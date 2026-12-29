package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	RoleAuthority     = "ROLE_AUTHORITY"
	RoleCoAdminAgent  = "ROLE_COADMIN_AGENT"
	RoleSafetyAuditor = "ROLE_SAFETY_AUDITOR"
	RoleEdgeNode      = "ROLE_EDGE_NODE"
	RoleCloudGateway  = "ROLE_CLOUD_GATEWAY"
	RoleObserver      = "ROLE_OBSERVER"

	maxRBACBodyBytes      = 32 << 10
	maxRoleAssignments    = 256
	maxCatalogueAssets    = 512
	MasterCatalogueSheet  = "1hDXDsR-v1CPPEA6RShzstrGl-MZKen0MwCiFu56OBks"
	DevCloudGCPProjectID  = "aegis-nexus-dbbaa"
	DevCloudFirebaseSite  = "https://aegis-nexus-dbbaa.web.app"
)

var validEnterpriseRoles = map[string]string{
	RoleAuthority:     "Sovereign human authority: final sign-off on merges, policy locks, and IAM boundaries",
	RoleCoAdminAgent:  "Autonomous engineering & cataloguing co-admin across GitHub, Dev Cloud, and Workspace",
	RoleSafetyAuditor: "Fail-closed life-critical invariant verifier (0 != empty-set, WallZero 0x4F, sorry=0, 0 B/op)",
	RoleEdgeNode:      "Hardware substrate node running verified local daemons, GCTL ingress, and telemetry",
	RoleCloudGateway:  "Dev Cloud or multi-cloud bridge operating under strict $0/budget guardrails",
	RoleObserver:      "Read-only telemetry and public cockpit observer",
}

var validSafetyTiers = map[string]bool{
	"LIFE_CRITICAL":         true,
	"VERIFICATION_BOUNDARY": true,
	"DEV_CLOUD":             true,
	"EDGE_SUBSTRATE":        true,
	"TELEMETRY":             true,
	"CATALOGUE":             true,
	"RESEARCH":              true,
	"PUBLIC_READONLY":       true,
}

type RoleAssignment struct {
	Handle       string `json:"handle"`
	DisplayName  string `json:"display_name"`
	Role         string `json:"role"`
	SafetyTier   string `json:"safety_tier"`
	Scope        string `json:"scope"`
	ApprovalGate string `json:"approval_gate"`
	Status       string `json:"status"`
	UpdatedUTC   string `json:"updated_utc"`
}

type RoleAssignRequest struct {
	Handle       string `json:"handle"`
	DisplayName  string `json:"display_name"`
	Role         string `json:"role"`
	SafetyTier   string `json:"safety_tier"`
	Scope        string `json:"scope"`
	ApprovalGate string `json:"approval_gate"`
}

type RoleDirectoryResponse struct {
	Principle          string            `json:"principle"`
	DevCloudProjectID  string            `json:"dev_cloud_project_id"`
	MasterCatalogueID  string            `json:"master_catalogue_sheet_id"`
	AuthorityImmutable bool              `json:"authority_immutable_over_http"`
	AvailableRoles     map[string]string `json:"available_roles"`
	Assignments        []RoleAssignment  `json:"assignments"`
	Status             string            `json:"status"`
}

type CoCreatedAsset struct {
	ID                string `json:"id"`
	Plane             string `json:"plane"`
	Name              string `json:"name"`
	Identifier        string `json:"identifier"`
	Attribution       string `json:"attribution"`
	SafetyTier        string `json:"safety_tier"`
	VerificationState string `json:"verification_state"`
	Notes             string `json:"notes"`
	CataloguedUTC     string `json:"catalogued_utc"`
}

type CatalogueRegisterRequest struct {
	ID                string `json:"id"`
	Plane             string `json:"plane"`
	Name              string `json:"name"`
	Identifier        string `json:"identifier"`
	SafetyTier        string `json:"safety_tier"`
	VerificationState string `json:"verification_state"`
	Notes             string `json:"notes"`
}

type CatalogueResponse struct {
	AttributionPolicy string           `json:"attribution_policy"`
	DevCloudProjectID string           `json:"dev_cloud_project_id"`
	DevCloudSiteURL   string           `json:"dev_cloud_site_url"`
	MasterSheetID     string           `json:"master_catalogue_sheet_id"`
	TotalAssets       int              `json:"total_assets"`
	FilterPlane       string           `json:"filter_plane,omitempty"`
	FilterTier        string           `json:"filter_tier,omitempty"`
	Assets            []CoCreatedAsset `json:"assets"`
	Status            string           `json:"status"`
}

type enterpriseGovernanceStore struct {
	mu          sync.RWMutex
	assignments []RoleAssignment
	assets      []CoCreatedAsset
}

func defaultRoleAssignments() []RoleAssignment {
	now := "2026-12-29T00:00:00Z"
	return []RoleAssignment{
		{
			Handle:       "SHIVA_0x186",
			DisplayName:  "Dr. Ansun Lee Perry",
			Role:         RoleAuthority,
			SafetyTier:   "LIFE_CRITICAL",
			Scope:        "Sovereign human authority: merges, policy lock, IAM and cost sign-off",
			ApprovalGate: "Human Sovereign",
			Status:       "ACTIVE",
			UpdatedUTC:   now,
		},
		{
			Handle:       "coadmin_antigravity@stuffnthangz.go",
			DisplayName:  "Antigravity Co-Admin",
			Role:         RoleCoAdminAgent,
			SafetyTier:   "VERIFICATION_BOUNDARY",
			Scope:        "GitHub PRs/CI, aegis-nexus-dbbaa dev cloud, Google Workspace cataloguing, code audits",
			ApprovalGate: "Authority approval on merges/IAM",
			Status:       "ACTIVE",
			UpdatedUTC:   now,
		},
		{
			Handle:       "gemini.notebook@stuffnthangz.go",
			DisplayName:  "NotebookLM Architect",
			Role:         RoleCoAdminAgent,
			SafetyTier:   "CATALOGUE",
			Scope:        "Formal Isabelle2026 proof synthesis and architecture drafting",
			ApprovalGate: "Audited before execution",
			Status:       "ACTIVE",
			UpdatedUTC:   now,
		},
		{
			Handle:       "wallzero.auditor@stuffnthangz.go",
			DisplayName:  "Life-Critical Safety Auditor",
			Role:         RoleSafetyAuditor,
			SafetyTier:   "LIFE_CRITICAL",
			Scope:        "Enforces 0 != empty-set, WallZero 0x4F, sorry=0, 0 B/op, promotion_allowed=false",
			ApprovalGate: "Fail-Closed Hard Gate",
			Status:       "ACTIVE",
			UpdatedUTC:   now,
		},
		{
			Handle:       "droid@debian",
			DisplayName:  "Edge Node 001 (Tensor G5 ARM64)",
			Role:         RoleEdgeNode,
			SafetyTier:   "LIFE_CRITICAL",
			Scope:        "node001.service (:8080), GCTL UDP :9137, /metrics, Isabelle2026 local prover",
			ApprovalGate: "systemd --user + SHA-256 manifest",
			Status:       "ACTIVE",
			UpdatedUTC:   now,
		},
		{
			Handle:       "mt8183-tablet@stuffnthangz.go",
			DisplayName:  "Mediatek MT8183 Tablet (Krane)",
			Role:         RoleEdgeNode,
			SafetyTier:   "EDGE_SUBSTRATE",
			Scope:        "Co-created tablet device share and gracecore_krane_lock.sh",
			ApprovalGate: "Co-Created Device",
			Status:       "CATALOGUED",
			UpdatedUTC:   now,
		},
		{
			Handle:       "aegis-nexus-dbbaa",
			DisplayName:  "GCP Dev Cloud Hub (AEGIS NEXUS)",
			Role:         RoleCloudGateway,
			SafetyTier:   "DEV_CLOUD",
			Scope:        "Firebase Hosting (aegis-nexus-dbbaa.web.app), Auth, Gemini API, BigQuery Sandbox",
			ApprovalGate: "billingEnabled=false ($0 Lock)",
			Status:       "CONNECTED",
			UpdatedUTC:   now,
		},
		{
			Handle:       "gracecoreuniversalos.github.io",
			DisplayName:  "Public Sovereign Cockpit",
			Role:         RoleObserver,
			SafetyTier:   "PUBLIC_READONLY",
			Scope:        "Read-only public status cockpit and verified CI/CodeQL links",
			ApprovalGate: "Zero Secrets Exposed",
			Status:       "LIVE",
			UpdatedUTC:   now,
		},
	}
}

func defaultCoCreatedAssets() []CoCreatedAsset {
	now := "2026-12-29T00:00:00Z"
	return []CoCreatedAsset{
		{
			ID:                "gh-stuffnthangz-info",
			Plane:             "github",
			Name:              "GracecoreUniversalOS/-stuffnthangz.info",
			Identifier:        "https://github.com/GracecoreUniversalOS/-stuffnthangz.info",
			Attribution:       "co-created",
			SafetyTier:        "LIFE_CRITICAL",
			VerificationState: "CI_GREEN_MAIN",
			Notes:             "Primary SHA-256 Git repository: GCTL 0 B/op, OAuth2 PKCE, node001, GitHub Pages",
			CataloguedUTC:     now,
		},
		{
			ID:                "gh-stuffnthangz-go",
			Plane:             "github",
			Name:              "GracecoreUniversalOS/-stuffnthangz.go",
			Identifier:        "https://github.com/GracecoreUniversalOS/-stuffnthangz.go",
			Attribution:       "co-created",
			SafetyTier:        "VERIFICATION_BOUNDARY",
			VerificationState: "CATALOGUED",
			Notes:             "Unified Invariant Consensus repository",
			CataloguedUTC:     now,
		},
		{
			ID:                "gh-gracecore-google",
			Plane:             "github",
			Name:              "GracecoreUniversalOS/gracecore.google",
			Identifier:        "https://github.com/GracecoreUniversalOS/gracecore.google",
			Attribution:       "co-created",
			SafetyTier:        "VERIFICATION_BOUNDARY",
			VerificationState: "CATALOGUED",
			Notes:             "GraceCoreOmniharmonic.Mainframe",
			CataloguedUTC:     now,
		},
		{
			ID:                "gcp-aegis-nexus",
			Plane:             "gcp",
			Name:              "AEGIS NEXUS Dev Cloud",
			Identifier:        "aegis-nexus-dbbaa (#557703958639)",
			Attribution:       "co-created",
			SafetyTier:        "DEV_CLOUD",
			VerificationState: "CONNECTED_ZERO_BILLING",
			Notes:             "Standard unbilled GCP project ($0), 50 APIs enabled, Firebase Hosting site https://aegis-nexus-dbbaa.web.app",
			CataloguedUTC:     now,
		},
		{
			ID:                "workspace-master-catalogue",
			Plane:             "workspace",
			Name:              "GraceCore Enterprise Master Catalogue & Role Registry",
			Identifier:        "https://docs.google.com/spreadsheets/d/" + MasterCatalogueSheet + "/edit",
			Attribution:       "co-created",
			SafetyTier:        "CATALOGUE",
			VerificationState: "LIVE_SYNCED",
			Notes:             "4-tab live Google Sheet with dropdown role validation across all devices and clouds",
			CataloguedUTC:     now,
		},
		{
			ID:                "edge-droid-debian",
			Plane:             "debian",
			Name:              "Node 001 (droid@debian Tensor G5)",
			Identifier:        "127.0.0.1:8080 | UDP :9137 | linux/arm64",
			Attribution:       "co-created",
			SafetyTier:        "LIFE_CRITICAL",
			VerificationState: "ACTIVE_SYSTEMD",
			Notes:             "Static Go hub_daemon, C99 GCTL filter, Isabelle2026 prover",
			CataloguedUTC:     now,
		},
		{
			ID:                "edge-mt8183-tablet",
			Plane:             "drive",
			Name:              "Mediatek MT8183 Tablet Share & Krane Lock",
			Identifier:        "drive:1G1245ak_qIGCu8jtaU996lUppl7R25wb",
			Attribution:       "co-created",
			SafetyTier:        "EDGE_SUBSTRATE",
			VerificationState: "CATALOGUED",
			Notes:             "Co-created tablet device share and gracecore_krane_lock.sh",
			CataloguedUTC:     now,
		},
		{
			ID:                "telemetry-grafana-cloud",
			Plane:             "grafana",
			Name:              "Grafana Cloud OpenMetrics Target",
			Identifier:        "https://vividwren2345.grafana.net/",
			Attribution:       "co-created",
			SafetyTier:        "TELEMETRY",
			VerificationState: "BOUND_FREE_TIER",
			Notes:             "$0 Free Forever observability target for /metrics",
			CataloguedUTC:     now,
		},
		{
			ID:                "aws-multi-account",
			Plane:             "aws",
			Name:              "AWS Multi-Account Spoke & Spend Guardrail",
			Identifier:        "profile:gracecore / gracecore-spoke-sso (us-east-1)",
			Attribution:       "co-created",
			SafetyTier:        "DEV_CLOUD",
			VerificationState: "BUDGET_ARMED_0.01",
			Notes:             "Env-redacted AWS CLI/SSO integration with $0.01 Zero-Spend Budget",
			CataloguedUTC:     now,
		},
	}
}

var governanceStore = &enterpriseGovernanceStore{
	assignments: defaultRoleAssignments(),
	assets:      defaultCoCreatedAssets(),
}

func cloneRolesMap() map[string]string {
	out := make(map[string]string, len(validEnterpriseRoles))
	for k, v := range validEnterpriseRoles {
		out[k] = v
	}
	return out
}

func handleEnterpriseRoles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		governanceStore.mu.RLock()
		list := make([]RoleAssignment, len(governanceStore.assignments))
		copy(list, governanceStore.assignments)
		governanceStore.mu.RUnlock()

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(RoleDirectoryResponse{
			Principle:          "STRUCTURE_ORDER_FREE_THOUGHT_LIFE_CRITICAL_FIRST",
			DevCloudProjectID:  DevCloudGCPProjectID,
			MasterCatalogueID:  MasterCatalogueSheet,
			AuthorityImmutable: true,
			AvailableRoles:     cloneRolesMap(),
			Assignments:        list,
			Status:             "RBAC_DIRECTORY_ACTIVE",
		})

	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, maxRBACBodyBytes)
		var req RoleAssignRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json payload"}`, http.StatusBadRequest)
			return
		}
		handle := strings.TrimSpace(req.Handle)
		role := strings.TrimSpace(req.Role)
		if handle == "" || role == "" {
			http.Error(w, `{"error":"handle and role are required"}`, http.StatusUnprocessableEntity)
			return
		}
		if _, ok := validEnterpriseRoles[role]; !ok {
			http.Error(w, `{"error":"unknown role; must match validEnterpriseRoles"}`, http.StatusUnprocessableEntity)
			return
		}
		if role == RoleAuthority {
			http.Error(w, `{"error":"ROLE_AUTHORITY cannot be granted over unauthenticated HTTP"}`, http.StatusForbidden)
			return
		}

		tier := strings.TrimSpace(req.SafetyTier)
		if tier == "" {
			tier = "CATALOGUE"
		}
		if !validSafetyTiers[tier] {
			http.Error(w, `{"error":"invalid safety_tier"}`, http.StatusUnprocessableEntity)
			return
		}
		display := strings.TrimSpace(req.DisplayName)
		if display == "" {
			display = handle
		}
		gate := strings.TrimSpace(req.ApprovalGate)
		if gate == "" {
			gate = "Assigned via RBAC API"
		}

		now := time.Now().UTC().Format(time.RFC3339)

		governanceStore.mu.Lock()
		for i := range governanceStore.assignments {
			if strings.EqualFold(governanceStore.assignments[i].Handle, handle) {
				if governanceStore.assignments[i].Role == RoleAuthority {
					governanceStore.mu.Unlock()
					http.Error(w, `{"error":"existing ROLE_AUTHORITY assignment is immutable over HTTP"}`, http.StatusForbidden)
					return
				}
				governanceStore.assignments[i].DisplayName = display
				governanceStore.assignments[i].Role = role
				governanceStore.assignments[i].SafetyTier = tier
				governanceStore.assignments[i].Scope = strings.TrimSpace(req.Scope)
				governanceStore.assignments[i].ApprovalGate = gate
				governanceStore.assignments[i].Status = "ACTIVE"
				governanceStore.assignments[i].UpdatedUTC = now
				updated := governanceStore.assignments[i]
				governanceStore.mu.Unlock()

				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(updated)
				return
			}
		}

		if len(governanceStore.assignments) >= maxRoleAssignments {
			governanceStore.mu.Unlock()
			http.Error(w, `{"error":"role directory capacity reached"}`, http.StatusInsufficientStorage)
			return
		}
		created := RoleAssignment{
			Handle:       handle,
			DisplayName:  display,
			Role:         role,
			SafetyTier:   tier,
			Scope:        strings.TrimSpace(req.Scope),
			ApprovalGate: gate,
			Status:       "ACTIVE",
			UpdatedUTC:   now,
		}
		governanceStore.assignments = append(governanceStore.assignments, created)
		governanceStore.mu.Unlock()

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(created)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func handleEnterpriseCatalogue(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		planeFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("plane")))
		tierFilter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("tier")))

		governanceStore.mu.RLock()
		filtered := make([]CoCreatedAsset, 0, len(governanceStore.assets))
		for _, a := range governanceStore.assets {
			if planeFilter != "" && strings.ToLower(a.Plane) != planeFilter {
				continue
			}
			if tierFilter != "" && strings.ToUpper(a.SafetyTier) != tierFilter {
				continue
			}
			filtered = append(filtered, a)
		}
		governanceStore.mu.RUnlock()

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(CatalogueResponse{
			AttributionPolicy: "ALL_DEVICE_AND_CLOUD_ASSETS_CO_CREATED",
			DevCloudProjectID: DevCloudGCPProjectID,
			DevCloudSiteURL:   DevCloudFirebaseSite,
			MasterSheetID:     MasterCatalogueSheet,
			TotalAssets:       len(filtered),
			FilterPlane:       planeFilter,
			FilterTier:        tierFilter,
			Assets:            filtered,
			Status:            "COCREATED_CATALOGUE_ACTIVE",
		})

	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, maxRBACBodyBytes)
		var req CatalogueRegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid json payload"}`, http.StatusBadRequest)
			return
		}
		id := strings.TrimSpace(req.ID)
		plane := strings.ToLower(strings.TrimSpace(req.Plane))
		name := strings.TrimSpace(req.Name)
		ident := strings.TrimSpace(req.Identifier)
		if id == "" || plane == "" || name == "" || ident == "" {
			http.Error(w, `{"error":"id, plane, name, and identifier are required"}`, http.StatusUnprocessableEntity)
			return
		}
		tier := strings.ToUpper(strings.TrimSpace(req.SafetyTier))
		if tier == "" {
			tier = "CATALOGUE"
		}
		if !validSafetyTiers[tier] {
			http.Error(w, `{"error":"invalid safety_tier"}`, http.StatusUnprocessableEntity)
			return
		}
		state := strings.TrimSpace(req.VerificationState)
		if state == "" {
			state = "CATALOGUED"
		}
		now := time.Now().UTC().Format(time.RFC3339)

		governanceStore.mu.Lock()
		for i := range governanceStore.assets {
			if governanceStore.assets[i].ID == id {
				governanceStore.assets[i].Plane = plane
				governanceStore.assets[i].Name = name
				governanceStore.assets[i].Identifier = ident
				governanceStore.assets[i].Attribution = "co-created"
				governanceStore.assets[i].SafetyTier = tier
				governanceStore.assets[i].VerificationState = state
				governanceStore.assets[i].Notes = strings.TrimSpace(req.Notes)
				governanceStore.assets[i].CataloguedUTC = now
				updated := governanceStore.assets[i]
				governanceStore.mu.Unlock()

				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(updated)
				return
			}
		}

		if len(governanceStore.assets) >= maxCatalogueAssets {
			governanceStore.mu.Unlock()
			http.Error(w, `{"error":"catalogue capacity reached"}`, http.StatusInsufficientStorage)
			return
		}
		created := CoCreatedAsset{
			ID:                id,
			Plane:             plane,
			Name:              name,
			Identifier:        ident,
			Attribution:       "co-created",
			SafetyTier:        tier,
			VerificationState: state,
			Notes:             strings.TrimSpace(req.Notes),
			CataloguedUTC:     now,
		}
		governanceStore.assets = append(governanceStore.assets, created)
		governanceStore.mu.Unlock()

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(created)

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}
