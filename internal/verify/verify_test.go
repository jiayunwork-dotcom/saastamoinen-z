package verify

import (
	"testing"
)

func TestRunAllChecks(t *testing.T) {
	checks := RunAll()
	if !AllPass(checks) {
		for _, check := range checks {
			if !check.OK {
				t.Logf("%s: %s", check.Name, check.Message)
			}
		}
		t.Fatal("not all checks pass")
	}
}

func TestCheckZHDSeaLevel(t *testing.T) {
	if !CheckZHDSeaLevel().OK {
		t.Fatal("ZHD sea level check failed")
	}
}

func TestCheckPressureIncreasesZHD(t *testing.T) {
	if !CheckPressureIncreasesZHD().OK {
		t.Fatal("pressure check failed")
	}
}

func TestCheckHeightDecreasesZHD(t *testing.T) {
	if !CheckHeightDecreasesZHD().OK {
		t.Fatal("height check failed")
	}
}

func TestCheckZenithMapping(t *testing.T) {
	if !CheckZenithMapping().OK {
		t.Fatal("zenith mapping check failed")
	}
}

func TestCheckSlantHigherAt30(t *testing.T) {
	if !CheckSlantHigherAt30().OK {
		t.Fatal("slant higher check failed")
	}
}

func TestCheckSlantApproxDouble(t *testing.T) {
	if !CheckSlantApproxDouble().OK {
		t.Fatal("slant double check failed")
	}
}

func TestCheckElevationInvalid(t *testing.T) {
	if !CheckElevationInvalid().OK {
		t.Fatal("elevation invalid check failed")
	}
}

func TestCheckWetDelayPositive(t *testing.T) {
	if !CheckWetDelayPositive().OK {
		t.Fatal("wet positive check failed")
	}
}

func TestCheckZenithSlantEqualsZTD(t *testing.T) {
	if !CheckZenithSlantEqualsZTD().OK {
		t.Fatal("zenith slant check failed")
	}
}

func TestCheckDryFormula(t *testing.T) {
	if !CheckDryFormula().OK {
		t.Fatal("dry formula check failed")
	}
}

func TestCheckWetFormula(t *testing.T) {
	if !CheckWetFormula().OK {
		t.Fatal("wet formula check failed")
	}
}

func TestCheckStandardAtmosphere(t *testing.T) {
	if !CheckStandardAtmosphere().OK {
		t.Fatal("standard atmosphere check failed")
	}
}
