package gmail

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"

	"github.com/tahminator/eml/internal/mail"
	"github.com/tahminator/eml/internal/mail/mime"
)

type Provider struct {
	oauth   *OAuth
	options []option.ClientOption
	build   func(message mail.Outgoing, options mime.Options) ([]byte, error)
}

func NewProvider(oauth *OAuth) *Provider {
	return &Provider{oauth: oauth, build: mime.Build}
}

func (p *Provider) service(ctx context.Context, account mail.Account) (*gmailapi.Service, error) {
	var options []option.ClientOption

	if p.oauth != nil {
		options = append(options, option.WithTokenSource(p.oauth.tokenSource(ctx, account.RefreshToken)))
	}

	service, err := gmailapi.NewService(ctx, append(options, p.options...)...)
	if err != nil {
		return nil, fmt.Errorf("create gmail client: %w", err)
	}

	return service, nil
}

func (p *Provider) Verify(ctx context.Context, account mail.Account) (mail.Identity, error) {
	service, err := p.service(ctx, account)
	if err != nil {
		return mail.Identity{}, err
	}

	profile, err := service.Users.GetProfile("me").Context(ctx).Do()
	if err != nil {
		return mail.Identity{}, classify(err)
	}

	return mail.Identity{Email: profile.EmailAddress}, nil
}

func classify(err error) error {
	var retrieveErr *oauth2.RetrieveError

	if errors.As(err, &retrieveErr) && retrieveErr.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%w: google revoked eml's access", mail.ErrReauthRequired)
	}

	var apiErr *googleapi.Error

	if errors.As(err, &apiErr) && (apiErr.Code == http.StatusUnauthorized || apiErr.Code == http.StatusForbidden) {
		return fmt.Errorf("%w: gmail answered HTTP %d", mail.ErrReauthRequired, apiErr.Code)
	}

	return fmt.Errorf("%w: gmail: %w", mail.ErrUnavailable, err)
}

func isNotFound(err error) bool {
	var apiErr *googleapi.Error

	return errors.As(err, &apiErr) && apiErr.Code == http.StatusNotFound
}

func classifyMessage(err error) error {
	if isNotFound(err) {
		return fmt.Errorf("%w: gmail answered HTTP 404", mail.ErrNotFound)
	}

	return classify(err)
}
