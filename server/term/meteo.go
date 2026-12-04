package term

import (
	"fmt"
	"strings"
	"time"

	"cockpit/twin"
)

// Station Oryx : bloc du cockpit, alertes météo et page /meteo.

var conseilChaleur = []string{
	"FAIBLE",
	"MODÉRÉ - boire régulièrement",
	"ÉLEVÉ - limiter l'effort, rester à l'ombre",
}

func hm(unix int64) string { return time.Unix(unix, 0).In(Namib).Format("15:04") }

// meteoBloc : mesures principales de la station (cockpit et /meteo).
func meteoBloc(b *strings.Builder, m twin.Meteo) {
	b.WriteString(" MÉTÉO DU CAMP (station Oryx)\n")
	fmt.Fprintf(b, "   Air       %5.1f °C  %s   Sol       %5.1f °C\n", m.Air, Bar(m.Air, 50, 20), m.Sol)
	fmt.Fprintf(b, "   Humidité  %3.0f %%      Vent  %2.0f km/h %-2s (rafales %2.0f)  Pression %4.0f hPa\n",
		m.Hum, m.Wind, m.Dir, m.Gust, m.Press)
	fmt.Fprintf(b, "   Coup de chaleur : %s\n", conseilChaleur[m.Heat])
}

// alertesMeteo : événements de la station, du plus grave au moins grave.
// Danger : orage ou vent de sable en cours ou dans les 30 min.
// Info : orage dans les 6 h, vent de sable prévu (12 h).
func alertesMeteo(m twin.Meteo, now time.Time) []string {
	t := now.Unix()
	var danger, autres []string
	if s := m.Sable; s.Start > 0 {
		switch {
		case t >= s.Start:
			danger = append(danger, fmt.Sprintf("[DANGER]    Vent de sable en cours, rafales %.0f km/h, fin vers %s",
				m.Gust, hm(s.End)))
		case s.Start-t <= 30*60:
			danger = append(danger, fmt.Sprintf("[DANGER]    Vent de sable dans %d min : abrite-toi dans la tente",
				(s.Start-t+59)/60))
		default:
			autres = append(autres, fmt.Sprintf("[INFO]      Vent de sable prévu vers %s", hm(s.Start)))
		}
	}
	if o := m.Orage; o.Start > 0 {
		switch {
		case t >= o.Start:
			danger = append(danger, fmt.Sprintf("[DANGER]    Orage en cours jusqu'à %s", hm(o.End)))
		case o.Start-t <= 30*60:
			danger = append(danger, fmt.Sprintf("[DANGER]    Orage imminent (%s) : rentre au camp", hm(o.Start)))
		case o.Start-t <= 6*3600:
			autres = append(autres, fmt.Sprintf("[INFO]      Orage possible %s - %s", hm(o.Start), hm(o.End)))
		}
	}
	if m.Heat == 2 {
		autres = append([]string{fmt.Sprintf("[ATTENTION] Chaleur élevée au camp : %.1f °C", m.Air)}, autres...)
	}
	return append(danger, autres...)
}

func alertes(b *strings.Builder, m twin.Meteo, now time.Time) {
	listeAlertes(b, alertesMeteo(m, now), "Aucune alerte météo.")
}

// meteo : page /meteo, mesures, journée et prévision de l'air sur 24 h.
func meteo(b *strings.Builder, now time.Time) {
	t := now.Unix()
	m := twin.Station(t)
	header(b, now)
	meteoBloc(b, m)
	fmt.Fprintf(b, "   Tendance pression : %+.0f hPa en 3 h\n", m.Trend)
	fmt.Fprintf(b, "   Aujourd'hui : min %.1f °C à %s, max %.1f °C à %s\n",
		m.Min, hm(m.MinAt), m.Max, hm(m.MaxAt))
	b.WriteString(Line('-') + "\n")
	alertes(b, m, now)
	b.WriteString(Line('-') + "\n")
	graphe(b, " PRÉVISION AIR 24 H (°C)", t, twin.AirTemp, 20, 5)
	b.WriteString(" Mesures calculées par le jumeau numérique de la station Oryx.\n")
	footer(b)
}

// graphe : valeur de f de l'heure en cours à +23 h, une colonne de 3
// caractères par heure, 6 lignes de pas « step » à partir de « base ».
func graphe(b *strings.Builder, titre string, t int64, f func(int64) float64, base, step float64) {
	start := t - t%3600
	var v [24]float64
	for i := range v {
		v[i] = f(start + int64(i)*3600)
	}
	b.WriteString(titre + "\n")
	for r := 5; r >= 0; r-- {
		seuil := base + float64(r)*step
		row := fmt.Sprintf("  %3.0f |", seuil)
		for _, x := range v {
			if x >= seuil {
				row += " ##"
			} else {
				row += "   "
			}
		}
		b.WriteString(strings.TrimRight(row, " ") + "\n")
	}
	b.WriteString("      +" + strings.Repeat("---", 24) + "\n")
	labels := "       "
	for i := 0; i < 24; i += 3 {
		h := time.Unix(start+int64(i)*3600, 0).In(Namib).Hour()
		labels += Pad(fmt.Sprintf("%02dh", h), 9)
	}
	b.WriteString(strings.TrimRight(labels, " ") + "\n")
}
