package term

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Aucune page texte ne doit dépasser 80 colonnes (défi curl-moi ça).
func TestWidth80(t *testing.T) {
	now := time.Date(2026, 12, 3, 21, 14, 0, 0, Namib)
	for _, p := range []string{"/", "/help", "/sortie", "/taches", "/meteo", "/robots", "/sante", "/demo", "/inconnue"} {
		for _, demo := range []string{"", "orage", "sable", "serpent", "malaise"} {
			var b strings.Builder
			d := DemoDe(demo, now)
			if demo == "serpent" {
				d.Until = now.Unix() + 480 // simulation partagée
			}
			Render(&b, p, now, d)
			for i, l := range strings.Split(b.String(), "\n") {
				if n := utf8.RuneCountInString(l); n > Width {
					t.Errorf("%s (demo %q) ligne %d : %d colonnes", p, demo, i+1, n)
				}
				if strings.ContainsAny(l, "<>") && strings.Contains(l, "</") {
					t.Errorf("%s ligne %d : HTML ?", p, i+1)
				}
			}
		}
	}
}

// Render tronque à 80 colonnes en dernier recours (Fit) : ce test vérifie que
// les pages du jumeau ne sont jamais tronquées, quel que soit leur état
// (deux semaines, toutes les 7 minutes).
func TestBalisesNeverTruncated(t *testing.T) {
	start := time.Date(2026, 12, 3, 0, 0, 0, 0, Namib)
	for i := 0; i < 14*24*60/7; i++ {
		now := start.Add(time.Duration(i) * 7 * time.Minute)
		for name, page := range map[string]func(*strings.Builder, time.Time){
			"/": cockpit, "/sortie": sortie, "/meteo": meteo, "/robots": robots, "/sante": sante} {
			var b strings.Builder
			page(&b, now)
			for _, l := range strings.Split(b.String(), "\n") {
				if n := utf8.RuneCountInString(l); n > Width {
					t.Fatalf("%s à %s : %d colonnes\n%q", name, now, n, l)
				}
			}
		}
	}
}
