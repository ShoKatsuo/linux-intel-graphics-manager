package diagnostics

import (
	"context"
	"errors"
	"strings"
)

// Runner is the outbound port. The test must enumerate a real GPU, not just load a library.
type Runner interface {
	Run(context.Context, string, []string) (string, error)
}

const Probe = `import bpy; p=bpy.context.preferences.addons['cycles'].preferences; p.compute_device_type='ONEAPI'; p.refresh_devices(); devices=[d for d in p.devices if d.type=='ONEAPI']; print('ONEAPI_DEVICES:', [(d.name,d.id) for d in devices],flush=True); assert devices, 'No compatible oneAPI GPU'; print('ONEAPI_PROBE_OK',flush=True)`

func CheckOneAPI(ctx context.Context, r Runner, path string) (string, error) {
	out, e := r.Run(ctx, path, []string{"--background", "--factory-startup", "--python-exit-code", "23", "--python-expr", Probe})
	if e != nil {
		return out, e
	}
	found := false
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "ONEAPI_PROBE_OK" {
			found = true
			break
		}
	}
	if !found {
		return out, errors.New("Cycles did not confirm a oneAPI device")
	}
	return out, nil
}
