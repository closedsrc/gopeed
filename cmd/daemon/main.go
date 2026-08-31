package main

// haul-daemon keeps the downloader and tray alive while the Flutter window is
// closed. The window is an on-demand client, reducing idle memory usage.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/GopeedLab/gopeed/pkg/rest"
	"github.com/GopeedLab/gopeed/pkg/rest/model"
	"github.com/energye/systray"
)

const discoverFile = "daemon.json"

type discoverInfo struct {
	Port     int    `json:"port"`
	ApiToken string `json:"apiToken"`
	Pid      int    `json:"pid"`
}

var (
	infoPath   string
	daemonPort int
)

func main() {
	// --hidden is accepted for parity with the UI launch args; the daemon is
	// always headless, so the flag has no effect here.
	flag.Bool("hidden", false, "accepted for launch-arg parity; daemon is always headless")
	storageFlag := flag.String("storage-dir", "", "storage/discovery directory (defaults to a writable dir near the exe)")
	uiExe := flag.String("ui-exe", "", "path to gopeed.exe, used by the tray to open the window")
	flag.Parse()
	storageDir := resolveStorageDir(*storageFlag)
	storageDirPath = storageDir
	uiExeFlag = *uiExe
	rememberUIExe(*uiExe)
	cfg := &model.StartConfig{
		Network: "tcp", Address: "127.0.0.1:0", Storage: model.StorageBolt,
		StorageDir: storageDir, ApiToken: randomToken(),
	}
	port, err := rest.Start(cfg)
	if err != nil {
		log.Fatal(err)
	}
	daemonPort = port
	infoPath = filepath.Join(storageDir, discoverFile)
	if err := writeDiscovery(infoPath, discoverInfo{Port: port, ApiToken: cfg.ApiToken, Pid: os.Getpid()}); err != nil {
		log.Fatal(err)
	}
	// Host the browser-extension bridge so the extension works with only the
	// daemon running. Non-fatal: the downloader still works without it.
	if err := startExtHost(port, cfg.ApiToken); err != nil {
		log.Printf("extension host bridge unavailable: %v", err)
	}
	go systray.Run(onTrayReady, onTrayExit)
	log.Printf("gopeed daemon listening on 127.0.0.1:%d", port)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	shutdown()
}

func executableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// resolveStorageDir picks the storage/discovery directory. An explicit dir
// (passed by the UI) always wins. Otherwise prefer <exeDir>\storage (portable)
// and fall back to %LOCALAPPDATA%\Gopeed\storage when the exe dir is not
// writable (e.g. installed under Program Files). Mirrors the UI's rule.
func resolveStorageDir(explicit string) string {
	if explicit != "" {
		_ = os.MkdirAll(explicit, 0755)
		return explicit
	}
	exeStorage := filepath.Join(executableDir(), "storage")
	if dirWritable(exeStorage) {
		return exeStorage
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		if cfg, err := os.UserConfigDir(); err == nil {
			base = cfg
		} else {
			base = executableDir()
		}
	}
	fallback := filepath.Join(base, "Gopeed", "storage")
	_ = os.MkdirAll(fallback, 0755)
	return fallback
}

func dirWritable(dir string) bool {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false
	}
	probe := filepath.Join(dir, ".write_test")
	if err := os.WriteFile(probe, []byte("ok"), 0644); err != nil {
		return false
	}
	_ = os.Remove(probe)
	return true
}
func randomToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	return hex.EncodeToString(b)
}
func writeDiscovery(path string, info discoverInfo) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
func shutdown() { rest.Stop(); _ = os.Remove(infoPath); systray.Quit() }
