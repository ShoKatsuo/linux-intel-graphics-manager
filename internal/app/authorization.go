package app

import (
	"errors"
	computeadapter "graphicsmanager.local/community/internal/adapters/outbound/compute"
)

type administrativeSession interface {
	Alive() bool
	Run(...string) error
	Close()
}

var errAdminRequired = errors.New("Se requiere autorización administrativa para continuar.")

func (m *Application) setAuthorization(granted bool) {
	status := errAdminRequired.Error()
	if granted {
		status = "Sesión administrativa activa hasta cerrar el instalador."
	}
	m.mu.Lock()
	m.r.AdminAuthorized = granted
	m.r.AdminStatus = status
	m.mu.Unlock()
	m.log(status)
}

func (m *Application) authorize() error {
	if m.admin != nil && m.admin.Alive() {
		return nil
	}
	if m.admin != nil {
		m.admin.Close()
	}
	m.setAuthorization(false)
	session, err := computeadapter.OpenSession(m.log)
	if err != nil {
		return errAdminRequired
	}
	m.admin = session
	m.setAuthorization(true)
	return nil
}

func (m *Application) requireAuthorization() error {
	if m.admin != nil && m.admin.Alive() {
		return nil
	}
	m.setAuthorization(false)
	return errAdminRequired
}

func (m *Application) adminRun(args ...string) error {
	if product != "installer" {
		return m.run("", nil, "/usr/bin/pkexec", append([]string{computeadapter.Helper}, args...)...)
	}
	if err := m.requireAuthorization(); err != nil {
		return err
	}
	err := m.admin.Run(args...)
	if !m.admin.Alive() {
		m.setAuthorization(false)
	}
	return err
}
