package advanced

import (
	"context"
	"testing"

	"github.com/warmbly/warmbly/internal/app/unsublink"
	"github.com/warmbly/warmbly/internal/models"
)

func testOptOutOrigin(account *models.Email, campaign *models.Campaign) string {
	host := ""
	if account != nil && account.TrackingDomainVerified {
		host = account.TrackingDomain
	}
	if campaign != nil && campaign.TrackingDomainVerified {
		host = campaign.TrackingDomain
	}
	if host == "" {
		return ""
	}
	return "https://" + host
}

func TestOptOutLinkAvailable(t *testing.T) {
	verified := models.Email{TrackingDomain: "t.acme.com", TrackingDomainVerified: true}
	plain := models.Email{}
	campaign := &models.Campaign{}

	for _, tc := range []struct {
		name     string
		base     string
		campaign *models.Campaign
		accounts []models.Email
		wantAll  bool
		wantSome bool
	}{
		{name: "localhost API without a verified domain", base: "http://localhost:8080", campaign: campaign, accounts: []models.Email{plain}},
		{name: "public API without a verified domain", base: "https://api.example.com", campaign: campaign, accounts: []models.Email{plain}, wantAll: true, wantSome: true},
		{name: "verified campaign domain", base: "http://localhost:8080", campaign: &models.Campaign{TrackingDomain: "go.acme.com", TrackingDomainVerified: true}, accounts: []models.Email{plain}, wantAll: true, wantSome: true},
		{name: "every sender verified", base: "http://localhost:8080", campaign: campaign, accounts: []models.Email{verified}, wantAll: true, wantSome: true},
		{name: "one sender not verified", base: "http://localhost:8080", campaign: campaign, accounts: []models.Email{verified, plain}, wantSome: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			all, some := optOutLinkAvailability(unsublink.New("secret", tc.base), testOptOutOrigin, tc.campaign, tc.accounts)
			if all != tc.wantAll || some != tc.wantSome {
				t.Fatalf("got all=%v some=%v, want all=%v some=%v", all, some, tc.wantAll, tc.wantSome)
			}
		})
	}
}

func TestPlainTextOptOutPassesWhenNoSenderCanMint(t *testing.T) {
	campaign := &models.Campaign{TextOnly: true}
	settings := models.UnsubscribeSettings{Mode: models.UnsubscribeModeLink}
	recommendations := []string{}

	got := (&service{}).plainTextOptOutCheck(context.Background(), campaign, settings, false, true, &recommendations)
	if !got.Passed {
		t.Fatalf("plain-text check failed although no link can reach the copy: %+v", got)
	}
	if len(recommendations) != 0 {
		t.Fatalf("unexpected recommendations: %v", recommendations)
	}
}
