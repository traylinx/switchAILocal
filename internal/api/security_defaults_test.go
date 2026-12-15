// Copyright 2026 The switchAILocal Authors. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHostValidationMiddleware_BlocksDNSRebindingOnLoopback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(hostValidationMiddleware("127.0.0.1"))
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	for _, allowed := range []string{"127.0.0.1:18080", "localhost:18080", "[::1]:18080", "localhost", ""} {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Host = allowed
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expected Host %q to be allowed, got %d", allowed, w.Code)
		}
	}

	for _, blocked := range []string{"evil.example:18080", "127.0.0.1.evil.example:18080", "192.168.1.50:18080"} {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Host = blocked
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("expected Host %q to be blocked with 403, got %d", blocked, w.Code)
		}
	}
}

func TestCORSMiddleware_RestrictsToLoopbackOrigins(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(corsMiddleware())
	executed := false
	r.GET("/v1/models", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.POST("/v1/chat/completions", func(c *gin.Context) {
		executed = true
		c.String(http.StatusOK, "ok")
	})

	// Loopback origin is reflected, never wildcard
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/v1/models", nil)
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for loopback origin, got %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:5173" {
		t.Errorf("expected reflected loopback origin, got %q", got)
	}

	// Non-loopback or "null" origins must be aborted with 403 BEFORE handler execution,
	// including non-preflight "simple" POST requests (Content-Type: text/plain).
	for _, badOrigin := range []string{"https://evil.example", "null", "http://127.0.0.1.evil.example"} {
		executed = false
		reqSimple := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/v1/chat/completions", nil)
		reqSimple.Header.Set("Origin", badOrigin)
		reqSimple.Header.Set("Content-Type", "text/plain")
		wSimple := httptest.NewRecorder()
		r.ServeHTTP(wSimple, reqSimple)
		if wSimple.Code != http.StatusForbidden {
			t.Errorf("expected 403 for simple POST with Origin %q, got %d", badOrigin, wSimple.Code)
		}
		if executed {
			t.Errorf("route handler executed for forbidden cross-origin simple POST (%q)", badOrigin)
		}
		if got := wSimple.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("expected empty ACAO for remote origin %q, got %q", badOrigin, got)
		}
	}

	reqPre := httptest.NewRequest(http.MethodOptions, "http://127.0.0.1/v1/models", nil)
	reqPre.Header.Set("Origin", "https://evil.example")
	wPre := httptest.NewRecorder()
	r.ServeHTTP(wPre, reqPre)
	if wPre.Code != http.StatusForbidden {
		t.Errorf("expected 403 for remote preflight OPTIONS, got %d", wPre.Code)
	}
}
