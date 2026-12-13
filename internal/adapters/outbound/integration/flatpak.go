package integration

import (
	"context"
	"fmt"
	"graphicsmanager.local/community/internal/domain/integration"
	"os"
	"os/exec"
	"strings"
)

const flatpak = "/usr/bin/flatpak"

// Update only already installed graphics extensions, using their existing origin and scope.
// Related extensions on new runtimes are handled by Flatpak's own transaction machinery.
func SyncFlatpak(ctx context.Context, system bool, log func(string)) error {
	if _, e := os.Stat(flatpak); os.IsNotExist(e) {
		return nil
	} else if e != nil {
		return e
	}
	scope := "--user"
	if system {
		scope = "--system"
	}
	run := func(args ...string) (string, error) {
		c := exec.CommandContext(ctx, flatpak, args...)
		if system {
			c.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C.UTF-8", "HOME=/root"}
			c.Dir = "/"
		}
		b, e := c.CombinedOutput()
		return string(b), e
	}
	output, e := run("list", scope, "--runtime", "--columns=ref")
	if e != nil {
		return fmt.Errorf("Flatpak inventory: %w: %s", e, output)
	}
	refs := integration.GraphicsRefs(output)
	if len(refs) == 0 {
		if log != nil {
			log("Flatpak " + scope + ": no installed graphics extensions to update; new related extensions are managed by Flatpak.")
		}
		return nil
	}
	for _, ref := range refs {
		if log != nil {
			log("Flatpak " + scope + ": " + ref)
		}
	}
	args := append([]string{"update", scope, "--noninteractive", "--no-related", "--no-deps", "--runtime"}, refs...)
	output, e = run(args...)
	if log != nil {
		log(strings.TrimSpace(output))
	}
	if e != nil {
		return fmt.Errorf("Flatpak graphics update: %w", e)
	}
	return nil
}
