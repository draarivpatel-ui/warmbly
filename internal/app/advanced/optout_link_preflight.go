package advanced

import (
	"context"

	"github.com/warmbly/warmbly/internal/app/unsublink"
	"github.com/warmbly/warmbly/internal/models"
	"github.com/warmbly/warmbly/internal/repository"
)

// optOutLinkAvailability reports whether all or any sender can mint a reachable opt-out link.
func optOutLinkAvailability(signer *unsublink.Signer, resolve OptOutOriginResolver, campaign *models.Campaign, accounts []models.Email) (all, some bool) {
	if signer == nil || resolve == nil || !signer.Enabled() {
		return false, false
	}
	if signer.CanMintOn("") || signer.CanMintOn(resolve(nil, campaign)) {
		return true, true
	}
	all = true
	for i := range accounts {
		if signer.CanMintOn(resolve(&accounts[i], campaign)) {
			some = true
		} else {
			all = false
		}
	}
	return all, some
}

// publicOptOutLinks resolves the campaign pool for optOutLinkAvailability;
// checked is false when the pool itself could not be read.
func (s *service) publicOptOutLinks(ctx context.Context, campaign *models.Campaign) (all, some, checked bool) {
	pool, err := repository.ResolveCampaignSenderPool(ctx, s.emailRepo, campaign)
	if err != nil {
		return false, false, false
	}
	all, some = optOutLinkAvailability(s.unsubLinks, s.optOutOrigin, campaign, pool.Accounts)
	return all, some, true
}
