package mime

import (
	"errors"

	"github.com/tahminator/eml/internal/mail"
)

var ErrNotImplemented = errors.New("mime builder not implemented")

type Options struct {
	BccHeader bool
	MessageID string
}

func Build(message mail.Outgoing, options Options) ([]byte, error) {
	return nil, ErrNotImplemented
}
