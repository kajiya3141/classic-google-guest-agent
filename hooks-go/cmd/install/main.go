// Writes a systemd drop-in so the snap services start *after* ssh and network-online

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	inst := os.Getenv("SNAP_INSTANCE_NAME")
	if inst == "" {
		inst = "google-guest-agent" // hard-code the name just in case
	}
	unit := fmt.Sprintf("snap.%s.guest-agent.service", inst)

	dir := filepath.Join("/etc/systemd/system", unit+".d")
	if err := os.MkdirAll(dir, 0755); err != nil {
		// best effort
	}

	conf := filepath.Join(dir, "01-guest-agent-snap-wait-ssh.conf")
	content := `[Unit]
Wants=ssh.service network-online.target
After=ssh.service network-online.target
`
	_ = os.WriteFile(conf, []byte(content), 0644)

	// Have the daemon pick it up
	_ = exec.Command("systemctl", "daemon-reload").Run()
}
