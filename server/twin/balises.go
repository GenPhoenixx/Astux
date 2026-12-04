package twin

import (
	"math"
	"strconv"
)

// Balises GPS B1 à B6 : une balise posée sur chaque équipement de sortie.
// Copie opération par opération de la partie « balises » de web/src/lib/twin.js.

const (
	CampLat          = -24.73412 // position du sac (B1), au camp
	CampLon          = 15.29285
	mPerDegLat       = 111320
	mPerDegLon       = 101120 // à -24,7° (cos fixé : pas de trigo à comparer)
	BaliseMaxM       = 10     // au-delà : loin du sac
	BaliseMinBattery = 30     // en dessous : à recharger (%)
	BaliseDrainH     = 9      // points de batterie perdus par heure
	oubliFenetre     = 1800   // fenêtre d'oubli (s)
	oubliProba       = 0.08   // probabilité d'oubli par fenêtre
)

// Lieu est un endroit du camp où un objet peut être oublié (mètres est/nord).
type Lieu struct {
	Name   string
	DX, DY float64
}

var Lieux = []Lieu{
	{"tente", 28, -19},
	{"panneaux", -45, 22},
	{"abri", 15, 52},
}

// BaliseDef décrit une balise : cycle de recharge (s), décalage, et Fixe si
// l'objet ne peut pas être oublié (le sac lui-même).
type BaliseDef struct {
	Num           uint32
	Name          string
	Period, Phase int64
	Fixe          bool
}

var BaliseDefs = []BaliseDef{
	{1, "Sac à dos", 10 * 3600, 7 * 3600, true},
	{2, "Trousse", 6 * 3600, 1 * 3600, false},
	{3, "Gourde 1", 7 * 3600, 4 * 3600, false},
	{4, "Gourde 2", 27000, 2 * 3600, false}, // 7 h 30
	{5, "Tél. satellite", 5 * 3600, 3 * 3600, false},
	{6, "Lampe", 8 * 3600, 6 * 3600, false},
}

// Balise est l'état d'une balise à un instant donné (mêmes champs que le JS).
type Balise struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	Dist     float64 `json:"dist"`
	Where    string  `json:"where"` // lieu de l'oubli, vide si avec l'explorateur
	Near     bool    `json:"near"`
	Battery  int64   `json:"battery"`
	Autonomy int64   `json:"autonomy"` // minutes
	OK       bool    `json:"ok"`
}

func round1(x float64) float64 { return jsRound(x*10) / 10 }
func round5(x float64) float64 { return jsRound(x*1e5) / 1e5 }

// BaliseAt renvoie l'état de la balise d à l'instant t (secondes Unix).
func BaliseAt(d BaliseDef, t int64) Balise {
	tf := float64(t)
	w := uint32(int64(math.Floor(tf / oubliFenetre)))
	oubli := !d.Fixe && hash(seed, 100+d.Num, w) < oubliProba
	dx := round1(noise(300+d.Num, tf) * 4)
	dy := round1(noise(400+d.Num, tf) * 4)
	where := ""
	if oubli {
		l := Lieux[int(math.Floor(hash(seed, 150+d.Num, w)*float64(len(Lieux))))]
		dx = round1(l.DX + dx)
		dy = round1(l.DY + dy)
		where = l.Name
	}
	dist := round1(math.Sqrt(dx*dx + dy*dy))
	near := dist <= BaliseMaxM
	m := ((t+d.Phase)%d.Period + d.Period) % d.Period
	battery := 100 - BaliseDrainH*m/3600 // m >= 0 : division entière = Math.floor
	return Balise{
		ID: "B" + strconv.Itoa(int(d.Num)), Name: d.Name,
		Lat:  round5(CampLat + dy/mPerDegLat),
		Lon:  round5(CampLon + dx/mPerDegLon),
		Dist: dist, Where: where, Near: near,
		Battery: battery, Autonomy: battery * 60 / BaliseDrainH,
		OK: near && battery >= BaliseMinBattery,
	}
}

// Balises renvoie toutes les balises à l'instant t.
func Balises(t int64) []Balise {
	out := make([]Balise, len(BaliseDefs))
	for i, d := range BaliseDefs {
		out[i] = BaliseAt(d, t)
	}
	return out
}
