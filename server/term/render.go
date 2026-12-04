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
	case "/sortie":
		sortie(&b, now)
	case "/taches", "/meteo":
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
	b.WriteString(Line('-') + "\n")
	// Gestion par exception : seules les balises qui posent problème.
	tags := twin.Tags(now.Unix())
	ready := countReady(tags)
	b.WriteString(Title(" SAC DE SORTIE (balises GPS Tag-Q)", verdict(ready, len(tags))+" ") + "\n")
	for _, g := range tags {
		if !g.OK {
			tagLine(b, g)
		}
	}
	footer(b)
}

// sortie : check-list complète du sac, d'après les balises Tag-Q.
func sortie(b *strings.Builder, now time.Time) {
	header(b, now)
	tags := twin.Tags(now.Unix())
	ready := countReady(tags)
	b.WriteString(Title(" SAC DE SORTIE (balises GPS Tag-Q)", verdict(ready, len(tags))+" ") + "\n")
	b.WriteString(Line('-') + "\n")
	b.WriteString("       OBJET              BATT.   TEMP.    POSITION\n")
	for _, g := range tags {
		tagLine(b, g)
	}
	b.WriteString(Line('-') + "\n")
	fmt.Fprintf(b, " Prêt = dans le sac (%d m ou moins) et batterie d'au moins %d %%.\n",
		twin.TagPresentM, twin.TagMinBatt)
	fmt.Fprintf(b, " Sac au camp : %.5f, %.5f. Mesures calculées par le jumeau numérique.\n",
		twin.CampLat, twin.CampLon)
	footer(b)
}

func countReady(tags []twin.Tag) int {
	n := 0
	for _, g := range tags {
		if g.OK {
			n++
		}
	}
	return n
}

func verdict(ready, total int) string {
	if ready == total {
		return fmt.Sprintf("PRÊT %d/%d", ready, total)
	}
	return fmt.Sprintf("PAS PRÊT %d/%d", ready, total)
}

// tagLine : une ligne par balise, le problème en fin de ligne.
func tagLine(b *strings.Builder, g twin.Tag) {
	box, pos, warn := "[x]", "dans le sac", ""
	if !g.Present {
		box = "[ ]"
		pos = fmt.Sprintf("%s, %.0f m", g.Where, g.Dist)
		warn = "/!\\ absent"
	}
	if g.Battery < twin.TagMinBatt {
		if warn == "" {
			warn = "/!\\ à recharger"
		} else {
			warn += ", batt."
		}
	}
	// 7 + 19 + 5 + 10 + 19 + 1 + 19 (alerte) = 80 colonnes au plus.
	line := fmt.Sprintf("   %s %s%3d %%  %5.1f °C  %s",
		box, Pad(g.Name, 19), g.Battery, g.Temp, Pad(pos, 17))
	b.WriteString(strings.TrimRight(line+" "+warn, " ") + "\n")
}

func help(b *strings.Builder) {
	b.WriteString(Line('=') + "\n")
	b.WriteString(" AIDE - version terminal du Cockpit Explorateur\n")
	b.WriteString(Line('=') + "\n")
	b.WriteString(` Chemins :
   /            cockpit : météo, alertes, robots, objets du sac à régler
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
