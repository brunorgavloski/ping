package ping

import (
	"os/exec"
)

func Pingar(ip string) (string, error) {
	cmd := exec.Command("ping", ip)
	output, err := cmd.CombinedOutput()
	return string(output), err
}
