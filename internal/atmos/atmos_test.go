package atmos

import (
	"math"
	"testing"
)

func TestStandardTemperature(t *testing.T) {
	value, err := TemperatureAt(0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(value-288.15) > 1e-9 {
		t.Fatalf("T=%g", value)
	}
}

func TestStandardPressure(t *testing.T) {
	value, err := PressureAt(0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(value-1013.25) > 1e-9 {
		t.Fatalf("P=%g", value)
	}
}

func TestPressureDecreasesWithHeight(t *testing.T) {
	p0, _ := PressureAt(0)
	p5, _ := PressureAt(5)
	if p5 >= p0 {
		t.Fatalf("P %g -> %g", p0, p5)
	}
}

func TestVaporPressure(t *testing.T) {
	sat, err := VaporPressureSaturation(288.15)
	if err != nil {
		t.Fatal(err)
	}
	if sat <= 0 {
		t.Fatalf("sat=%g", sat)
	}
}

func TestProfile(t *testing.T) {
	layers, err := Profile([]float64{0, 5, 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(layers) != 3 {
		t.Fatalf("layers=%d", len(layers))
	}
}

func TestDescribeLayers(t *testing.T) {
	if DescribeLayers() == "" {
		t.Fatal("empty layers")
	}
}

func TestHeightForPressure(t *testing.T) {
	h, err := HeightForPressure(500)
	if err != nil {
		t.Fatal(err)
	}
	if h <= 0 {
		t.Fatalf("h=%g", h)
	}
}

func TestMixingRatio(t *testing.T) {
	if MixingRatio(10) <= 0 {
		t.Fatal("mixing ratio non-positive")
	}
}
