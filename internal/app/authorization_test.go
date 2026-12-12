package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthorizationRequiredAndRevoked(t *testing.T) {
	m := &Application{}
	checks := 0
	check := func(interactive bool) error {
		checks++
		if interactive {
			t.Fatal("unexpected prompt")
		}
		return nil
	}
	if err := m.requireAuthorization(check); !errors.Is(err, errAdminRequired) || checks != 0 {
		t.Fatal(err, checks)
	}
	m.setAuthorization(true)
	if err := m.requireAuthorization(check); err != nil || checks != 1 {
		t.Fatal(err, checks)
	}
	if err := m.requireAuthorization(func(bool) error { return errors.New("expired") }); !errors.Is(err, errAdminRequired) || m.r.AdminAuthorized {
		t.Fatal(err)
	}
	if err := m.requireAuthorization(check); !errors.Is(err, errAdminRequired) {
		t.Fatal(err)
	}
}

func TestInstallerRejectsUnauthorizedRequests(t *testing.T) {
	oldHost, oldRole := serverHost, product
	defer func() { serverHost, product = oldHost, oldRole }()
	serverHost, product = "127.0.0.1:9999", "installer"
	m := &Application{token: "test"}
	for _, action := range []string{"plan", "install"} {
		request := httptest.NewRequest("POST", "http://"+serverHost+"/test/action", strings.NewReader(`{"Action":"`+action+`","AcceptTerms":true,"InstallManager":true}`))
		request.Header.Set("Origin", "http://"+serverHost)
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		m.serve(response, request)
		if response.Code != http.StatusForbidden || m.r.Busy {
			t.Fatal(action, response.Code)
		}
	}
}

func TestManagerRejectsPrivilegedInstallerActions(t *testing.T) {
	old := product
	product = "manager"
	defer func() { product = old }()
	for _, action := range []string{"authorize", "reboot", "install", "plan", "restore-mesa"} {
		if err := (&Application{}).do(Request{Action: action}); err == nil {
			t.Fatal(action)
		}
	}
}
