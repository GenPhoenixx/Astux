package term

import (
	"fmt"
	"strings"
	"time"

	"cockpit/twin"
)

// Robots CH2019 et QrX16, bracelet physio : blocs du cockpit, alertes et pages
// /robots et /sante.

// au : « au puits », « à l'hélisurface » ; du : « du puits », « de l'hélisurface ».
func au(site string) string {
	if strings.HasPrefix(site, "h") || strings.HasPrefix(site, "é") {
		return "à l'" + site
	}
	return "au " + site
}

func du(site string) string {
	if strings.HasPrefix(site, "h") || strings.HasPrefix(site, "é") {
		return "de l'" + site
	}
	return "du " + site
}

func vers(site string) string {
	if strings.HasPrefix(site, "h") || strings.HasPrefix(site, "é") {
		return "vers l'" + site
	}
	return "vers le " + site
}

func km(m float64) string { return fmt.Sprintf("%.1f km", m/1000) }

// chEtat : état de CH2019 en une phrase courte (30 colonnes au plus).
func chEtat(c twin.Sentinelle) (etat, suite string) {
	if c.Etat == "recharge" {
		return "en recharge aux panneaux", "reprise dans " + duree(c.Next)
	}
	return fmt.Sprintf("ronde côté %s (tour %d)", c.Cote, c.Tour), "fin dans " + duree(c.Next)
}

// qrxEtat : état de QrX16 en une phrase courte (30 colonnes au plus).
func qrxEtat(q twin.Mule) (etat, suite string) {
	switch q.Etat {
	case "aller":
		return fmt.Sprintf("%s (%s)", vers(q.Site), km(q.Dist)), "retour " + hm(q.Retour)
	case "site":
		return fmt.Sprintf("%s, %d kg chargés", au(q.Site), q.Charge), "retour " + hm(q.Retour)
	case "retour":
		return fmt.Sprintf("retour %s, %d kg", du(q.Site), q.Charge), "arrivée " + hm(q.Retour)
	}
	if q.Battery < 100 {
		return "au camp, en charge", ""
	}
	return "au camp, prête", ""
}

// robotsBloc : une ligne par robot (cockpit).
func robotsBloc(b *strings.Builder, c twin.Sentinelle, q twin.Mule) {
	b.WriteString(" ROBOTS\n")
	ligne := func(id, e, s string, batt int64) {
		l := fmt.Sprintf("   %s %s %s %3d %%   %s", Pad(id, 7), Pad(e, 30), Bar(float64(batt), 100, 6), batt, s)
		b.WriteString(strings.TrimRight(l, " ") + "\n")
	}
	e, s := chEtat(c)
	ligne("CH2019", e, s, c.Battery)
	e, s = qrxEtat(q)
	ligne("QrX16", e, s, q.Battery)
}

// physioBloc : mesures du bracelet sur deux lignes (cockpit).
func physioBloc(b *strings.Builder, p twin.Physio) {
	b.WriteString(" EXPLORATEUR (bracelet physio)\n")
	fmt.Fprintf(b, "   FC %3.0f bpm   Peau %4.1f °C   Activité : %-8s  Risque : %s\n",
		p.FC, p.Peau, p.Activite, twin.Risque[p.Risque])
}

// alertesObjets : alertes des robots et du bracelet.
func alertesObjets(c twin.Sentinelle, q twin.Mule, p twin.Physio, now time.Time) []string {
	var l []string
	if s := c.Serpent; s.Start > 0 {
		l = append(l, fmt.Sprintf("[DANGER]    Serpent détecté par CH2019 côté %s, à %.0f m du camp",
			s.Cote, s.Dist))
	}
	if p.Malaise.Start > 0 {
		l = append(l, fmt.Sprintf("[DANGER]    Malaise suspecté : FC %.0f, peau %.1f °C. Ombre, eau, QG",
			p.FC, p.Peau))
	} else if p.Risque == 1 {
		l = append(l, fmt.Sprintf("[ATTENTION] Effort sous chaleur : FC %.0f, peau %.1f °C. Fais une pause",
			p.FC, p.Peau))
	}
	if p.Battery < 30 {
		l = append(l, fmt.Sprintf("[ATTENTION] Bracelet à recharger (%d %%)", p.Battery))
	}
	if c.Etat == "recharge" {
		l = append(l, fmt.Sprintf("[INFO]      CH2019 en recharge : pas de ronde avant %s",
			hm(now.Unix()+c.Next*60)))
	}
	if q.Etat != "camp" {
		l = append(l, fmt.Sprintf("[INFO]      QrX16 en mission (%s), retour au camp vers %s", q.Site, hm(q.Retour)))
	}
	return l
}

// rang : ordre d'affichage des alertes (Danger, Attention, Info).
func rang(a string) int {
	switch {
	case strings.HasPrefix(a, "[DANGER]"):
		return 0
	case strings.HasPrefix(a, "[ATTENTION]"):
		return 1
	}
	return 2
}

// trier : alertes par gravité, ordre conservé à gravité égale.
func trier(l []string) []string {
	var out []string
	for r := 0; r <= 2; r++ {
		for _, a := range l {
			if rang(a) == r {
				out = append(out, a)
			}
		}
	}
	return out
}

func listeAlertes(b *strings.Builder, l []string, vide string) {
	b.WriteString(" ALERTES\n")
	if len(l) == 0 {
		b.WriteString("   " + vide + "\n")
	}
	for _, a := range trier(l) {
		b.WriteString("   " + a + "\n")
	}
}

func position2(lat, lon, dist float64) string {
	return fmt.Sprintf("%.5f, %.5f  (à %.0f m du camp)", lat, lon, dist)
}

// robots : page /robots.
func robots(b *strings.Builder, now time.Time) {
	t := now.Unix()
	c, q := twin.CH2019(t), twin.QrX16(t)
	header(b, now)
	b.WriteString(Title(" ROBOT SENTINELLE CH2019", "["+strings.ToUpper(c.Etat)+"] ") + "\n")
	if c.Etat == "ronde" {
		fmt.Fprintf(b, "   État       ronde, côté %s, tour %d sur 13\n", c.Cote, c.Tour)
	} else {
		b.WriteString("   État       en recharge à la borne des panneaux solaires\n")
	}
	fmt.Fprintf(b, "   Position   %s\n", position2(c.Lat, c.Lon, c.Dist))
	_, s := chEtat(c)
	fmt.Fprintf(b, "   Batterie   %s %3d %%   %s\n", Bar(float64(c.Battery), 100, 10), c.Battery, s)
	if sp := c.Serpent; sp.Start > 0 {
		fmt.Fprintf(b, "   Serpent    DÉTECTÉ côté %s, à %.0f m du camp, à %s\n", sp.Cote, sp.Dist, hm(sp.Start))
	} else if c.Etat == "ronde" {
		b.WriteString("   Serpent    aucun détecté\n")
	} else {
		b.WriteString("   Serpent    surveillance interrompue pendant la recharge\n")
	}
	b.WriteString("   Ronde      carré de 100 m autour du camp, 13 min 20 s par tour ;\n")
	b.WriteString("              3 h de ronde, puis 1 h de recharge\n")
	b.WriteString(Line('-') + "\n")
	b.WriteString(Title(" MULE QrX16", "["+strings.ToUpper(q.Etat)+"] ") + "\n")
	e, _ := qrxEtat(q)
	fmt.Fprintf(b, "   État       %s\n", e)
	fmt.Fprintf(b, "   Position   %s\n", position2(q.Lat, q.Lon, q.Dist))
	fmt.Fprintf(b, "   Batterie   %s %3d %%\n", Bar(float64(q.Battery), 100, 10), q.Battery)
	fmt.Fprintf(b, "   Charge     %d kg\n", q.Charge)
	if q.Etat != "camp" {
		fmt.Fprintf(b, "   Mission    %s, départ %s, retour au camp %s\n", q.Site, hm(q.Retour-9000), hm(q.Retour))
	}
	b.WriteString("   Missions   départs possibles à 06:00 et 17:00 : puits (eau, 2,5 km)\n")
	b.WriteString("              ou hélisurface (ravitaillement, 3 km), 2 h 30 aller-retour\n")
	b.WriteString(Line('-') + "\n")
	listeAlertes(b, alertesObjets(c, q, twin.Physio{Battery: 100}, now), "Aucune alerte robot.")
	b.WriteString(" Mesures calculées par le jumeau numérique des robots.\n")
	footer(b)
}

// sante : page /sante (bracelet physio).
func sante(b *strings.Builder, now time.Time) {
	t := now.Unix()
	p, m := twin.Bracelet(t), twin.Station(t)
	header(b, now)
	b.WriteString(Title(" BRACELET PHYSIO (explorateur)", "RISQUE "+strings.ToUpper(twin.Risque[p.Risque])+" ") + "\n")
	fmt.Fprintf(b, "   Fréquence cardiaque  %3.0f bpm   %s\n", p.FC, Bar(p.FC-40, 110, 20))
	fmt.Fprintf(b, "   Température peau    %4.1f °C    %s\n", p.Peau, Bar(p.Peau-31, 8, 20))
	fmt.Fprintf(b, "   Activité prévue      %s\n", p.Activite)
	fmt.Fprintf(b, "   Air au camp         %4.1f °C    coup de chaleur (air) : %s\n", m.Air, twin.Chaleur[m.Heat])
	fmt.Fprintf(b, "   Batterie             %s %3d %%   recharge chaque soir à 21:00\n",
		Bar(float64(p.Battery), 100, 10), p.Battery)
	b.WriteString("   Seuils : modéré dès 115 bpm ou 37 °C, élevé dès 130 bpm ou 38 °C\n")
	b.WriteString(Line('-') + "\n")
	listeAlertes(b, alertesObjets(twin.Sentinelle{}, twin.Mule{Etat: "camp"}, p, now), "Aucune alerte santé.")
	b.WriteString(Line('-') + "\n")
	graphe(b, " FRÉQUENCE CARDIAQUE PRÉVUE 24 H (bpm)", t,
		func(s int64) float64 { return twin.Bracelet(s).FC }, 50, 15)
	b.WriteString(" Mesures calculées par le jumeau numérique du bracelet.\n")
	footer(b)
}
