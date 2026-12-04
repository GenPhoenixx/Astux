package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestSignalPublishFanoutMatchesYWebRTC(t *testing.T) {
	server := httptest.NewServer(newMux())
	t.Cleanup(server.Close)

	first := dialSignal(t, server.URL)
	defer first.Close()
	second := dialSignal(t, server.URL)
	defer second.Close()

	for _, conn := range []*websocket.Conn{first, second} {
		if err := conn.WriteJSON(map[string]any{"type": "subscribe", "topics": []string{"mission-1"}}); err != nil {
			t.Fatal(err)
		}
	}
	waitForSignalSubscribers(t, "mission-1", 2)

	if err := first.WriteJSON(map[string]any{
		"type":  "publish",
		"topic": "mission-1",
		"data":  map[string]string{"type": "announce", "from": "peer-a"},
	}); err != nil {
		t.Fatal(err)
	}

	for _, conn := range []*websocket.Conn{first, second} {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("read publish: %v", err)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		var clients int
		if err := json.Unmarshal(got["clients"], &clients); err != nil || clients != 2 {
			t.Fatalf("clients = %s, want 2", got["clients"])
		}
		if string(got["data"]) != `{"from":"peer-a","type":"announce"}` {
			t.Fatalf("data = %s", got["data"])
		}
	}
}

func TestSignalPingAndUnsubscribe(t *testing.T) {
	server := httptest.NewServer(newMux())
	t.Cleanup(server.Close)

	first := dialSignal(t, server.URL)
	defer first.Close()
	second := dialSignal(t, server.URL)
	defer second.Close()

	for _, conn := range []*websocket.Conn{first, second} {
		if err := conn.WriteJSON(map[string]any{"type": "subscribe", "topics": []string{"mission-2"}}); err != nil {
			t.Fatal(err)
		}
	}
	waitForSignalSubscribers(t, "mission-2", 2)

	if err := second.WriteJSON(map[string]any{"type": "unsubscribe", "topics": []string{"mission-2"}}); err != nil {
		t.Fatal(err)
	}
	waitForSignalSubscribers(t, "mission-2", 1)

	if err := first.WriteJSON(map[string]string{"type": "ping"}); err != nil {
		t.Fatal(err)
	}
	_ = first.SetReadDeadline(time.Now().Add(2 * time.Second))
	var pong map[string]string
	if err := first.ReadJSON(&pong); err != nil || pong["type"] != "pong" {
		t.Fatalf("ping response = %#v, error %v", pong, err)
	}

	if err := first.WriteJSON(map[string]string{"type": "publish", "topic": "mission-2"}); err != nil {
		t.Fatal(err)
	}
	_, _, err := first.ReadMessage()
	if err != nil {
		t.Fatalf("publisher should receive its own room broadcast: %v", err)
	}
	_ = second.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	_, _, err = second.ReadMessage()
	if err == nil || !strings.Contains(err.Error(), "i/o timeout") {
		t.Fatalf("unsubscribed peer unexpectedly received data: %v", err)
	}
}

func TestSignalSurvivesHTTPTimeoutsAfterUpgrade(t *testing.T) {
	server := httptest.NewUnstartedServer(newMux())
	server.Config.ReadTimeout = 50 * time.Millisecond
	server.Config.WriteTimeout = 50 * time.Millisecond
	server.Start()
	t.Cleanup(server.Close)

	conn := dialSignal(t, server.URL)
	defer conn.Close()
	time.Sleep(100 * time.Millisecond)

	if err := conn.WriteJSON(map[string]string{"type": "ping"}); err != nil {
		t.Fatalf("write after HTTP timeout: %v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	var pong map[string]string
	if err := conn.ReadJSON(&pong); err != nil || pong["type"] != "pong" {
		t.Fatalf("ping response after HTTP timeout = %#v, error %v", pong, err)
	}
}

func dialSignal(t *testing.T, serverURL string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(serverURL, "http")
	conn, response, err := websocket.DefaultDialer.Dial(wsURL+"/signal", nil)
	if err != nil {
		if response != nil {
			t.Fatalf("dial /signal: %v (status %d)", err, response.StatusCode)
		}
		t.Fatalf("dial /signal: %v", err)
	}
	return conn
}

func waitForSignalSubscribers(t *testing.T, topic string, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_, got := signalRooms.subscribers(topic)
		if got == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	_, got := signalRooms.subscribers(topic)
	t.Fatalf("subscribers(%q) = %d, want %d", topic, got, want)
}
