package twin

import "math"

// Robots CH2019 (sentinelle) et QrX16 (mule).
// Copie opération par opération de la partie « robots » de web/src/lib/twin.js.

func mod(a, n int64) int64     { return (a%n + n) % n }
func secOfDay(t int64) int64   { return mod(t+7200, 86400) }
func dayIndex(t int64) int64   { return floorDiv(t+7200, 86400) }
func toLat(dy float64) float64 { return round5(CampLat + dy/mPerDegLat) }
func toLon(dx float64) float64 { return round5(CampLon + dx/mPerDegLon) }

// --- Robot sentinelle CH2019 ------------------------------------------------

// Cotes : côtés du carré de ronde, dans l'ordre du parcours (sens horaire).
var Cotes = []string{"nord", "est", "sud", "ouest"}

const (
	chDemi         = 50 // demi-côté du carré (m)
	chTour         = 800
	chCycle        = 4 * 3600
	chRonde        = 3 * 3600
	chPhase        = 5400
	chDockDX       = -45 // borne de recharge, aux panneaux
	chDockDY       = 22
	evSerpent      = 920
	serpentFenetre = 1800
	serpentProba   = 0.05
	serpentDuree   = 600
)

// Serpent : détection de CH2019 ; zéros si aucune en cours.
type Serpent struct {
	Start int64   `json:"start"`
	End   int64   `json:"end"`
	Dist  float64 `json:"dist"` // distance au camp (m)
	Cote  string  `json:"cote"`
}

// Sentinelle : état de CH2019 (mêmes champs que le JS).
type Sentinelle struct {
	ID      string  `json:"id"`
	Etat    string  `json:"etat"` // ronde ou recharge
	Cote    string  `json:"cote"`
	Tour    int64   `json:"tour"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Dist    float64 `json:"dist"`
	Battery int64   `json:"battery"`
	Next    int64   `json:"next"` // minutes avant la fin de la ronde ou la reprise
	Serpent Serpent `json:"serpent"`
}

func rondePos(s int64) (dx, dy float64, cote string) {
	p := float64(s) / 2
	c := int(math.Floor(p / 100))
	u := p - float64(c)*100
	switch c {
	case 0:
		dx, dy = -chDemi+u, chDemi
	case 1:
		dx, dy = chDemi, chDemi-u
	case 2:
		dx, dy = chDemi-u, -chDemi
	default:
		dx, dy = -chDemi, -chDemi+u
	}
	return dx, dy, Cotes[c]
}

// serpentAt : serpent de la fenêtre k, s'il a été détecté.
func serpentAt(k int64) (Serpent, bool) {
	if hash(seed, evSerpent, uint32(k)) >= serpentProba {
		return Serpent{}, false
	}
	start := k*serpentFenetre + int64(math.Floor(hash(seed, evSerpent+1, uint32(k))*20))*60
	m := mod(start+chPhase, chCycle)
	if m >= chRonde {
		return Serpent{}, false
	}
	dx, dy, cote := rondePos(m % chTour)
	return Serpent{start, start + serpentDuree, round1(math.Sqrt(dx*dx + dy*dy)), cote}, true
}

// CH2019 renvoie l'état du robot sentinelle à l'instant t.
func CH2019(t int64) Sentinelle {
	tf := float64(t)
	m := mod(t+chPhase, chCycle)
	ronde := m < chRonde
	dx, dy, cote := float64(chDockDX), float64(chDockDY), "panneaux"
	if ronde {
		dx, dy, cote = rondePos(m % chTour)
	}
	dx = round1(dx + noise(510, tf)*2)
	dy = round1(dy + noise(511, tf)*2)
	r := Sentinelle{ID: "CH2019", Etat: "recharge", Cote: cote,
		Lat: toLat(dy), Lon: toLon(dx), Dist: round1(math.Sqrt(dx*dx + dy*dy))}
	if ronde {
		r.Etat = "ronde"
		r.Tour = m/chTour + 1
		r.Battery = 100 - 25*m/3600
		r.Next = (chRonde - m) / 60
	} else {
		r.Battery = 25 + 75*(m-chRonde)/3600
		r.Next = (chCycle - m) / 60
	}
	if s, ok := serpentAt(floorDiv(t, serpentFenetre)); ok && t >= s.Start && t < s.End {
		r.Serpent = s
	}
	return r
}

// --- Mule QrX16 ---------------------------------------------------------------

// Site : destination d'une mission de QrX16 (mètres est/nord du camp).
type Site struct {
	Name   string
	DX, DY float64
}

var QrxSites = []Site{
	{"puits", -1500, 2000},
	{"hélisurface", 2400, -1800},
}

const (
	evQrx        = 940
	qrxProba     = 0.7
	qrxTrajet    = 2700
	qrxSite      = 3600
	qrxMission   = 2*qrxTrajet + qrxSite
	qrxRechargeH = 20
)

var qrxDeparts = [2]int64{6 * 3600, 17 * 3600}

// Mule : état de QrX16 (mêmes champs que le JS).
type Mule struct {
	ID      string  `json:"id"`
	Etat    string  `json:"etat"` // camp, aller, site, retour
	Site    string  `json:"site"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Dist    float64 `json:"dist"`
	Battery int64   `json:"battery"`
	Charge  int64   `json:"charge"` // kg
	Retour  int64   `json:"retour"` // arrivée au camp (s Unix), 0 au camp
}

type mission struct {
	start, load, drain int64
	site               Site
}

func qrxMissionAt(d int64, i int) (mission, bool) {
	k := uint32(d*2 + int64(i))
	if hash(seed, evQrx, k) >= qrxProba {
		return mission{}, false
	}
	site := QrxSites[int(math.Floor(hash(seed, evQrx+1, k)*float64(len(QrxSites))))]
	load := 40 + int64(math.Floor(hash(seed, evQrx+2, k)*5))*10
	return mission{d*86400 - 7200 + qrxDeparts[i], load, 10 + load/10, site}, true
}

// QrX16 renvoie l'état de la mule à l'instant t.
func QrX16(t int64) Mule {
	tf := float64(t)
	d0 := dayIndex(t)
	var cur, last *mission
	for d := d0 - 1; d <= d0; d++ {
		for i := 0; i < 2; i++ {
			ms, ok := qrxMissionAt(d, i)
			if !ok || ms.start > t {
				continue
			}
			if t < ms.start+qrxMission {
				cur = &ms
			} else {
				last = &ms
			}
		}
	}
	r := Mule{ID: "QrX16", Etat: "camp", Battery: 100}
	f, tx, ty := 0.0, 0.0, 0.0
	if cur != nil {
		e := t - cur.start
		r.Site = cur.site.Name
		r.Retour = cur.start + qrxMission
		r.Battery = 100 - cur.drain*e/3600
		tx, ty = cur.site.DX, cur.site.DY
		switch {
		case e < qrxTrajet:
			r.Etat = "aller"
			f = float64(e) / qrxTrajet
		case e < qrxTrajet+qrxSite:
			r.Etat = "site"
			f = 1
			r.Charge = cur.load * (e - qrxTrajet) / qrxSite
		default:
			r.Etat = "retour"
			f = 1 - float64(e-qrxTrajet-qrxSite)/qrxTrajet
			r.Charge = cur.load
		}
	} else if last != nil {
		fin := last.start + qrxMission
		reste := 100 - last.drain*qrxMission/3600
		r.Battery = min(100, reste+qrxRechargeH*(t-fin)/3600)
	}
	dx := round1(tx*f + noise(520, tf)*4)
	dy := round1(ty*f + noise(521, tf)*4)
	r.Lat, r.Lon = toLat(dy), toLon(dx)
	r.Dist = round1(math.Sqrt(dx*dx + dy*dy))
	return r
}
