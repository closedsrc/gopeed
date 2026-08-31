package main

// Locating the UI executable. The daemon lives in the storage dir (which may be
// <appDir>\storage or %LOCALAPPDATA%\Gopeed\storage), so gopeed.exe is NOT
// necessarily its sibling — it must be resolved explicitly, otherwise tray
// "Show Gopeed" silently launches nothing.

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	uiExeName = "gopeed.exe"
	uiExeFile = "ui_exe.txt"
)

var (
	// set from --ui-exe when the UI spawns the daemon
	uiExeFlag string
	// storage dir chosen in main; also where the UI path is remembered
	storageDirPath string
)

// findUIExe picks the first existing candidate: the path the UI passed, the
// path remembered from a previous UI launch, then conventional locations
// relative to the daemon exe (same dir, then parent — the portable layout
// where the daemon sits in <appDir>\storage).
func findUIExe(flagPath, storedPath, exeDir string) string {
	candidates := []string{
		flagPath,
		storedPath,
		filepath.Join(exeDir, uiExeName),
		filepath.Join(filepath.Dir(exeDir), uiExeName),
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func resolveUIExe() string {
	return findUIExe(uiExeFlag, readRememberedUIExe(), executableDir())
}

// rememberUIExe persists the UI path so a daemon started later (autostart, or
// from the tray after a reboot) can still find the window binary.
func rememberUIExe(p string) {
	if p == "" || storageDirPath == "" {
		return
	}
	_ = os.WriteFile(filepath.Join(storageDirPath, uiExeFile), []byte(p), 0644)
}

func readRememberedUIExe() string {
	if storageDirPath == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(storageDirPath, uiExeFile))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
