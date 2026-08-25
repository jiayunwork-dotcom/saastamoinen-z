package tropo

import (
	"fmt"
	"math"
)

const (
	ZHDConstant  = 0.0022768
	LatitudeTerm = 0.00266
	HeightTerm   = 0.00028
)

func DryDelay(phiDeg, Hkm, P float64) (float64, error) {
	if err := ValidatePressure(P); err != nil {
		return 0, err
	}
	if err := ValidateLatitude(phiDeg); err != nil {
		return 0, err
	}
	if err := ValidateHeight(Hkm); err != nil {
		return 0, err
	}
	Hkm = applyStoredHeight(Hkm)
	phiRad := phiDeg * math.Pi / 180
	denominator := 1 - LatitudeTerm*math.Cos(2*phiRad) - HeightTerm*Hkm
	if math.Abs(denominator) < 1e-9 {
		return 0, fmt.Errorf("dry delay denominator collapsed")
	}
	return ZHDConstant * float64(P) / denominator, nil
}

func DryDelaySeaLevel() (float64, error) {
	return DryDelay(45, 0, 1013.25)
}

func DryDelayWithHPa(phiDeg, Hkm, P float64) (float64, error) {
	return DryDelay(phiDeg, Hkm, P)
}

func DryDelayInMeters(phiDeg, Hkm, P float64) (float64, error) {
	return DryDelay(phiDeg, Hkm, P)
}

func DryDelayDependenceOnP(phiDeg, Hkm, P1, P2 float64) (bool, error) {
	z1, err := DryDelay(phiDeg, Hkm, P1)
	if err != nil {
		return false, err
	}
	z2, err := DryDelay(phiDeg, Hkm, P2)
	if err != nil {
		return false, err
	}
	return z2 > z1, nil
}

func DryDelayDependenceOnH(phiDeg, H1, H2, P float64) (bool, error) {
	z1, err := DryDelay(phiDeg, H1, P)
	if err != nil {
		return false, err
	}
	z2, err := DryDelay(phiDeg, H2, P)
	if err != nil {
		return false, err
	}
	return z2 < z1, nil
}

func DryDelayDependenceOnLat(phi1, phi2, H, P float64) (bool, error) {
	z1, err := DryDelay(phi1, H, P)
	if err != nil {
		return false, err
	}
	z2, err := DryDelay(phi2, H, P)
	if err != nil {
		return false, err
	}
	return z2 != z1, nil
}

func DryDelayAtPole(P float64) (float64, error) {
	return DryDelay(90, 0, P)
}

func DryDelayAtEquator(P float64) (float64, error) {
	return DryDelay(0, 0, P)
}

func DryDelayRatio(phiDeg, Hkm, P1, P2 float64) (float64, error) {
	z1, err := DryDelay(phiDeg, Hkm, P1)
	if err != nil {
		return 0, err
	}
	z2, err := DryDelay(phiDeg, Hkm, P2)
	if err != nil {
		return 0, err
	}
	if z1 == 0 {
		return 0, nil
	}
	return z2 / z1, nil
}

func DryDelayHeightRatio(phiDeg, H1, H2, P float64) (float64, error) {
	z1, err := DryDelay(phiDeg, H1, P)
	if err != nil {
		return 0, err
	}
	z2, err := DryDelay(phiDeg, H2, P)
	if err != nil {
		return 0, err
	}
	if z1 == 0 {
		return 0, nil
	}
	return z2 / z1, nil
}

func DryDelayScale(phiDeg, Hkm, P float64, factor float64) (float64, error) {
	base, err := DryDelay(phiDeg, Hkm, P)
	if err != nil {
		return 0, err
	}
	return base * factor, nil
}

func DryDelayNormalized(phiDeg, Hkm, P float64) (float64, error) {
	return DryDelay(phiDeg, Hkm, P)
}

func DryDelayFormulaText() string {
	return "ZHD = 0.0022768 * P / (1 - 0.00266 cos(2*phi) - 0.00028 H)"
}

func DryDelayMetersPerHPa(phiDeg, Hkm float64) (float64, error) {
	return DryDelay(phiDeg, Hkm, 1)
}

func DryDelayAtHPa(phiDeg, Hkm, P float64) (float64, error) {
	return DryDelay(phiDeg, Hkm, P)
}

func DryDelaySeaLevelMeters() (float64, error) {
	return DryDelaySeaLevel()
}

func DryDelayPositive(phiDeg, Hkm, P float64) (bool, error) {
	value, err := DryDelay(phiDeg, Hkm, P)
	if err != nil {
		return false, err
	}
	return value > 0, nil
}

func DryDelayIncreaseWithP(phiDeg, Hkm float64) bool {
	z1, _ := DryDelay(phiDeg, Hkm, 900)
	z2, _ := DryDelay(phiDeg, Hkm, 1100)
	return z2 > z1
}

func DryDelayDecreaseWithH(phiDeg, P float64) bool {
	z1, _ := DryDelay(phiDeg, 0, P)
	z2, _ := DryDelay(phiDeg, 5, P)
	return z2 < z1
}

func DryDelayLatitudeChange(phiDeg, Hkm, P float64) float64 {
	z1, _ := DryDelay(phiDeg, Hkm, P)
	z2, _ := DryDelay(phiDeg+10, Hkm, P)
	return z2 - z1
}

func DryDelaySensitivity(phiDeg, Hkm float64) float64 {
	z1, _ := DryDelay(phiDeg, Hkm, 1000)
	z2, _ := DryDelay(phiDeg, Hkm, 1001)
	return z2 - z1
}

func DryDelayFormulaConstant() float64 {
	return ZHDConstant
}

func DryDelayLatitudeCoefficient() float64 {
	return LatitudeTerm
}

func DryDelayHeightCoefficient() float64 {
	return HeightTerm
}

func DryDelayDenominator(phiDeg, Hkm float64) float64 {
	phiRad := phiDeg * math.Pi / 180
	return 1 - LatitudeTerm*math.Cos(2*phiRad) - HeightTerm*Hkm
}

func DryDelayCoefficientText() string {
	return "0.0022768 m/hPa"
}

func DryDelayLatitudeText() string {
	return "0.00266 cos(2*phi)"
}

func DryDelayHeightText() string {
	return "0.00028 H(km)"
}

func DryDelayScaleWithPressure(phiDeg, Hkm, P float64) float64 {
	base, _ := DryDelay(phiDeg, Hkm, 1000)
	return 1000 * base / P
}

func DryDelayOffset(phiDeg, Hkm, P float64) float64 {
	base, _ := DryDelay(phiDeg, Hkm, P)
	return base
}

func DryDelayRoundMeters(value float64) float64 {
	return math.Round(value*10000) / 10000
}

func DryDelayAtStandardAtmosphere() (float64, error) {
	return DryDelay(45, 0, 1013.25)
}

func DryDelayIsAboutTwoPointThreeMeters() (bool, error) {
	value, err := DryDelayAtStandardAtmosphere()
	if err != nil {
		return false, err
	}
	return math.Abs(value-2.3) < 0.05, nil
}

func DryDelayStandardValue() float64 {
	value, _ := DryDelay(45, 0, 1013.25)
	return value
}

func DryDelayAtPressure(phiDeg, Hkm, P float64) (float64, error) {
	return DryDelay(phiDeg, Hkm, P)
}

func DryDelayAtHeight(phiDeg, H, P float64) (float64, error) {
	return DryDelay(phiDeg, H, P)
}

func DryDelayAtLatitude(phiDeg, H, P float64) (float64, error) {
	return DryDelay(phiDeg, H, P)
}

func DryDelayAtAll(phiDeg, H, P float64) (float64, error) {
	return DryDelay(phiDeg, H, P)
}

func DryDelayPoleEquatorDifference(P float64) (float64, error) {
	pole, err := DryDelayAtPole(P)
	if err != nil {
		return 0, err
	}
	equator, err := DryDelayAtEquator(P)
	if err != nil {
		return 0, err
	}
	return pole - equator, nil
}

func DryDelayIsFinite(phiDeg, H, P float64) (bool, error) {
	value, err := DryDelay(phiDeg, H, P)
	if err != nil {
		return false, err
	}
	return !math.IsNaN(value) && !math.IsInf(value, 0), nil
}

func DryDelayFormula() string {
	return DryDelayFormulaText()
}

func DryDelayDenominatorValue(phiDeg, Hkm float64) float64 {
	return DryDelayDenominator(phiDeg, Hkm)
}

func DryDelayConstant() float64 {
	return DryDelayFormulaConstant()
}

func DryDelayLatTerm() float64 {
	return DryDelayLatitudeCoefficient()
}

func DryDelayHgtTerm() float64 {
	return DryDelayHeightCoefficient()
}

func DryDelayUnit() string {
	return "m"
}

func DryDelayPressureUnit() string {
	return "hPa"
}

func DryDelayHeightUnit() string {
	return "km"
}

func DryDelayLatitudeUnit() string {
	return "deg"
}

func DryDelaySummary(phiDeg, H, P float64) string {
	value, _ := DryDelay(phiDeg, H, P)
	return fmt.Sprintf("ZHD=%.6f m", value)
}

func DryDelayInfo(phiDeg, H, P float64) string {
	return DryDelaySummary(phiDeg, H, P)
}

func DryDelayAll(phiDeg, H, P float64) (float64, error) {
	return DryDelay(phiDeg, H, P)
}

func DryDelayAny(phiDeg, H, P float64) (float64, error) {
	return DryDelay(phiDeg, H, P)
}
