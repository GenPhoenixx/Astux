// Package term produit les pages texte 80 colonnes servies à curl.
// Toutes les largeurs se comptent en runes (pas en octets) : « é » = 1 colonne.
// Pas d'emoji ni de caractère double largeur.
package term

import (
	"strings"
	"unicode/utf8"
)

// Width est la largeur maximale d'une ligne.
const Width = 80

// Pad complète s avec des espaces jusqu'à n runes, ou le tronque à n runes.
func Pad(s string, n int) string {
	c := utf8.RuneCountInString(s)
	if c > n {
		r := []rune(s)
		return string(r[:n])
	}
	return s + strings.Repeat(" ", n-c)
}

// Line renvoie une ligne de séparation de 80 caractères.
func Line(ch rune) string { return strings.Repeat(string(ch), Width) }

// Title met left à gauche et right à droite sur 80 colonnes.
func Title(left, right string) string {
	gap := Width - utf8.RuneCountInString(left) - utf8.RuneCountInString(right)
	if gap < 1 {
		return Pad(left, Width)
	}
	return left + strings.Repeat(" ", gap) + right
}

// Bar dessine une jauge ASCII [####----] de largeur intérieure w.
func Bar(v, max float64, w int) string {
	if max <= 0 {
		max = 1
	}
	n := int(v / max * float64(w))
	n = min(max0(n), w)
	return "[" + strings.Repeat("#", n) + strings.Repeat("-", w-n) + "]"
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// Fit tronque chaque ligne à 80 runes : dernier filet de sécurité avant l'envoi.
func Fit(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if utf8.RuneCountInString(l) > Width {
			lines[i] = Pad(l, Width)
		}
	}
	return strings.Join(lines, "\n")
}
