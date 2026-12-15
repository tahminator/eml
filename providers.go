package main

import (
	"context"
	"errors"

	"github.com/tahminator/eml/internal/mail"
)

var errProviderPending = errors.New("the mail provider does not read mail yet")

type pendingProvider struct {
	mail.Provider
}

func (pendingProvider) Sync(context.Context, mail.Account, mail.SyncRequest, mail.SyncSink) (mail.SyncCursor, error) {
	return mail.SyncCursor{}, errProviderPending
}

func (pendingProvider) Body(context.Context, mail.Account, mail.MessageRef) (mail.RemoteBody, error) {
	return mail.RemoteBody{}, errProviderPending
}

func (pendingProvider) Attachment(context.Context, mail.Account, mail.MessageRef, string) ([]byte, error) {
	return nil, errProviderPending
}

func (pendingProvider) Modify(context.Context, mail.Account, mail.ModifyRequest) error {
	return errProviderPending
}

func (pendingProvider) Send(context.Context, mail.Account, mail.Outgoing) (mail.SentMessage, error) {
	return mail.SentMessage{}, errProviderPending
}

func (pendingProvider) SaveDraft(context.Context, mail.Account, mail.DraftRequest) (string, error) {
	return "", errProviderPending
}

func (pendingProvider) DeleteDraft(context.Context, mail.Account, mail.DraftRef) error {
	return errProviderPending
}
