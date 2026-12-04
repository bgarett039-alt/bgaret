//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

// createDesktopShortcut кладёт на рабочий стол ярлык «Дима Крохобор» на запущенную программу.
func createDesktopShortcut() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	script := `$d=[Environment]::GetFolderPath('Desktop');` +
		`$s=(New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path $d 'Дима Крохобор.lnk'));` +
		`$s.TargetPath=$env:KR_EXE;$s.WorkingDirectory=(Split-Path $env:KR_EXE);$s.IconLocation=$env:KR_EXE+',0';` +
		`$s.Description='Дима Крохобор — возврат приложений на iPhone';$s.Save()`
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.Env = append(os.Environ(), "KR_EXE="+exe)
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return errors.New(strings.TrimSpace(string(out)))
	}
	return nil
}
