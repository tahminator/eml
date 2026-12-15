package mcpserver

import (
	"time"
	"uuid"
)

const (
	dateLayout        = "2006-01-02"
	maxQuerySpan      = 5 * 366 * 24 * time.Hour
	maxFilterListSize = 100
)

func dateRange(rawFrom, rawTo string, now time.Time, lookback time.Duration) (time.Time, time.Time, error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	to := today

	if rawTo != "" {
		parsed, err := time.Parse(dateLayout, rawTo)
		if err != nil {
			return time.Time{}, time.Time{}, invalidParams("to must be a date like 2026-01-31")
		}

		to = parsed
	}

	from := to.Add(-lookback)

	if rawFrom != "" {
		parsed, err := time.Parse(dateLayout, rawFrom)
		if err != nil {
			return time.Time{}, time.Time{}, invalidParams("from must be a date like 2026-01-01")
		}

		from = parsed
	}

	if from.After(to) {
		return time.Time{}, time.Time{}, invalidParams("from must not be after to")
	}

	if to.Sub(from) > maxQuerySpan {
		return time.Time{}, time.Time{}, invalidParams("the date range may span at most 5 years")
	}

	return from, to, nil
}

func parseIDs(field string, raw []string) ([]uuid.UUID, error) {
	if len(raw) > maxFilterListSize {
		return nil, invalidParams("%s may hold at most %d IDs", field, maxFilterListSize)
	}

	ids := make([]uuid.UUID, 0, len(raw))

	for _, value := range raw {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, invalidParams("%s must contain IDs returned by eml, got %q", field, value)
		}

		ids = append(ids, id)
	}

	return ids, nil
}

func formatDate(t time.Time) string {
	return t.Format(dateLayout)
}

func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}

	formatted := t.UTC().Format(time.RFC3339)

	return &formatted
}
