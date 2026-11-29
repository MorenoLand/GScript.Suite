package app

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func registerFileAssociations() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	add := func(key, value string) error {
		cmd := exec.Command("reg", "add", key, "/ve", "/d", value, "/f")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return cmd.Run()
	}
	var failed []string
	for _, a := range [][2]string{{"nw", "Graal Level"}, {"gmap", "Graal Map"}, {"gani", "Graal Animation"}, {"zelda", "Graal Level (Zelda)"}, {"graal", "Graal Level"}} {
		progID := "GSuite." + a[0]
		if add(`HKCU\Software\Classes\.`+a[0], progID) != nil || add(`HKCU\Software\Classes\`+progID, a[1]) != nil || add(`HKCU\Software\Classes\`+progID+`\shell\open\command`, fmt.Sprintf(`"%s" "%%1"`, exe)) != nil {
			failed = append(failed, a[0])
		}
	}
	if len(failed) != 0 {
		return "", fmt.Errorf("failed: %s", strings.Join(failed, ", "))
	}
	return "Registered .nw .gmap .gani .zelda .graal", nil
}
