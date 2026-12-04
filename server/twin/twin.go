// Package twin est le jumeau numérique côté serveur.
// Il doit rester identique, opération par opération, à web/src/lib/twin.js :
// le test de parité (twin_test.go) le vérifie.
package twin

import "math"

const seed = 2026

// SensorAir identifie la sonde de température de l'air (station Oryx).
const SensorAir = 1

// hash reproduit le hash JS : Math.imul + >>> 0 <=> multiplication uint32.
func hash(a, b, c uint32) float64 {
	h := (a ^ 0x9e3779b9) * 0x85ebca6b
	h = (h ^ b) * 0xc2b2ae35
	h = (h ^ c) * 0x27d4eb2f
	return float64(h^(h>>15)) / 4294967296
}

// noise : bruit lissé dans [-0.5, 0.5), interpolé entre fenêtres de 10 s.
func noise(sensor uint32, t float64) float64 {
	k := math.Floor(t / 10)
	f := t/10 - k
	ki := int64(k)
	a := hash(seed, sensor, uint32(ki))
	b := hash(seed, sensor, uint32(ki+1))
	return a + (b-a)*f - 0.5
}

// jsRound reproduit Math.round (arrondi de .5 vers +inf, contrairement à math.Round).
func jsRound(x float64) float64 { return math.Floor(x + 0.5) }

// dayCycle : cycle jour/nuit dans [-1, 1], -1 vers 3 h et +1 vers 15 h
// (heure de Namibie, UTC+2).
func dayCycle(t float64) float64 {
	h := math.Mod(math.Mod(t/3600+2, 24)+24, 24)
	return math.Sin((2 * math.Pi * (h - 9)) / 24)
}

// AirTemp renvoie la température de l'air (°C) à l'instant t (secondes Unix).
func AirTemp(t int64) float64 {
	tf := float64(t)
	day := dayCycle(tf)
	return jsRound((32.5+12.5*day+2*noise(SensorAir, tf))*10) / 10
}
