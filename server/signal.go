package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	maxSignalConnections  = 200
	maxSignalMessageBytes = 64 << 10
	maxSignalTopics       = 16
	maxSignalTopicBytes   = 128
	signalPingInterval    = 25 * time.Second
	signalPongTimeout     = 55 * time.Second
	signalWriteTimeout    = 5 * time.Second
)

var (
	signalSlots = make(chan struct{}, maxSignalConnections)
	signalRooms = newSignalRooms()
	signalWS    = websocket.Upgrader{HandshakeTimeout: signalWriteTimeout}
)

type signalPeer struct {
	conn  *websocket.Conn
	write sync.Mutex
	rooms map[string]struct{}
}

type signalBroker struct {
	mu    sync.Mutex
	rooms map[string]map[*signalPeer]struct{}
}

func newSignalRooms() *signalBroker {
	return &signalBroker{rooms: make(map[string]map[*signalPeer]struct{})}
}

func signalHandler(w http.ResponseWriter, r *http.Request) {
	select {
	case signalSlots <- struct{}{}:
	default:
		http.Error(w, "too many signaling connections", http.StatusServiceUnavailable)
		return
	}

	conn, err := signalWS.Upgrade(w, r, nil)
	if err != nil {
		<-signalSlots
		return
	}
	peer := &signalPeer{conn: conn, rooms: make(map[string]struct{})}
	done := make(chan struct{})
	defer func() {
		close(done)
		signalRooms.removePeer(peer)
		conn.Close()
		<-signalSlots
	}()

	if err := conn.UnderlyingConn().SetDeadline(time.Time{}); err != nil {
		return
	}
	conn.SetReadLimit(maxSignalMessageBytes)
	conn.SetReadDeadline(time.Now().Add(signalPongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(signalPongTimeout))
	})

	go peer.keepAlive(done)

	for {
		messageType, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if messageType != websocket.TextMessage {
			peer.closeWith(websocket.CloseUnsupportedData, "text messages only")
			return
		}
		if err := peer.handleMessage(data); err != nil {
			peer.closeWith(websocket.ClosePolicyViolation, err.Error())
			return
		}
	}
}

func (p *signalPeer) handleMessage(data []byte) error {
	var message map[string]json.RawMessage
	if err := json.Unmarshal(data, &message); err != nil || message == nil {
		return errors.New("invalid JSON message")
	}

	var messageType string
	if err := json.Unmarshal(message["type"], &messageType); err != nil {
		return errors.New("message type is required")
	}

	switch messageType {
	case "subscribe", "unsubscribe":
		var topics []string
		if err := json.Unmarshal(message["topics"], &topics); err != nil || len(topics) > maxSignalTopics {
			return errors.New("invalid topics")
		}
		for _, topic := range topics {
			if topic == "" || len(topic) > maxSignalTopicBytes {
				return errors.New("invalid topic")
			}
			if messageType == "subscribe" {
				if _, exists := p.rooms[topic]; !exists && len(p.rooms) >= maxSignalTopics {
					return errors.New("too many subscribed topics")
				}
				signalRooms.subscribe(p, topic)
			} else {
				signalRooms.unsubscribe(p, topic)
			}
		}
	case "publish":
		var topic string
		if err := json.Unmarshal(message["topic"], &topic); err != nil || topic == "" || len(topic) > maxSignalTopicBytes {
			return errors.New("invalid topic")
		}
		if _, subscribed := p.rooms[topic]; !subscribed {
			return nil
		}
		receivers, count := signalRooms.subscribers(topic)
		message["clients"], _ = json.Marshal(count)
		payload, err := json.Marshal(message)
		if err != nil {
			return errors.New("invalid publish message")
		}
		for _, receiver := range receivers {
			if err := receiver.send(payload); err != nil {
				receiver.conn.Close()
			}
		}
	case "ping":
		return p.send([]byte(`{"type":"pong"}`))
	}
	return nil
}

func (p *signalPeer) keepAlive(done <-chan struct{}) {
	ticker := time.NewTicker(signalPingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			p.write.Lock()
			_ = p.conn.SetWriteDeadline(time.Now().Add(signalWriteTimeout))
			err := p.conn.WriteMessage(websocket.PingMessage, nil)
			p.write.Unlock()
			if err != nil {
				p.conn.Close()
				return
			}
		}
	}
}

func (p *signalPeer) send(data []byte) error {
	p.write.Lock()
	defer p.write.Unlock()
	if err := p.conn.SetWriteDeadline(time.Now().Add(signalWriteTimeout)); err != nil {
		return err
	}
	return p.conn.WriteMessage(websocket.TextMessage, data)
}

func (p *signalPeer) closeWith(code int, reason string) {
	_ = p.conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(code, reason),
		time.Now().Add(signalWriteTimeout),
	)
}

func (b *signalBroker) subscribe(peer *signalPeer, topic string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	subscribers := b.rooms[topic]
	if subscribers == nil {
		subscribers = make(map[*signalPeer]struct{})
		b.rooms[topic] = subscribers
	}
	subscribers[peer] = struct{}{}
	peer.rooms[topic] = struct{}{}
}

func (b *signalBroker) unsubscribe(peer *signalPeer, topic string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.removeLocked(peer, topic)
}

func (b *signalBroker) removePeer(peer *signalPeer) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for topic := range peer.rooms {
		b.removeLocked(peer, topic)
	}
}

func (b *signalBroker) removeLocked(peer *signalPeer, topic string) {
	if subscribers := b.rooms[topic]; subscribers != nil {
		delete(subscribers, peer)
		if len(subscribers) == 0 {
			delete(b.rooms, topic)
		}
	}
	delete(peer.rooms, topic)
}

func (b *signalBroker) subscribers(topic string) ([]*signalPeer, int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	subscribers := b.rooms[topic]
	peers := make([]*signalPeer, 0, len(subscribers))
	for peer := range subscribers {
		peers = append(peers, peer)
	}
	return peers, len(peers)
}
