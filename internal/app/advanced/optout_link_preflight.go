package advanced

import (
	"context"

	"github.com/warmbly/warmbly/internal/app/unsublink"
	"github.com/warmbly/warmbly/internal/models"
	"github.com/warmbly/warmbly/internal/repository"
)

// optOutLinkAvailable reports whether every sender can mint a reachable opt-out link.
func optOutLinkAvailable(signer *unsublink.Signer, resolve OptOutOriginResolver, campaign *models.Campaign, accounts []models.Email) bool {
	if signer == nil || resolve == nil || !signer.Enabled() {
		return false
	}
	if signer.CanMintOn("") || signer.CanMintOn(resolve(nil, campaign)) {
		return true
	}
	for i := range accounts {
		if !signer.CanMintOn(resolve(&accounts[i], campaign)) {
			return false
		}
	}
	return true
}

// publicOptOutLink resolves the campaign pool for optOutLinkAvailable; checked
// is false when the pool itself could not be read.
func (s *service) publicOptOutLink(ctx context.Context, campaign *models.Campaign) (available, checked bool) {
	pool, err := repository.ResolveCampaignSenderPool(ctx, s.emailRepo, campaign)
	if err != nil {
		return false, false
	}
	return optOutLinkAvailable(s.unsubLinks, s.optOutOrigin, campaign, pool.Accounts), true
}
