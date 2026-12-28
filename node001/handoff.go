package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var tunnelURLRe = regexp.MustCompile(`https://[a-zA-Z0-9-]+\.trycloudflare\.com`)

func resolveExeDir() string {
	if p, err := os.Executable(); err == nil {
		return filepath.Dir(p)
	}
	return filepath.Dir(os.Args[0])
}

func activeTunnelURL() string {
	data, err := os.ReadFile("/tmp/cloudflared.log")
	if err != nil {
		return "(unavailable)"
	}
	matches := tunnelURLRe.FindAllString(string(data), -1)
	if len(matches) == 0 {
		return "(initializing)"
	}
	return matches[len(matches)-1]
}

func tailLines(path string, maxLines int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("(unavailable: %v)", err)
	}
	trimmed := strings.TrimRight(string(data), "\n")
	if trimmed == "" {
		return "(empty)"
	}
	lines := strings.Split(trimmed, "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.Join(lines, "\n")
}

func handleLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, tailLines(filepath.Join(resolveExeDir(), "hub.log"), 50))
}

func handleHandoff(w http.ResponseWriter, r *http.Request) {
	exeDir := resolveExeDir()
	telemBytes, _ := json.MarshalIndent(getTelemetry(), "", "  ")
	nodeManifest := tailLines(filepath.Join(exeDir, "SHA256SUMS.manifest"), 30)
	masterManifest := tailLines("/tmp/SHA256SUMS.manifest", 30)
	recentLogs := tailLines(filepath.Join(exeDir, "hub.log"), 25)

	packet := fmt.Sprintf(`### NODE 001 // CROSS-MODEL CO-ADMIN HANDOFF PACKET
Generated: %s
Host: droid@debian (aarch64)
Active Tunnel: %s

#### 1. Live Telemetry (/api/telemetry)
`+"```json\n%s\n```"+`

#### 2. Persistent Node Manifest (~/node001/SHA256SUMS.manifest)
`+"```text\n%s\n```"+`

#### 3. Epistemic & Chain Master Manifest (/tmp/SHA256SUMS.manifest)
`+"```text\n%s\n```"+`

#### 4. Recent Daemon Logs (~/node001/hub.log)
`+"```text\n%s\n```"+`
`, time.Now().UTC().Format(time.RFC3339), activeTunnelURL(), string(telemBytes), nodeManifest, masterManifest, recentLogs)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, packet)
}
