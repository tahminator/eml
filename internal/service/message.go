package service

import (
	"context"
	"errors"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
)

var errNotImplemented = errors.New("not implemented")

type ThreadListRequest struct {
	MailboxID   *uuid.UUID
	Role        domain.FolderRole
	Query       string
	Unread      bool
	Starred     bool
	Attachments bool
	Cursor      string
}

type ThreadPage struct {
	Items      []domain.ThreadSummary
	NextCursor *string
}

type MessageService struct{}

func (s *MessageService) ListThreads(ctx context.Context, user domain.User, request ThreadListRequest) (ThreadPage, error) {
	return ThreadPage{}, errNotImplemented
}

func (s *MessageService) Thread(ctx context.Context, user domain.User, threadID uuid.UUID) (domain.ThreadDetail, error) {
	return domain.ThreadDetail{}, errNotImplemented
}

func (s *MessageService) UpdateThread(ctx context.Context, user domain.User, threadID uuid.UUID, change domain.ThreadChange) error {
	return errNotImplemented
}

func (s *MessageService) Body(ctx context.Context, user domain.User, messageID uuid.UUID, loadImages bool) (domain.MessageBody, error) {
	return domain.MessageBody{}, errNotImplemented
}

func (s *MessageService) AllowImages(ctx context.Context, user domain.User, email string) error {
	return errNotImplemented
}

func (s *MessageService) UnreadCounts(ctx context.Context, user domain.User) ([]domain.UnreadCount, error) {
	return nil, errNotImplemented
}
