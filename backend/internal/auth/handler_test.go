package auth

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"root-cms/internal/shared/oapi"
	"root-cms/internal/user"
)

func newTestHandler(t *testing.T, users *fakeUsers, sessions *fakeSessions) *Handler {
	t.Helper()

	return NewHandler(newTestService(t, users, sessions, &fakeCounter{count: 1}))
}

func loginRequest(t *testing.T, handler *Handler) oapi.LoginAdminResponseObject {
	t.Helper()

	response, err := handler.LoginAdmin(context.Background(), oapi.LoginAdminRequestObject{
		Body: &oapi.LoginRequest{Email: "admin@example.com", Password: "secret password"},
	})
	if err != nil {
		t.Fatalf("LoginAdmin() error = %v", err)
	}

	return response
}

func TestLoginResponseSetsTheCookie(t *testing.T) {
	hash, err := HashPassword("secret password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	handler := newTestHandler(t, &fakeUsers{
		found:       user.User{ID: uuid.New(), Email: "admin@example.com", PasswordHash: hash, IsActive: true},
		permissions: []string{PermissionAdminAccess},
	}, &fakeSessions{})

	response := loginRequest(t, handler)

	recorder := httptest.NewRecorder()
	if err := response.VisitLoginAdminResponse(recorder); err != nil {
		t.Fatalf("VisitLoginAdminResponse() error = %v", err)
	}

	if recorder.Code != 200 {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	cookie := recorder.Header().Get("Set-Cookie")
	for _, want := range []string{"cms_session=", "HttpOnly", "Secure", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(cookie, want) {
			t.Errorf("Set-Cookie = %q, want it to contain %q", cookie, want)
		}
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestLoginHandlerRejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("another password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	handler := newTestHandler(t, &fakeUsers{
		found: user.User{ID: uuid.New(), Email: "admin@example.com", PasswordHash: hash, IsActive: true},
	}, &fakeSessions{})

	response := loginRequest(t, handler)
	if _, ok := response.(oapi.LoginAdmin401JSONResponse); !ok {
		t.Fatalf("response = %T, want LoginAdmin401JSONResponse", response)
	}
}

func TestLoginHandlerRejectsUserWithoutAccess(t *testing.T) {
	hash, err := HashPassword("secret password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	handler := newTestHandler(t, &fakeUsers{
		found:       user.User{ID: uuid.New(), Email: "editor@example.com", PasswordHash: hash, IsActive: true},
		permissions: []string{"content:write"},
	}, &fakeSessions{})

	response := loginRequest(t, handler)
	if _, ok := response.(oapi.LoginAdmin403JSONResponse); !ok {
		t.Fatalf("response = %T, want LoginAdmin403JSONResponse", response)
	}
}

func TestLogoutClearsTheCookie(t *testing.T) {
	handler := newTestHandler(t, &fakeUsers{}, &fakeSessions{})

	response, err := handler.LogoutAdmin(context.Background(), oapi.LogoutAdminRequestObject{})
	if err != nil {
		t.Fatalf("LogoutAdmin() error = %v", err)
	}

	recorder := httptest.NewRecorder()
	if err := response.VisitLogoutAdminResponse(recorder); err != nil {
		t.Fatalf("VisitLogoutAdminResponse() error = %v", err)
	}

	if recorder.Code != 204 {
		t.Fatalf("status = %d, want 204", recorder.Code)
	}
	if cookie := recorder.Header().Get("Set-Cookie"); !strings.Contains(cookie, "Max-Age=0") {
		t.Errorf("Set-Cookie = %q, want the cookie cleared", cookie)
	}
}

func TestGetSessionWithoutSessionIsUnauthorized(t *testing.T) {
	handler := newTestHandler(t, &fakeUsers{}, &fakeSessions{})

	response, err := handler.GetSession(context.Background(), oapi.GetSessionRequestObject{})
	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}

	if _, ok := response.(oapi.GetSession401JSONResponse); !ok {
		t.Fatalf("response = %T, want GetSession401JSONResponse", response)
	}
}
