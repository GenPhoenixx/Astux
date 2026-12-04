package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"cockpit/term"
)

// Simulation partagée (« simuler un dépassement », défis Ctrl+Alt+Lab et
// curl-moi ça) : POST /demo (curl) ou POST /api/demo (bouton du site) avance
// l'horloge du jumeau jusqu'au prochain événement choisi, pour tous les
// clients, pendant demoDuree. Le site relit GET /api/demo toutes les 10 s.
// Ce n'est pas une donnée échangée entre utilisateurs : seulement un réglage
// de démonstration du jumeau, gardé en mémoire (perdu au redémarrage).

const demoDuree = 8 * 60 // secondes

var partage = struct {
	sync.Mutex
	d term.Demo
}{}

// demoActive renvoie la simulation partagée en cours, ou Demo{}.
func demoActive(now time.Time) term.Demo {
	partage.Lock()
	defer partage.Unlock()
	if partage.d.Until > now.Unix() {
		return partage.d
	}
	return term.Demo{}
}

// demoLancer démarre (ou arrête, kind = "stop") la simulation partagée.
func demoLancer(kind string, now time.Time) (term.Demo, error) {
	var d term.Demo
	if kind != "stop" {
		d = term.DemoDe(kind, now)
		if d.Kind == "" {
			return d, fmt.Errorf("événement inconnu : %q (orage, sable, serpent, malaise ou stop)", kind)
		}
		d.Until = now.Unix() + demoDuree
	}
	partage.Lock()
	partage.d = d
	partage.Unlock()
	return d, nil
}

// demoDe : simulation qui s'applique à cette requête. ?demo= (propre à la
// requête) l'emporte sur la simulation partagée.
func demoDe(r *http.Request, now time.Time) term.Demo {
	if d := term.DemoDe(r.URL.Query().Get("demo"), now); d.Kind != "" {
		return d
	}
	return demoActive(now)
}

// evenementDe lit le choix dans le corps du POST : evenement=serpent, ou
// simplement « serpent » (curl -d serpent).
func evenementDe(w http.ResponseWriter, r *http.Request) string {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if err := r.ParseForm(); err != nil {
		return ""
	}
	if k := r.PostForm.Get("evenement"); k != "" {
		return k
	}
	for k := range r.PostForm {
		return k
	}
	return ""
}

// demoTexte : POST /demo, pour curl. Répond par la page d'accueil simulée.
func demoTexte(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	d, err := demoLancer(evenementDe(w, r), now)
	var buf bytes.Buffer
	if !wantsText(r) {
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(&buf, " ERREUR : %s\n", err)
		term.Render(&buf, "/demo", now, demoActive(now))
		w.Write(buf.Bytes())
		return
	}
	if d.Kind == "" {
		buf.WriteString(" OK : simulation arrêtée, retour au temps réel pour tous.\n")
	} else {
		fmt.Fprintf(&buf, " OK : %s simulé pour tous pendant 8 min (site et terminal).\n", d.Kind)
	}
	term.Render(&buf, "/", now, d)
	w.Write(buf.Bytes())
}

// demoAPI : GET / POST /api/demo, pour le site (JSON).
func demoAPI(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	d := demoActive(now)
	if r.Method == http.MethodPost {
		var err error
		if d, err = demoLancer(evenementDe(w, r), now); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
	}
	json.NewEncoder(w).Encode(d)
}
