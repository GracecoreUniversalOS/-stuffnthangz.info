package main

import (
	"encoding/json"
	"net/http"
	"time"
)

const (
	EnterpriseBusinessSuiteVersion = "v3.5.0-BUSINESS-SUITE"
	PrimaryAdminEmail              = "ansun@stuffnthangz.info"
	RecoveryAdminEmail             = "ansunperrycomm@gmail.com"
	ForensicWALSink                = "4n6.y'all.forensics@stuffnthangz.go"
	GoogleDNSVerification          = "google-site-verification=ED4B4OvtR8gVTZyrto5f4ak83X1H8wlWnSERAVMHY9s"
	AwsSSOInstanceID               = "ssoins-7223943ffa20f320"
	AwsSpokeAccountID              = "475218104633"
	SuiteAuthority                 = "coadmin_antigravity@stuffnthangz.info"
	SuiteLedgerAnchor              = "94adf1fda1d8fd0102ce3b9448715cdc7ab97de4b527b6dde0cecb08bfb76f18"
)

type BusinessIdentity struct {
	PrimaryEmail  string `json:"primary_email"`
	RecoveryEmail string `json:"recovery_email"`
	OrgUnitPath   string `json:"org_unit_path"`
	Status        string `json:"status"`
	LastSignInTs  int64  `json:"last_sign_in_ts"`
}

type EnterpriseSuiteConfig struct {
	Authority       string           `json:"authority"`
	LedgerAnchor    string           `json:"ledger_anchor"`
	IdentityRecord  BusinessIdentity `json:"identity_record"`
	DnsVerification string           `json:"dns_verification_token"`
	AwsSSOInstance  string           `json:"aws_sso_instance_id"`
	AwsAccountID    string           `json:"aws_account_id"`
	ForensicSink    string           `json:"forensic_wal_sink"`
}

var globalSuiteConfig = EnterpriseSuiteConfig{
	Authority:    SuiteAuthority,
	LedgerAnchor: SuiteLedgerAnchor,
	IdentityRecord: BusinessIdentity{
		PrimaryEmail:  PrimaryAdminEmail,
		RecoveryEmail: RecoveryAdminEmail,
		OrgUnitPath:   "/",
		Status:        "ACTIVE_INTELLIGENCE_BY_DEFINITION",
		LastSignInTs:  time.Now().Unix(),
	},
	DnsVerification: GoogleDNSVerification,
	AwsSSOInstance:  AwsSSOInstanceID,
	AwsAccountID:    AwsSpokeAccountID,
	ForensicSink:    ForensicWALSink,
}

func handleEnterpriseSuiteProvisioning(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(globalSuiteConfig)
}
