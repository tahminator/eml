package handler_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/handler"
	"github.com/tahminator/eml/internal/repository"
	"github.com/tahminator/eml/internal/service"
)

type previewUsers struct {
	repository.UserRepository
	previews map[uuid.UUID]bool
}

func (p *previewUsers) PushPreviews(_ context.Context, id uuid.UUID) (bool, error) {
	return p.previews[id], nil
}

func (p *previewUsers) SetPushPreviews(_ context.Context, id uuid.UUID, previews bool) error {
	p.previews[id] = previews

	return nil
}

type noPusher struct{}

func (noPusher) SendToUser(context.Context, uuid.UUID, domain.PushMessage) error {
	return nil
}

func TestNotificationSettings(t *testing.T) {
	user := newUser()
	users := &previewUsers{previews: map[uuid.UUID]bool{user.ID: true}}
	api := newAPI(t, user, handler.NewNotificationHandler(service.NewNotificationService(users, noPusher{}, nil)))

	got := decode[map[string]any](t, api.Get("/api/notifications/settings"))
	if got["previews"] != true {
		t.Errorf("GET previews = %v, want true", got["previews"])
	}

	rec := api.Put("/api/notifications/settings", strings.NewReader(`{"previews":false}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, body %s", rec.Code, rec.Body.String())
	}

	if put := decode[map[string]any](t, rec); put["previews"] != false || users.previews[user.ID] {
		t.Errorf("PUT body %v stored %v, want previews false", put, users.previews[user.ID])
	}

	if got := decode[map[string]any](t, api.Get("/api/notifications/settings")); got["previews"] != false {
		t.Errorf("GET after PUT previews = %v, want false", got["previews"])
	}
}

func TestNotificationSettingsRejectsBadBody(t *testing.T) {
	user := newUser()
	users := &previewUsers{previews: map[uuid.UUID]bool{user.ID: true}}
	api := newAPI(t, user, handler.NewNotificationHandler(service.NewNotificationService(users, noPusher{}, nil)))

	if rec := api.Put("/api/notifications/settings", strings.NewReader(`{"previews":"maybe"}`)); rec.Code != http.StatusUnprocessableEntity || !users.previews[user.ID] {
		t.Errorf("status = %d, want %d and no change", rec.Code, http.StatusUnprocessableEntity)
	}
}
