package twin

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type parityCase struct {
	T       int64            `json:"t"`
	Air     float64          `json:"air"`
	Balises []Balise         `json:"balises"`
	Station Meteo            `json:"station"`
	CH2019  Sentinelle       `json:"ch2019"`
	QrX16   Mule             `json:"qrx16"`
	Physio  Physio           `json:"bracelet"`
	Demo    map[string]int64 `json:"demo"`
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

// TestParityObjetsJS compare CH2019, QrX16, le bracelet et le mode démo à twin.js.
func TestParityObjetsJS(t *testing.T) {
	cases := loadParity(t)
	fails := 0
	for _, c := range cases {
		demo := map[string]int64{}
		for _, k := range Demos {
			demo[k] = Prochain(k, c.T)
		}
		ch, q, p := CH2019(c.T), QrX16(c.T), Bracelet(c.T)
		if ch != c.CH2019 || q != c.QrX16 || p != c.Physio || !reflect.DeepEqual(demo, c.Demo) {
			fails++
			if fails <= 5 {
				t.Errorf("t=%d :\n Go %+v %+v %+v %v\n JS %+v %+v %+v %v",
					c.T, ch, q, p, demo, c.CH2019, c.QrX16, c.Physio, c.Demo)
			}
		}
	}
	if fails > 0 {
		t.Fatalf("%d/%d divergences Go/JS sur les robots et le bracelet", fails, len(cases))
	}
}

func TestObjetsRange(t *testing.T) {
	for s := int64(1796256000); s < 1796256000+14*86400; s += 61 {
		ch, q, p := CH2019(s), QrX16(s), Bracelet(s)
		if ch.Battery < 25 || ch.Battery > 100 || ch.Dist > 75 || ch.Next < 0 || ch.Next > 180 {
			t.Fatalf("t=%d : CH2019 hors plage %+v", s, ch)
		}
		if q.Battery < 40 || q.Battery > 100 || q.Dist > 3100 || q.Charge < 0 || q.Charge > 80 ||
			(q.Etat == "camp") != (q.Retour == 0) {
			t.Fatalf("t=%d : QrX16 hors plage %+v", s, q)
		}
		if p.FC < 40 || p.FC > 150 || p.Peau < 31 || p.Peau > 39.5 || p.Battery < 25 || p.Battery > 100 ||
			(p.Malaise.Start != 0) != (p.Risque == 2) {
			t.Fatalf("t=%d : bracelet hors plage %+v", s, p)
		}
	}
	for _, k := range Demos {
		if s := Prochain(k, 1796256000); s <= 1796256000 {
			t.Fatalf("mode démo %s : aucun événement trouvé", k)
		}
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
