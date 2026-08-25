package cli

import (
	"testing"

	"saastamoinen-z/internal/tropo"
)

func TestValidateParams(t *testing.T) {
	if err := validateParams(45, 0, 1013.25, 288.15, 10); err != nil {
		t.Fatal(err)
	}
	if err := validateParams(45, 0, 0, 288.15, 10); err == nil {
		t.Fatal("accepted zero pressure")
	}
}

func TestValidateElevation(t *testing.T) {
	if err := validateElevation(30); err != nil {
		t.Fatal(err)
	}
	if err := validateElevation(0); err == nil {
		t.Fatal("accepted zero elevation")
	}
}

func TestLoadExample(t *testing.T) {
	params, err := loadExample("../../example/sea-level.json")
	if err != nil {
		t.Fatal(err)
	}
	if params.P != 1013.25 {
		t.Fatalf("params=%+v", params)
	}
}

func TestExamplePaths(t *testing.T) {
	if len(ExamplePaths()) != 1 {
		t.Fatal("expected one example path")
	}
}

func TestEvaluateExample(t *testing.T) {
	params, _ := loadExample("../../example/sea-level.json")
	result, err := tropo.ZenithTotal(params)
	if err != nil {
		t.Fatal(err)
	}
	if result.ZHD < 2.25 || result.ZHD > 2.35 {
		t.Fatalf("ZHD=%g", result.ZHD)
	}
}
