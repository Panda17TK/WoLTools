package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeShutdowner struct {
	shutdownErr error
	abortErr    error
	shutdownHit bool
}

func (f *fakeShutdowner) Shutdown(ctx context.Context) error { f.shutdownHit = true; return f.shutdownErr }
func (f *fakeShutdowner) Abort(ctx context.Context) error    { return f.abortErr }

func TestIndexServesHTML(t *testing.T) {
	h := New(Deps{Wake: func() error { return nil }, Shutdowner: &fakeShutdowner{}})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "Wake") {
		t.Error("page missing Wake button")
	}
}

func TestWakeSuccess(t *testing.T) {
	called := false
	h := New(Deps{Wake: func() error { called = true; return nil }, Shutdowner: &fakeShutdowner{}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/wake", nil))
	if rr.Code != http.StatusOK || !called {
		t.Fatalf("status=%d called=%v", rr.Code, called)
	}
}

func TestWakeFailureReturns500(t *testing.T) {
	h := New(Deps{Wake: func() error { return errors.New("boom") }, Shutdowner: &fakeShutdowner{}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/wake", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func TestShutdownFailureReturns502(t *testing.T) {
	fs := &fakeShutdowner{shutdownErr: errors.New("unreachable")}
	h := New(Deps{Wake: func() error { return nil }, Shutdowner: fs})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/shutdown", nil))
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rr.Code)
	}
	if !fs.shutdownHit {
		t.Error("Shutdown not invoked")
	}
}

func TestWakeRejectsGET(t *testing.T) {
	h := New(Deps{Wake: func() error { return nil }, Shutdowner: &fakeShutdowner{}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/wake", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rr.Code)
	}
}
