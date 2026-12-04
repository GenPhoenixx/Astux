package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSnapshotPutAndGet(t *testing.T) {
	setSnapshotForTest(t, nil)
	mux := newMux()

	put := httptest.NewRequest(http.MethodPut, "/api/snapshot", strings.NewReader(`{"radio":{"present":true}}`))
	putResponse := httptest.NewRecorder()
	mux.ServeHTTP(putResponse, put)
	if putResponse.Code != http.StatusNoContent {
		t.Fatalf("PUT status = %d, want %d", putResponse.Code, http.StatusNoContent)
	}

	getResponse := httptest.NewRecorder()
	mux.ServeHTTP(getResponse, httptest.NewRequest(http.MethodGet, "/api/snapshot", nil))
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", getResponse.Code, http.StatusOK)
	}
	if got, want := getResponse.Body.String(), `{"radio":{"present":true}}`; got != want {
		t.Fatalf("GET body = %q, want %q", got, want)
	}
	if got := getResponse.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}

func TestSnapshotRejectsInvalidAndOversizedBodies(t *testing.T) {
	setSnapshotForTest(t, nil)

	for _, test := range []struct {
		name string
		body string
		want int
	}{
		{name: "invalid JSON", body: `{"broken":`, want: http.StatusBadRequest},
		{name: "not an object", body: `[]`, want: http.StatusBadRequest},
		{name: "too large", body: `{"value":"` + strings.Repeat("x", maxSnapshotBytes) + `"}`, want: http.StatusRequestEntityTooLarge},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPut, "/api/snapshot", strings.NewReader(test.body))
			snapshotHandler(response, request)
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}

func TestSnapshotGetEmptyAndRejectsMethods(t *testing.T) {
	setSnapshotForTest(t, nil)

	getResponse := httptest.NewRecorder()
	snapshotHandler(getResponse, httptest.NewRequest(http.MethodGet, "/api/snapshot", nil))
	if getResponse.Code != http.StatusNotFound {
		t.Fatalf("empty GET status = %d, want %d", getResponse.Code, http.StatusNotFound)
	}

	postResponse := httptest.NewRecorder()
	snapshotHandler(postResponse, httptest.NewRequest(http.MethodPost, "/api/snapshot", nil))
	if postResponse.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want %d", postResponse.Code, http.StatusMethodNotAllowed)
	}
	if got := postResponse.Header().Get("Allow"); got != "GET, PUT" {
		t.Fatalf("Allow = %q", got)
	}
}

func setSnapshotForTest(t *testing.T, data []byte) {
	t.Helper()
	snapshot.Lock()
	previous := snapshot.data
	snapshot.data = data
	snapshot.Unlock()
	t.Cleanup(func() {
		snapshot.Lock()
		snapshot.data = previous
		snapshot.Unlock()
	})
}
