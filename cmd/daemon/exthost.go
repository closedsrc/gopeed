package main

// Browser-extension native-messaging bridge, hosted by the daemon so the
// extension works with only the tray process running (no UI window).
//
// The browser's native host (host.exe) forwards messages to the gopeed_host
// named pipe. Upstream that pipe was served by the Flutter UI; here the daemon
// serves it and mirrors the UI's old HostRpcService semantics:
//   - silent create  -> POST straight to the local REST API (no window)
//   - normal create   -> open the create popup via the gopeed: deep link
//   - forward         -> proxy the call to the local REST API

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	winio "github.com/Microsoft/go-winio"
)

const hostPipe = `\\.\pipe\gopeed_host`

func startExtHost(port int, token string) error {
	l, err := winio.ListenPipe(hostPipe, nil)
	if err != nil {
		return err
	}
	base := "http://127.0.0.1:" + strconv.Itoa(port)

	mux := http.NewServeMux()
	mux.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		silent := false
		if m := r.Header.Get("X-Gopeed-Host-Meta"); m != "" {
			var meta struct {
				Silent bool `json:"silent"`
			}
			if json.Unmarshal([]byte(m), &meta) == nil {
				silent = meta.Silent
			}
		}
		if silent {
			paramsJSON, err := decodeParams(string(body))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req, _ := http.NewRequest(http.MethodPost, base+"/api/v1/tasks", bytes.NewReader(paramsJSON))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Api-Token", token)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.Copy(w, resp.Body)
			return
		}
		// Non-silent: open the create popup. The body is the base64 params
		// string the deep-link handler expects (quotes stripped).
		params := strings.TrimSpace(strings.Trim(string(body), `"`))
		openWindowWithURL("gopeed:///create?params=" + params)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0}`))
	})

	mux.HandleFunc("/forward", func(w http.ResponseWriter, r *http.Request) {
		var fwd struct {
			Method string          `json:"method"`
			Path   string          `json:"path"`
			Data   json.RawMessage `json:"data"`
			Query  map[string]any  `json:"query"`
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &fwd)
		method := strings.ToUpper(fwd.Method)
		if method == "" {
			method = http.MethodGet
		}
		path := fwd.Path
		if path == "" {
			path = "/"
		}
		var reqBody io.Reader
		if len(fwd.Data) > 0 && string(fwd.Data) != "null" {
			reqBody = bytes.NewReader(fwd.Data)
		}
		req, err := http.NewRequest(method, base+path, reqBody)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Api-Token", token)
		if len(fwd.Query) > 0 {
			q := req.URL.Query()
			for k, v := range fwd.Query {
				q.Set(k, toQueryValue(v))
			}
			req.URL.RawQuery = q.Encode()
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.Copy(w, resp.Body)
	})

	srv := &http.Server{Handler: mux, ReadTimeout: 65 * time.Second}
	go func() { _ = srv.Serve(l) }()
	return nil
}

// decodeParams mirrors the UI's _decodeParams: strip quotes, turn spaces back
// into '+', pad, then base64-decode to the CreateTask JSON.
func decodeParams(params string) ([]byte, error) {
	s := strings.ReplaceAll(params, `"`, "")
	s = strings.ReplaceAll(s, " ", "+")
	if m := len(s) % 4; m != 0 {
		s += strings.Repeat("=", 4-m)
	}
	return base64.StdEncoding.DecodeString(s)
}

func toQueryValue(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}
