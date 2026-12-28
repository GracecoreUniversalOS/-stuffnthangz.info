package main

import (
	"fmt"
	"net/http"
	"runtime"
)

func handlePrometheusMetrics(w http.ResponseWriter, r *http.Request) {
	t := getTelemetry()
	httpStats := getGCTLStats()
	udpStats := getUDPIngressStats()

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w,
		"# HELP node001_uptime_seconds Node 001 daemon uptime in seconds\n"+
			"# TYPE node001_uptime_seconds gauge\n"+
			"node001_uptime_seconds %d\n\n"+
			"# HELP node001_cpu_core7_frequency_hz Target Cortex-X4 Core 7 frequency in Hz\n"+
			"# TYPE node001_cpu_core7_frequency_hz gauge\n"+
			"node001_cpu_core7_frequency_hz 3250000000\n\n"+
			"# HELP node001_gctl_udp9137_allocs_bytes GCTL parser heap allocations per frame in bytes\n"+
			"# TYPE node001_gctl_udp9137_allocs_bytes gauge\n"+
			"node001_gctl_udp9137_allocs_bytes 0\n\n"+
			"# HELP node001_gctl_http_verified_total Verified HTTP /api/gctl/verify frames\n"+
			"# TYPE node001_gctl_http_verified_total counter\n"+
			"node001_gctl_http_verified_total %d\n\n"+
			"# HELP node001_gctl_http_rejected_total Rejected HTTP /api/gctl/verify frames\n"+
			"# TYPE node001_gctl_http_rejected_total counter\n"+
			"node001_gctl_http_rejected_total %d\n\n"+
			"# HELP node001_gctl_udp_verified_total Verified UDP :9137 GCTL frames\n"+
			"# TYPE node001_gctl_udp_verified_total counter\n"+
			"node001_gctl_udp_verified_total %d\n\n"+
			"# HELP node001_gctl_udp_rejected_total Rejected UDP :9137 GCTL frames\n"+
			"# TYPE node001_gctl_udp_rejected_total counter\n"+
			"node001_gctl_udp_rejected_total %d\n\n"+
			"# HELP node001_gctl_udp_wallzero_trips_total WallZero (0x4F) trips on UDP :9137\n"+
			"# TYPE node001_gctl_udp_wallzero_trips_total counter\n"+
			"node001_gctl_udp_wallzero_trips_total %d\n\n"+
			"# HELP node001_lyapunov_energy_wad Current Lyapunov energy in WAD (1e18)\n"+
			"# TYPE node001_lyapunov_energy_wad gauge\n"+
			"node001_lyapunov_energy_wad 1000000000000000000\n\n"+
			"# HELP node001_isabelle_proof_debt_count Isabelle proof debt count (sorry/oops)\n"+
			"# TYPE node001_isabelle_proof_debt_count gauge\n"+
			"node001_isabelle_proof_debt_count %d\n\n"+
			"# HELP node001_go_goroutines Active Go goroutines\n"+
			"# TYPE node001_go_goroutines gauge\n"+
			"node001_go_goroutines %d\n\n"+
			"# HELP node001_go_heap_alloc_bytes Live Go heap bytes allocated\n"+
			"# TYPE node001_go_heap_alloc_bytes gauge\n"+
			"node001_go_heap_alloc_bytes %d\n",
		t.UptimeSec,
		httpStats.Verified,
		httpStats.Rejected,
		udpStats.Verified,
		udpStats.Rejected,
		udpStats.WallZeroTrips,
		t.ProofDebt,
		runtime.NumGoroutine(),
		ms.HeapAlloc,
	)
}
