package app

import (
	"graphicsmanager.local/community/internal/catalog"
	"graphicsmanager.local/community/internal/release"
	"os"
	"path/filepath"
)

var product = "installer"
var version = release.Version
var home, _ = os.UserHomeDir()

// Preserve the existing state directory and backups across upgrades.
var state = filepath.Join(home, ".local/share/intel-graphics-manager-v2")
var media = filepath.Join(home, ".local/opt/intel-media-driver", catalog.MediaVersion)
var compute = filepath.Join(home, ".local/opt/intel-compute-runtime", catalog.ComputeVersion)
var testMode = false
