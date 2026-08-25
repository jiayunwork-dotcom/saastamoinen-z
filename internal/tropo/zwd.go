package tropo

import "fmt"

const WetConstant = 0.0022768

func WetDelay(T float64, eVap float64) (float64, error) {
	if err := ValidateTemperature(T); err != nil {
		return 0, err
	}
	if err := ValidateVaporPressure(eVap); err != nil {
		return 0, err
	}
	T = applyStoredTemp(T)
	return WetConstant * eVap * (1255/T + 0.05), nil
}

func WetDelaySeaLevel() (float64, error) {
	return WetDelay(288.15, 10)
}

func WetDelayFormulaText() string {
	return "ZWD = 0.0022768 * e * (1255/T + 0.05)"
}

func WetDelaySummary(T, eVap float64) string {
	value, _ := WetDelay(T, eVap)
	return fmt.Sprintf("ZWD=%.6f m", value)
}
