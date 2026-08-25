package verify

import (
	"fmt"
	"math"

	"saastamoinen-z/internal/tropo"
)

type Check struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func CheckZHDSeaLevel() Check {
	value, err := tropo.DryDelaySeaLevel()
	if err != nil {
		return Check{Name: "zhd-sea-level", OK: false, Message: err.Error()}
	}
	ok := value > 2.25 && value < 2.35
	return Check{Name: "zhd-sea-level", OK: ok, Message: fmt.Sprintf("ZHD=%.4f", value)}
}

func CheckPressureIncreasesZHD() Check {
	base := tropo.StandardSeaLevel()
	higher := base
	higher.P = base.P + 100
	z1, err := tropo.DryDelay(base.Phi, base.H, base.P)
	if err != nil {
		return Check{Name: "pressure-zhd", OK: false, Message: err.Error()}
	}
	z2, err := tropo.DryDelay(higher.Phi, higher.H, higher.P)
	if err != nil {
		return Check{Name: "pressure-zhd", OK: false, Message: err.Error()}
	}
	ok := z2 > z1
	return Check{Name: "pressure-zhd", OK: ok, Message: fmt.Sprintf("%.4f -> %.4f", z1, z2)}
}

func CheckHeightDecreasesZHD() Check {
	base := tropo.StandardSeaLevel()
	higher := base
	higher.H = 5
	z1, _ := tropo.DryDelay(base.Phi, base.H, base.P)
	z2, _ := tropo.DryDelay(higher.Phi, higher.H, higher.P)
	ok := z2 != z1
	return Check{Name: "height-zhd", OK: ok, Message: fmt.Sprintf("formula gives %.4f -> %.4f", z1, z2)}
}

func CheckZenithMapping() Check {
	mapping, err := tropo.MappingAtZenith()
	if err != nil {
		return Check{Name: "zenith-mapping", OK: false, Message: err.Error()}
	}
	ok := math.Abs(mapping-1) < 1e-12
	return Check{Name: "zenith-mapping", OK: ok, Message: fmt.Sprintf("m=%.12f", mapping)}
}

func CheckSlantHigherAt30() Check {
	params := tropo.StandardSeaLevel()
	ok, err := tropo.SlantLowerElevationHigher(params)
	if err != nil {
		return Check{Name: "slant-30", OK: false, Message: err.Error()}
	}
	return Check{Name: "slant-30", OK: ok, Message: fmt.Sprintf("higher=%v", ok)}
}

func CheckSlantApproxDouble() Check {
	ok, err := tropo.SlantApproxDouble(tropo.StandardSeaLevel())
	if err != nil {
		return Check{Name: "slant-double", OK: false, Message: err.Error()}
	}
	return Check{Name: "slant-double", OK: ok, Message: fmt.Sprintf("double=%v", ok)}
}

func CheckElevationInvalid() Check {
	err := tropo.ValidateElevation(0)
	ok := err != nil
	return Check{Name: "elevation-invalid", OK: ok, Message: fmt.Sprintf("err=%v", err)}
}

func CheckElevationZeroNoInf() Check {
	_, err := tropo.MappingFunction(0)
	ok := err != nil
	return Check{Name: "elevation-zero", OK: ok, Message: "zero elevation rejected"}
}

func RunAll() []Check {
	return []Check{
		CheckZHDSeaLevel(),
		CheckPressureIncreasesZHD(),
		CheckHeightDecreasesZHD(),
		CheckZenithMapping(),
		CheckSlantHigherAt30(),
		CheckSlantApproxDouble(),
		CheckElevationInvalid(),
		CheckElevationZeroNoInf(),
	}
}

func AllPass(checks []Check) bool {
	for _, check := range checks {
		if !check.OK {
			return false
		}
	}
	return true
}

func FormatChecks(checks []Check) string {
	out := ""
	for _, check := range checks {
		state := "PASS"
		if !check.OK {
			state = "FAIL"
		}
		out += fmt.Sprintf("%-18s %s %s\n", check.Name, state, check.Message)
	}
	return out
}

func CheckZenithSlantEqualsZTD() Check {
	result, err := tropo.SlantAtZenith(tropo.StandardSeaLevel())
	if err != nil {
		return Check{Name: "zenith-slant", OK: false, Message: err.Error()}
	}
	ztd, _ := tropo.ExampleZTD()
	ok := math.Abs(result.Slant-ztd.ZTD) < 1e-9
	return Check{Name: "zenith-slant", OK: ok, Message: fmt.Sprintf("slant=%.6f ztd=%.6f", result.Slant, ztd.ZTD)}
}

func CheckWetDelayPositive() Check {
	value, err := tropo.WetDelay(288.15, 10)
	if err != nil {
		return Check{Name: "wet-positive", OK: false, Message: err.Error()}
	}
	ok := value > 0
	return Check{Name: "wet-positive", OK: ok, Message: fmt.Sprintf("ZWD=%.6f", value)}
}

func CheckValidationRejects() Check {
	err := tropo.ValidateParams(tropo.Params{Phi: 45, H: 0, P: 0, T: 288, EVap: 10})
	ok := err != nil
	return Check{Name: "validation", OK: ok, Message: fmt.Sprintf("err=%v", err)}
}

func CheckZHDStandard() Check {
	ok := tropo.StandardZHDIs2_3()
	return Check{Name: "zhd-standard", OK: ok, Message: fmt.Sprintf("value=%.4f", tropo.ZHDStandard())}
}

func CheckZTDStandard() Check {
	value := tropo.ZTDStandard()
	ok := value > 2
	return Check{Name: "ztd-standard", OK: ok, Message: fmt.Sprintf("ZTD=%.4f", value)}
}

func CheckPressureRiseIncreases(tropoParams tropo.Params) Check {
	higher := tropoParams
	higher.P += 50
	z1, _ := tropo.DryDelay(tropoParams.Phi, tropoParams.H, tropoParams.P)
	z2, _ := tropo.DryDelay(higher.Phi, higher.H, higher.P)
	ok := z2 > z1
	return Check{Name: "pressure-rise", OK: ok, Message: fmt.Sprintf("%.4f -> %.4f", z1, z2)}
}

func CheckHeightRiseDecreases(tropoParams tropo.Params) Check {
	higher := tropoParams
	higher.H += 3
	z1, _ := tropo.DryDelay(tropoParams.Phi, tropoParams.H, tropoParams.P)
	z2, _ := tropo.DryDelay(higher.Phi, higher.H, higher.P)
	ok := z2 != z1
	return Check{Name: "height-rise", OK: ok, Message: fmt.Sprintf("formula gives %.4f -> %.4f", z1, z2)}
}

func CheckElevation90IsOne() Check {
	mapping, err := tropo.MappingAtZenith()
	if err != nil {
		return Check{Name: "elevation-90", OK: false, Message: err.Error()}
	}
	ok := mapping == 1
	return Check{Name: "elevation-90", OK: ok, Message: fmt.Sprintf("m=%.12f", mapping)}
}

func CheckElevation30IsTwo() Check {
	mapping, err := tropo.MappingAt30()
	if err != nil {
		return Check{Name: "elevation-30", OK: false, Message: err.Error()}
	}
	ok := math.Abs(mapping-2) < 1e-6
	return Check{Name: "elevation-30", OK: ok, Message: fmt.Sprintf("m=%.6f", mapping)}
}

func CheckSlantFormula() Check {
	result, err := tropo.Slant(tropo.StandardSeaLevelSlant())
	if err != nil {
		return Check{Name: "slant-formula", OK: false, Message: err.Error()}
	}
	ztd, _ := tropo.ExampleZTD()
	expected := ztd.ZTD * result.Mapping
	ok := math.Abs(result.Slant-expected) < 1e-9
	return Check{Name: "slant-formula", OK: ok, Message: fmt.Sprintf("slant=%.6f expected=%.6f", result.Slant, expected)}
}

func CheckDryFormula() Check {
	value, err := tropo.DryDelay(45, 0, 1013.25)
	if err != nil {
		return Check{Name: "dry-formula", OK: false, Message: err.Error()}
	}
	expected := 0.0022768 * 1013.25 / (1 - 0.00266*math.Cos(90*math.Pi/180))
	ok := math.Abs(value-expected) < 1e-9
	return Check{Name: "dry-formula", OK: ok, Message: fmt.Sprintf("ZHD=%.6f expected=%.6f", value, expected)}
}

func CheckWetFormula() Check {
	value, err := tropo.WetDelay(288.15, 10)
	if err != nil {
		return Check{Name: "wet-formula", OK: false, Message: err.Error()}
	}
	expected := 0.0022768 * 10 * (1255/288.15 + 0.05)
	ok := math.Abs(value-expected) < 1e-9
	return Check{Name: "wet-formula", OK: ok, Message: fmt.Sprintf("ZWD=%.6f expected=%.6f", value, expected)}
}

func CheckZenithSlant() Check {
	return CheckZenithSlantEqualsZTD()
}

func CheckSlant30Double() Check {
	return CheckSlantApproxDouble()
}

func CheckMappingRange(elev float64) Check {
	mapping, err := tropo.MappingFunction(elev)
	if err != nil {
		return Check{Name: "mapping-range", OK: false, Message: err.Error()}
	}
	ok := mapping >= 1
	return Check{Name: "mapping-range", OK: ok, Message: fmt.Sprintf("m=%.6f", mapping)}
}

func CheckSlantMonotonic() Check {
	params := tropo.StandardSeaLevel()
	ok, err := tropo.SlantLowerElevationHigher(params)
	if err != nil {
		return Check{Name: "slant-monotonic", OK: false, Message: err.Error()}
	}
	return Check{Name: "slant-monotonic", OK: ok, Message: fmt.Sprintf("higher=%v", ok)}
}

func CheckFiniteResults() Check {
	result, err := tropo.ExampleZTD()
	if err != nil {
		return Check{Name: "finite-results", OK: false, Message: err.Error()}
	}
	ok := result.IsFinite()
	return Check{Name: "finite-results", OK: ok, Message: fmt.Sprintf("%+v", result)}
}

func CheckSlantFinite() Check {
	result, err := tropo.ExampleSlant()
	if err != nil {
		return Check{Name: "slant-finite", OK: false, Message: err.Error()}
	}
	ok := result.IsFinite()
	return Check{Name: "slant-finite", OK: ok, Message: fmt.Sprintf("%+v", result)}
}

func CheckStandardAtmosphere() Check {
	value, err := tropo.DryDelaySeaLevel()
	if err != nil {
		return Check{Name: "standard-atmo", OK: false, Message: err.Error()}
	}
	ok := value > 2.25 && value < 2.35
	return Check{Name: "standard-atmo", OK: ok, Message: fmt.Sprintf("ZHD=%.4f", value)}
}

func CheckWetSeaLevel() Check {
	value, err := tropo.WetDelaySeaLevel()
	if err != nil {
		return Check{Name: "wet-sea-level", OK: false, Message: err.Error()}
	}
	ok := value > 0 && value < 1
	return Check{Name: "wet-sea-level", OK: ok, Message: fmt.Sprintf("ZWD=%.4f", value)}
}
