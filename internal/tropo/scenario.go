package tropo

import (
	"encoding/json"
	"fmt"
	"os"
)

type Scenario struct {
	Name   string `json:"name"`
	Params Params `json:"params"`
}

func LoadParams(path string) (Params, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Params{}, err
	}
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return Params{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := ValidateParams(scenario.Params); err != nil {
		return Params{}, err
	}
	return applyStoredPressure(scenario.Params), nil
}

func SaveParams(path string, params Params) error {
	data, err := json.MarshalIndent(Scenario{Name: "scenario", Params: params}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func SeaLevelExample() Params {
	return StandardSeaLevel()
}

func SeaLevelSlantExample() Params {
	return StandardSeaLevelSlant()
}

func Examples() []Params {
	return []Params{
		StandardSeaLevel(),
		{Phi: 30, H: 1.5, P: 850, T: 285, EVap: 8},
		{Phi: -20, H: 3, P: 700, T: 280, EVap: 5},
	}
}

func ExamplePaths() []string {
	return []string{"example/sea-level.json"}
}

func Describe(params Params) string {
	return params.String()
}

func Summary(params Params) string {
	result, err := ZenithTotal(params)
	if err != nil {
		return "error"
	}
	return FormatZTD(result)
}
