package main

import (
	"encoding/json"
	"net/http"
)

type VerifiedReviewAnchor struct {
	Rating      string `json:"rating"`
	Headline    string `json:"headline"`
	ReviewID    string `json:"review_id"`
	ReviewURL   string `json:"review_url"`
	HeartCount  int    `json:"heart_count"`
}

type AmazonAccountMatrix struct {
	ProfileName       string                 `json:"profile_name"`
	AccountID         string                 `json:"account_id"`
	IngressLinks      []string               `json:"ingress_links"`
	BioKV             string                 `json:"bio_kv"`
	VerificationToken string                 `json:"verification_token"`
	VerifiedReviews   []VerifiedReviewAnchor `json:"verified_reviews"`
	Status            string                 `json:"status"`
}

var currentAmazonMatrix = AmazonAccountMatrix{
	ProfileName: "GracecoreUOS_stuffnthangz_amazon",
	AccountID:   "amzn1.account.AH6DF3Q6PIAIA66GGWPKMHFCHL6Q",
	IngressLinks: []string{
		"https://a.co/d/03XGkOS3",
		"https://a.co/d/04AAEJt5",
		"https://a.co/d/04GCUrp9",
	},
	BioKV:             "org=GracecoreUniversalOS | handle=@stuffnthangz.go | surface=amazon | node=node001 | pcr0=2eb5c1ef",
	VerificationToken: "ED4B4OvtR8gVTZyrto5f4ak83X1H8wIWnSERAVMHY9s",
	VerifiedReviews: []VerifiedReviewAnchor{
		{
			Rating:     "5 Stars",
			Headline:   "Great case especially for the price",
			ReviewID:   "R2GUO5UKZBXJLD",
			ReviewURL:  "https://amazon.com/gp/customer-reviews/R2GUO5UKZBXJLD?ref=pf_vv_at_pdctrvw_srp",
			HeartCount: 1,
		},
	},
	Status: "TERTIARY_LINK_INGRESS_ACTIVE",
}

func handleAmazonContextMatrix(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(currentAmazonMatrix)
}
