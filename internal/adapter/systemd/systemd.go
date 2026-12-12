// Package systemd manages the user unit that starts the daemon at login.
package systemd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const unitName = "kissth.service"

// Flags are passed to `kissth daemon` in the unit. Each one is a separate
// argument and must not contain spaces.
func unit(exe string, flags []string) string {
	return fmt.Sprintf(`[Unit]
Description=kissth: wallpaper driven colour schemes for Caelestia

[Service]
ExecStart=%s daemon %s
Restart=on-failure
RestartSec=2

[Install]
WantedBy=default.target
`, exe, strings.Join(flags, " "))
}

func unitPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "systemd", "user", unitName), nil
}

// Enable installs the unit and starts it now and at every login.
func Enable(exe string, flags []string) error {
	p, err := unitPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(unit(exe, flags)), 0o644); err != nil {
		return err
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	return systemctl("enable", "--now", unitName)
}

// Disable stops the daemon and removes the unit.
func Disable() error {
	p, err := unitPath()
	if err != nil {
		return err
	}
	// The unit may be absent or already stopped; removing it is what matters.
	_ = systemctl("disable", "--now", unitName)
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return systemctl("daemon-reload")
}

func systemctl(args ...string) error {
	out, err := exec.Command("systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %w: %s", strings.Join(args, " "), err, out)
	}
	return nil
}
