package twin

import (
	"encoding/json"
	"os"
	"testing"
)

// TestParityJS compare AirTemp aux valeurs produites par twin.js
// (générées par `node tests/twin-parity.mjs`).
func TestParityJS(t *testing.T) {
	raw, err := os.ReadFile("testdata/parity.json")
	if err != nil {
		t.Fatalf("lancer d'abord `node tests/twin-parity.mjs` depuis la racine : %v", err)
	}
	var cases []struct {
		T   int64   `json:"t"`
		Air float64 `json:"air"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 1000 {
		t.Fatalf("seulement %d instants, 1000 attendus", len(cases))
	}
	fails := 0
	for _, c := range cases {
		if got := AirTemp(c.T); got != c.Air {
			fails++
			if fails <= 10 {
				t.Errorf("t=%d : Go %.1f, JS %.1f", c.T, got, c.Air)
			}
		}
	}
	if fails > 0 {
		t.Fatalf("%d/%d divergences Go/JS", fails, len(cases))
	}
}

func TestAirTempRange(t *testing.T) {
	for s := int64(1796256000); s < 1796256000+86400; s += 60 {
		if v := AirTemp(s); v < 18 || v > 47 {
			t.Fatalf("t=%d : %.1f °C hors plage", s, v)
		}
	}
}
