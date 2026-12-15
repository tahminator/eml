package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/eml/internal/service"
)

type NotificationSettings struct {
	Previews bool `json:"previews" doc:"Whether notifications show the sender and subject"`
}

type NotificationSettingsOutput struct {
	Body NotificationSettings
}

type PutNotificationSettingsInput struct {
	Body NotificationSettings
}

type NotificationHandler struct {
	notifications *service.NotificationService
}

func NewNotificationHandler(notifications *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifications: notifications}
}

func (h *NotificationHandler) Register(api huma.API) {
	tags := []string{"notifications"}

	huma.Register(api, huma.Operation{
		OperationID: "get-notification-settings",
		Method:      http.MethodGet,
		Path:        "/notifications/settings",
		Summary:     "Notification settings of the signed-in user",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "put-notification-settings",
		Method:      http.MethodPut,
		Path:        "/notifications/settings",
		Summary:     "Save notification settings of the signed-in user",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.put)
}

func (h *NotificationHandler) get(ctx context.Context, _ *struct{}) (*NotificationSettingsOutput, error) {
	previews, err := h.notifications.Previews(ctx, UserFrom(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &NotificationSettingsOutput{Body: NotificationSettings{Previews: previews}}, nil
}

func (h *NotificationHandler) put(ctx context.Context, input *PutNotificationSettingsInput) (*NotificationSettingsOutput, error) {
	if err := h.notifications.SetPreviews(ctx, UserFrom(ctx).ID, input.Body.Previews); err != nil {
		return nil, problem(ctx, err)
	}

	return &NotificationSettingsOutput{Body: input.Body}, nil
}
