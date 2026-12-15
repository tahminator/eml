package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/repository"
)

const (
	notifyWindow       = time.Hour
	notifySummaryAbove = 5
	notifyHiddenTitle  = "New message"
)

type NewInboxMessage struct {
	ThreadID   string
	FromName   string
	FromEmail  string
	Subject    string
	ReceivedAt time.Time
	IsRead     bool
}

type UnreadCounter interface {
	InboxUnread(ctx context.Context, userID uuid.UUID) (int, error)
}

type UserPusher interface {
	SendToUser(ctx context.Context, userID uuid.UUID, message domain.PushMessage) error
}

type NotificationService struct {
	users  repository.UserRepository
	pusher UserPusher
	unread UnreadCounter
	now    func() time.Time
}

func NewNotificationService(users repository.UserRepository, pusher UserPusher, unread UnreadCounter) *NotificationService {
	return &NotificationService{users: users, pusher: pusher, unread: unread, now: time.Now}
}

func (s *NotificationService) Previews(ctx context.Context, userID uuid.UUID) (bool, error) {
	previews, err := s.users.PushPreviews(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("read push previews: %w", err)
	}

	return previews, nil
}

func (s *NotificationService) SetPreviews(ctx context.Context, userID uuid.UUID, previews bool) error {
	if err := s.users.SetPushPreviews(ctx, userID, previews); err != nil {
		return fmt.Errorf("save push previews: %w", err)
	}

	return nil
}

func (s *NotificationService) NotifyNew(ctx context.Context, mailbox domain.Mailbox, firstSync bool, messages []NewInboxMessage) error {
	if firstSync || !mailbox.Notify {
		return nil
	}

	threads := s.eligibleThreads(messages)
	if len(threads) == 0 {
		return nil
	}

	previews, err := s.Previews(ctx, mailbox.UserID)
	if err != nil {
		return err
	}

	badge := s.badge(ctx, mailbox.UserID)

	if len(threads) > notifySummaryAbove {
		total := 0

		for _, thread := range threads {
			total += thread.count
		}

		return s.pusher.SendToUser(ctx, mailbox.UserID, domain.PushMessage{
			Title: "eml",
			Body:  fmt.Sprintf("%d new messages in %s", total, mailbox.Email),
			Tag:   "mailbox-" + mailbox.ID.String(),
			URL:   "/",
			Badge: badge,
		})
	}

	var errs []error

	for _, thread := range threads {
		message := domain.PushMessage{
			Title: notifyHiddenTitle,
			Body:  mailbox.Email,
			Tag:   thread.latest.ThreadID,
			URL:   "/threads/" + thread.latest.ThreadID,
			Badge: badge,
		}

		if previews {
			message.Title = senderLabel(thread.latest)
			message.Body = thread.latest.Subject
		}

		if err := s.pusher.SendToUser(ctx, mailbox.UserID, message); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

type notifyThread struct {
	latest NewInboxMessage
	count  int
}

func (s *NotificationService) eligibleThreads(messages []NewInboxMessage) []notifyThread {
	cutoff := s.now().Add(-notifyWindow)
	byThread := map[string]*notifyThread{}

	var order []string

	for _, message := range messages {
		if message.IsRead || message.ThreadID == "" || message.ReceivedAt.Before(cutoff) {
			continue
		}

		thread, ok := byThread[message.ThreadID]
		if !ok {
			byThread[message.ThreadID] = &notifyThread{latest: message, count: 1}
			order = append(order, message.ThreadID)

			continue
		}

		thread.count++

		if message.ReceivedAt.After(thread.latest.ReceivedAt) {
			thread.latest = message
		}
	}

	threads := make([]notifyThread, 0, len(order))

	for _, id := range order {
		threads = append(threads, *byThread[id])
	}

	sort.SliceStable(threads, func(i, j int) bool {
		return threads[i].latest.ReceivedAt.After(threads[j].latest.ReceivedAt)
	})

	return threads
}

func (s *NotificationService) badge(ctx context.Context, userID uuid.UUID) *int {
	if s.unread == nil {
		return nil
	}

	count, err := s.unread.InboxUnread(ctx, userID)
	if err != nil {
		slog.WarnContext(ctx, "count unread for push badge", "err", err)

		return nil
	}

	return &count
}

func senderLabel(message NewInboxMessage) string {
	if name := strings.TrimSpace(message.FromName); name != "" {
		return name
	}

	return message.FromEmail
}
