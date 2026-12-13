package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeAdmin struct {
	alive bool
	calls int
}

func (f *fakeAdmin) Alive() bool         { return f.alive }
func (f *fakeAdmin) Run(...string) error { f.calls++; return nil }
func (f *fakeAdmin) Close()              { f.alive = false }

func TestAuthorizationRequiredAndRevoked(t *testing.T) {
	m := &Application{}
	if err := m.requireAuthorization(); !errors.Is(err, errAdminRequired) {
		t.Fatal(err)
	}
	f := &fakeAdmin{alive: true}
	m.admin = f
	m.setAuthorization(true)
	if err := m.requireAuthorization(); err != nil {
		t.Fatal(err)
	}
	if err := m.adminRun("refresh-indices"); err != nil || f.calls != 1 {
		t.Fatal(err, f.calls)
	}
	f.Close()
	if err := m.requireAuthorization(); !errors.Is(err, errAdminRequired) || m.r.AdminAuthorized {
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
