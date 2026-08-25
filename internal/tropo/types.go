package tropo

import "fmt"

type Params struct {
	Phi  float64 `json:"phi"`
	H    float64 `json:"H"`
	P    float64 `json:"P"`
	T    float64 `json:"T"`
	EVap float64 `json:"e_vap"`
	Elev float64 `json:"elev_deg,omitempty"`
}

type ZTDResult struct {
	Phi  float64 `json:"phi"`
	H    float64 `json:"H"`
	P    float64 `json:"P"`
	T    float64 `json:"T"`
	EVap float64 `json:"e_vap"`
	ZHD  float64 `json:"ZHD_m"`
	ZWD  float64 `json:"ZWD_m"`
	ZTD  float64 `json:"ZTD_m"`
}

type SlantResult struct {
	ZTDResult
	Elev    float64 `json:"elev_deg"`
	Mapping float64 `json:"mapping"`
	Slant   float64 `json:"slant_delay_m"`
}

func (p Params) String() string {
	return fmt.Sprintf("phi=%.4g H=%.4g P=%.4g T=%.4g e=%.4g", p.Phi, p.H, p.P, p.T, p.EVap)
}

func (r ZTDResult) IsFinite() bool {
	return !bad(r.ZHD) && !bad(r.ZWD) && !bad(r.ZTD)
}

func (r SlantResult) IsFinite() bool {
	return !bad(r.Mapping) && !bad(r.Slant)
}

func bad(value float64) bool {
	return value != value || value > 1e300 || value < -1e300
}

func Total(result ZTDResult) float64 {
	return result.ZHD + result.ZWD
}

func DryFraction(result ZTDResult) float64 {
	if result.ZTD == 0 {
		return 0
	}
	return result.ZHD / result.ZTD
}

func WetFraction(result ZTDResult) float64 {
	if result.ZTD == 0 {
		return 0
	}
	return result.ZWD / result.ZTD
}

func FormatZTD(result ZTDResult) string {
	return fmt.Sprintf("ZHD=%.6f ZWD=%.6f ZTD=%.6f", result.ZHD, result.ZWD, result.ZTD)
}

func FormatSlant(result SlantResult) string {
	return fmt.Sprintf("m=%.6f slant=%.6f", result.Mapping, result.Slant)
}
