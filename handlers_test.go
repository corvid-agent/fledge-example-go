package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	HealthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestPutAndGet(t *testing.T) {
	store := NewStore()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /kv/{key}", store.GetHandler)
	mux.HandleFunc("PUT /kv/{key}", store.PutHandler)

	// PUT a value
	putReq := httptest.NewRequest(http.MethodPut, "/kv/greeting", strings.NewReader("hello"))
	putRec := httptest.NewRecorder()
	mux.ServeHTTP(putRec, putReq)

	if putRec.Code != http.StatusCreated {
		t.Fatalf("PUT: expected 201, got %d", putRec.Code)
	}

	// GET the value back
	getReq := httptest.NewRequest(http.MethodGet, "/kv/greeting", nil)
	getRec := httptest.NewRecorder()
	mux.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("GET: expected 200, got %d", getRec.Code)
	}
	if !strings.Contains(getRec.Body.String(), `"value":"hello"`) {
		t.Fatalf("GET: unexpected body: %s", getRec.Body.String())
	}
}

func TestGetNotFound(t *testing.T) {
	store := NewStore()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /kv/{key}", store.GetHandler)

	req := httptest.NewRequest(http.MethodGet, "/kv/missing", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestDeleteKey(t *testing.T) {
	store := NewStore()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /kv/{key}", store.PutHandler)
	mux.HandleFunc("DELETE /kv/{key}", store.DeleteHandler)

	// PUT then DELETE
	putReq := httptest.NewRequest(http.MethodPut, "/kv/temp", strings.NewReader("data"))
	putRec := httptest.NewRecorder()
	mux.ServeHTTP(putRec, putReq)

	delReq := httptest.NewRequest(http.MethodDelete, "/kv/temp", nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)

	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE: expected 204, got %d", delRec.Code)
	}
}

func TestDeleteNotFound(t *testing.T) {
	store := NewStore()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /kv/{key}", store.DeleteHandler)

	req := httptest.NewRequest(http.MethodDelete, "/kv/nope", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
