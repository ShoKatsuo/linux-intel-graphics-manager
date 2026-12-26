#!/usr/bin/env bash
set -euo pipefail
[[ -f VERSION && -f go.mod && -f compose.yaml ]] && grep -qx 'module graphicsmanager.local/community' go.mod || { printf '%s\n' 'Ejecuta desde la raíz de intel-graphics.' >&2; exit 1; }
command -v git >/dev/null || { printf '%s\n' 'Se requiere Git.' >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
patch="$work/alpha29.patch"
cat > "$patch" <<'GRAPHICS_ALPHA_29'
diff --git a/CHANGELOG.md b/CHANGELOG.md
index cf9bc07..524c7b4 100644
--- a/CHANGELOG.md
+++ b/CHANGELOG.md
@@ -1,5 +1,11 @@
 # Changelog
 
+## 0.5.0-alpha.29
+
+- Preserve all published DEB packages; retain only managed temporary builds, profiles and logs.
+- Simplify Assistance with capability-aware advanced controls and a contextual trial-boot confirmation.
+- Integrate initial native Mesa/Vulkan activation into the supported installer flow using its existing authorized session. Preserve existing global releases until transactional upgrades are implemented.
+
 ## 0.5.0-alpha.28
 
 - Retain only current and previous verified package artifacts after successful builds.
diff --git a/VERSION b/VERSION
index 3345edb..48afccc 100644
--- a/VERSION
+++ b/VERSION
@@ -1 +1 @@
-0.5.0-alpha.28
+0.5.0-alpha.29
diff --git a/internal/adapters/outbound/compute/apt.go b/internal/adapters/outbound/compute/apt.go
index 425304b..1f1397a 100644
--- a/internal/adapters/outbound/compute/apt.go
+++ b/internal/adapters/outbound/compute/apt.go
@@ -518,11 +518,42 @@ func rootSupported() bool {
 	return false
 }
 
+// globalActivationRequest allows only version numbers, a local display and a
+// bounded authority path. The installed helper validates the system again.
+func globalActivationRequest(args []string) bool {
+	if len(args) != 5 || args[0] != "global-activate" {
+		return false
+	}
+	version := regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?$`)
+	display := regexp.MustCompile(`^:[0-9]+(\.[0-9]+)?$`)
+	return version.MatchString(args[1]) && version.MatchString(args[2]) && display.MatchString(args[3]) && len(args[4]) <= 4096 && !strings.ContainsAny(args[4], "\x00\r\n") && (args[4] == "" || filepath.IsAbs(args[4]))
+}
+
 // Admin is the only privileged entrypoint; it never accepts arbitrary commands or repositories.
 func Admin(args []string) error {
 	if os.Geteuid() != 0 {
 		return errors.New("administrator authorization required")
 	}
+	if globalActivationRequest(args) {
+		if !rootSupported() {
+			return errors.New("unsupported system")
+		}
+		uid, err := strconv.ParseUint(os.Getenv("PKEXEC_UID"), 10, 32)
+		if err != nil || uid == 0 {
+			return errors.New("administrator authorization required")
+		}
+		unlock, err := recoveryLock()
+		if err != nil {
+			return err
+		}
+		defer unlock()
+		// Do not terminate a compiling/activating transaction on the generic APT timeout.
+		c := exec.Command("/usr/lib/intel-graphics-assistant/global-graphics", append([]string{"activate"}, args[1:]...)...)
+		c.Env = append(systemEnv(), "PKEXEC_UID="+strconv.FormatUint(uid, 10))
+		c.Dir = "/"
+		c.Stdout, c.Stderr = os.Stderr, os.Stderr
+		return c.Run()
+	}
 	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
 	defer cancel()
 	if len(args) == 2 && args[0] == "maintenance" && (args[1] == "open" || args[1] == "close") {
diff --git a/internal/adapters/outbound/compute/session.go b/internal/adapters/outbound/compute/session.go
index 97d7030..b0d9972 100644
--- a/internal/adapters/outbound/compute/session.go
+++ b/internal/adapters/outbound/compute/session.go
@@ -40,6 +40,8 @@ func sessionAction(args []string) bool {
 		return (args[0] == "maintenance" && (args[1] == "open" || args[1] == "close")) || (args[0] == "integration" && args[1] == "enable")
 	case 4:
 		return args[0] == "apply"
+	case 5:
+		return globalActivationRequest(args)
 	default:
 		return false
 	}
diff --git a/internal/adapters/outbound/compute/session_test.go b/internal/adapters/outbound/compute/session_test.go
index 579a45e..42b6b41 100644
--- a/internal/adapters/outbound/compute/session_test.go
+++ b/internal/adapters/outbound/compute/session_test.go
@@ -102,3 +102,26 @@ func TestGraphicsBuildAuthorization(t *testing.T) {
 		t.Fatal("graphics dependency allowlist")
 	}
 }
+
+func TestGlobalActivationSessionAllowlist(t *testing.T) {
+	for _, args := range [][]string{
+		{"global-activate", "26.3.3", "1.4.372", ":0", "/home/user/.Xauthority"},
+		{"global-activate", "26.3.3", "1.4.372", ":1.0", ""},
+	} {
+		if !sessionAction(args) {
+			t.Fatal(args)
+		}
+	}
+	for _, args := range [][]string{
+		{"global-activate", "master", "1.4.372", ":0", ""},
+		{"global-activate", "26.3.3", "1.4.372", "remote:0", ""},
+		{"global-activate", "26.3.3", "1.4.372", ":0", "relative"},
+		{"global-activate", "26.3.3", "1.4.372", ":0", "/path\narg"},
+		{"global-activate", "26.3.3", "1.4.372", ":0", "", "extra"},
+		{"global-restore"}, {"/bin/sh", "-c", "a", "b", "c"},
+	} {
+		if sessionAction(args) {
+			t.Fatal(args)
+		}
+	}
+}
diff --git a/internal/app/assistance.go b/internal/app/assistance.go
new file mode 100644
index 0000000..673d356
--- /dev/null
+++ b/internal/app/assistance.go
@@ -0,0 +1,63 @@
+package app
+
+import (
+	"errors"
+	"fmt"
+	"os"
+	"strings"
+)
+
+const globalConfig = "/etc/ld.so.conf.d/00-intel-graphics-assistant-global.conf"
+
+type assistanceCapabilities struct {
+	Native, Linglong, Runtimes, Metrics, Global, GlobalActive, GlobalTrial, GlobalTrialReady, Monitoring bool
+}
+
+func assistanceFor(supported, linglong, flatpak, snap, metrics, x11, helper, active, trial, ready, monitoring bool) assistanceCapabilities {
+	return assistanceCapabilities{Native: supported, Linglong: linglong, Runtimes: flatpak || snap, Metrics: supported && metrics, Global: supported && x11 && helper, GlobalActive: active, GlobalTrial: active && trial, GlobalTrialReady: active && trial && ready, Monitoring: supported && monitoring}
+}
+
+func currentAssistance(supported bool) assistanceCapabilities {
+	if testMode {
+		return assistanceCapabilities{}
+	}
+	active := exists(globalConfig) || exists(globalState+"/active")
+	trial := exists(globalState + "/trial")
+	boot := read("/proc/sys/kernel/random/boot_id")
+	ready := boot != "" && read(globalState+"/testboot") == boot
+	return assistanceFor(supported, exists("/usr/bin/ll-cli"), has("flatpak"), has("snap"), supported, strings.EqualFold(os.Getenv("XDG_SESSION_TYPE"), "x11"), exists(globalHelper), active, trial, ready, exists("/etc/systemd/system/timers.target.wants/intel-graphics-integration.timer"))
+}
+
+// Only attempt activation after the existing local graphics install has succeeded.
+// Never replace a functioning global release in this pilot; it has no previous-global rollback yet.
+func (m *Application) installGraphicsIntegrated(clean bool) error {
+	err := m.installLatestGraphics(clean)
+	if err != nil && !errors.Is(err, errComponentCurrent) {
+		return err
+	}
+	dir, mesa, vk := currentSourceGraphics()
+	if dir == "" {
+		return err
+	} // native package path already applies globally
+	db := installed()
+	if mediaAtLeast(db["libgl1-mesa-dri:amd64"], mesa) && mediaAtLeast(db["libvulkan1:amd64"], vk) && !exists(globalConfig) {
+		return err
+	}
+	if exists(globalConfig) || exists(globalState+"/active") {
+		versions := read(globalState + "/versions")
+		if exists(globalConfig) && exists(globalState+"/active") && strings.HasPrefix(versions, "Mesa "+mesa+" · Vulkan Loader "+vk+" ·") {
+			m.log("Integración global existente conservada; no se recompila.")
+			return err
+		}
+		return fmt.Errorf("%w: integración global existente conservada; cambio de versión global pendiente de soporte transaccional", errComponentUnavailable)
+	}
+	if !currentAssistance(supported()).Global {
+		return fmt.Errorf("%w: perfil local válido; activación global aún no compatible con esta sesión", errComponentUnavailable)
+	}
+	m.status("Validando y activando gráficos del sistema…")
+	if e := m.adminRun("global-activate", mesa, vk, os.Getenv("DISPLAY"), os.Getenv("XAUTHORITY")); e != nil {
+		return fmt.Errorf("Mesa local conservado; activación global: %w", e)
+	}
+	m.log("Integración global activada. Reinicia y confirma el arranque de prueba en Asistencia.")
+	return nil
+}
diff --git a/internal/app/assistance_test.go b/internal/app/assistance_test.go
new file mode 100644
index 0000000..ddd880e
--- /dev/null
+++ b/internal/app/assistance_test.go
@@ -0,0 +1,18 @@
+package app
+
+import "testing"
+
+func TestAssistanceCapabilities(t *testing.T) {
+	c := assistanceFor(false, false, true, false, false, true, true, false, false, false, false)
+	if c.Native || c.Linglong || c.Global || c.Metrics || c.GlobalTrial || !c.Runtimes {
+		t.Fatal(c)
+	}
+	c = assistanceFor(true, true, false, false, true, true, true, true, true, false, true)
+	if !c.Native || !c.Linglong || !c.Global || !c.GlobalTrial || c.GlobalTrialReady || !c.Monitoring {
+		t.Fatal(c)
+	}
+	c = assistanceFor(false, false, false, false, false, false, false, true, true, true, false)
+	if c.Global || !c.GlobalActive || !c.GlobalTrialReady {
+		t.Fatal(c)
+	}
+}
diff --git a/internal/app/global_graphics.go b/internal/app/global_graphics.go
index 0e7b455..444ee09 100644
--- a/internal/app/global_graphics.go
+++ b/internal/app/global_graphics.go
@@ -41,6 +41,9 @@ func (m *Application) globalGraphics(action string) error {
 	args := []string{globalHelper}
 	switch action {
 	case "global-graphics":
+		if !currentAssistance(supported()).Global {
+			return errors.New("Integración global no compatible con este equipo o sesión.")
+		}
 		_, mesa, vk := currentSourceGraphics()
 		if mesa == "" || vk == "" {
 			return errors.New("Primero instala el perfil local Mesa/Vulkan validado desde el instalador.")
diff --git a/internal/app/http.go b/internal/app/http.go
index 92f2b8c..d408438 100644
--- a/internal/app/http.go
+++ b/internal/app/http.go
@@ -38,6 +38,7 @@ func (m *Application) serve(w http.ResponseWriter, r *http.Request) {
 		w.Header().Set("Content-Type", "application/json")
 		report := m.r
 		report.GPUs = append([]GPU(nil), m.r.GPUs...)
+		report.Assistance = currentAssistance(report.Supported)
 		if product == "manager" {
 			if !testMode {
 				report.IntegrationStatus = integrationStatus()
diff --git a/internal/app/workflow.go b/internal/app/workflow.go
index d71b230..7398ab0 100644
--- a/internal/app/workflow.go
+++ b/internal/app/workflow.go
@@ -29,6 +29,7 @@ type Report struct {
 	Busy                                      bool
 	Status, Log, Prompt, Mode                 string
 	IntegrationStatus                         string
+	Assistance                                assistanceCapabilities
 	AdminStatus, ProtectionStatus             string
 	AdminAuthorized                           bool
 	Maintenance                               maintenance.Status
@@ -162,7 +163,7 @@ func (m *Application) preflight(r Request) error {
 	}
 	plan := ""
 	if r.Mesa {
-		plan += "Gráficos: Mesa (Iris y ANV) y Vulkan Loader desde publicaciones oficiales cuando APT no ofrezca las versiones estables; compilación en perfil local validado.\n"
+		plan += "Gráficos: Mesa (Iris y ANV) y Vulkan Loader desde publicaciones oficiales cuando APT no ofrezca las versiones estables; compilación validada y activación nativa automática cuando sea compatible. Se conserva el controlador original; un arranque de prueba requiere confirmación.\n"
 		if r.Mode == "clean" {
 			plan += "Reinstalación limpia: reconstrucción de Mesa, Vulkan y vídeo en directorios nuevos; no se purgan paquetes del escritorio.\n"
 		}
@@ -174,7 +175,7 @@ func (m *Application) preflight(r Request) error {
 
 	}
 	if r.Compute {
-		if exists("/usr/bin/ll-cli") {
+		if has("ll-cli") {
 			plan += "\nIntegración Linglong: comprobar Blender de la tienda y reparar el acceso oneAPI del usuario si falla; se revierte si la comprobación no supera la prueba."
 		}
 		if !has("pkexec") || !exists(computeadapter.Helper) || !exists(computeadapter.Probe) {
@@ -276,7 +277,7 @@ func (m *Application) do(r Request) error {
 		}
 		tasks := []installTask{
 			{"Firmware y microcódigo Intel", r.Mesa, func() error { return m.stack("platform") }},
-			{"Graphics Driver (Mesa / Vulkan)", r.Mesa, func() error { return m.installLatestGraphics(r.Mode == "clean") }},
+			{"Graphics Driver (Mesa / Vulkan)", r.Mesa, func() error { return m.installGraphicsIntegrated(r.Mode == "clean") }},
 			{"Intel Compute Runtime", r.Compute, func() error { return m.installNativeCompute(r.Mode == "clean") }},
 			{"Integración Linglong (oneAPI)", r.Compute && exists("/usr/bin/ll-cli"), m.linglongComputeRepair},
 			{"Intel Media Driver", r.Media, func() error { return m.installLatestMedia(r.Mode == "clean") }},
@@ -293,11 +294,7 @@ func (m *Application) do(r Request) error {
 		if installErr != nil {
 			return installErr
 		}
-		if r.Mesa || r.Compute || r.Media {
-			if !m.integrationConfigured() {
-				return m.offerIntegration()
-			}
-		}
+		// Optional monitoring changes APT manual marks; do not make it a condition of installation.
 		return nil
 
 	case "telemetry-enable":
diff --git a/internal/presentation/assets/manager/app.js b/internal/presentation/assets/manager/app.js
index ff91ec5..0c5058a 100644
--- a/internal/presentation/assets/manager/app.js
+++ b/internal/presentation/assets/manager/app.js
@@ -86,10 +86,32 @@ function renderHardware(r) {
     $('batteryCard').classList.toggle('hidden',!batteries.children.length);
     renderDriverUpdates($('cards'),r);
 }
+function updateAssistance(c) {
+    const visible = (id, value) => $(id).classList.toggle('hidden', !value);
+    visible('nativeRecoveryGroup', c.Native);
+    visible('metricsGroup', c.Metrics);
+    visible('globalTrialCard', c.GlobalTrial);
+    visible('globalGraphicsStatus', c.Global || c.GlobalActive);
+    visible('homeTrialNotice', c.GlobalTrial);
+    text('homeTrialHint', c.GlobalTrialReady ? 'Confirma que el escritorio funciona para conservar el nuevo controlador.' : 'Reinicia una vez para probar el nuevo controlador.');
+    visible('globalConfirmButton', c.GlobalTrialReady);
+    text('globalTrialHint', c.GlobalTrialReady ? 'Si el escritorio y tus aplicaciones funcionan, confirma este arranque.' : 'Reinicia una vez para probar el nuevo controlador. El anterior se conserva para recuperación.');
+    visible('globalGroup', !c.GlobalTrial && (c.Global || c.GlobalActive));
+    visible('globalActivateButton', c.Global && !c.GlobalActive);
+    visible('globalRestoreButton', c.GlobalActive && !c.GlobalTrial);
+    visible('integrationGroup', c.Native || c.Linglong);
+    visible('integrationEnable', c.Native && !c.Monitoring);
+    visible('integrationDisable', c.Native && c.Monitoring);
+    visible('syncRuntimes', c.Native && c.Runtimes);
+    visible('linglongRepair', c.Linglong);
+    visible('linglongRemove', c.Linglong);
+    visible('integrationStatus', c.Native);
+}
 function update(r) {
     report = r; busy = r.Busy;
     text('globalGraphicsStatus', (r.Packages || {})['Integración gráfica global'] || 'Sin activación global');
     text('integrationStatus',r.IntegrationStatus||'Sin informe de vigilancia.');
+    updateAssistance(r.Assistance || {});
     if (operationAction && r.LastAction === operationAction) {
         text('status', r.Error ? friendlyError(r.Error) : r.Status);
         $('progress').classList.toggle('busy', busy);
@@ -129,6 +151,7 @@ dlg.oncancel = e => { e.preventDefault(); answer(false); };
 document.querySelectorAll('[data-page]').forEach(b=>b.onclick=()=>page(b.dataset.page));
 document.querySelectorAll('[data-settings]').forEach(b=>b.onclick=()=>settingsTab(b.dataset.settings));
 $('cpuJump').onclick=()=>openSystem($('cpuCard'));
+$('reviewTrial').onclick=()=>{page('settings');settingsTab('assistance');$('globalTrialCard').scrollIntoView({block:'nearest'});};
 settingsTab('system');
 function navLabels() { document.querySelectorAll('nav button .nav-label').forEach(label=>{label.parentElement.title=label.textContent;label.parentElement.setAttribute('aria-label',label.textContent);}); }
 document.querySelectorAll('[data-action]').forEach(b=>b.onclick=()=>action(b.dataset.action));
diff --git a/internal/presentation/assets/manager/index.html b/internal/presentation/assets/manager/index.html
index b259db4..9280514 100644
--- a/internal/presentation/assets/manager/index.html
+++ b/internal/presentation/assets/manager/index.html
@@ -5,7 +5,7 @@
 <div class="layout"><nav aria-label="Navegación principal">
 <button data-page="home" class="active"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 10 12 3l9 7v11h-6v-7H9v7H3z"/></svg><span class="nav-label">Inicio</span></button><button data-page="profiles"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="2"/><path d="M5 17q4-6 8 0m2-8h3m-3 4h3"/></svg><span class="nav-label">Perfiles</span></button><button data-page="graphics"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="3"/><path d="m4 17 6-7 4 4 3-3 4 5"/><circle cx="16" cy="7" r="1"/></svg><span class="nav-label">Gráficos</span></button><button data-page="display"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="2" y="3" width="20" height="14" rx="2"/><path d="M12 17v4m-5 0h10"/></svg><span class="nav-label">Pantalla</span></button><button data-page="tests"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 18a9 9 0 0 1 18 0M12 15l5-6"/><circle cx="12" cy="15" r="1"/></svg><span class="nav-label">Rendimiento</span></button><button data-page="video"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="4" width="18" height="16" rx="3"/><path d="m10 8 6 4-6 4z"/></svg><span class="nav-label">Vídeo</span></button><div class="nav-spacer"></div><button data-page="notifications"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9m-9 12a3 3 0 0 0 6 0"/></svg><span class="nav-label">Notificaciones</span><span id="notifyCount" class="notify-count hidden"></span></button><button data-page="settings"><svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 3h6l.7 3 2.8 1.6 3-.9 1.5 2.6-2.3 2.2v3.1l2.3 2.2-1.5 2.6-3-.9-2.8 1.6-.7 3H9l-.7-3-2.8-1.6-3 .9L1 16.8l2.3-2.2v-3.1L1 9.3l1.5-2.6 3 .9L8.3 6z" transform="translate(1 0) scale(.92)"/><circle cx="12" cy="12" r="3"/></svg><span class="nav-label">Configuración</span></button></nav>
 <main>
-<section id="home" class="page"><div class="page-heading"><h1>Inicio</h1><button data-action="check-updates" class="text-button update-link">Comprobar actualizaciones <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 8a8 8 0 0 0-14-3L3 8m0-5v5h5m-4 8a8 8 0 0 0 14 3l3-3m0 5v-5h-5"/></svg></button></div><div class="hero welcome"><div><small>Bienvenido/a a</small><h2>Graphics <span>Software</span></h2><p>Edición comunitaria no oficial · __VERSION__</p></div><div><strong id="checkState">Analizando…</strong><p id="checkTime"></p></div></div><details class="card"><summary>Opciones de actualización</summary><div class="pref-row"><div><b>Actualizaciones de software</b><small>Mostrar avisos cuando se detecten nuevas versiones.</small></div><select id="updateMode"><option value="notification">Notificación</option><option value="manual">Manual</option></select></div><div class="pref-row"><div><b>Modo de instalación</b><small>El instalador solicita confirmación antes de modificar controladores.</small></div><span>Personalizado</span></div><div class="pref-row"><div><b>Fuentes de actualización</b><small>Se utilizan los repositorios configurados. No existe certificación WHQL para Linux.</small></div><button data-action="open-installer" class="text-button">Abrir instalador</button></div></details><h2 class="section-title">Sistema</h2><div id="gpus" class="muted">Analizando…</div><button class="card device-row" id="cpuJump"><span class="device-symbol" aria-hidden="true">CPU</span><span id="cpuHome"></span><span aria-hidden="true">›</span></button><details class="card"><summary>Versiones de controladores</summary><div id="cards"></div></details><div class="card hidden" id="compatCard"><h2>Compatibilidad</h2><div id="warnings"></div></div></section>
+<section id="home" class="page"><div class="page-heading"><h1>Inicio</h1><button data-action="check-updates" class="text-button update-link">Comprobar actualizaciones <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 8a8 8 0 0 0-14-3L3 8m0-5v5h5m-4 8a8 8 0 0 0 14 3l3-3m0 5v-5h-5"/></svg></button></div><div class="hero welcome"><div><small>Bienvenido/a a</small><h2>Graphics <span>Software</span></h2><p>Edición comunitaria no oficial · __VERSION__</p></div><div><strong id="checkState">Analizando…</strong><p id="checkTime"></p></div></div><div id="homeTrialNotice" class="card hidden"><h2>Arranque de prueba</h2><p id="homeTrialHint"></p><button id="reviewTrial" class="primary">Revisar arranque de prueba</button></div><details class="card"><summary>Opciones de actualización</summary><div class="pref-row"><div><b>Actualizaciones de software</b><small>Mostrar avisos cuando se detecten nuevas versiones.</small></div><select id="updateMode"><option value="notification">Notificación</option><option value="manual">Manual</option></select></div><div class="pref-row"><div><b>Modo de instalación</b><small>El instalador solicita confirmación antes de modificar controladores.</small></div><span>Personalizado</span></div><div class="pref-row"><div><b>Fuentes de actualización</b><small>Se utilizan los repositorios configurados. No existe certificación WHQL para Linux.</small></div><button data-action="open-installer" class="text-button">Abrir instalador</button></div></details><h2 class="section-title">Sistema</h2><div id="gpus" class="muted">Analizando…</div><button class="card device-row" id="cpuJump"><span class="device-symbol" aria-hidden="true">CPU</span><span id="cpuHome"></span><span aria-hidden="true">›</span></button><details class="card"><summary>Versiones de controladores</summary><div id="cards"></div></details><div class="card hidden" id="compatCard"><h2>Compatibilidad</h2><div id="warnings"></div></div></section>
 <section id="profiles" class="page hidden"><div class="page-heading"><h1>Perfiles</h1><div class="heading-spacer"></div><button id="findApps" class="text-button">Buscar juegos/aplicaciones</button></div><div class="row"><button id="addProfile" class="primary">Agregar perfil +</button><input id="profileSearch" placeholder="Encontrar un perfil" aria-label="Encontrar un perfil"></div><div class="row profile-toolbar"><label>Mostrar: <select id="profileFilter"><option value="all">Todos los perfiles</option><option value="graphics">Gráficos</option><option value="media">Vídeo</option><option value="system">Sistema</option></select></label><label>Ordenar: <select id="profileOrder"><option value="az">Alfabéticamente</option><option value="za">Alfabéticamente inverso</option></select></label><div class="heading-spacer"></div><button id="profilesGrid" aria-label="Cuadrícula">▦</button><button id="profilesList" aria-label="Lista">☰</button></div><div id="profileCards" class="profile-grid"></div><div class="card hidden" id="profileEditor"><h2>Configuración por aplicación</h2><p>Los perfiles son opcionales. Los controladores nativos están disponibles independientemente de este panel.</p><label>Nombre<input id="profileName" maxlength="80"></label><label>Perfil<select id="profile"><option value="system">Sistema</option><option value="graphics">Gráficos Mesa</option><option value="media">Vídeo local</option></select></label><label>GPU<select id="gpu"><option value="auto">Automática</option></select></label><label>Ruta del programa<input type="text" id="app" placeholder="/ruta/al/ejecutable" maxlength="1024"></label><div class="row"><button id="saveProfile" class="primary">Guardar perfil</button><button data-action="launch">Abrir aplicación</button><button id="deleteProfile" class="hidden">Eliminar perfil</button><button id="closeProfile">Cerrar</button></div><p id="profileError" role="status"></p></div></section>
 <section id="graphics" class="page hidden"><div class="page-heading"><h1>Gráficos</h1><div class="heading-spacer"></div><button id="resetGraphics" class="text-button">Restablecer configuración ↶</button></div><details open class="feature-group"><summary>Entrega de fotogramas</summary><div class="card feature-row"><svg viewBox="0 0 24 24" class="feature-icon"><rect x="3" y="3" width="18" height="18" rx="3"/><path d="M12 6v12m-4-4 4 4 4-4"/></svg><div><b>Sincronización de fotograma</b><small>Selecciona el método de sincronización vertical. En Linux depende del programa y del compositor.</small></div><select id="frameSync" disabled aria-label="Sincronización de fotograma"><option>Elección de aplicación</option><option>VSync activado</option><option>Smooth Sync</option><option>Smart VSync</option></select></div><p class="muted">El control global no está disponible en esta versión. No se modifican los ajustes del compositor.</p></details></section>
 <section id="display" class="page hidden"><div class="page-heading"><h1>Pantalla</h1><div class="heading-spacer"></div><button data-action="open-display" class="text-button">Configuración del sistema operativo ↗</button></div><div id="displayChoices" class="row"></div><div class="card feature-row"><svg viewBox="0 0 24 24" class="feature-icon"><path d="M3 5l18 14V5L3 19z"/></svg><div><b>Rango de cuantificación</b><small>Niveles de blanco y negro del contenido en pantalla.</small></div><span class="muted">Gestionado por el sistema</span></div><div class="card feature-row"><svg viewBox="0 0 24 24" class="feature-icon"><circle cx="12" cy="12" r="9"/><path d="M4 9h16M3 12h18M4 15h16"/></svg><div><b>Profundidad de color</b><small>Gama de colores de la pantalla.</small></div><span class="muted">No verificado</span></div><div class="card feature-row"><svg viewBox="0 0 24 24" class="feature-icon"><rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/></svg><div><b>Formato de color</b><small>Formato de envío de colores.</small></div><span class="muted">No verificado</span></div><details id="displayPower" class="feature-group hidden"><summary>Ahorro de energía</summary><div class="card pref-row"><span>Tecnología de ahorro de energía de pantalla</span><button data-action="open-power" class="text-button">Configuración de energía del SO ↗</button></div></details><details open class="feature-group"><summary>Información</summary><div class="card"><h2>Información de pantalla</h2><div id="displayInfo"></div></div></details></section>
@@ -13,7 +13,16 @@
 <section id="video" class="page hidden"><div class="page-heading"><h1>Vídeo</h1><div class="heading-spacer"></div><button id="resetVideo" class="text-button">Restablecer configuración ↶</button></div><div class="card info-banner"><b>Vista previa en tiempo real</b><small>La muestra permite visualizar el efecto de los perfiles. No cambia la reproducción de otras aplicaciones.</small></div><details open class="feature-group"><summary>General</summary><div class="card feature-row"><svg viewBox="0 0 24 24" class="feature-icon"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="m10 8 6 4-6 4z"/></svg><div><b>Perfil de vídeo</b><small>Previsualización local.</small></div><select id="videoPreviewMode" aria-label="Perfil de vídeo"><option value="1">Predeterminado</option><option value="1.2">Aclarar</option><option value="0.75">Oscurecer</option><option value="custom">Personalizado</option></select></div><div id="videoCustom" class="card hidden"><label>Brillo de la muestra <input type="range" id="videoBrightness" min="50" max="150" value="100"></label></div><div class="card"><svg id="videoPreview" viewBox="0 0 600 180" role="img" aria-label="Muestra ilustrada de color y luminosidad"><defs><linearGradient id="previewSky" x2="0" y2="1"><stop stop-color="#1457b7"/><stop offset="1" stop-color="#eab277"/></linearGradient></defs><rect width="600" height="180" fill="url(#previewSky)"/><circle cx="465" cy="65" r="30" fill="#ffe1a0"/><path d="M0 150 135 65 210 130 310 45 465 165 600 90V180H0Z" fill="#263956"/><path d="M0 170 195 118 360 170 520 120 600 160V180H0Z" fill="#173e42"/></svg></div></details></section>
 
 
-<section id="settings" class="page hidden"><div class="page-heading settings-heading"><h1>Configuración</h1><div class="settings-tabs"><button data-settings="system">Sistema</button><button data-settings="preferences">Preferencias</button><button data-settings="assistance">Asistencia</button><button data-settings="about">Acerca de</button></div></div><div id="settings-system" class="system-grid"><div><h2 class="section-title">Gráficos</h2><div id="systemGPU"></div></div><div><h2 class="section-title">Procesador</h2><div class="card device-card" id="cpuCard"><div class="device-heading"><div><span class="kicker">CPU</span><h2 id="cpuModel">Procesador</h2><small id="cpuSummary"></small></div><span class="device-symbol cpu-symbol" aria-hidden="true">CPU</span></div><details><summary>Información detallada</summary><div id="systemCPU"></div></details></div><div class="hidden" id="batteryCard"><h2 class="section-title">Batería y energía</h2><div class="card"><div id="batteries"></div><button class="text-button" data-action="open-power">Configuración de energía del SO ↗</button></div></div></div></div><div id="settings-preferences" class="hidden"><h2 class="section-title">General</h2><div class="card pref-row"><div><b>Idioma de la aplicación</b><small>Cambiar el idioma predeterminado de la aplicación.</small></div>__LANGUAGE_SELECTOR__</div><p id="translationNote" lang="en" class="hidden">Translation preview: some text, terms and technical details remain in English or Spanish.</p><div class="card pref-row"><div><b>Menú de bandeja del sistema</b><small>Mostrar u ocultar el icono de la bandeja mientras la aplicación está abierta (X11 compatible).</small></div><label class="switch"><input id="tray" type="checkbox" aria-label="Menú de bandeja del sistema"><span></span></label></div><div class="card pref-row"><div><b>Tema de color</b><small>Seleccionar el tema de color de Graphics Software.</small></div><select id="theme"><option value="auto">Automático</option><option value="light">Claro</option><option value="dark">Oscuro</option></select></div><div class="card pref-row"><div><b>Escala del texto</b><small>Cambiar el tamaño de fuente en el escritorio.</small></div><button class="text-button" data-action="open-font">Cambiar configuración del SO ↗</button></div><h2 class="section-title">Navegación</h2><details class="card pref-details"><summary>Personalización de menú<small>Personaliza lo que ves en el menú principal.</small></summary><div id="menuPrefs"></div></details><h2 class="section-title">Notificaciones</h2><div class="card"><div class="pref-row"><div><b>Mostrar notificaciones</b><small>Personaliza los avisos de Graphics Software.</small></div><label class="switch"><input type="checkbox" id="notificationsEnabled" aria-label="Mostrar notificaciones"><span></span></label></div></div><h2 class="section-title">Restablecer</h2><div class="card pref-row"><div><b>Restablecer todos los ajustes</b><small>Restablece las preferencias de la aplicación a sus valores predeterminados.</small></div><button id="resetPrefs" class="primary">Restablecer configuración</button></div><h2 class="section-title">Análisis</h2><div class="card pref-row"><div><b>Telemetría</b><small>Desactivada. No se recopilan ni envían datos automáticamente.</small></div><label class="switch"><input type="checkbox" disabled aria-label="Telemetría no disponible"><span></span></label></div><p id="settingsError" role="status" class="hidden"></p></div><div id="settings-assistance" class="hidden"><h2 class="section-title">Asistencia</h2><div class="card"><h2>Diagnóstico</h2><div class="diagnostic-grid"><button class="card diagnostic-test" data-action="scan"><svg viewBox="0 0 24 24"><circle cx="11" cy="11" r="7"/><path d="m16 16 5 5"/></svg>Analizar equipo</button><button class="card diagnostic-test" data-action="graphics"><svg viewBox="0 0 24 24"><path d="M3 4h18v16H3zM6 16l5-6 4 4 3-3"/></svg>Gráficos 3D</button><button class="card diagnostic-test" data-action="compute"><svg viewBox="0 0 24 24"><rect x="5" y="5" width="14" height="14" rx="2"/><path d="M9 1v4m6-4v4M9 19v4m6-4v4M1 9h4m-4 6h4m14-6h4m-4 6h4"/></svg>Comprobar Level Zero y OpenCL</button><button class="card diagnostic-test" data-action="media"><svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="m10 8 6 4-6 4z"/></svg>Comprobar VA-API</button><button class="card diagnostic-test" data-action="video"><svg viewBox="0 0 24 24"><path d="M3 5h18v14H3zM7 8v8m10-8v8m-7-5 5 2-5 2z"/></svg>Prueba de vídeo real</button></div><button data-action="open-installer" class="text-button">Abrir instalador</button><p>No se envían diagnósticos automáticamente.</p></div><div class="card"><h2>Recuperación</h2><div class="row"><button data-action="restore-native">Restaurar versión anterior</button><button data-action="clean-native-backups">Limpiar copias anteriores</button><button data-action="restore-media">Restaurar copia multimedia local</button></div><h2>Mediciones y compatibilidad</h2><p>Las mediciones ampliadas permiten leer la VRAM global en dispositivos Xe. Se realizan localmente y no se envían datos.</p><div class="row"><button data-action="telemetry-enable">Habilitar mediciones ampliadas</button><button data-action="telemetry-disable">Desactivar mediciones ampliadas</button><button data-action="compatibility">Comprobar entornos de aplicaciones</button></div><h2>Integración gráfica nativa (piloto)</h2><p>Activa Mesa y Vulkan Loader para los procesos nativos de 64 bits. Conserva los paquetes originales. Requiere una autorización administrativa independiente y una confirmación después de reiniciar.</p><p id="globalGraphicsStatus" role="status"></p><div class="row"><button data-action="global-graphics">Activar Mesa y Vulkan globales</button><button data-action="global-confirm">Confirmar arranque de prueba</button><button data-action="global-restore">Restaurar gráficos nativos</button></div><h2>Integración de aplicaciones</h2><p>Conserva los controladores nativos y revisa los entornos de aplicaciones actuales y futuros. No bloquea actualizaciones del sistema.</p><p id="integrationStatus" role="status"></p><div class="row"><button data-action="integration-enable">Activar conservación automática</button><button data-action="integration-disable">Desactivar vigilancia</button><button data-action="sync-runtimes">Actualizar extensiones gráficas</button><button data-action="linglong-compute">Comprobar y reparar oneAPI en Linglong</button><button data-action="linglong-compute-remove">Retirar puente oneAPI</button></div></div></div><div id="settings-about" class="hidden"><h2 class="section-title">Información legal</h2><div class="card pref-row"><div><b>Contrato de licencia de software</b><small>Consultar la licencia y las condiciones de uso de Graphics Software.</small></div><button class="text-button" data-legal="project">Ver licencia</button></div><details class="card pref-details"><summary>Licencias de software de terceros<small>Consultar los avisos y las licencias originales de los componentes utilizados.</small></summary><div class="pref-row"><span>Controladores y componentes gráficos</span><button class="text-button" data-legal="drivers">Ver licencia</button></div><div class="pref-row"><span>Bibliotecas de terceros</span><button class="text-button" data-legal="third-party">Ver licencia</button></div></details><p>Linux Graphics Assistant · __VERSION__ · Edición comunitaria no oficial.</p></div></section><section id="notifications" class="page hidden"><div class="page-heading"><h1 id="notificationTitle">Notificaciones</h1><button id="clearNotices" class="text-button">Borrar notificaciones</button></div><div class="row"><label>Ordenar: <select id="notificationOrder"><option value="recent">Más reciente</option><option value="old">Más antigua</option></select></label></div><div id="notificationsList"></div></section><section id="operation" class="card hidden" aria-live="polite"><div class="diagnostic-result"><span id="resultIcon" class="result-icon" aria-hidden="true"></span><div><strong id="status"></strong><small id="resultCaption"></small></div></div><button id="dismissResult" class="text-button hidden">Cerrar resultado</button><div id="progress" class="progress"></div><details><summary>Detalles de la operación</summary><pre id="log"></pre></details></section>
+<section id="settings" class="page hidden"><div class="page-heading settings-heading"><h1>Configuración</h1><div class="settings-tabs"><button data-settings="system">Sistema</button><button data-settings="preferences">Preferencias</button><button data-settings="assistance">Asistencia</button><button data-settings="about">Acerca de</button></div></div><div id="settings-system" class="system-grid"><div><h2 class="section-title">Gráficos</h2><div id="systemGPU"></div></div><div><h2 class="section-title">Procesador</h2><div class="card device-card" id="cpuCard"><div class="device-heading"><div><span class="kicker">CPU</span><h2 id="cpuModel">Procesador</h2><small id="cpuSummary"></small></div><span class="device-symbol cpu-symbol" aria-hidden="true">CPU</span></div><details><summary>Información detallada</summary><div id="systemCPU"></div></details></div><div class="hidden" id="batteryCard"><h2 class="section-title">Batería y energía</h2><div class="card"><div id="batteries"></div><button class="text-button" data-action="open-power">Configuración de energía del SO ↗</button></div></div></div></div><div id="settings-preferences" class="hidden"><h2 class="section-title">General</h2><div class="card pref-row"><div><b>Idioma de la aplicación</b><small>Cambiar el idioma predeterminado de la aplicación.</small></div>__LANGUAGE_SELECTOR__</div><p id="translationNote" lang="en" class="hidden">Translation preview: some text, terms and technical details remain in English or Spanish.</p><div class="card pref-row"><div><b>Menú de bandeja del sistema</b><small>Mostrar u ocultar el icono de la bandeja mientras la aplicación está abierta (X11 compatible).</small></div><label class="switch"><input id="tray" type="checkbox" aria-label="Menú de bandeja del sistema"><span></span></label></div><div class="card pref-row"><div><b>Tema de color</b><small>Seleccionar el tema de color de Graphics Software.</small></div><select id="theme"><option value="auto">Automático</option><option value="light">Claro</option><option value="dark">Oscuro</option></select></div><div class="card pref-row"><div><b>Escala del texto</b><small>Cambiar el tamaño de fuente en el escritorio.</small></div><button class="text-button" data-action="open-font">Cambiar configuración del SO ↗</button></div><h2 class="section-title">Navegación</h2><details class="card pref-details"><summary>Personalización de menú<small>Personaliza lo que ves en el menú principal.</small></summary><div id="menuPrefs"></div></details><h2 class="section-title">Notificaciones</h2><div class="card"><div class="pref-row"><div><b>Mostrar notificaciones</b><small>Personaliza los avisos de Graphics Software.</small></div><label class="switch"><input type="checkbox" id="notificationsEnabled" aria-label="Mostrar notificaciones"><span></span></label></div></div><h2 class="section-title">Restablecer</h2><div class="card pref-row"><div><b>Restablecer todos los ajustes</b><small>Restablece las preferencias de la aplicación a sus valores predeterminados.</small></div><button id="resetPrefs" class="primary">Restablecer configuración</button></div><h2 class="section-title">Análisis</h2><div class="card pref-row"><div><b>Telemetría</b><small>Desactivada. No se recopilan ni envían datos automáticamente.</small></div><label class="switch"><input type="checkbox" disabled aria-label="Telemetría no disponible"><span></span></label></div><p id="settingsError" role="status" class="hidden"></p></div><div id="settings-assistance" class="hidden"><h2 class="section-title">Asistencia</h2>
+<div class="card assistance-card"><h2>Estado y actualizaciones</h2><p>Comprueba tu equipo o actualiza los controladores. El instalador se encarga de la integración compatible.</p><p id="globalGraphicsStatus" role="status"></p><div class="row assistance-actions"><button class="primary" data-action="scan">Analizar equipo</button><button data-action="open-installer">Abrir instalador</button></div></div>
+<div id="globalTrialCard" class="card assistance-card hidden"><h2>Arranque de prueba</h2><p id="globalTrialHint" role="status"></p><div class="row assistance-actions"><button id="globalConfirmButton" class="primary hidden" data-action="global-confirm">Confirmar arranque de prueba</button><button data-action="global-restore">Restaurar gráficos nativos</button></div></div>
+<details class="card assistance-card pref-details" id="advancedAssistance"><summary>Opciones avanzadas<small>Diagnóstico, recuperación y ajustes opcionales.</small></summary><div class="assistance-groups">
+<section><h3>Diagnóstico</h3><div class="row assistance-actions"><button data-action="graphics">Gráficos 3D</button><button data-action="compute">Comprobar Level Zero y OpenCL</button><button data-action="media">Comprobar VA-API</button><button data-action="video">Prueba de vídeo real</button><button data-action="compatibility">Comprobar entornos de aplicaciones</button></div><p>No se envían diagnósticos automáticamente.</p></section>
+<section id="nativeRecoveryGroup" class="hidden"><h3>Recuperación</h3><div class="row assistance-actions"><button data-action="restore-native">Restaurar versión anterior</button><button data-action="clean-native-backups">Limpiar copias anteriores</button><button data-action="restore-media">Restaurar copia multimedia local</button></div></section>
+<section id="metricsGroup" class="hidden"><h3>Mediciones ampliadas</h3><p>Consulta local de VRAM; no se envían datos.</p><div class="row assistance-actions"><button data-action="telemetry-enable">Habilitar mediciones ampliadas</button><button data-action="telemetry-disable">Desactivar mediciones ampliadas</button></div></section>
+<section id="globalGroup" class="hidden"><h3>Integración gráfica nativa</h3><p>Recuperación y activación manual para casos excepcionales.</p><div class="row assistance-actions"><button id="globalActivateButton" class="hidden" data-action="global-graphics">Activar Mesa y Vulkan globales</button><button id="globalRestoreButton" class="hidden" data-action="global-restore">Restaurar gráficos nativos</button></div></section>
+<section id="integrationGroup" class="hidden"><h3>Integración de aplicaciones</h3><p id="integrationStatus" role="status"></p><div class="row assistance-actions"><button id="integrationEnable" class="hidden" data-action="integration-enable">Activar conservación automática</button><button id="integrationDisable" class="hidden" data-action="integration-disable">Desactivar vigilancia</button><button id="syncRuntimes" class="hidden" data-action="sync-runtimes">Actualizar extensiones gráficas</button><button id="linglongRepair" class="hidden" data-action="linglong-compute">Comprobar y reparar oneAPI en Linglong</button><button id="linglongRemove" class="hidden" data-action="linglong-compute-remove">Retirar puente oneAPI</button></div></section>
+</div></details></div><div id="settings-about" class="hidden"><h2 class="section-title">Información legal</h2><div class="card pref-row"><div><b>Contrato de licencia de software</b><small>Consultar la licencia y las condiciones de uso de Graphics Software.</small></div><button class="text-button" data-legal="project">Ver licencia</button></div><details class="card pref-details"><summary>Licencias de software de terceros<small>Consultar los avisos y las licencias originales de los componentes utilizados.</small></summary><div class="pref-row"><span>Controladores y componentes gráficos</span><button class="text-button" data-legal="drivers">Ver licencia</button></div><div class="pref-row"><span>Bibliotecas de terceros</span><button class="text-button" data-legal="third-party">Ver licencia</button></div></details><p>Linux Graphics Assistant · __VERSION__ · Edición comunitaria no oficial.</p></div></section><section id="notifications" class="page hidden"><div class="page-heading"><h1 id="notificationTitle">Notificaciones</h1><button id="clearNotices" class="text-button">Borrar notificaciones</button></div><div class="row"><label>Ordenar: <select id="notificationOrder"><option value="recent">Más reciente</option><option value="old">Más antigua</option></select></label></div><div id="notificationsList"></div></section><section id="operation" class="card hidden" aria-live="polite"><div class="diagnostic-result"><span id="resultIcon" class="result-icon" aria-hidden="true"></span><div><strong id="status"></strong><small id="resultCaption"></small></div></div><button id="dismissResult" class="text-button hidden">Cerrar resultado</button><div id="progress" class="progress"></div><details><summary>Detalles de la operación</summary><pre id="log"></pre></details></section>
 </main></div>
 <dialog id="confirm"><h2>Confirmar operación</h2><pre id="prompt"></pre><div class="row end"><button id="no">Cancelar</button><button class="primary" id="yes">Continuar</button></div></dialog>
 <dialog id="legalDialog" class="legal-dialog"><h2 id="legalTitle">Licencia</h2><div id="legalContent" class="legal-copy" tabindex="0"></div><div class="legal-footer"><button id="closeLegal">Cerrar</button></div></dialog><dialog id="appDiscovery"><h2>Buscar juegos/aplicaciones</h2><input id="discoverySearch" placeholder="Encontrar una aplicación"><div id="discoveredApps" class="discovery-list"></div><div class="row end"><button id="closeDiscovery">Cerrar</button></div></dialog><dialog id="metricDialog"><h2>Seleccionar métricas</h2><div id="metricChoices"></div><div class="row end"><button id="closeMetric">Cerrar</button></div></dialog><script>__SCRIPT__</script></body></html>
diff --git a/internal/presentation/assets/manager/style.css b/internal/presentation/assets/manager/style.css
index 1a74b43..d330c61 100644
--- a/internal/presentation/assets/manager/style.css
+++ b/internal/presentation/assets/manager/style.css
@@ -351,3 +351,15 @@ nav button { transition:background .16s ease,color .16s ease; }
 .legal-copy,.license-entry pre{text-align:justify;text-align-last:start;white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.55}.legal-copy{padding-inline:clamp(20px,4vw,42px);margin-inline:auto;width:100%}.license-entry pre{font-family:inherit;max-width:100%;margin:14px 0}.license-entry h3,.license-entry p{text-align:start}.profile-toolbar{margin:12px 0 24px}.profile-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(140px,180px));gap:12px}.profile-grid.list{grid-template-columns:1fr}.profile-tile{min-height:220px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:12px;text-align:center;margin:0}.profile-grid.list .profile-tile{min-height:68px;flex-direction:row;justify-content:flex-start}.profile-symbol{display:grid;place-items:center;width:70px;height:70px;border-radius:12px;background:var(--input);color:var(--blue);font-size:26px;font-weight:600}.profile-grid.list .profile-symbol{width:42px;height:42px;font-size:16px}.profile-tile small{margin:0}.profile-grid+ .card{margin-top:20px}#profileSearch{flex:1;min-width:140px;max-width:440px}#profileError{color:var(--muted)}.feature-group{margin:28px 0}.feature-group>summary{font-size:17px;color:var(--muted);margin-bottom:14px}.feature-row{display:flex;align-items:center;gap:14px;min-height:78px}.feature-row>div{flex:1}.feature-row small,.info-banner small{display:block;color:var(--muted);margin-top:5px}.feature-row select{width:auto;max-width:42%}.feature-icon,.diagnostic-test svg{width:34px;height:34px;flex:none;fill:none;stroke:var(--blue);stroke-width:1.6;stroke-linecap:round;stroke-linejoin:round}.info-banner{border:1px solid var(--blue)}#videoPreview{width:100%;height:auto;display:block;transition:filter .25s}.diagnostic-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(132px,1fr));gap:12px;margin:18px 0}.diagnostic-test{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:12px;min-height:100px;margin:0}.diagnostic-result{display:flex;align-items:center;gap:16px;margin-bottom:12px}.diagnostic-result small{display:block;color:var(--muted);margin-top:6px}.result-icon{width:42px;height:42px;display:grid;place-items:center;border-radius:50%;font-size:25px;font-weight:600;border:2px solid var(--muted);flex:none}.result-icon.complete{border-color:#78c964;color:#78c964}.result-icon.failure{border-color:#e7a652;color:#e7a652}.result-icon.running{border-color:var(--line);border-top-color:var(--blue);animation:diagnostic-spin .9s linear infinite}@keyframes diagnostic-spin{to{transform:rotate(360deg)}}@media(prefers-reduced-motion:reduce){.result-icon.running{animation:none}#videoPreview{transition:none}}@media(max-width:650px){.feature-row{flex-wrap:wrap}.feature-row select{max-width:100%}.profile-grid{grid-template-columns:repeat(auto-fit,minmax(120px,1fr))}}
 .discovery-list{max-height:45vh;overflow:auto;display:grid;gap:6px;margin:12px 0}.discovery-entry{text-align:start;width:100%;margin:0}
 .license-paragraph{text-align:justify;text-align-last:start;white-space:normal;margin:0 0 16px;overflow-wrap:anywhere}.license-paragraph.structured{white-space:pre-wrap;text-align:start}.license-text{line-height:1.55}
+
+/* Assistance uses short, separated cards and progressive disclosure. */
+#settings-assistance .assistance-card{margin:0 0 20px;padding:22px;}
+#settings-assistance .assistance-card h2{margin:0 0 12px;}
+#settings-assistance .assistance-card p{margin:0 0 16px;line-height:1.5;}
+#settings-assistance .assistance-actions{display:flex;flex-wrap:wrap;gap:12px;margin:12px 0 0;align-items:center;}
+#settings-assistance .assistance-actions button{margin:0;min-height:40px;white-space:normal;text-align:start;}
+#settings-assistance .assistance-groups{display:grid;gap:24px;}
+#settings-assistance .assistance-groups section+section{border-top:1px solid var(--line);padding-top:20px;}
+#settings-assistance .assistance-groups h3{margin:0 0 12px;font-size:16px;}
+#settings-assistance .assistance-groups p{margin-top:12px;}
+#settings-assistance .hidden{display:none!important;}
diff --git a/internal/presentation/assets/shared/i18n.js b/internal/presentation/assets/shared/i18n.js
index a7d51d3..bfbde24 100644
--- a/internal/presentation/assets/shared/i18n.js
+++ b/internal/presentation/assets/shared/i18n.js
@@ -1,5 +1,17 @@
 'use strict';
 const translations = new Map([
+    ["Estado y actualizaciones", "Status and updates"],
+    ["Comprueba tu equipo o actualiza los controladores. El instalador se encarga de la integración compatible.", "Check your system or update drivers. The installer handles supported integration."],
+    ["Arranque de prueba", "Trial boot"],
+    ["Revisar arranque de prueba", "Review trial boot"],
+    ["Si el escritorio y tus aplicaciones funcionan, confirma este arranque.", "If your desktop and applications work, confirm this boot."],
+    ["Reinicia una vez para probar el nuevo controlador. El anterior se conserva para recuperación.", "Restart once to test the new driver. The previous driver is retained for recovery."],
+    ["Confirma que el escritorio funciona para conservar el nuevo controlador.", "Confirm that the desktop works to keep the new driver."],
+    ["Reinicia una vez para probar el nuevo controlador.", "Restart once to test the new driver."],
+    ["Opciones avanzadas", "Advanced options"],
+    ["Diagnóstico, recuperación y ajustes opcionales.", "Diagnostics, recovery and optional settings."],
+    ["Consulta local de VRAM; no se envían datos.", "Local VRAM measurement; no data is sent."],
+    ["Recuperación y activación manual para casos excepcionales.", "Recovery and manual activation for exceptional cases."],
     ["Agregar perfil +", "Add profile +"],
     ["Buscar juegos/aplicaciones", "Search games/applications"],
     ["Encontrar un perfil", "Find a profile"],
diff --git a/scripts/pipeline.sh b/scripts/pipeline.sh
index 4e752b8..25fc3b7 100755
--- a/scripts/pipeline.sh
+++ b/scripts/pipeline.sh
@@ -55,7 +55,7 @@ case "${1:-build}" in
         } > "$WORK/reports/source.sha256"
         (cd "$PROJECT" && sha256sum -c "$WORK/reports/source.sha256" >/dev/null)
         (cd "$WORK/dist" && sha256sum -c SHA256SUMS)
-        # Serialize publishing; retain the latest successful build and one prior version.
+        # Serialize publishing; preserve every previously published package.
         exec 9>"$DIST/.publish.lock"
         flock -x 9
         for artifact in "$WORK/dist/"*.deb "$WORK/dist/BUILD-TOOLCHAIN.txt"; do
diff --git a/scripts/retain-dist.sh b/scripts/retain-dist.sh
index 2ac7f91..cc16106 100755
--- a/scripts/retain-dist.sh
+++ b/scripts/retain-dist.sh
@@ -12,25 +12,12 @@ valid(){
     [ "$(dpkg-deb -f "$1" Architecture 2>/dev/null)" = amd64 ] &&
     [ "$(dpkg-deb -f "$1" Version 2>/dev/null)" = "$v" ]
 }
-valid "$current" || { echo 'Paquete nuevo inválido; no se limpia dist.' >&2; exit 1; }
-previous= previous_version=
-for f in intel-graphics-assistant_*_amd64.deb; do
-    [ "$f" != "$current" ] && valid "$f" || continue
-    v=${f#intel-graphics-assistant_}; v=${v%_amd64.deb}
-    if dpkg --compare-versions "$v" gt "$version"; then
-        echo 'Compilación anterior a un paquete existente: se conserva dist sin podar.' >&2
-        exit 0
-    fi
-    if [ -z "$previous" ] || dpkg --compare-versions "$v" gt "$previous_version"; then
-        previous=$f; previous_version=$v
-    fi
-done
-# Prepare the manifest for both retained packages before deleting anything.
+valid "$current" || { echo 'Paquete nuevo inválido; dist se conserva.' >&2; exit 1; }
+# The published packages are user-owned deliverables, not build cache.
+# Recompute checksums for every verified project package, without removing anything.
 tmp=$(mktemp .SHA256SUMS.XXXXXXXX); trap 'rm -f -- "$tmp"' EXIT
-if [ -n "$previous" ]; then sha256sum "$current" "$previous" > "$tmp"; else sha256sum "$current" > "$tmp"; fi
 for f in intel-graphics-assistant_*_amd64.deb; do
-    [ "$f" != "$current" ] && [ "$f" != "$previous" ] && valid "$f" || continue
-    rm -- "$f"
-    printf 'Paquete obsoleto retirado: %s\n' "$f"
+    valid "$f" || continue
+    sha256sum "$f" >> "$tmp"
 done
 chmod 0644 "$tmp"; mv -f -- "$tmp" SHA256SUMS
diff --git a/scripts/test-retention.sh b/scripts/test-retention.sh
index 8b73890..8a45eb0 100755
--- a/scripts/test-retention.sh
+++ b/scripts/test-retention.sh
@@ -12,4 +12,8 @@ printf 'unknown\n' > "$work/dist/unknown.deb"
 printf 'invalid\n' > "$work/dist/intel-graphics-assistant_0.5.0~alpha.8_amd64.deb"
 ln -s unknown.deb "$work/dist/intel-graphics-assistant_0.5.0~alpha.7_amd64.deb"
 "$helper" "$work/dist" 'intel-graphics-assistant_0.5.0~alpha.28_amd64.deb'
-(cd "$work/dist"; sha256sum -c SHA256SUMS; test -f unknown.deb; test -f 'intel-graphics-assistant_0.5.0~alpha.8_amd64.deb'; test -L 'intel-graphics-assistant_0.5.0~alpha.7_amd64.deb'; test ! -e 'intel-graphics-assistant_0.5.0~alpha.25_amd64.deb'; test ! -e 'intel-graphics-assistant_0.5.0~alpha.9_amd64.deb'; test -f 'intel-graphics-assistant_0.5.0~alpha.26_amd64.deb')
+(cd "$work/dist"; sha256sum -c SHA256SUMS; test -f unknown.deb; test -f 'intel-graphics-assistant_0.5.0~alpha.8_amd64.deb'; test -L 'intel-graphics-assistant_0.5.0~alpha.7_amd64.deb'; test -f 'intel-graphics-assistant_0.5.0~alpha.25_amd64.deb'; test -f 'intel-graphics-assistant_0.5.0~alpha.9_amd64.deb'; test -f 'intel-graphics-assistant_0.5.0~alpha.26_amd64.deb')
+
+# Check preservation when publishing an older package too.
+"$helper" "$work/dist" 'intel-graphics-assistant_0.5.0~alpha.9_amd64.deb'
+(cd "$work/dist"; sha256sum -c SHA256SUMS; test "$(wc -l < SHA256SUMS)" -eq 4)
GRAPHICS_ALPHA_29
case "$(cat VERSION)" in
    0.5.0-alpha.29)
        git apply --reverse --check "$patch" || { echo 'Alpha.29 con cambios distintos; no se modifica.' >&2; exit 1; }
        echo 'Alpha.29 ya aplicada. No se modifica ningún paquete.'; exit 0;;
    0.5.0-alpha.28) ;;
    *) echo 'Se requiere la base alpha.28. No se modifica el proyecto.' >&2; exit 1;;
esac
git apply --check "$patch"
git apply "$patch"
./scripts/test-retention.sh
printf '%s\n' 'Alpha.29 aplicada. Todos los DEB se conservan. Asistencia contextual e integración inicial automática.' 'Compila con docker compose up --build.'
