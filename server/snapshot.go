package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
)

const maxSnapshotBytes = 64 << 10

var snapshot = struct {
	sync.RWMutex
	data []byte
}{}

func snapshotHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		snapshot.RLock()
		data := append([]byte(nil), snapshot.data...)
		snapshot.RUnlock()
		if data == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(data)
	case http.MethodPut:
		data, err := readSnapshot(w, r)
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "snapshot exceeds 64 KiB", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "snapshot must be a JSON object no larger than 64 KiB", http.StatusBadRequest)
			return
		}
		snapshot.Lock()
		snapshot.data = data
		snapshot.Unlock()
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func readSnapshot(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	body := http.MaxBytesReader(w, r.Body, maxSnapshotBytes)
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return nil, errors.New("snapshot must be a JSON object")
	}
	return data, nil
}
