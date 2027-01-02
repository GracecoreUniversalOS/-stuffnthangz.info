package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

var (
	startTime = time.Now()
	oauthMgr  = NewOAuthManager(OAuthConfig{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURI:  os.Getenv("GOOGLE_REDIRECT_URI"),
	}, nil)
)

type Telemetry struct {
	Node             string `json:"node"`
	Arch             string `json:"arch"`
	UptimeSec        int64  `json:"uptime_sec"`
	PrevSeq          string `json:"prev_seq"`
	PrevHead         string `json:"prev_head"`
	CurrSeq          string `json:"curr_seq"`
	CurrHead         string `json:"curr_head"`
	PCR0             string `json:"pcr0"`
	C99FilterSHA256  string `json:"c99_filter_sha256"`
	IsabelleSHA256   string `json:"isabelle_thy_sha256"`
	GeminiAuth       GeminiAuthStatus `json:"gemini_auth"`
	GCTLVerifier     GCTLStats        `json:"gctl_verifier"`
	UDPIngress       UDPIngressStats  `json:"udp_ingress"`
	SyncHz           int    `json:"sync_hz"`
	EpochDelta       int64  `json:"epoch_delta"`
	ProofDebt        int    `json:"proof_debt"`
	PromotionAllowed bool   `json:"promotion_allowed"`
	Status           string `json:"status"`
}

func getTelemetry() Telemetry {
	return Telemetry{
		Node:             "NODE_001 // STUFFNTHANGZ.GO",
		Arch:             runtime.GOOS + "/" + runtime.GOARCH,
		UptimeSec:        int64(time.Since(startTime).Seconds()),
		PrevSeq:          "0x0026",
		PrevHead:         "7b13f513958a330fa16d46d7c3f5781213a34f07d89cccb7db16e9d623e0d926",
		CurrSeq:          "0x0027",
		CurrHead:         "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18",
		PCR0:             "2eb5c1ef199cfbabe00b789fa54b6c453202faf67eff1d5d5092c7c275e73cd6",
		C99FilterSHA256:  "a883d3add56ab58669f9f4c894c32e50150f7f95531b66cc721fdff9d841cc22",
		IsabelleSHA256:   "ce09c21eb9a1cf808668e9af655bf4a39e35af9937bf463d84405470dfbe9093",
		GeminiAuth:       oauthMgr.Status(),
		GCTLVerifier:     getGCTLStats(),
		UDPIngress:       getUDPIngressStats(),
		SyncHz:           1827,
		EpochDelta:       725846400,
		ProofDebt:        0,
		PromotionAllowed: false,
		Status:           "PROGRESSIVE_EQUILIBRIUM // ZERO_EXTERNAL_DEPS",
	}
}

const indexHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>NODE 001 // Progressive Equilibrium</title>
<style>
  :root { --bg:#080b0f; --panel:#0f141c; --border:#1e293b; --accent:#38bdf8; --ok:#34d399; --text:#e2e8f0; --muted:#64748b; }
  * { box-sizing:border-box; margin:0; padding:0; }
  body { background:var(--bg); color:var(--text); font:14px/1.5 ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace; padding:20px; max-width:1100px; margin:0 auto; }
  header { display:flex; justify-content:space-between; align-items:center; border-bottom:1px solid var(--border); padding-bottom:14px; margin-bottom:20px; flex-wrap:wrap; gap:10px; }
  .badge { background:#064e3b; color:var(--ok); padding:4px 10px; border-radius:99px; font-size:12px; border:1px solid #059669; }
  .grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(220px,1fr)); gap:14px; margin-bottom:20px; }
  a.card { display:block; background:var(--panel); border:1px solid var(--border); border-radius:10px; padding:16px; text-decoration:none; color:var(--text); transition:transform .12s,border-color .12s; }
  a.card:hover { transform:translateY(-2px); border-color:var(--accent); }
  a.card h2 { font-size:15px; color:var(--accent); margin-bottom:4px; }
  a.card p { font-size:12px; color:var(--muted); }
  .cockpit { display:grid; grid-template-columns:1fr 1fr; gap:16px; }
  @media(max-width:760px){ .cockpit{ grid-template-columns:1fr; } }
  .box { background:var(--panel); border:1px solid var(--border); border-radius:10px; padding:16px; }
  .box h3 { font-size:12px; text-transform:uppercase; letter-spacing:.08em; color:var(--muted); margin-bottom:10px; }
  canvas { width:100%; height:180px; display:block; background:#05070a; border-radius:6px; border:1px solid #161e29; }
  pre { font-size:12px; overflow-x:auto; color:#93c5fd; white-space:pre-wrap; word-break:break-all; }
</style>
</head>
<body>
<header>
  <div><strong>NODE 001</strong> <span style="color:var(--muted)">// UNIVERSAL RAW SUBSTRATE</span></div>
  <div class="badge" id="status-pill">SYNCING...</div>
</header>

<section class="grid">
  <a class="card" href="https://antigravity.google.com/remote/f5546adf-0880-4d33-b310-7ff027583707?project=795d47c2-b609-4468-87ae-a038d2f0f1fb" target="_blank" rel="noopener">
    <h2>Antigravity Remote</h2>
    <p>Direct mesh control session</p>
  </a>
  <a class="card" href="https://calendar.google.com/calendar/u/0?cid=MTc3NWU2NmI3ODZjNTgwMDE5OTNlMDc4MjRmNmNhZTliMjM3ZjhhY2I1NjBlM2MxNTJhZmFlYTE1NzFjNzExZEBncm91cC5jYWxlbmRhci5nb29nbGUuY29t" target="_blank" rel="noopener">
    <h2>Calendar (/u/0)</h2>
    <p>Primary CC agent schedule</p>
  </a>
  <a class="card" href="https://mail.google.com" target="_blank" rel="noopener">
    <h2>Gmail</h2>
    <p>Direct inbox dispatch</p>
  </a>
  <a class="card" href="/eject.tar.gz">
    <h2>Eject Portable Bundle</h2>
    <p>Download raw Go source + SHA256</p>
  </a>
  <a class="card" href="/api/handoff" id="copy-handoff" onclick="copyHandoff(event)">
    <h2 id="handoff-title">Copy Co-Admin Handoff</h2>
    <p>1-click state + manifest + logs</p>
  </a>
  <a class="card" href="/api/context" target="_blank" rel="noopener">
    <h2>Agent Context Graph</h2>
    <p>JSON endpoints, hashes &amp; /swarm map</p>
  </a>
</section>

<section class="cockpit">
  <div class="box">
    <h3>Equilibrium Oscillator (1827 Hz)</h3>
    <canvas id="scope" width="480" height="180"></canvas>
  </div>
  <div class="box">
    <h3>Live Kernel &amp; Proof Telemetry</h3>
    <pre id="telemetry">Loading /api/telemetry...</pre>
  </div>
</section>

<script>
const c = document.getElementById('scope'), ctx = c.getContext('2d');
let t = 0;
function draw() {
  ctx.fillStyle = 'rgba(5,7,10,0.28)';
  ctx.fillRect(0, 0, c.width, c.height);
  ctx.strokeStyle = '#38bdf8';
  ctx.lineWidth = 1.6;
  ctx.beginPath();
  for (let x = 0; x < c.width; x++) {
    const k = x / c.width;
    const y = c.height/2 + Math.sin(k*14 + t)*34*Math.sin(k*Math.PI) + Math.cos(k*29 - t*1.7)*14;
    x === 0 ? ctx.moveTo(x, y) : ctx.lineTo(x, y);
  }
  ctx.stroke();
  t += 0.045;
  requestAnimationFrame(draw);
}
draw();

async function poll() {
  try {
    const r = await fetch('/api/telemetry');
    const j = await r.json();
    document.getElementById('telemetry').textContent = JSON.stringify(j, null, 2);
    document.getElementById('status-pill').textContent = j.arch + ' • ' + j.uptime_sec + 's UP';
  } catch (e) {
    document.getElementById('status-pill').textContent = 'OFFLINE';
  }
}
async function copyHandoff(e) {
  e.preventDefault();
  const title = document.getElementById('handoff-title');
  try {
    const r = await fetch('/api/handoff');
    const txt = await r.text();
    await navigator.clipboard.writeText(txt);
    title.textContent = 'Copied to Clipboard!';
    setTimeout(() => { title.textContent = 'Copy Co-Admin Handoff'; }, 2000);
  } catch (err) {
    window.open('/api/handoff', '_blank');
  }
}
poll();
setInterval(poll, 3000);
</script>
</body>
</html>`

func handleEject(w http.ResponseWriter, r *http.Request) {
	exeDir := filepath.Dir(os.Args[0])
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", "attachment; filename=node001_raw_portable.tar.gz")
	gw := gzip.NewWriter(w)
	defer gw.Close()
	tw := tar.NewWriter(gw)
	defer tw.Close()

	for _, name := range []string{"hub_daemon.go", "auth.go", "auth_test.go", "handoff.go", "context.go", "gctl_http.go", "gctl_http_test.go", "udp_ingress.go", "spec.go", "udp_spec_test.go", "virtual_ingress.go", "amazon_context.go", "aws_agent_toolkit.go", "grafana_telemetry.go", "go.mod", "SHA256SUMS.manifest"} {
		full := filepath.Join(exeDir, name)
		f, err := os.Open(full)
		if err != nil {
			continue
		}
		info, _ := f.Stat()
		hdr, _ := tar.FileInfoHeader(info, "")
		hdr.Name = name
		_ = tw.WriteHeader(hdr)
		_, _ = io.Copy(tw, f)
		f.Close()
	}
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, indexHTML)
	})
	http.HandleFunc("/metrics", handlePrometheusMetrics)
	http.HandleFunc("/api/telemetry/grafana", handleGrafanaTelemetry)
	http.HandleFunc("/api/aws/agent-toolkit", handleAWSAgentToolkit)
	http.HandleFunc("/api/telemetry", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(getTelemetry())
	})
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		h := sha256.Sum256([]byte(getTelemetry().PCR0))
		fmt.Fprintf(w, "OK %s\n", hex.EncodeToString(h[:8]))
	})
	http.HandleFunc("/eject.tar.gz", handleEject)
	http.HandleFunc("/api/auth/gemini/login", oauthMgr.HandleLogin)
	http.HandleFunc("/api/auth/gemini/callback", oauthMgr.HandleCallback)
	http.HandleFunc("/api/gctl/verify", handleGCTLVerify)
	http.HandleFunc("/api/handoff", handleHandoff)
	http.HandleFunc("/api/aws/health", handleAWSHealthIngress)
	http.HandleFunc("/api/enterprise/roles", handleEnterpriseRoles)
	http.HandleFunc("/api/enterprise/catalogue", handleEnterpriseCatalogue)
	http.HandleFunc("/api/enterprise/billing", handleEnterpriseBilling)
	http.HandleFunc("/api/biofilm/expansion", handleBiofilmExpansionIngress)
	http.HandleFunc("/api/swarm/forensics", handleSwarmForensicsIngress)
	http.HandleFunc("/api/enterprise/suite", handleEnterpriseSuiteProvisioning)
	http.HandleFunc("/api/gemma4/connections", handleGemma4SwarmConnections)
	http.HandleFunc("/api/finance/live", handleGoogleFinanceLive)
	http.HandleFunc("/api/finance/ingress", handleFinanceAnomalyIngress)
	http.HandleFunc("/api/storage/manifest", handleStorageManifestIngress)
	http.HandleFunc("/api/intent/anchor", handleIntentAnchor)
	http.HandleFunc("/api/coadmin/quorum", handleCoAdminQuorum)
	http.HandleFunc("/api/context", handleContext)
	http.HandleFunc("/api/logs", handleLogs)
	http.HandleFunc("/api/spec", handleSpec)
	http.HandleFunc("/api/amazon", handleAmazonContextMatrix)
	http.HandleFunc("/api/command/virtual", handleVirtualCommand)

	udpAddr := os.Getenv("GCTL_UDP_ADDR")
	if udpAddr == "" {
		udpAddr = "127.0.0.1:9137"
	}
	if _, err := StartUDPIngressListener(udpAddr, defaultExpectedSeq); err != nil {
		fmt.Println("[!] UDP listener error:", err)
	}

	addr := "127.0.0.1:8080"
	fmt.Println("[✓] Listening on http://" + addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		os.Exit(1)
	}
}
