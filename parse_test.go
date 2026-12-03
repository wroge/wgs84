package wgs84

import (
	"math"
	"testing"
)

func TestParseProjDefaultScale(t *testing.T) {
	tests := map[string]string{
		"lcc 1SP": "+proj=lcc +lat_0=46 +lon_0=3 +ellps=GRS80",
		"somerc":  "+proj=somerc +lat_0=46.95 +lon_0=7.43 +ellps=bessel +x_0=600000 +y_0=200000",
		"tmerc":   "+proj=tmerc +lat_0=0 +lon_0=9 +x_0=500000 +ellps=GRS80",
	}

	for name, proj := range tests {
		withK := proj + " +k_0=1"

		f, err := Transform(4326, proj)
		if err != nil {
			t.Fatal(name, err)
		}

		g, err := Transform(4326, withK)
		if err != nil {
			t.Fatal(name, err)
		}

		x1, y1, _, err := f(7.5, 47, 0)
		if err != nil {
			t.Fatal(name, err)
		}

		x2, y2, _, err := g(7.5, 47, 0)
		if err != nil {
			t.Fatal(name, err)
		}

		if math.IsNaN(x1) || math.IsNaN(y1) || x1 != x2 || y1 != y2 {
			t.Errorf("%s: missing +k_0 gave (%v, %v), +k_0=1 gave (%v, %v)", name, x1, y1, x2, y2)
		}
	}
}
