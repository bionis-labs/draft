package desktop

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/bionis-labs/draft/domain"
)

const (
	messageNotFound      = "That page no longer exists."
	messageConflict      = "That page changed somewhere else. Try again."
	messageInvalid       = "That request was not valid."
	messagePicker        = "The file picker could not open."
	messageShortcutTaken = "That shortcut is taken by another app or by the system. Try another one."
	messageInternal      = "Something went wrong. Your pages are untouched."
)

type failures struct {
	logger *slog.Logger
}

func (f failures) userFacing(operation string, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return errors.New(messageNotFound)
	case errors.Is(err, domain.ErrConflict):
		return errors.New(messageConflict)
	case errors.Is(err, domain.ErrInvalid):
		return errors.New(invalidMessage(err))
	}
	f.logger.Error("desktop call failed", "operation", operation, "error", err)
	return errors.New(messageInternal)
}

func invalidMessage(err error) string {
	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return fmt.Sprintf("The %s %s.", validation.Field, validation.Reason)
	}
	return messageInvalid
}
