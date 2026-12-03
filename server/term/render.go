package term

import (
	"fmt"
	"io"
	"strings"
	"time"

	"cockpit/twin"
)

// Namib : heure de Namibie (UTC+2, pas d'heure d'été).
var Namib = time.FixedZone("CAT", 2*3600)

var jours = [...]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}

// Render écrit la page texte correspondant à path. Renvoie false si la page
// n'existe pas (l'appelant envoie alors un 404).
func Render(w io.Writer, path string, now time.Time) bool {
	var b strings.Builder
	switch strings.TrimSuffix(path, "/") {
	case "":
		cockpit(&b, now)
	case "/help":
		help(&b)
	case "/sortie", "/taches", "/meteo":
		header(&b, now)
		fmt.Fprintf(&b, " %s : page en construction (phase 2).\n", path)
		footer(&b)
	default:
		header(&b, now)
		fmt.Fprintf(&b, " Page inconnue : %s\n", path)
		footer(&b)
		io.WriteString(w, Fit(b.String()))
		return false
	}
	io.WriteString(w, Fit(b.String()))
	return true
}

func header(b *strings.Builder, now time.Time) {
	n := now.In(Namib)
	date := fmt.Sprintf("%s %s", jours[n.Weekday()], n.Format("02/01 15:04"))
	b.WriteString(Line('=') + "\n")
	b.WriteString(Title(" COCKPIT EXPLORATEUR - Mission Seul dans le Namib", date+" ") + "\n")
	b.WriteString(Line('=') + "\n")
}

func footer(b *strings.Builder) {
	b.WriteString(Line('-') + "\n")
	b.WriteString(" Autres vues :  curl <site>/sortie   curl <site>/taches   curl <site>/help\n")
	b.WriteString(Line('=') + "\n")
}

func cockpit(b *strings.Builder, now time.Time) {
	header(b, now)
	air := twin.AirTemp(now.Unix())
	b.WriteString(" METEO DU CAMP (station Oryx)\n")
	fmt.Fprintf(b, "   Air      %5.1f °C   %s\n", air, Bar(air, 50, 20))
	b.WriteString(Line('-') + "\n")
	b.WriteString(" ALERTES      (phase 2)\n")
	b.WriteString(" ROBOTS       QrX16 (mule), CH2019 (sentinelle) - phase 2\n")
	b.WriteString(" SAC (Tag-Q)  phase 2\n")
	footer(b)
}

func help(b *strings.Builder) {
	b.WriteString(Line('=') + "\n")
	b.WriteString(" AIDE - version terminal du Cockpit Explorateur\n")
	b.WriteString(Line('=') + "\n")
	b.WriteString(` Chemins :
   /            cockpit : météo, alertes, robots, résumé du sac
   /sortie      check-list de sortie, verdict prêt / pas prêt
   /taches      tâches du jour, faites et en retard
   /meteo       mesures + prévision 24 h (mini-graphique ASCII)
   /healthz     état du serveur et mémoire (RSS)
   /help        cette aide

 Options :
   ?format=txt  force le texte     ?format=html  force le HTML

 Exemple :
   curl -sL --max-time 10 <site>/sortie
`)
	b.WriteString(Line('=') + "\n")
}
