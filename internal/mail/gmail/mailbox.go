package gmail

import (
	"context"
	"errors"

	"github.com/tahminator/eml/internal/mail"
)

var errNotImplemented = errors.New("not implemented")

var _ mail.MailProvider = (*Provider)(nil)

func (p *Provider) Sync(ctx context.Context, account mail.Account, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
	return mail.SyncCursor{}, errNotImplemented
}

func (p *Provider) Body(ctx context.Context, account mail.Account, message mail.MessageRef) (mail.RemoteBody, error) {
	return mail.RemoteBody{}, errNotImplemented
}

func (p *Provider) Attachment(ctx context.Context, account mail.Account, message mail.MessageRef, attachmentExternalID string) ([]byte, error) {
	return nil, errNotImplemented
}

func (p *Provider) Modify(ctx context.Context, account mail.Account, request mail.ModifyRequest) error {
	return errNotImplemented
}

func (p *Provider) Send(ctx context.Context, account mail.Account, message mail.Outgoing) (mail.SentMessage, error) {
	return mail.SentMessage{}, errNotImplemented
}

func (p *Provider) SaveDraft(ctx context.Context, account mail.Account, draft mail.DraftRequest) (string, error) {
	return "", errNotImplemented
}

func (p *Provider) DeleteDraft(ctx context.Context, account mail.Account, draft mail.DraftRef) error {
	return errNotImplemented
}
