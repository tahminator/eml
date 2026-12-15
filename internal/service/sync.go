package service

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
)

type SyncOutcome string

const (
	SyncOutcomeSynced      SyncOutcome = "synced"
	SyncOutcomeThrottled   SyncOutcome = "throttled"
	SyncOutcomeNeedsReauth SyncOutcome = "needs_reauth"
	SyncOutcomeFailed      SyncOutcome = "failed"
)

type MailboxSyncResult struct {
	MailboxID  uuid.UUID
	Outcome    SyncOutcome
	RetryAfter time.Duration
}

type SyncService struct{}

func (s *SyncService) SyncNow(ctx context.Context, user domain.User, mailboxID *uuid.UUID) ([]MailboxSyncResult, error) {
	return nil, errNotImplemented
}

func (s *SyncService) SyncMailbox(ctx context.Context, user domain.User, mailboxID uuid.UUID) error {
	return errNotImplemented
}
