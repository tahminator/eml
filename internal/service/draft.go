package service

import (
	"context"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
)

type DraftStart struct {
	MailboxID *uuid.UUID
	Mode      domain.DraftMode
	MessageID *uuid.UUID
}

type DraftPage struct {
	Items      []domain.Draft
	NextCursor *string
}

type NewAttachment struct {
	Filename string
	MIMEType string
	Content  []byte
}

type SendResult struct {
	MailboxID uuid.UUID
	ThreadID  *uuid.UUID
}

type DraftService struct{}

func (s *DraftService) List(ctx context.Context, user domain.User, mailboxID *uuid.UUID, cursor string) (DraftPage, error) {
	return DraftPage{}, errNotImplemented
}

func (s *DraftService) Create(ctx context.Context, user domain.User, start DraftStart) (domain.DraftDetail, error) {
	return domain.DraftDetail{}, errNotImplemented
}

func (s *DraftService) Get(ctx context.Context, user domain.User, draftID uuid.UUID) (domain.DraftDetail, error) {
	return domain.DraftDetail{}, errNotImplemented
}

func (s *DraftService) Save(ctx context.Context, user domain.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error) {
	return domain.DraftDetail{}, errNotImplemented
}

func (s *DraftService) Delete(ctx context.Context, user domain.User, draftID uuid.UUID) error {
	return errNotImplemented
}

func (s *DraftService) AddAttachment(ctx context.Context, user domain.User, draftID uuid.UUID, attachment NewAttachment) (domain.DraftAttachment, error) {
	return domain.DraftAttachment{}, errNotImplemented
}

func (s *DraftService) RemoveAttachment(ctx context.Context, user domain.User, draftID, attachmentID uuid.UUID) error {
	return errNotImplemented
}

func (s *DraftService) Send(ctx context.Context, user domain.User, draftID uuid.UUID) (SendResult, error) {
	return SendResult{}, errNotImplemented
}

func (s *DraftService) Contacts(ctx context.Context, user domain.User, query string) ([]domain.Contact, error) {
	return nil, errNotImplemented
}
