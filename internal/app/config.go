package app

import (
	"graphicsmanager.local/community/internal/catalog"
	"graphicsmanager.local/community/internal/release"
	"os"
	"path/filepath"
	"strings"
)

var product = "installer"
var managerPayload []byte
var version = release.Version
var mediaDeps = strings.Fields("build-essential cmake ninja-build meson pkg-config libdrm-dev libx11-dev libxext-dev libxfixes-dev libx11-xcb-dev libxcb1-dev libxcb-dri3-dev libwayland-dev libgl-dev")
var home, _ = os.UserHomeDir()

// Preserve the existing state directory and backups across upgrades.
var state = filepath.Join(home, ".local/share/intel-graphics-manager-v2")
var media = filepath.Join(home, ".local/opt/intel-media-driver", catalog.MediaVersion)
var compute = filepath.Join(home, ".local/opt/intel-compute-runtime", catalog.ComputeVersion)
var testMode = false
