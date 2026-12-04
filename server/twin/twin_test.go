package twin

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type parityCase struct {
	T    int64   `json:"t"`
	Air  float64 `json:"air"`
	Tags []Tag   `json:"tags"`
}

func loadParity(t *testing.T) []parityCase {
	t.Helper()
	raw, err := os.ReadFile("testdata/parity.json")
	if err != nil {
		t.Fatalf("lancer d'abord `node tests/twin-parity.mjs` depuis la racine : %v", err)
	}
	var cases []parityCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 1000 {
		t.Fatalf("seulement %d instants, 1000 attendus", len(cases))
	}
	return cases
}

// TestParityJS compare AirTemp aux valeurs produites par twin.js
// (générées par `node tests/twin-parity.mjs`).
func TestParityJS(t *testing.T) {
	cases := loadParity(t)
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

// TestParityTagsJS compare les balises Tag-Q, champ par champ, à twin.js.
func TestParityTagsJS(t *testing.T) {
	cases := loadParity(t)
	fails := 0
	for _, c := range cases {
		if got := Tags(c.T); !reflect.DeepEqual(got, c.Tags) {
			fails++
			if fails <= 5 {
				t.Errorf("t=%d :\n Go %+v\n JS %+v", c.T, got, c.Tags)
			}
		}
	}
	if fails > 0 {
		t.Fatalf("%d/%d divergences Go/JS sur les balises", fails, len(cases))
	}
}

func TestTagsRange(t *testing.T) {
	for s := int64(1796256000); s < 1796256000+7*86400; s += 97 {
		for _, g := range Tags(s) {
			if g.Battery < 0 || g.Battery > 100 || g.Dist < 0 || g.Dist > 100 {
				t.Fatalf("t=%d : balise hors plage %+v", s, g)
			}
			if g.Present != (g.Where == "dans le sac") {
				t.Fatalf("t=%d : présence incohérente %+v", s, g)
			}
		}
	}
}

func TestAirTempRange(t *testing.T) {
	for s := int64(1796256000); s < 1796256000+86400; s += 60 {
		if v := AirTemp(s); v < 18 || v > 47 {
			t.Fatalf("t=%d : %.1f °C hors plage", s, v)
		}
	}
}
