package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"circuit-sim/internal/netlist"
	"circuit-sim/internal/transient"
)

type tranRequest struct {
	Netlist json.RawMessage `json:"netlist"`
	DT      float64         `json:"dt"`
	TStop   float64         `json:"tstop"`
}

func (s *Server) handleTran(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "read_failed", err.Error())
		return
	}
	var req tranRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "invalid request json: "+err.Error())
		return
	}
	nlData, err := netlistPayload(req.Netlist)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad_netlist", err.Error())
		return
	}
	nl, err := netlist.Parse(nlData)
	if err != nil {
		writeErr(w, statusOf(err), codeOf(err), err.Error())
		return
	}
	res, err := transient.Run(nl, req.DT, req.TStop)
	if err != nil {
		writeErr(w, statusOf(err), codeOf(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func netlistPayload(raw json.RawMessage) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, &netlist.Error{Code: netlist.ErrEmpty, Message: "netlist is empty"}
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return nil, &netlist.Error{Code: netlist.ErrBadSyntax, Message: "netlist string is invalid"}
		}
		return []byte(text), nil
	}
	return trimmed, nil
}
