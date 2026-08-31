package main

// Tray + window management for the headless daemon.

import (
	_ "embed"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/energye/systray"
)

//go:embed tray_icon.ico
var trayIconBytes []byte

func trayIcon() []byte {
	for _, p := range []string{
		filepath.Join(executableDir(), "tray_icon.ico"),
		filepath.Join(executableDir(), "assets", "tray_icon", "icon.ico"),
	} {
		if data, err := os.ReadFile(p); err == nil {
			return data
		}
	}
	return trayIconBytes
}

func openWindow() {
	launchUI()
}

// openWindowWithURL launches the UI with a gopeed: deep link (e.g. the create
// popup). main.cpp's single-instance guard forwards the link to an existing
// window if one is already open.
func openWindowWithURL(url string) {
	launchUI(url)
}

func launchUI(args ...string) {
	exe := resolveUIExe()
	if exe == "" {
		log.Printf("cannot open window: %s not found near %s", uiExeName, executableDir())
		return
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0}
	if err := cmd.Start(); err != nil {
		log.Printf("cannot open window %s: %v", exe, err)
	}
}

func onTrayReady() {
	systray.SetIcon(trayIcon())
	systray.SetTitle("Gopeed")
	systray.SetTooltip("Gopeed daemon (port " + strconv.Itoa(daemonPort) + ")")
	show := systray.AddMenuItem("Show Gopeed", "open the main window")
	show.Click(openWindow)
	systray.AddSeparator()
	exit := systray.AddMenuItem("Exit", "stop the daemon")
	exit.Click(shutdown)
}

func onTrayExit() {}
