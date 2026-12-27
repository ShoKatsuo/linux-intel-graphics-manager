package app

import (
	"encoding/json"
	"graphicsmanager.local/community/internal/adapters/outbound/desktop"
	hw "graphicsmanager.local/community/internal/adapters/outbound/hardware"
	"graphicsmanager.local/community/internal/presentation"
	"io"
	"net/http"
	"strings"
)

func (m *Application) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	prefix := "/" + m.token + "/"
	if !strings.HasPrefix(r.URL.Path, prefix) || r.Host != serverHost {
		http.NotFound(w, r)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, prefix)
	if r.Method == "GET" && p == "" {
		m.windowOpened()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if product == "installer" {
			io.WriteString(w, presentation.Page("installer", version))
		} else {
			io.WriteString(w, presentation.Page("manager", version))
		}
		return
	}
	if r.Method == "GET" && p == "status" {
		m.mu.Lock()
		defer m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		report := m.r
		report.GPUs = append([]GPU(nil), m.r.GPUs...)
		report.Health.Checks = append([]HealthCheck(nil), m.r.Health.Checks...)
		report.Assistance = currentAssistance(report.Supported)
		if product == "manager" {
			if !testMode {
				report.IntegrationStatus = integrationStatus()
			}
			sample := hw.ReadMemorySample()
			for i := range report.GPUs {
				g := &report.GPUs[i]
				if v, ok := sample.Devices[g.PCI]; ok {
					g.VRAM = gib(v.Total)
					g.VRAMUsed = gib(v.Used)
					if f, ok := v.Free(); ok {
						g.VRAMFree = gib(f)
					}
				} else if g.Driver == "xe" && !hw.CanReadXeUsage() {
					g.VRAMUsed = ""
					g.VRAMFree = ""
				}
			}
		}
		json.NewEncoder(w).Encode(report)
		return
	}
	if r.Method == "GET" && p == "apps" && product == "manager" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(desktop.DiscoverApps(home))
		return
	}
	if r.Method == "GET" && p == "metrics" && product == "manager" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(currentMetrics())
		return
	}
	if r.Method == "GET" && p == "licenses" && product == "manager" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(legalDocuments("/usr/share/doc/intel-graphics-assistant", "/usr/share/doc"))
		return
	}
	if r.Method == "GET" && p == "preferences" && product == "manager" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(loadPreferences(state))
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+serverHost || r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Forbidden", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	switch p {
	case "preferences":
		if product != "manager" {
			http.NotFound(w, r)
			return
		}
		var value preferences
		if json.NewDecoder(r.Body).Decode(&value) != nil || !validPreferences(value) {
			http.Error(w, "Invalid preferences", 400)
			return
		}
		previous := loadPreferences(state)
		if savePreferences(state, value) != nil {
			http.Error(w, "Could not save preferences", 500)
			return
		}
		if previous.Tray != value.Tray && m.window != nil {
			m.window.toggleTray()
		}
	case "activate":
		if m.window == nil || m.window.activate() != nil {
			http.Error(w, "Session already active", 409)
			return
		}
	case "window-closed":
		m.markWindowClosed()
	case "action":
		var a Request
		if json.NewDecoder(r.Body).Decode(&a) != nil {
			http.Error(w, "Bad request", 400)
			return
		}
		if product == "installer" && (a.Action == "plan" || a.Action == "install") {
			m.mu.Lock()
			granted := m.r.AdminAuthorized
			m.mu.Unlock()
			if !granted {
				http.Error(w, errAdminRequired.Error(), http.StatusForbidden)
				return
			}
		}
		if !m.start(a) {
			http.Error(w, "Busy", 409)
			return
		}
	case "answer":
		var a struct{ Yes bool }
		if json.NewDecoder(r.Body).Decode(&a) != nil {
			http.Error(w, "Bad request", 400)
			return
		}
		m.mu.Lock()
		pending := m.r.Prompt != ""
		m.mu.Unlock()
		if !pending {
			http.Error(w, "No prompt", 409)
			return
		}
		select {
		case m.answer <- a.Yes:
		default:
			http.Error(w, "No pending confirmation", 409)
			return
		}
	case "quit":
		if !m.requestCloseIfIdle() {
			http.Error(w, "Busy", 409)
			return
		}
	default:
		http.NotFound(w, r)
		return
	}
	w.Write([]byte("ok"))
}
