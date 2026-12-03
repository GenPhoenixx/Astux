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
	for _, p := range []string{"/", "/help", "/sortie", "/taches", "/meteo", "/inconnue"} {
		var b strings.Builder
		Render(&b, p, now)
		for i, l := range strings.Split(b.String(), "\n") {
			if n := utf8.RuneCountInString(l); n > Width {
				t.Errorf("%s ligne %d : %d colonnes", p, i+1, n)
			}
			if strings.ContainsAny(l, "<>") && strings.Contains(l, "</") {
				t.Errorf("%s ligne %d : HTML ?", p, i+1)
			}
		}
	}
}
