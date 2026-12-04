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
//
// demo (paramètre ?demo=) : si c'est un événement connu (twin.Demos), l'horloge
// est avancée jusqu'à 1 min après le début du prochain événement de ce type.
func Render(w io.Writer, path string, now time.Time, demo string) bool {
	var b strings.Builder
	if s := twin.Prochain(demo, now.Unix()); s > 0 {
		avance := (s + 60 - now.Unix()) / 60
		now = time.Unix(s+60, 0)
		fmt.Fprintf(&b, " MODE DÉMO : prochain %s, horloge avancée de %s\n", demo, duree(avance))
	}
	switch strings.TrimSuffix(path, "/") {
	case "":
		cockpit(&b, now)
	case "/help":
		help(&b)
	case "/sortie":
		sortie(&b, now)
	case "/meteo":
		meteo(&b, now)
	case "/robots":
		robots(&b, now)
	case "/sante":
		sante(&b, now)
	case "/taches":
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
	b.WriteString(" Autres vues : curl <site>/sortie  /meteo  /robots  /sante  /taches  /help\n")
	b.WriteString(Line('=') + "\n")
}

func cockpit(b *strings.Builder, now time.Time) {
	header(b, now)
	t := now.Unix()
	m := twin.Station(t)
	c, q, p := twin.CH2019(t), twin.QrX16(t), twin.Bracelet(t)
	meteoBloc(b, m)
	b.WriteString(Line('-') + "\n")
	listeAlertes(b, append(alertesMeteo(m, now), alertesObjets(c, q, p, now)...), "Aucune alerte.")
	b.WriteString(Line('-') + "\n")
	physioBloc(b, p)
	b.WriteString(Line('-') + "\n")
	// Gestion par exception : les balises en attention une par une,
	// les autres regroupées sur une ligne.
	bs := twin.Balises(t)
	b.WriteString(Title(fmt.Sprintf(" BALISES GPS (%d)", len(bs)), verdict(bs)+" ") + "\n")
	var okIDs []string
	minOK := int64(100)
	for _, g := range bs {
		if !g.OK {
			fmt.Fprintf(b, "   %s  %s %s %3d %%   %s %s\n",
				g.ID, Pad(g.Name, 16), Bar(float64(g.Battery), 100, 6), g.Battery,
				Pad(position(g), 20), warning(g))
			continue
		}
		okIDs = append(okIDs, g.ID)
		minOK = min(minOK, g.Battery)
	}
	if len(okIDs) > 0 {
		fmt.Fprintf(b, "   %s>=%3d %%   avec l'explorateur\n",
			Pad(strings.Join(okIDs, " "), 28), minOK)
	}
	b.WriteString(Line('-') + "\n")
	robotsBloc(b, c, q)
	footer(b)
}

// sortie : check-list complète d'après les balises GPS B1 à B6.
func sortie(b *strings.Builder, now time.Time) {
	header(b, now)
	bs := twin.Balises(now.Unix())
	b.WriteString(Title(" SORTIE - BALISES GPS", verdict(bs)+" ") + "\n")
	b.WriteString(Line('-') + "\n")
	b.WriteString("   ETAT  BALISE  OBJET           BATTERIE        AUTONOMIE  POSITION\n")
	for _, g := range bs {
		etat := "ok"
		if !g.OK {
			etat = "ATT."
		}
		// 3 + 6 + 8 + 16 + 16 + 11 + 20 = 80 colonnes au plus.
		fmt.Fprintf(b, "   %s%s%s%s %3d %%  %s%s\n",
			Pad(etat, 6), Pad(g.ID, 8), Pad(g.Name, 16), Bar(float64(g.Battery), 100, 6),
			g.Battery, Pad(duree(g.Autonomy), 11), position(g))
	}
	b.WriteString(Line('-') + "\n")
	fmt.Fprintf(b, " Il faut %d %% de batterie minimum. Une balise à plus de %d m du sac\n",
		twin.BaliseMinBattery, twin.BaliseMaxM)
	b.WriteString(" passe en attention. Positions calculées par le jumeau numérique.\n")
	fmt.Fprintf(b, " Sac (B1) au camp : %.5f, %.5f.\n", twin.CampLat, twin.CampLon)
	footer(b)
}

// verdict : « PRÊT » ou « PAS PRÊT », barre et nombre de balises prêtes.
func verdict(bs []twin.Balise) string {
	n := 0
	for _, g := range bs {
		if g.OK {
			n++
		}
	}
	v := "PAS PRÊT"
	if n == len(bs) {
		v = "PRÊT"
	}
	return fmt.Sprintf("%s  %s %d/%d", v, Bar(float64(n), float64(len(bs)), 6), n, len(bs))
}

func position(g twin.Balise) string {
	if g.Near {
		return "avec l'explorateur"
	}
	return fmt.Sprintf("à %.0f m, %s", g.Dist, g.Where)
}

func warning(g twin.Balise) string {
	low := g.Battery < twin.BaliseMinBattery
	switch {
	case low && !g.Near:
		return "/!\\ batt., hors sac"
	case low:
		return "/!\\ à recharger"
	case !g.Near:
		return "/!\\ hors du sac"
	}
	return ""
}

// duree : minutes -> « 1 h 50 ».
func duree(min int64) string {
	return fmt.Sprintf("%d h %02d", min/60, min%60)
}

func help(b *strings.Builder) {
	b.WriteString(Line('=') + "\n")
	b.WriteString(" AIDE - version terminal du Cockpit Explorateur\n")
	b.WriteString(Line('=') + "\n")
	b.WriteString(` Chemins :
   /            cockpit : météo, alertes, bracelet, balises en attention, robots
   /sortie      balises GPS B1 à B6, verdict prêt / pas prêt
   /taches      tâches du jour, faites et en retard
   /meteo       station Oryx : mesures, alertes, prévision 24 h (ASCII)
   /robots      CH2019 (sentinelle, serpents) et QrX16 (mule, missions)
   /sante       bracelet physio : fréquence cardiaque, peau, risque
   /healthz     état du serveur et mémoire (RSS)
   /help        cette aide

 Options :
   ?format=txt  force le texte     ?format=html  force le HTML
   ?demo=orage  avance l'horloge au prochain orage (aussi : sable,
                serpent, malaise), pour montrer les alertes

 Exemple :
   curl -sL --max-time 10 <site>/sortie
`)
	b.WriteString(Line('=') + "\n")
}
