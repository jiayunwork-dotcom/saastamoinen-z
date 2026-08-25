package server

import (
	"net/http"

	"saastamoinen-z/internal/tropo"
)

type ztdRequest struct {
	Phi  float64 `json:"phi"`
	H    float64 `json:"H"`
	P    float64 `json:"P"`
	T    float64 `json:"T"`
	EVap float64 `json:"e_vap"`
}

type slantRequest struct {
	ztdRequest
	Elev float64 `json:"elev_deg"`
}

func ztdHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req ztdRequest
	if !readJSON(w, r, &req) {
		return
	}
	params := tropo.Params{Phi: req.Phi, H: req.H, P: req.P, T: req.T, EVap: req.EVap}
	result, err := tropo.ZenithTotal(params)
	if err != nil {
		writeValidationOutcome(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func slantHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req slantRequest
	if !readJSON(w, r, &req) {
		return
	}
	params := tropo.Params{Phi: req.Phi, H: req.H, P: req.P, T: req.T, EVap: req.EVap, Elev: req.Elev}
	result, err := tropo.Slant(params)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": "saastamoinen-z", "version": "1.0.0"})
}
