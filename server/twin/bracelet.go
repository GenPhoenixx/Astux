package twin

import "math"

// Bracelet physio de l'explorateur, et mode démo.
// Copie opération par opération de la partie « bracelet » de web/src/lib/twin.js.

// Activites : activité prévue (index de Planning).
var Activites = []string{"sommeil", "repos", "marche", "travail"}

// Risque : libellés du risque physiologique (0 faible, 1 modéré, 2 élevé).
var Risque = []string{"faible", "modéré", "élevé"}

var planning = [24]int{0, 0, 0, 0, 0, 1, 2, 2, 2, 2, 3, 3, 1, 1, 1, 1, 3, 3, 3, 1, 1, 1, 0, 0}
var fcBase = [4]float64{52, 66, 105, 88}

const (
	sensorFC         = 530
	sensorPeau       = 531
	evMalaise        = 930
	malaiseProba     = 0.12
	malaiseDuree     = 20 * 60
	braceletDrainH   = 3
	braceletRecharge = 21 * 3600
)

// Physio : mesures du bracelet (mêmes champs que le JS).
type Physio struct {
	FC       float64   `json:"fc"`   // battements par minute
	Peau     float64   `json:"peau"` // °C
	Activite string    `json:"activite"`
	Risque   int       `json:"risque"`
	Battery  int64     `json:"battery"`
	Malaise  Evenement `json:"malaise"`
}

func malaiseDay(d int64) (Evenement, bool) {
	if hash(seed, evMalaise, uint32(d)) >= malaiseProba {
		return Evenement{}, false
	}
	start := d*86400 - 7200 + 13*3600 + int64(math.Floor(hash(seed, evMalaise+1, uint32(d))*18))*600
	return Evenement{start, start + malaiseDuree}, true
}

// Bracelet renvoie les mesures du bracelet physio à l'instant t.
func Bracelet(t int64) Physio {
	tf := float64(t)
	act := planning[secOfDay(t)/3600]
	air := AirTemp(t)
	chaud := math.Max(0, air-30)
	var ml Evenement
	if e, ok := malaiseDay(dayIndex(t)); ok && t >= e.Start && t < e.End {
		ml = e
	}
	fc := jsRound(fcBase[act] + 0.8*chaud + 8*noise(sensorFC, tf))
	bump := 0.0
	if act >= 2 {
		bump = 0.6
	}
	peau := round1(33.6 + 0.12*(air-30) + bump + 0.4*noise(sensorPeau, tf))
	if ml.Start != 0 {
		fc = jsRound(140 + 8*noise(sensorFC, tf))
		peau = round1(38.6 + 0.4*noise(sensorPeau, tf))
	}
	risque := 0
	switch {
	case peau >= 38 || fc >= 130:
		risque = 2
	case peau >= 37 || fc >= 115:
		risque = 1
	}
	return Physio{
		FC: fc, Peau: peau, Activite: Activites[act], Risque: risque,
		Battery: 100 - braceletDrainH*mod(secOfDay(t)-braceletRecharge, 86400)/3600,
		Malaise: ml,
	}
}

// Demos : événements que le mode démo sait provoquer.
var Demos = []string{"orage", "sable", "serpent", "malaise"}

// Prochain renvoie le début (s Unix) du prochain événement kind après t, ou 0.
// Le mode démo avance l'horloge jusque-là (voir prochain() dans twin.js).
func Prochain(kind string, t int64) int64 {
	switch kind {
	case "orage", "sable":
		pas := int64(86400)
		if kind == "sable" {
			pas = 12 * 3600
		}
		for i, s := 0, t; i < 60; i, s = i+1, s+pas {
			ev := Orage(s)
			if kind == "sable" {
				ev = Sable(s)
			}
			if ev.Start > t {
				return ev.Start
			}
		}
	case "serpent":
		for k, n := floorDiv(t, serpentFenetre), 0; n < 2000; k, n = k+1, n+1 {
			if s, ok := serpentAt(k); ok && s.Start > t {
				return s.Start
			}
		}
	case "malaise":
		for d, n := dayIndex(t), 0; n < 200; d, n = d+1, n+1 {
			if e, ok := malaiseDay(d); ok && e.Start > t {
				return e.Start
			}
		}
	}
	return 0
}
