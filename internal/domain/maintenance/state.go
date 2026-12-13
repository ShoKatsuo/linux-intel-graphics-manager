package maintenance

import "errors"

var ErrRequired = errors.New("Deepin requiere mantenimiento antes de completar esta instalación")

// BlocksInstall covers only a confirmed pending reboot or an uncertain restoration.
// A protected /usr alone does not prevent the Deepin-adapted APT from working.
func BlocksInstall(phase string) bool {
	switch phase {
	case "restart-open", "restart-close", "close-unverified", "unknown":
		return true
	default:
		return false
	}
}

// Phase distinguishes a requested change from the currently mounted filesystem.
func Phase(readOnly bool, requested, requestBoot, currentBoot string) string {
	switch requested {
	case "opening":
		if !readOnly {
			return "ready"
		}
		return "open-unverified"
	case "open":
		if !readOnly {
			return "ready"
		}
		if requestBoot != currentBoot {
			return "open-unverified"
		}
		return "restart-open"
	case "closing":
		if readOnly && requestBoot != currentBoot {
			return "restored"
		}
		return "close-unverified"
	case "close":
		if readOnly && requestBoot != currentBoot {
			return "restored"
		}
		if requestBoot != currentBoot {
			return "close-unverified"
		}
		return "restart-close"
	default:
		if readOnly {
			return "protected"
		}
		return "writable"
	}
}
