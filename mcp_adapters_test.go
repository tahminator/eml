package main

import (
	"errors"
	"testing"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/mcpserver"
	"github.com/tahminator/eml/internal/service"
)

func TestMCPAdaptersForwardToTheServices(t *testing.T) {
	messages := newMCPMessages(&service.MessageService{})
	drafts := newMCPDrafts(&service.DraftService{})
	user := domain.User{ID: uuid.New()}

	calls := map[string]error{}

	_, calls["search"] = messages.SearchThreads(t.Context(), user, mcpserver.SearchRequest{})
	_, calls["thread"] = messages.Thread(t.Context(), user, uuid.New())
	_, calls["body"] = messages.Body(t.Context(), user, uuid.New(), false)
	_, calls["unread"] = messages.UnreadCounts(t.Context(), user)
	_, calls["new"] = drafts.NewDraft(t.Context(), user, nil)
	_, calls["get"] = drafts.GetDraft(t.Context(), user, uuid.New())
	_, calls["save"] = drafts.SaveDraft(t.Context(), user, uuid.New(), 1, domain.DraftContent{})

	for name, err := range calls {
		if err == nil || errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%s = %v, want the service's error", name, err)
		}
	}
}
