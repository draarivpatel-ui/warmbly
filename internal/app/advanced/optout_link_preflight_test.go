package advanced

import (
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
		want     bool
	}{
		{name: "localhost API without a verified domain", base: "http://localhost:8080", campaign: campaign, accounts: []models.Email{plain}},
		{name: "public API without a verified domain", base: "https://api.example.com", campaign: campaign, accounts: []models.Email{plain}, want: true},
		{name: "verified campaign domain", base: "http://localhost:8080", campaign: &models.Campaign{TrackingDomain: "go.acme.com", TrackingDomainVerified: true}, accounts: []models.Email{plain}, want: true},
		{name: "every sender verified", base: "http://localhost:8080", campaign: campaign, accounts: []models.Email{verified}, want: true},
		{name: "one sender not verified", base: "http://localhost:8080", campaign: campaign, accounts: []models.Email{verified, plain}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := optOutLinkAvailable(unsublink.New("secret", tc.base), testOptOutOrigin, tc.campaign, func() ([]models.Email, error) {
				return tc.accounts, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
