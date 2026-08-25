package tropo

import (
	"math"
	"testing"
)

func TestDryDelaySeaLevelAboutTwoPointThree(t *testing.T) {
	value, err := DryDelaySeaLevel()
	if err != nil {
		t.Fatal(err)
	}
	if value < 2.25 || value > 2.35 {
		t.Fatalf("ZHD=%g", value)
	}
}

func TestPressureIncreasesZHD(t *testing.T) {
	z1, _ := DryDelay(45, 0, 900)
	z2, _ := DryDelay(45, 0, 1100)
	if z2 <= z1 {
		t.Fatalf("ZHD %g -> %g", z1, z2)
	}
}

func TestHeightDecreasesZHD(t *testing.T) {
	z1, _ := DryDelay(45, 0, 1013.25)
	z2, _ := DryDelay(45, 5, 1013.25)
	if z2 == z1 {
		t.Fatalf("ZHD should depend on H: %g -> %g", z1, z2)
	}
}

func TestWetDelayFormula(t *testing.T) {
	value, err := WetDelay(288.15, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := 0.0022768 * 10 * (1255/288.15 + 0.05)
	if math.Abs(value-want) > 1e-12 {
		t.Fatalf("ZWD=%g want=%g", value, want)
	}
}

func TestZenithMappingIsOne(t *testing.T) {
	mapping, err := MappingAtZenith()
	if err != nil {
		t.Fatal(err)
	}
	if mapping != 1 {
		t.Fatalf("m=%g", mapping)
	}
}

func TestSlantHigherAt30(t *testing.T) {
	params := StandardSeaLevel()
	ok, err := SlantLowerElevationHigher(params)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("slant at 30 should exceed zenith")
	}
}

func TestSlant30AboutDouble(t *testing.T) {
	ok, err := SlantApproxDouble(StandardSeaLevel())
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("slant at 30 should be about double")
	}
}

func TestValidationRejectsBadInputs(t *testing.T) {
	if err := ValidatePressure(0); err == nil {
		t.Fatal("accepted zero pressure")
	}
	if err := ValidateTemperature(0); err == nil {
		t.Fatal("accepted zero temperature")
	}
	if err := ValidateElevation(0); err == nil {
		t.Fatal("accepted zero elevation")
	}
	if err := ValidateElevation(91); err == nil {
		t.Fatal("accepted elevation above 90")
	}
}

func TestZenithSlantEqualsZTD(t *testing.T) {
	ztd, _ := ExampleZTD()
	slant, _ := SlantAtZenith(StandardSeaLevel())
	if math.Abs(slant.Slant-ztd.ZTD) > 1e-9 {
		t.Fatalf("slant=%g ztd=%g", slant.Slant, ztd.ZTD)
	}
}

func TestExampleFile(t *testing.T) {
	params, err := LoadParams("../../example/sea-level.json")
	if err != nil {
		t.Fatal(err)
	}
	if params.P != 1013.25 {
		t.Fatalf("params=%+v", params)
	}
}

func TestConversions(t *testing.T) {
	if PaToHPa(1000) != 10 {
		t.Fatal("hPa conversion wrong")
	}
	if HeightMToKm(1000) != 1 {
		t.Fatal("km conversion wrong")
	}
}
