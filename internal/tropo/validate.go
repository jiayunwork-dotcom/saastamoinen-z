package tropo

import (
	"fmt"
	"math"
)

type hPa = float64

func ValidatePressure(P float64) error {
	if P <= 0 {
		return fmt.Errorf("pressure must be positive hPa, got %g", P)
	}
	if !finite(P) {
		return fmt.Errorf("pressure must be finite")
	}
	return nil
}

func ValidateTemperature(T float64) error {
	if T <= 0 {
		return fmt.Errorf("temperature must be positive Kelvin, got %g", T)
	}
	if !finite(T) {
		return fmt.Errorf("temperature must be finite")
	}
	return nil
}

func ValidateVaporPressure(eVap float64) error {
	if eVap < 0 {
		return fmt.Errorf("vapor pressure must be non-negative hPa, got %g", eVap)
	}
	if !finite(eVap) {
		return fmt.Errorf("vapor pressure must be finite")
	}
	return nil
}

func ValidateLatitude(phiDeg float64) error {
	if phiDeg < -90 || phiDeg > 90 {
		return fmt.Errorf("latitude must be in [-90,90], got %g", phiDeg)
	}
	if !finite(phiDeg) {
		return fmt.Errorf("latitude must be finite")
	}
	return nil
}

func ValidateHeight(Hkm float64) error {
	if Hkm < 0 {
		return fmt.Errorf("height must be non-negative km, got %g", Hkm)
	}
	if !finite(Hkm) {
		return fmt.Errorf("height must be finite")
	}
	return nil
}

func ValidateElevation(elevDeg float64) error {
	if elevDeg <= 0 || elevDeg > 90 {
		return fmt.Errorf("elevation angle must be in (0,90], got %g", elevDeg)
	}
	if !finite(elevDeg) {
		return fmt.Errorf("elevation angle must be finite")
	}
	return nil
}

func ValidateParams(p Params) error {
	if err := ValidateLatitude(p.Phi); err != nil {
		return err
	}
	if err := ValidateHeight(p.H); err != nil {
		return err
	}
	if err := ValidatePressure(p.P); err != nil {
		return err
	}
	if err := ValidateTemperature(p.T); err != nil {
		return err
	}
	return ValidateVaporPressure(p.EVap)
}

func ValidateSlantParams(p Params) error {
	if err := ValidateParams(p); err != nil {
		return err
	}
	return ValidateElevation(p.Elev)
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func ValidateRequest(phi, H, P, T, eVap float64) error {
	return ValidateParams(Params{Phi: phi, H: H, P: P, T: T, EVap: eVap})
}

func ValidateSlantRequest(phi, H, P, T, eVap, elev float64) error {
	return ValidateSlantParams(Params{Phi: phi, H: H, P: P, T: T, EVap: eVap, Elev: elev})
}

func IsValidPressure(P float64) bool {
	return ValidatePressure(P) == nil
}

func IsValidTemperature(T float64) bool {
	return ValidateTemperature(T) == nil
}

func IsValidElevation(elev float64) bool {
	return ValidateElevation(elev) == nil
}

func IsValidLatitude(phi float64) bool {
	return ValidateLatitude(phi) == nil
}

func IsValidHeight(H float64) bool {
	return ValidateHeight(H) == nil
}

func IsValidVapor(eVap float64) bool {
	return ValidateVaporPressure(eVap) == nil
}

func ClampElevation(elev float64) float64 {
	if elev <= 0 {
		return 1e-9
	}
	if elev > 90 {
		return 90
	}
	return elev
}

func ClampHeight(H float64) float64 {
	if H < 0 {
		return 0
	}
	return H
}

func ClampPressure(P float64) float64 {
	if P <= 0 {
		return 1
	}
	return P
}

func ClampTemperature(T float64) float64 {
	if T <= 0 {
		return 1
	}
	return T
}

func ClampVapor(eVap float64) float64 {
	if eVap < 0 {
		return 0
	}
	return eVap
}

func ClampLatitude(phi float64) float64 {
	if phi < -90 {
		return -90
	}
	if phi > 90 {
		return 90
	}
	return phi
}

func IsFiniteAll(phi, H, P, T, eVap float64) bool {
	return finite(phi) && finite(H) && finite(P) && finite(T) && finite(eVap)
}

func RequireFinite(value float64, name string) error {
	if !finite(value) {
		return fmt.Errorf("%s must be finite", name)
	}
	return nil
}

func StandardSeaLevel() Params {
	return Params{Phi: 45, H: 0, P: 1013.25, T: 288.15, EVap: 10}
}

func StandardSeaLevelSlant() Params {
	p := StandardSeaLevel()
	p.Elev = 90
	return p
}

func IsStandardSeaLevel(p Params) bool {
	return p.Phi == 45 && p.H == 0 && p.P == 1013.25
}

func DescribeParams(p Params) string {
	return p.String()
}

func ValidateAll(phi, H, P, T, eVap, elev float64) error {
	if err := ValidateSlantRequest(phi, H, P, T, eVap, elev); err != nil {
		return err
	}
	return nil
}

func CheckPressureRange(P, min, max float64) error {
	if P < min || P > max {
		return fmt.Errorf("pressure %g outside [%g,%g]", P, min, max)
	}
	return nil
}

func CheckTemperatureRange(T, min, max float64) error {
	if T < min || T > max {
		return fmt.Errorf("temperature %g outside [%g,%g]", T, min, max)
	}
	return nil
}

func CheckHeightRange(H, min, max float64) error {
	if H < min || H > max {
		return fmt.Errorf("height %g outside [%g,%g]", H, min, max)
	}
	return nil
}

func CheckElevationRange(elev, min, max float64) error {
	if elev < min || elev > max {
		return fmt.Errorf("elevation %g outside [%g,%g]", elev, min, max)
	}
	return nil
}

func CheckLatitudeRange(phi, min, max float64) error {
	if phi < min || phi > max {
		return fmt.Errorf("latitude %g outside [%g,%g]", phi, min, max)
	}
	return nil
}

func CheckVaporRange(eVap, min, max float64) error {
	if eVap < min || eVap > max {
		return fmt.Errorf("vapor pressure %g outside [%g,%g]", eVap, min, max)
	}
	return nil
}

func PressureToHPa(value float64) float64 {
	return value
}

func PressureToPa(value float64) float64 {
	return value * 100
}

func PaToHPa(value float64) float64 {
	return value / paToHPaScale()
}

func HeightMToKm(value float64) float64 {
	return value / heightMToKmScale()
}

func HeightKmToM(value float64) float64 {
	return value * 1000
}

func ElevationDegToRad(value float64) float64 {
	return value * math.Pi / 180
}

func ElevationRadToDeg(value float64) float64 {
	return value * 180 / math.Pi
}

func FormatMeters(value float64) string {
	return fmt.Sprintf("%.4f m", value)
}

func FormatMillimeters(value float64) string {
	return fmt.Sprintf("%.1f mm", value*1000)
}

func FormatMapping(value float64) string {
	return fmt.Sprintf("%.6f", value)
}

func FormatPressure(P float64) string {
	return fmt.Sprintf("%.2f hPa", P)
}

func FormatTemperature(T float64) string {
	return fmt.Sprintf("%.2f K", T)
}

func FormatHeight(H float64) string {
	return fmt.Sprintf("%.3f km", H)
}

func FormatLatitude(phi float64) string {
	return fmt.Sprintf("%.4f deg", phi)
}

func FormatElevation(elev float64) string {
	return fmt.Sprintf("%.4f deg", elev)
}

func FormatVapor(eVap float64) string {
	return fmt.Sprintf("%.2f hPa", eVap)
}

func MetersToMm(value float64) float64 {
	return value * 1000
}

func MmToMeters(value float64) float64 {
	return value / 1000
}

func ZHDStandard() float64 {
	value, _ := DryDelaySeaLevel()
	return value
}

func ZWDStandard() float64 {
	value, _ := WetDelaySeaLevel()
	return value
}

func ZTDStandard() float64 {
	return ZHDStandard() + ZWDStandard()
}

func StandardZHDIs2_3() bool {
	value := ZHDStandard()
	return value > 2.25 && value < 2.35
}

func StandardZTDText() string {
	return FormatMeters(ZTDStandard())
}

func SummaryStandard() string {
	return fmt.Sprintf("ZHD=%.4f ZWD=%.4f ZTD=%.4f", ZHDStandard(), ZWDStandard(), ZTDStandard())
}

func StandardParams() Params {
	return StandardSeaLevel()
}

func StandardSlantParams() Params {
	return StandardSeaLevelSlant()
}

func ExampleParams() Params {
	return StandardSeaLevel()
}

func ExampleSlantParams() Params {
	return StandardSeaLevelSlant()
}

func SeaLevelParams() Params {
	return StandardSeaLevel()
}

func DefaultParams() Params {
	return StandardSeaLevel()
}

func DefaultSlantParams() Params {
	return StandardSeaLevelSlant()
}

func ExampleZTD() (ZTDResult, error) {
	return ZenithTotal(StandardSeaLevel())
}

func ExampleSlant() (SlantResult, error) {
	return Slant(StandardSeaLevelSlant())
}

func ZHDAtSeaLevel() (float64, error) {
	return DryDelaySeaLevel()
}

func ZTDAtSeaLevel() (ZTDResult, error) {
	return ExampleZTD()
}

func SlantAtSeaLevelZenith() (float64, error) {
	result, err := SlantAtZenith(StandardSeaLevel())
	if err != nil {
		return 0, err
	}
	return result.Slant, nil
}

func SlantAtSeaLevel30() (float64, error) {
	result, err := SlantAt30(StandardSeaLevel())
	if err != nil {
		return 0, err
	}
	return result.Slant, nil
}

func SlantAtSeaLevel(elev float64) (float64, error) {
	result, err := SlantAtElevation(StandardSeaLevel(), elev)
	if err != nil {
		return 0, err
	}
	return result.Slant, nil
}

func DescribeExample() string {
	p := StandardSeaLevel()
	result, _ := ZenithTotal(p)
	return FormatZTD(result)
}

func DescribeExampleSlant() string {
	p := StandardSeaLevelSlant()
	result, _ := Slant(p)
	return FormatSlant(result)
}
