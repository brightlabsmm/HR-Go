package workflowcheck

import (
	"errors"

	"gorm.io/gorm"
)

// ErrStateChanged means another request changed the row after it was read, so the
// conditional update matched nothing and the transaction must be rolled back.
var ErrStateChanged = errors.New("request state changed")

// RequireUpdated returns the error of a conditional update, or ErrStateChanged when it matched no row.
func RequireUpdated(res *gorm.DB) error {
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrStateChanged
	}
	return nil
}
