package twin

import "math"

// Station météo Oryx (camp) : air, sol, hygrométrie, vent, pression, et deux
// événements prévus à l'avance (orage, vent de sable).
// Copie opération par opération de la partie « station » de web/src/lib/twin.js.

const (
	sensorSol    = 2
	sensorHum    = 3
	sensorVent   = 4
	sensorRafale = 5
	sensorDir    = 6
	sensorPress  = 7
	evOrage      = 900
	evSable      = 910

	chaleurModere = 35
	chaleurEleve  = 41

	orageProba   = 0.4
	orageDuree   = 2 * 3600
	sableFenetre = 4 * 3600
	sableProba   = 0.15
	sableDuree   = 40 * 60
)

// Directions du vent, par secteur de 45°.
var Directions = []string{"N", "NE", "E", "SE", "S", "SO", "O", "NO"}

// Chaleur : libellés du risque de coup de chaleur (0 faible, 1 modéré, 2 élevé).
var Chaleur = []string{"faible", "modéré", "élevé"}

// Evenement : début et fin (secondes Unix) ; {0, 0} si aucun de prévu.
type Evenement struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

// Meteo : toutes les mesures de la station (mêmes champs que le JS).
type Meteo struct {
	Air   float64   `json:"air"`
	Sol   float64   `json:"sol"`
	Hum   float64   `json:"hum"`
	Wind  float64   `json:"wind"`
	Gust  float64   `json:"gust"`
	Dir   string    `json:"dir"`
	Press float64   `json:"press"`
	Trend float64   `json:"trend"` // hPa en 3 h
	Heat  int       `json:"heat"`
	Min   float64   `json:"min"`
	MinAt int64     `json:"minAt"`
	Max   float64   `json:"max"`
	MaxAt int64     `json:"maxAt"`
	Orage Evenement `json:"orage"`
	Sable Evenement `json:"sable"`
}

// slow : bruit lent dans [-0.5, 0.5), interpolé entre fenêtres de w secondes.
func slow(sensor uint32, t, w float64) float64 {
	k := math.Floor(t / w)
	f := t/w - k
	ki := int64(k)
	a := hash(seed, sensor, uint32(ki))
	b := hash(seed, sensor, uint32(ki+1))
	return a + (b-a)*f - 0.5
}

func floorDiv(a, b int64) int64 { return int64(math.Floor(float64(a) / float64(b))) }

func dayStart(t int64) int64 { return floorDiv(t+7200, 86400)*86400 - 7200 }

// Orage renvoie le prochain orage non terminé à t (aujourd'hui ou demain).
func Orage(t int64) Evenement {
	d0 := floorDiv(t+7200, 86400)
	for d := d0; d <= d0+1; d++ {
		if hash(seed, evOrage, uint32(d)) >= orageProba {
			continue
		}
		start := d*86400 - 7200 + (18+int64(math.Floor(hash(seed, evOrage+1, uint32(d))*4)))*3600
		if start+orageDuree > t {
			return Evenement{start, start + orageDuree}
		}
	}
	return Evenement{}
}

// Sable renvoie le prochain vent de sable non terminé à t (12 h à venir).
func Sable(t int64) Evenement {
	k0 := floorDiv(t, sableFenetre)
	for k := k0; k <= k0+3; k++ {
		if hash(seed, evSable, uint32(k)) >= sableProba {
			continue
		}
		start := k*sableFenetre + int64(math.Floor(hash(seed, evSable+1, uint32(k))*12))*600
		if start+sableDuree > t {
			return Evenement{start, start + sableDuree}
		}
	}
	return Evenement{}
}

func pressure(t int64) float64 {
	ev := Sable(t)
	drop := 0.0
	if ev.Start > 0 && t < ev.End {
		drop = math.Min(math.Max(float64(t-(ev.Start-3600))/3600, 0), 1) * 4
	}
	tf := float64(t)
	return jsRound(1009 - 2*dayCycle(tf) + 3*slow(sensorPress, tf, 3600) - drop)
}

// AirDay renvoie le min et le max de l'air sur la journée (pas de 10 min).
func AirDay(t int64) (min float64, minAt int64, max float64, maxAt int64) {
	d := dayStart(t)
	min, max = math.Inf(1), math.Inf(-1)
	minAt, maxAt = d, d
	for i := int64(0); i < 144; i++ {
		s := d + i*600
		v := AirTemp(s)
		if v < min {
			min, minAt = v, s
		}
		if v > max {
			max, maxAt = v, s
		}
	}
	return
}

// Station renvoie toutes les mesures de la station Oryx à l'instant t.
func Station(t int64) Meteo {
	tf := float64(t)
	day := dayCycle(tf)
	air := AirTemp(t)
	ev := Sable(t)
	inSable := ev.Start > 0 && t >= ev.Start && t < ev.End
	wind := jsRound(14 + 8*day + 10*noise(sensorVent, tf))
	if inSable {
		wind = jsRound(55 + 10*noise(sensorVent, tf))
	}
	gust := math.Max(wind, jsRound(wind*1.5+6*noise(sensorRafale, tf)))
	press := pressure(t)
	heat := 0
	if air >= chaleurEleve {
		heat = 2
	} else if air >= chaleurModere {
		heat = 1
	}
	m := Meteo{
		Air:   air,
		Sol:   jsRound((43+25*day+3*noise(sensorSol, tf))*10) / 10,
		Hum:   jsRound(15 - 9*day + 4*noise(sensorHum, tf)),
		Wind:  wind,
		Gust:  gust,
		Dir:   Directions[int(math.Floor(hash(seed, sensorDir, uint32(floorDiv(t, 3600)))*8))],
		Press: press,
		Trend: press - pressure(t-3*3600),
		Heat:  heat,
		Orage: Orage(t),
		Sable: ev,
	}
	m.Min, m.MinAt, m.Max, m.MaxAt = AirDay(t)
	return m
}
