package presentation

import (
	"os"
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	for _, role := range []string{"installer", "manager"} {
		t.Run(role, func(t *testing.T) {
			p := Page(role, "9.8.7-test.1")
			for _, s := range []string{"<style>", "<script>", "9.8.7-test.1"} {
				if !strings.Contains(p, s) {
					t.Fatal(s)
				}
			}
			if strings.Contains(p, "__STYLE__") || strings.Contains(p, "__SCRIPT__") {
				t.Fatal("unresolved template")
			}
		})
	}
	if Page("unknown", "1") == "" {
		return
	}
	t.Fatal("unknown role accepted")
}

func TestInstallerHasAutomaticReviewAndAlternatives(t *testing.T) {
	page := Page("installer", "test")
	for _, required := range []string{"id=\"tryHWE\"", "id=\"keepMesa\"", "id=\"removalList\"", "schedulePlan();", "grid-template-rows:auto minmax(0,1fr) auto", "Graphics Driver Installer</title>"} {
		if !strings.Contains(page, required) {
			t.Fatal("missing", required)
		}
	}
	if strings.Contains(page, "Pulsa Analizar selección") || strings.Contains(page, "No desinstala el escritorio ni Steam") {
		t.Fatal("outdated instructions")
	}
}

func TestLanguageSelection(t *testing.T) {
	for _, tc := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"LANG": "es_PE.UTF-8"}, "es"},
		{map[string]string{"LANG": "es_PE.UTF-8", "LC_ALL": "en_US.UTF-8"}, "en"},
		{map[string]string{"LANG": "fr_FR.UTF-8"}, "fr"},
		{map[string]string{"LANGUAGE": "pt_BR:es:en"}, "pt"},
		{map[string]string{"LANG": "quz_PE.UTF-8"}, "qu"},
		{map[string]string{"LANG": "zh_TW.UTF-8"}, "zh-Hant"},
		{map[string]string{"LANG": "xx_XX"}, "en"},
		{map[string]string{}, "en"},
	} {
		if got := SystemLanguage(func(key string) string { return tc.env[key] }); got != tc.want {
			t.Fatalf("%v: %s", tc.env, got)
		}
	}
}

func TestIndependentGraphicsSoftwareNavigation(t *testing.T) {
	page := Page("manager", "test")
	for _, item := range []string{"Graphics Software — Intel graphics</title>", "Edición comunitaria no oficial", `data-page="display"`, `data-page="profiles"`, `data-page="tests"`, `data-action="open-installer"`, `data-page="settings"`, `id="theme"`, `id="language"`} {
		if !strings.Contains(page, item) {
			t.Fatal("missing", item)
		}
	}
	if strings.Contains(page, "Intel Graphics Software</title>") {
		t.Fatal("official branding")
	}
}

func TestInstallerFinalActionsAndLanguagePreview(t *testing.T) {
	p := Page("installer", "test")
	for _, expected := range []string{`show('reboot', restartForPreviousMaintenance || restartForDrivers || (stage === 3 &&`, `stage === 3 ? 'Finalizar' : 'Cancelar'`, `id="retryAuth"`, `id="protectionStatus"`, `value="qu"`, `value="pt"`, `value="zh-Hans"`, `id="translationNote"`, `Planned translations`} {
		if !strings.Contains(p, expected) {
			t.Fatal("missing", expected)
		}
	}
}

func TestInstallerTermsAndAuthorizationGate(t *testing.T) {
	p := Page("installer", "test")
	for _, expected := range []string{"1. Naturaleza y alcance", "1. Nature and scope", "!report.AdminAuthorized", "id=\"termsES\"", "id=\"termsEN\""} {
		if !strings.Contains(p, expected) {
			t.Fatal(expected)
		}
	}
	if strings.Contains(p, "__TERMS_ES__") || strings.Contains(p, "__TERMS_EN__") {
		t.Fatal("unresolved terms")
	}
}
func TestManagerHasContextualActions(t *testing.T) {
	p := Page("manager", "test")
	for _, expected := range []string{`id="operation" class="card hidden"`, `data-page="video"`, `data-page="settings"`, `data-theme=light`, `value="qu"`, `fetch('preferences'`} {
		if !strings.Contains(p, expected) {
			t.Fatal(expected)
		}
	}
	if strings.Contains(p, `data-action="reboot"`) || strings.Contains(p, `id="quit"`) {
		t.Fatal("unconditional system actions")
	}
}

func TestPackagedTermsMatchDisplayedTerms(t *testing.T) {
	doc, err := os.ReadFile("../../docs/legal/terms-of-use.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"es", "en"} {
		data, err := assets.ReadFile("assets/installer/terms." + lang + ".txt")
		if err != nil || !strings.Contains(string(doc), strings.TrimSpace(string(data))) {
			t.Fatal(lang, err)
		}
	}
}

func TestInstallerIndependentRiskNotice(t *testing.T) {
	p := Page("installer", "test")
	for _, value := range []string{"Este NO es el instalador oficial de Intel", "This is NOT the official Intel installer", "12. Confirmación", "12. Confirmation", "no añade restricciones", "no recopila ni envía telemetría"} {
		if !strings.Contains(p, value) {
			t.Fatal("missing legal notice", value)
		}
	}
}

func TestManagerAdaptiveHardwareOverview(t *testing.T) {
	p := Page("manager", "test")
	for _, value := range []string{`class="nav-icon"`, `id="systemCPU"`, `id="batteryCard"`, `id="resetPrefs"`, `id="checkTime"`, `data-settings="preferences"`, `@media(max-width:1050px)`} {
		if !strings.Contains(p, value) {
			t.Fatal("missing", value)
		}
	}
}

func TestManagerReferenceSections(t *testing.T) {
	p := Page("manager", "test")
	for _, expected := range []string{`data-settings="about"`, `id="legalDialog"`, `data-legal="drivers"`, `data-legal="third-party"`, `id="closeLegal"`, `id="menuPrefs"`, `id="tray"`, `id="notificationsEnabled"`, `data-action="open-font"`, `id="metricGrid"`, `id="metricGPU"`, `id="resetMetrics"`, `id="settings-system" class="system-grid"`, `data-page="notifications"`, `fetch('licenses')`, `fetch('metrics'`, `id="resetPrefs"`} {
		if !strings.Contains(p, expected) {
			t.Fatal(expected)
		}
	}
	if strings.Contains(p, `data-page="about"`) || strings.Contains(p, "Endurance Gaming") {
		t.Fatal("unrelated navigation or license")
	}
	if strings.Index(p, `data-page="notifications"`) > strings.Index(p, `data-page="settings"`) {
		t.Fatal("navigation order")
	}
}

func TestSharedUpdateReport(t *testing.T) {
	for _, role := range []string{"installer", "manager"} {
		page := Page(role, "9.8.7-test.9")
		for _, want := range []string{"function renderDriverUpdates", "check-updates", "UpstreamCheckedAt", "Referencia validada", "9.8.7-test.9"} {
			if !strings.Contains(page, want) {
				t.Fatalf("%s: missing %s", role, want)
			}
		}
		if strings.Contains(page, "26.14.37833.4 · referencia local") || strings.Contains(page, "26.3.5 · referencia local") {
			t.Fatalf("%s: hardcoded presentation versions", role)
		}
	}
}

func TestManagerNativeHardwareAndDiagnostics(t *testing.T) {
	p := Page("manager", "test")
	for _, x := range []string{`id="profileCards"`, `id="profileSearch"`, `id="videoPreview"`, `id="displayChoices"`, `id="resultIcon"`, `data-action="compute"`, `VRAM disponible (estimación)`} {
		if !strings.Contains(p, x) {
			t.Fatal(x)
		}
	}
	if strings.Contains(p, `['Versión de API D3D',`) || strings.Contains(p, `['Versión del modelo de sombreador',`) {
		t.Fatal("Windows-only fields")
	}
	// Blender may appear as an optional diagnostic; never expose an app-specific launch or required oneAPI control.
	if strings.Contains(p, `data-action="oneapi"`) || strings.Contains(p, `data-action="blender"`) {
		t.Fatal("application-specific coupling")
	}
}

func TestInstallerResultStates(t *testing.T) {
	p := Page("installer", "test")
	for _, expected := range []string{`id="reviewFinish"`, `function resultState`, `Actualización pendiente`, `Requiere atención`, `function finishSummary`, `class="finish-table"`, `id="maintenanceNotice"`, `Reinicio necesario`} {
		if !strings.Contains(p, expected) {
			t.Fatal(expected)
		}
	}
}

func TestInstallerNoManualMaintenanceControls(t *testing.T) {
	p := Page("installer", "test")
	for _, id := range []string{`id="maintenanceOpen"`, `id="maintenanceClose"`} {
		if strings.Contains(p, id) {
			t.Fatal(id)
		}
	}
}

func TestCleanModeEnabled(t *testing.T) {
	p := Page("installer", "test")
	if strings.Contains(p, "$('clean').disabled=true") || !strings.Contains(p, `id="clean"`) {
		t.Fatal("clean mode not available")
	}
}

func TestManagerHealthAndRecoveryPresentation(t *testing.T) {
	p := Page("manager", "test")
	for _, want := range []string{`data-action="health-all"`, `id="healthOverview"`, `id="healthResults"`, `data-action="check-native-backup"`, `class="assist-icon"`, `function healthHeadline`, `Sin validación funcional`, `No es una copia completa del sistema.`, `Detalles técnicos`} {
		if !strings.Contains(p, want) {
			t.Fatal(want)
		}
	}
}

func TestApplicationFiltersAndMotionPreferences(t *testing.T) {
	p := Page("manager", "test")
	for _, want := range []string{`id="animations"`, `reduceMotion`, `data-reduced-motion`, `prefers-reduced-motion:reduce`, `app-results-toolbar`, `function renderAppResults`, `Entornos y procesos observados`} {
		if !strings.Contains(p, want) {
			t.Fatal(want)
		}
	}
}
