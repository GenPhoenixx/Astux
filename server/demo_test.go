package main

import (
	"encoding/json"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cockpit/term"
)

func faire(t *testing.T, method, path, body, accept string) *httptest.ResponseRecorder {
	t.Helper()
	if dist == nil {
		dist, _ = fs.Sub(distFS, "dist") // fait par main() en production
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Accept", accept)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)
	return rec
}

// curl -d evenement=serpent <site>/demo : l'état change pour tout le monde,
// visible côté terminal (page d'accueil) et côté site (/api/demo).
func TestDemoCurlPuisSite(t *testing.T) {
	t.Cleanup(func() { partage.d = term.Demo{} })
	rec := faire(t, "POST", "/demo", "evenement=serpent", "*/*")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "OK : serpent simulé") ||
		!strings.Contains(rec.Body.String(), "Serpent détecté par CH2019") {
		t.Fatalf("POST /demo : %d\n%s", rec.Code, rec.Body)
	}
	if !strings.Contains(faire(t, "GET", "/", "", "*/*").Body.String(), "SIMULATION : serpent, pour tous") {
		t.Fatal("la page texte ne montre pas la simulation partagée")
	}
	var d term.Demo
	json.Unmarshal(faire(t, "GET", "/api/demo", "", "application/json").Body.Bytes(), &d)
	if d.Kind != "serpent" || d.Offset <= 0 || d.Until == 0 {
		t.Fatalf("GET /api/demo = %+v", d)
	}
	// curl -d stop : retour au temps réel.
	if rec := faire(t, "POST", "/demo", "stop", "*/*"); !strings.Contains(rec.Body.String(), "simulation arrêtée") {
		t.Fatalf("stop : %s", rec.Body)
	}
	json.Unmarshal(faire(t, "GET", "/api/demo", "", "application/json").Body.Bytes(), &d)
	if d.Kind != "" {
		t.Fatalf("après stop : %+v", d)
	}
}

// Bouton du site : POST /api/demo, puis la version texte le montre.
func TestDemoSitePuisCurl(t *testing.T) {
	t.Cleanup(func() { partage.d = term.Demo{} })
	rec := faire(t, "POST", "/api/demo", "evenement=malaise", "application/json")
	var d term.Demo
	if json.Unmarshal(rec.Body.Bytes(), &d); rec.Code != 200 || d.Kind != "malaise" {
		t.Fatalf("POST /api/demo : %d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(faire(t, "GET", "/sante", "", "*/*").Body.String(), "Malaise suspecté") {
		t.Fatal("/sante ne montre pas le malaise simulé")
	}
}

func TestDemoRefuse(t *testing.T) {
	t.Cleanup(func() { partage.d = term.Demo{} })
	if rec := faire(t, "POST", "/demo", "evenement=volcan", "*/*"); rec.Code != 400 || !strings.Contains(rec.Body.String(), "inconnu") {
		t.Fatalf("événement inconnu : %d %s", rec.Code, rec.Body)
	}
	if rec := faire(t, "POST", "/api/demo", "evenement=volcan", "application/json"); rec.Code != 400 {
		t.Fatalf("API, événement inconnu : %d", rec.Code)
	}
	if d := demoActive(time.Now()); d.Kind != "" {
		t.Fatalf("un refus a lancé une simulation : %+v", d)
	}
}
