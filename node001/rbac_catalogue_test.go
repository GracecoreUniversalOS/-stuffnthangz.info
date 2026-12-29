package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func resetGovernanceStore() {
	governanceStore.mu.Lock()
	governanceStore.assignments = defaultRoleAssignments()
	governanceStore.assets = defaultCoCreatedAssets()
	governanceStore.mu.Unlock()
}

func TestHandleEnterpriseRolesAndGuards(t *testing.T) {
	resetGovernanceStore()

	// 1. GET returns active directory
	rec := httptest.NewRecorder()
	handleEnterpriseRoles(rec, httptest.NewRequest(http.MethodGet, "/api/enterprise/roles", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET expected 200, got %d", rec.Code)
	}
	var dir RoleDirectoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &dir); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !dir.AuthorityImmutable || dir.DevCloudProjectID != DevCloudGCPProjectID || len(dir.Assignments) < 5 {
		t.Fatalf("unexpected role directory: %+v", dir)
	}

	// 2. POST creates new assignable role cleanly
	body := `{"handle":"safety.sim@stuffnthangz.go","display_name":"Life-Critical Sim","role":"ROLE_SAFETY_AUDITOR","safety_tier":"LIFE_CRITICAL","scope":"Sim verification"}`
	postRec := httptest.NewRecorder()
	handleEnterpriseRoles(postRec, httptest.NewRequest(http.MethodPost, "/api/enterprise/roles", bytes.NewBufferString(body)))
	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST expected 201, got %d: %s", postRec.Code, postRec.Body.String())
	}

	// 3. POST must block privilege escalation to ROLE_AUTHORITY (403)
	escRec := httptest.NewRecorder()
	handleEnterpriseRoles(escRec, httptest.NewRequest(http.MethodPost, "/api/enterprise/roles", bytes.NewBufferString(`{"handle":"attacker","role":"ROLE_AUTHORITY"}`)))
	if escRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 blocking ROLE_AUTHORITY grant, got %d", escRec.Code)
	}

	// 4. POST must block overwriting existing ROLE_AUTHORITY principal (403)
	overRec := httptest.NewRecorder()
	handleEnterpriseRoles(overRec, httptest.NewRequest(http.MethodPost, "/api/enterprise/roles", bytes.NewBufferString(`{"handle":"SHIVA_0x186","role":"ROLE_OBSERVER"}`)))
	if overRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 blocking SHIVA_0x186 mutation, got %d", overRec.Code)
	}

	// 5. Unknown role rejected (422)
	badRec := httptest.NewRecorder()
	handleEnterpriseRoles(badRec, httptest.NewRequest(http.MethodPost, "/api/enterprise/roles", bytes.NewBufferString(`{"handle":"x","role":"ROLE_FAKE"}`)))
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for unknown role, got %d", badRec.Code)
	}
}

func TestHandleEnterpriseCatalogueFilteringAndRegistration(t *testing.T) {
	resetGovernanceStore()

	// 1. Filter by tier=LIFE_CRITICAL
	rec := httptest.NewRecorder()
	handleEnterpriseCatalogue(rec, httptest.NewRequest(http.MethodGet, "/api/enterprise/catalogue?tier=LIFE_CRITICAL", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET expected 200, got %d", rec.Code)
	}
	var cat CatalogueResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &cat); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if cat.TotalAssets == 0 {
		t.Fatalf("expected at least 1 LIFE_CRITICAL asset")
	}
	for _, a := range cat.Assets {
		if a.SafetyTier != "LIFE_CRITICAL" || a.Attribution != "co-created" {
			t.Fatalf("unexpected filtered asset: %+v", a)
		}
	}

	// 2. Register new co-created device asset
	postBody := `{"id":"device-pixel-sensor","plane":"debian","name":"Sensor Bridge","identifier":"local://sensor0","safety_tier":"LIFE_CRITICAL","notes":"Co-created telemetry bridge"}`
	postRec := httptest.NewRecorder()
	handleEnterpriseCatalogue(postRec, httptest.NewRequest(http.MethodPost, "/api/enterprise/catalogue", bytes.NewBufferString(postBody)))
	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST expected 201, got %d: %s", postRec.Code, postRec.Body.String())
	}
	var created CoCreatedAsset
	if err := json.Unmarshal(postRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("invalid created json: %v", err)
	}
	if created.Attribution != "co-created" || created.ID != "device-pixel-sensor" {
		t.Fatalf("unexpected created asset: %+v", created)
	}
}
