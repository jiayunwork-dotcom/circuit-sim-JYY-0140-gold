package api

import (
	"io/fs"
	"net/http"
	"sort"
)

type MetaResponse struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Methods  []string `json:"methods"`
	Examples []string `json:"examples"`
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET")
		return
	}
	entries, err := fs.ReadDir(s.example, ".")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	examples := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			examples = append(examples, e.Name())
		}
	}
	sort.Strings(examples)
	writeJSON(w, http.StatusOK, MetaResponse{
		Name:     "circuit-sim",
		Version:  "1.0.0",
		Methods:  []string{"POST /api/dc", "POST /api/tran"},
		Examples: examples,
	})
}
