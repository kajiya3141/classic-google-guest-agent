// Clean up the systemd-ordering file on the snap's removal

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
	conf := filepath.Join(dir, "01-guest-agent-snap-wait-ssh.conf")

	_ = os.Remove(conf)
	_ = os.Remove(dir)

	_ = exec.Command("systemctl", "daemon-reload").Run()
}
