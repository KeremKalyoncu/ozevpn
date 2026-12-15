package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPanelServesRealUIWithExampleData(t *testing.T) {
	h := handler()
	get := func(path string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://"+addr+path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s = %d", path, rec.Code)
		}
		return rec.Body.String()
	}
	if !strings.Contains(get("/"), "OzeVPN") {
		t.Error("panel page missing")
	}
	if !strings.Contains(get("/api/status"), `"running":true`) {
		t.Error("status is not connected")
	}
	// Every address-bearing endpoint must come from the examples, never this PC.
	for path := range examples() {
		if !json.Valid([]byte(get(path))) {
			t.Errorf("%s: invalid JSON", path)
		}
	}
	if !strings.Contains(get("/api/trace"), "203.0.113.") {
		t.Error("trace is not the documentation address")
	}
}
