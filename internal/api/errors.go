package api

import (
	"encoding/json"
	"net/http"

	"circuit-sim/internal/mna"
	"circuit-sim/internal/netlist"
	"circuit-sim/internal/transient"
)

type ErrResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrResponse{Code: code, Message: message})
}

func statusOf(err error) int {
	switch err.(type) {
	case *mna.SingularError:
		return http.StatusUnprocessableEntity
	case *mna.NewtonError:
		return http.StatusUnprocessableEntity
	case *netlist.Error:
		return http.StatusUnprocessableEntity
	case *transient.LimitError:
		return http.StatusUnprocessableEntity
	}
	return http.StatusBadRequest
}

func codeOf(err error) string {
	if e, ok := err.(*netlist.Error); ok {
		return e.Code
	}
	if _, ok := err.(*mna.SingularError); ok {
		return "singular_matrix"
	}
	if _, ok := err.(*mna.NewtonError); ok {
		return "no_convergence"
	}
	if _, ok := err.(*transient.LimitError); ok {
		return "bad_parameters"
	}
	return "internal_error"
}
