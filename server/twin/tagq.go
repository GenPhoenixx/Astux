package twin

import "math"

// Balises GPS Tag-Q : une balise posée sur chaque équipement de sortie.
// Copie opération par opération de la partie Tag-Q de web/src/lib/twin.js.

// Position du sac de sortie (au camp), en degrés décimaux.
const (
	CampLat     = -24.73412
	CampLon     = 15.29285
	mPerDegLat  = 111320
	mPerDegLon  = 101120 // à -24,7° (cos fixé : pas de trigo à comparer)
	TagPresentM = 3      // dans le sac si à 3 m ou moins
	TagMinBatt  = 50     // batterie minimale pour partir (%)
	tagWindow   = 1800   // fenêtre d'oubli (s)
	tagForget   = 0.08   // probabilité d'oubli par fenêtre
)

// Spot est un endroit du camp où un objet peut être oublié (mètres est/nord).
type Spot struct {
	Name   string
	DX, DY float64
}

var Spots = []Spot{
	{"tente", 12, -8},
	{"atelier", -25, 14},
	{"panneaux", 40, 30},
	{"abri QrX16", -60, -35},
}

// TagDef décrit une balise : cycle de recharge (s), décalage et points perdus par cycle.
type TagDef struct {
	ID            uint32
	Name          string
	Period, Phase int64
	Drain         int64
}

var TagDefs = []TagDef{
	{1, "Radio VHF", 40 * 3600, 11 * 3600, 80},
	{2, "Téléphone sat.", 30 * 3600, 3 * 3600, 70},
	{3, "Gourde 1", 20 * 86400, 5 * 86400, 25},
	{4, "Gourde 2", 20 * 86400, 12 * 86400, 25},
	{5, "Trousse de secours", 25 * 86400, 2 * 86400, 30},
	{6, "Lampe frontale", 18 * 3600, 7 * 3600, 70},
}

// Tag est l'état d'une balise à un instant donné (mêmes champs que le JS).
type Tag struct {
	ID      uint32  `json:"id"`
	Name    string  `json:"name"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Dist    float64 `json:"dist"`
	Where   string  `json:"where"`
	Present bool    `json:"present"`
	Battery int64   `json:"battery"`
	Temp    float64 `json:"temp"`
	OK      bool    `json:"ok"`
}

func round1(x float64) float64 { return jsRound(x*10) / 10 }
func round5(x float64) float64 { return jsRound(x*1e5) / 1e5 }

// TagAt renvoie l'état de la balise d à l'instant t (secondes Unix).
func TagAt(d TagDef, t int64) Tag {
	tf := float64(t)
	w := int64(math.Floor(tf / tagWindow))
	forgotten := hash(seed, 100+d.ID, uint32(w)) < tagForget
	dx := round1(noise(300+d.ID, tf) * 2)
	dy := round1(noise(400+d.ID, tf) * 2)
	where := "dans le sac"
	if forgotten {
		s := Spots[int(math.Floor(hash(seed, 150+d.ID, uint32(w))*float64(len(Spots))))]
		dx = round1(s.DX + dx)
		dy = round1(s.DY + dy)
		where = s.Name
	}
	dist := round1(math.Sqrt(dx*dx + dy*dy))
	present := dist <= TagPresentM
	m := ((t+d.Phase)%d.Period + d.Period) % d.Period
	battery := 100 - d.Drain*m/d.Period // m >= 0 : division entière = Math.floor
	off := 6.0
	if present {
		off = 2
	}
	temp := round1(AirTemp(t) + off + noise(200+d.ID, tf))
	return Tag{
		ID: d.ID, Name: d.Name,
		Lat:  round5(CampLat + dy/mPerDegLat),
		Lon:  round5(CampLon + dx/mPerDegLon),
		Dist: dist, Where: where, Present: present,
		Battery: battery, Temp: temp,
		OK: present && battery >= TagMinBatt,
	}
}

// Tags renvoie toutes les balises à l'instant t.
func Tags(t int64) []Tag {
	out := make([]Tag, len(TagDefs))
	for i, d := range TagDefs {
		out[i] = TagAt(d, t)
	}
	return out
}
