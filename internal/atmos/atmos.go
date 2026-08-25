package atmos

import (
	"fmt"
	"math"
)

const (
	SeaLevelPressure = 1013.25
	SeaLevelTemp     = 288.15
	LapseRate        = 0.0065
	GasConstant      = 287.05
	Gravity          = 9.80665
)

type Layer struct {
	BaseHeight float64 `json:"base_height_km"`
	BaseTemp   float64 `json:"base_temp_k"`
	BasePress  float64 `json:"base_pressure_hpa"`
	Lapse      float64 `json:"lapse_k_per_km"`
}

func StandardLayers() []Layer {
	return []Layer{
		{BaseHeight: 0, BaseTemp: 288.15, BasePress: 1013.25, Lapse: -6.5},
		{BaseHeight: 11, BaseTemp: 216.65, BasePress: 226.32, Lapse: 0},
		{BaseHeight: 20, BaseTemp: 216.65, BasePress: 54.75, Lapse: 1},
		{BaseHeight: 32, BaseTemp: 228.65, BasePress: 8.68, Lapse: 2.8},
	}
}

func TemperatureAt(km float64) (float64, error) {
	if km < 0 {
		return 0, fmt.Errorf("height must be non-negative")
	}
	layers := StandardLayers()
	for i, layer := range layers {
		next := math.Inf(1)
		if i+1 < len(layers) {
			next = layers[i+1].BaseHeight
		}
		if km >= layer.BaseHeight && km <= next {
			return layer.BaseTemp + layer.Lapse*(km-layer.BaseHeight), nil
		}
	}
	return layers[len(layers)-1].BaseTemp + layers[len(layers)-1].Lapse*(km-layers[len(layers)-1].BaseHeight), nil
}

func PressureAt(km float64) (float64, error) {
	if km < 0 {
		return 0, fmt.Errorf("height must be non-negative")
	}
	layers := StandardLayers()
	for i, layer := range layers {
		next := math.Inf(1)
		if i+1 < len(layers) {
			next = layers[i+1].BaseHeight
		}
		if km < layer.BaseHeight || km > next {
			continue
		}
		if layer.Lapse == 0 {
			scale := GasConstant * layer.BaseTemp / Gravity
			return layer.BasePress * math.Exp(-(km-layer.BaseHeight)*1000/scale), nil
		}
		exponent := -Gravity / (GasConstant * (layer.Lapse / 1000))
		ratio := (layer.BaseTemp + layer.Lapse*(km-layer.BaseHeight)) / layer.BaseTemp
		return layer.BasePress * math.Pow(ratio, exponent), nil
	}
	return 0, fmt.Errorf("height outside standard atmosphere")
}

func DensityAt(km float64) (float64, error) {
	p, err := PressureAt(km)
	if err != nil {
		return 0, err
	}
	t, err := TemperatureAt(km)
	if err != nil {
		return 0, err
	}
	return p * 100 / (GasConstant * t), nil
}

func ScaleHeight(km float64) (float64, error) {
	t, err := TemperatureAt(km)
	if err != nil {
		return 0, err
	}
	return GasConstant * t / (Gravity * 1000), nil
}

func VaporPressureSaturation(tK float64) (float64, error) {
	if tK <= 0 {
		return 0, fmt.Errorf("temperature must be positive")
	}
	return 6.112 * math.Exp(17.62*(tK-273.15)/(243.12+tK-273.15)), nil
}

func VaporPressureFromRH(tK, rh float64) (float64, error) {
	if rh < 0 || rh > 1 {
		return 0, fmt.Errorf("relative humidity must be 0..1")
	}
	sat, err := VaporPressureSaturation(tK)
	if err != nil {
		return 0, err
	}
	return rh * sat, nil
}

func MixingRatio(e float64) float64 {
	return 622 * e / (1013.25 - e)
}

func SpecificHumidity(e float64) float64 {
	return 0.622 * e / 1013.25
}

func RelativeHumidity(e, tK float64) (float64, error) {
	sat, err := VaporPressureSaturation(tK)
	if err != nil {
		return 0, err
	}
	return e / sat, nil
}

func Profile(heights []float64) ([]Layer, error) {
	out := make([]Layer, 0, len(heights))
	cap := profileCapacity()
	for _, h := range heights {
		if len(out) >= cap {
			break
		}
		t, err := TemperatureAt(h)
		if err != nil {
			return nil, err
		}
		p, err := PressureAt(h)
		if err != nil {
			return nil, err
		}
		out = append(out, Layer{BaseHeight: h, BaseTemp: t, BasePress: p})
	}
	return out, nil
}

func IsValidHeight(km float64) bool {
	return km >= 0
}

func HeightForPressure(target float64) (float64, error) {
	if target <= 0 || target > SeaLevelPressure {
		return 0, fmt.Errorf("target pressure out of range")
	}
	for h := 0.0; h <= 80; h += 0.01 {
		p, err := PressureAt(h)
		if err != nil {
			return 0, err
		}
		if p <= target {
			return h, nil
		}
	}
	return 0, fmt.Errorf("pressure not found")
}

func TemperatureGradient(km1, km2 float64) (float64, error) {
	t1, err := TemperatureAt(km1)
	if err != nil {
		return 0, err
	}
	t2, err := TemperatureAt(km2)
	if err != nil {
		return 0, err
	}
	return (t2 - t1) / (km2 - km1), nil
}

func PressureRatio(h1, h2 float64) (float64, error) {
	p1, err := PressureAt(h1)
	if err != nil {
		return 0, err
	}
	p2, err := PressureAt(h2)
	if err != nil {
		return 0, err
	}
	return p2 / p1, nil
}

func Summary(km float64) string {
	t, _ := TemperatureAt(km)
	p, _ := PressureAt(km)
	return fmt.Sprintf("h=%.3f km T=%.2f K P=%.2f hPa", km, t, p)
}

func StandardSummary() string {
	return Summary(0)
}

func StandardTemp() float64 {
	return SeaLevelTemp
}

func StandardPressure() float64 {
	return SeaLevelPressure
}

func LapseRateValue() float64 {
	return LapseRate
}

func GasConstantValue() float64 {
	return GasConstant
}

func GravityValue() float64 {
	return Gravity
}

func IsSeaLevel(km float64) bool {
	return km == 0
}

func DescribeLayers() string {
	out := ""
	for _, layer := range StandardLayers() {
		out += fmt.Sprintf("%.0f km T=%.2f K P=%.2f hPa lapse=%.2f K/km\n",
			layer.BaseHeight, layer.BaseTemp, layer.BasePress, layer.Lapse)
	}
	return out
}
