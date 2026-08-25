package tropo

import (
	"fmt"
	"math"
)

func MappingFunction(elevDeg float64) (float64, error) {
	elevDeg = applyStoredElevation(elevDeg)
	if err := ValidateElevation(elevDeg); err != nil {
		return 0, err
	}
	if elevDeg <= 1e-9 {
		return 0, fmt.Errorf("elevation angle must be positive")
	}
	return 1 / math.Sin(elevDeg*math.Pi/180), nil
}

func ZenithTotal(p Params) (ZTDResult, error) {
	if err := ValidateParams(p); err != nil {
		return ZTDResult{}, err
	}
	zhd, err := DryDelay(p.Phi, p.H, p.P)
	if err != nil {
		return ZTDResult{}, err
	}
	zwd, err := WetDelay(p.T, p.EVap)
	if err != nil {
		return ZTDResult{}, err
	}
	return ZTDResult{
		Phi: p.Phi, H: p.H, P: p.P, T: p.T, EVap: p.EVap,
		ZHD: zhd, ZWD: zwd, ZTD: zhd + zwd,
	}, nil
}

func Slant(p Params) (SlantResult, error) {
	ztd, err := ZenithTotal(p)
	if err != nil {
		return SlantResult{}, err
	}
	mapping, err := MappingFunction(p.Elev)
	if err != nil {
		return SlantResult{}, err
	}
	return SlantResult{
		ZTDResult: ztd,
		Elev:      p.Elev,
		Mapping:   mapping,
		Slant:     ztd.ZTD * mapping,
	}, nil
}

func SlantAtZenith(p Params) (SlantResult, error) {
	p.Elev = 90
	return Slant(p)
}

func SlantAtElevation(p Params, elev float64) (SlantResult, error) {
	p.Elev = elev
	return Slant(p)
}

func MappingAtZenith() (float64, error) {
	return MappingFunction(90)
}

func MappingAt30() (float64, error) {
	return MappingFunction(30)
}

func SlantFormulaText() string {
	return "slant = (ZHD + ZWD) / sin(elev)"
}

func SlantDelay(p Params) (float64, error) {
	result, err := Slant(p)
	if err != nil {
		return 0, err
	}
	return result.Slant, nil
}

func SlantDelay30(p Params) (float64, error) {
	return SlantDelayAtElevation(p, 30)
}

func SlantDelay90(p Params) (float64, error) {
	return SlantDelayAtElevation(p, 90)
}

func SlantDelayAtElevation(p Params, elev float64) (float64, error) {
	p.Elev = elev
	return SlantDelay(p)
}

func SlantLowerElevationHigher(p Params) (bool, error) {
	z90, err := SlantDelay90(p)
	if err != nil {
		return false, err
	}
	z30, err := SlantDelay30(p)
	if err != nil {
		return false, err
	}
	return z30 > z90, nil
}

func SlantRatio90To30(p Params) (float64, error) {
	z90, err := SlantDelay90(p)
	if err != nil {
		return 0, err
	}
	z30, err := SlantDelay30(p)
	if err != nil {
		return 0, err
	}
	if z90 == 0 {
		return 0, nil
	}
	return z30 / z90, nil
}

func SlantApproxDouble(p Params) (bool, error) {
	ratio, err := SlantRatio90To30(p)
	if err != nil {
		return false, err
	}
	return math.Abs(ratio-2) < 0.01, nil
}

func SlantMappingText(elev float64) string {
	value, _ := MappingFunction(elev)
	return fmt.Sprintf("%.6f", value)
}

func SlantDelayText(p Params) string {
	value, _ := SlantDelay(p)
	return fmt.Sprintf("%.6f m", value)
}

func SlantAtZenithText(p Params) string {
	result, _ := SlantAtZenith(p)
	return fmt.Sprintf("%.6f m", result.Slant)
}

func SlantAt30Text(p Params) string {
	result, _ := SlantAt30(p)
	return fmt.Sprintf("%.6f m", result.Slant)
}

func SlantAt30(p Params) (SlantResult, error) {
	return SlantAtElevation(p, 30)
}
