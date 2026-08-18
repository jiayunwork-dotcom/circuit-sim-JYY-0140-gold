package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func newTestServer() *Server {
	web := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html></html>")},
	}
	examples := fstest.MapFS{
		"rc.json": &fstest.MapFile{Data: []byte(`{"ground":"0","elements":[]}`)},
	}
	return New(web, examples)
}

func post(t *testing.T, s *Server, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestAPIDC(t *testing.T) {
	s := newTestServer()
	body := `{"ground":"0","elements":[
		{"name":"V1","kind":"V","a":"n1","b":"0","value":10},
		{"name":"R1","kind":"R","a":"n1","b":"n2","value":5000},
		{"name":"R2","kind":"R","a":"n2","b":"0","value":5000}]}`
	rec := post(t, s, "/api/dc", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		NodeVoltages map[string]float64 `json:"NodeVoltages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.NodeVoltages["n2"] != 5 {
		t.Fatalf("v(n2) = %v, want 5", out.NodeVoltages["n2"])
	}
}

func TestAPIDCTextNetlist(t *testing.T) {
	s := newTestServer()
	rec := post(t, s, "/api/dc", "V1 n1 0 10\nR1 n1 n2 5000\nR2 n2 0 5000\n")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"n2":5`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestAPITran(t *testing.T) {
	s := newTestServer()
	body := `{"netlist":{"ground":"0","elements":[
		{"name":"V1","kind":"V","a":"n1","b":"0","value":5},
		{"name":"R1","kind":"R","a":"n1","b":"n2","value":1000},
		{"name":"C1","kind":"C","a":"n2","b":"0","value":0.0001,"ic":0}]},
		"dt":0.001,"tstop":0.01}`
	rec := post(t, s, "/api/tran", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		T []float64 `json:"T"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.T) < 2 {
		t.Fatalf("expected at least 2 samples, got %d", len(out.T))
	}
}

func TestAPITranTextNetlist(t *testing.T) {
	s := newTestServer()
	body := `{"netlist":"V1 n1 0 5\nR1 n1 n2 1000\nC1 n2 0 0.0001 ic=0\n","dt":0.001,"tstop":0.01}`
	rec := post(t, s, "/api/tran", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAPIErrorJSON(t *testing.T) {
	s := newTestServer()
	rec := post(t, s, "/api/dc", `{"ground":"0","elements":[
		{"name":"X1","kind":"X","a":"n1","b":"0","value":5}]}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", rec.Code)
	}
	var out ErrResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != "unknown_element_kind" {
		t.Fatalf("code = %q, want unknown_element_kind", out.Code)
	}
	if out.Message == "" {
		t.Fatal("message must not be empty")
	}
}

func TestAPITranBadLimits(t *testing.T) {
	s := newTestServer()
	body := `{"netlist":{"ground":"0","elements":[
		{"name":"R1","kind":"R","a":"n1","b":"0","value":1000}]},
		"dt":0,"tstop":0.01}`
	rec := post(t, s, "/api/tran", body)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422: %s", rec.Code, rec.Body.String())
	}
}

func TestAPIStaticIndex(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<html>") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestAPIMethodNotAllowed(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/dc", nil)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d, want 405", rec.Code)
	}
}
