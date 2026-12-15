package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/repository"
)

type notifyUsers struct {
	repository.UserRepository
	previews bool
	err      error
	saved    *bool
}

func (u *notifyUsers) PushPreviews(context.Context, uuid.UUID) (bool, error) {
	return u.previews, u.err
}

func (u *notifyUsers) SetPushPreviews(_ context.Context, _ uuid.UUID, previews bool) error {
	u.saved = &previews

	return u.err
}

type recordingPusher struct {
	sent []domain.PushMessage
	err  error
}

func (r *recordingPusher) SendToUser(_ context.Context, _ uuid.UUID, message domain.PushMessage) error {
	r.sent = append(r.sent, message)

	return r.err
}

type fixedUnread struct {
	count int
	err   error
}

func (f fixedUnread) InboxUnread(context.Context, uuid.UUID) (int, error) {
	return f.count, f.err
}

var notifyNow = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func notifyMailbox() domain.Mailbox {
	return domain.Mailbox{ID: uuid.New(), UserID: uuid.New(), Email: "work@company.com", Notify: true}
}

func inboxMessage(thread string, age time.Duration) NewInboxMessage {
	return NewInboxMessage{
		ThreadID:   thread,
		FromName:   "Grace Hopper",
		FromEmail:  "grace@example.com",
		Subject:    "Compiler " + thread,
		ReceivedAt: notifyNow.Add(-age),
	}
}

func newNotifier(users *notifyUsers, pusher *recordingPusher, unread UnreadCounter) *NotificationService {
	service := NewNotificationService(users, pusher, unread)
	service.now = func() time.Time { return notifyNow }

	return service
}

func TestNotifyNewSelection(t *testing.T) {
	read := inboxMessage("read", time.Minute)
	read.IsRead = true

	tests := []struct {
		name      string
		firstSync bool
		notify    bool
		messages  []NewInboxMessage
		want      int
	}{
		{name: "first sync never notifies", firstSync: true, notify: true, messages: []NewInboxMessage{inboxMessage("a", time.Minute)}},
		{name: "muted mailbox", notify: false, messages: []NewInboxMessage{inboxMessage("a", time.Minute)}},
		{name: "old mail", notify: true, messages: []NewInboxMessage{inboxMessage("a", 2*time.Hour)}},
		{name: "read mail", notify: true, messages: []NewInboxMessage{read}},
		{name: "recent unread", notify: true, messages: []NewInboxMessage{inboxMessage("a", 59*time.Minute)}, want: 1},
		{name: "mixed", notify: true, messages: []NewInboxMessage{read, inboxMessage("old", 3*time.Hour), inboxMessage("a", time.Minute)}, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pusher := &recordingPusher{}
			mailbox := notifyMailbox()
			mailbox.Notify = tt.notify

			if err := newNotifier(&notifyUsers{previews: true}, pusher, nil).NotifyNew(context.Background(), mailbox, tt.firstSync, tt.messages); err != nil {
				t.Fatalf("NotifyNew() error = %v", err)
			}

			if len(pusher.sent) != tt.want {
				t.Errorf("sent %d notifications, want %d", len(pusher.sent), tt.want)
			}
		})
	}
}

func TestNotifyNewGroupsByThread(t *testing.T) {
	pusher := &recordingPusher{}
	older := inboxMessage("t1", 10*time.Minute)
	older.Subject = "first"
	newer := inboxMessage("t1", time.Minute)
	newer.Subject = "second"

	err := newNotifier(&notifyUsers{previews: true}, pusher, nil).NotifyNew(context.Background(), notifyMailbox(), false, []NewInboxMessage{older, newer, inboxMessage("t2", 5*time.Minute)})
	if err != nil {
		t.Fatalf("NotifyNew() error = %v", err)
	}

	if len(pusher.sent) != 2 {
		t.Fatalf("sent %d, want 2", len(pusher.sent))
	}

	first := pusher.sent[0]
	if first.Tag != "t1" || first.URL != "/threads/t1" || first.Title != "Grace Hopper" || first.Body != "second" {
		t.Errorf("first = %+v, want the newest message of thread t1", first)
	}
}

func TestNotifyNewSummaryThreshold(t *testing.T) {
	tests := []struct {
		name    string
		threads int
		extra   bool
		want    int
	}{
		{name: "five threads stay separate", threads: 5, want: 5},
		{name: "six threads summarize", threads: 6, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var messages []NewInboxMessage

			for i := range tt.threads {
				messages = append(messages, inboxMessage(string(rune('a'+i)), time.Duration(i+1)*time.Minute))
			}

			messages = append(messages, inboxMessage("a", 30*time.Second))

			pusher := &recordingPusher{}
			mailbox := notifyMailbox()

			if err := newNotifier(&notifyUsers{previews: true}, pusher, nil).NotifyNew(context.Background(), mailbox, false, messages); err != nil {
				t.Fatalf("NotifyNew() error = %v", err)
			}

			if len(pusher.sent) != tt.want {
				t.Fatalf("sent %d, want %d", len(pusher.sent), tt.want)
			}

			if tt.want == 1 {
				got := pusher.sent[0]
				if got.Body != "7 new messages in work@company.com" || got.Tag != "mailbox-"+mailbox.ID.String() || got.URL != "/" {
					t.Errorf("summary = %+v", got)
				}
			}
		})
	}
}

func TestNotifyNewSenderFallbackAndPreviewsOff(t *testing.T) {
	noName := inboxMessage("a", time.Minute)
	noName.FromName = " "

	t.Run("falls back to the address", func(t *testing.T) {
		pusher := &recordingPusher{}

		if err := newNotifier(&notifyUsers{previews: true}, pusher, nil).NotifyNew(context.Background(), notifyMailbox(), false, []NewInboxMessage{noName}); err != nil {
			t.Fatal(err)
		}

		if pusher.sent[0].Title != "grace@example.com" {
			t.Errorf("title = %q, want the sender address", pusher.sent[0].Title)
		}
	})

	t.Run("previews off hides sender and subject", func(t *testing.T) {
		pusher := &recordingPusher{}

		if err := newNotifier(&notifyUsers{previews: false}, pusher, nil).NotifyNew(context.Background(), notifyMailbox(), false, []NewInboxMessage{inboxMessage("a", time.Minute)}); err != nil {
			t.Fatal(err)
		}

		got := pusher.sent[0]
		if got.Title != "New message" || got.Body != "work@company.com" || got.Tag != "a" || got.URL != "/threads/a" {
			t.Errorf("message = %+v", got)
		}
	})
}

func TestNotifyNewBadge(t *testing.T) {
	messages := []NewInboxMessage{inboxMessage("a", time.Minute)}

	tests := []struct {
		name   string
		unread UnreadCounter
		want   *int
	}{
		{name: "nil counter omits the badge"},
		{name: "counter sets the badge", unread: fixedUnread{count: 9}, want: new(9)},
		{name: "counter error omits the badge", unread: fixedUnread{err: errors.New("down")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pusher := &recordingPusher{}

			if err := newNotifier(&notifyUsers{previews: true}, pusher, tt.unread).NotifyNew(context.Background(), notifyMailbox(), false, messages); err != nil {
				t.Fatal(err)
			}

			got := pusher.sent[0].Badge

			if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
				t.Errorf("badge = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNotifyNewPayloadHasNoBodyText(t *testing.T) {
	pusher := &recordingPusher{}

	if err := newNotifier(&notifyUsers{previews: true}, pusher, fixedUnread{count: 2}).NotifyNew(context.Background(), notifyMailbox(), false, []NewInboxMessage{inboxMessage("a", time.Minute)}); err != nil {
		t.Fatal(err)
	}

	message := pusher.sent[0]
	encoded, err := json.Marshal(pushPayload{Title: message.Title, Body: message.Body, Tag: message.Tag, URL: message.URL, Badge: message.Badge})
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}

	for key := range fields {
		switch key {
		case "title", "body", "tag", "url", "badge":
		default:
			t.Errorf("unexpected payload field %q", key)
		}
	}

	if fields["badge"] != float64(2) {
		t.Errorf("badge = %v, want 2", fields["badge"])
	}

	if strings.Contains(string(encoded), "Compiler a body") {
		t.Errorf("payload %s leaked body text", encoded)
	}
}

func TestPushPayloadOmitsBadgeWhenNil(t *testing.T) {
	encoded, err := json.Marshal(pushPayload{Title: "t"})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(encoded), "badge") {
		t.Errorf("payload %s includes badge", encoded)
	}
}

func TestNotifyNewReturnsSendError(t *testing.T) {
	pusher := &recordingPusher{err: errors.New("boom")}

	err := newNotifier(&notifyUsers{previews: true}, pusher, nil).NotifyNew(context.Background(), notifyMailbox(), false, []NewInboxMessage{inboxMessage("a", time.Minute)})
	if err == nil {
		t.Error("NotifyNew() error = nil, want the send error")
	}
}
