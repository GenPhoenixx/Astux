package term

import (
	"fmt"
	"strings"
	"time"
)

// Simulations proposées par /demo, avec leur effet.
var demoChoix = []struct{ kind, effet string }{
	{"serpent", "CH2019 détecte un serpent"},
	{"malaise", "le bracelet signale un malaise"},
	{"orage", "orage sur le camp"},
	{"sable", "vent de sable"},
	{"stop", "retour au temps réel"},
}

// demoPage : page /demo, mode d'emploi de la simulation et état actuel.
func demoPage(b *strings.Builder, now, reel time.Time, d Demo) {
	header(b, now)
	b.WriteString(" SIMULER UN DÉPASSEMENT (jumeau numérique)\n")
	b.WriteString(" Avance l'horloge du jumeau jusqu'au prochain événement choisi, pour tous\n")
	b.WriteString(" les écrans (site et terminal), pendant 8 min. Le site se met à jour en\n")
	b.WriteString(" moins de 10 s ; son bouton « Simuler un dépassement » fait la même chose.\n")
	b.WriteString(Line('-') + "\n")
	for _, c := range demoChoix {
		fmt.Fprintf(b, "   %s %s\n", Pad("curl -d evenement="+c.kind+" <site>/demo", 40), c.effet)
	}
	b.WriteString(Line('-') + "\n")
	switch {
	case d.Kind != "" && d.Until > 0:
		fmt.Fprintf(b, " ÉTAT : %s simulé pour tous jusqu'à %s (heure réelle), encore %d min.\n",
			d.Kind, hm(d.Until), (d.Until-reel.Unix()+59)/60)
	case d.Kind != "":
		fmt.Fprintf(b, " ÉTAT : %s simulé pour cette requête seulement (?demo=%s).\n", d.Kind, d.Kind)
	default:
		b.WriteString(" ÉTAT : aucune simulation, temps réel.\n")
	}
	footer(b)
}
