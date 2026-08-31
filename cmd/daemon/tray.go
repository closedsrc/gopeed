package main

// Tray + window management for the headless daemon.

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/energye/systray"
)

const exeName = "gopeed.exe"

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
	cmd := exec.Command(filepath.Join(executableDir(), exeName))
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0}
	_ = cmd.Start()
}

// openWindowWithURL launches the UI with a gopeed: deep link (e.g. the create
// popup). main.cpp's single-instance guard forwards the link to an existing
// window if one is already open.
func openWindowWithURL(url string) {
	cmd := exec.Command(filepath.Join(executableDir(), exeName), url)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0}
	_ = cmd.Start()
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
