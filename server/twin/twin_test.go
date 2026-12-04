package twin

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type parityCase struct {
	T       int64    `json:"t"`
	Air     float64  `json:"air"`
	Balises []Balise `json:"balises"`
	Station Meteo    `json:"station"`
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

// TestParityBalisesJS compare les balises GPS, champ par champ, à twin.js.
func TestParityBalisesJS(t *testing.T) {
	cases := loadParity(t)
	fails := 0
	for _, c := range cases {
		if got := Balises(c.T); !reflect.DeepEqual(got, c.Balises) {
			fails++
			if fails <= 5 {
				t.Errorf("t=%d :\n Go %+v\n JS %+v", c.T, got, c.Balises)
			}
		}
	}
	if fails > 0 {
		t.Fatalf("%d/%d divergences Go/JS sur les balises", fails, len(cases))
	}
}

// TestParityStationJS compare la station Oryx, champ par champ, à twin.js.
func TestParityStationJS(t *testing.T) {
	cases := loadParity(t)
	fails := 0
	for _, c := range cases {
		if got := Station(c.T); got != c.Station {
			fails++
			if fails <= 5 {
				t.Errorf("t=%d :\n Go %+v\n JS %+v", c.T, got, c.Station)
			}
		}
	}
	if fails > 0 {
		t.Fatalf("%d/%d divergences Go/JS sur la station", fails, len(cases))
	}
}

func TestStationRange(t *testing.T) {
	for s := int64(1796256000); s < 1796256000+7*86400; s += 97 {
		m := Station(s)
		if m.Sol < 10 || m.Sol > 72 || m.Hum < 2 || m.Hum > 30 || m.Wind < 0 ||
			m.Gust < m.Wind || m.Press < 995 || m.Press > 1020 || m.Min > m.Air+3 || m.Max < m.Air-3 {
			t.Fatalf("t=%d : station hors plage %+v", s, m)
		}
	}
}

func TestBalisesRange(t *testing.T) {
	for s := int64(1796256000); s < 1796256000+7*86400; s += 97 {
		for _, g := range Balises(s) {
			if g.Battery < 5 || g.Battery > 100 || g.Dist < 0 || g.Dist > 100 {
				t.Fatalf("t=%d : balise hors plage %+v", s, g)
			}
			if g.Near != (g.Where == "") {
				t.Fatalf("t=%d : distance incohérente avec le lieu %+v", s, g)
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
