package api

import (
	"io"
	"net/http"

	"circuit-sim/internal/mna"
	"circuit-sim/internal/netlist"
)

func (s *Server) handleDC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "read_failed", err.Error())
		return
	}
	nl, err := netlist.Parse(body)
	if err != nil {
		writeErr(w, statusOf(err), codeOf(err), err.Error())
		return
	}
	sol, err := mna.SolveDC(nl)
	if err != nil {
		writeErr(w, statusOf(err), codeOf(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sol)
}
