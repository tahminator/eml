package mcpserver

import (
	"testing"
	"time"
)

func TestDateRange(t *testing.T) {
	now := time.Date(2026, 6, 15, 13, 0, 0, 0, time.UTC)
	lookback := 30 * 24 * time.Hour

	tests := map[string]struct {
		from, to string
		wantFrom string
		wantTo   string
		wantErr  bool
	}{
		"defaults":         {wantFrom: "2026-05-16", wantTo: "2026-06-15"},
		"explicit":         {from: "2026-01-01", to: "2026-01-31", wantFrom: "2026-01-01", wantTo: "2026-01-31"},
		"from after to":    {from: "2026-02-01", to: "2026-01-31", wantErr: true},
		"bad from":         {from: "yesterday", wantErr: true},
		"bad to":           {to: "tomorrow", wantErr: true},
		"span over 5 year": {from: "2010-01-01", to: "2026-01-01", wantErr: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			from, to, err := dateRange(tt.from, tt.to, now, lookback)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			if formatDate(from) != tt.wantFrom || formatDate(to) != tt.wantTo {
				t.Errorf("range = %s..%s, want %s..%s", formatDate(from), formatDate(to), tt.wantFrom, tt.wantTo)
			}
		})
	}
}

func TestParseIDs(t *testing.T) {
	ids, err := parseIDs("mailbox_ids", []string{"0198d3a2-6b1e-7c34-8a21-5f9d7e3b2c10"})
	if err != nil || len(ids) != 1 {
		t.Fatalf("ids = %v, err = %v", ids, err)
	}

	if _, err := parseIDs("mailbox_ids", []string{"nope"}); err == nil {
		t.Error("invalid ID accepted")
	}

	tooMany := make([]string, maxFilterListSize+1)

	if _, err := parseIDs("mailbox_ids", tooMany); err == nil {
		t.Error("oversized list accepted")
	}
}

func TestFormatOptionalTime(t *testing.T) {
	if formatOptionalTime(nil) != nil {
		t.Error("nil time formatted")
	}

	at := time.Date(2026, 6, 15, 13, 0, 0, 0, time.FixedZone("x", 3600))

	if got := formatOptionalTime(&at); got == nil || *got != "2026-06-15T12:00:00Z" {
		t.Errorf("got %v", got)
	}
}
