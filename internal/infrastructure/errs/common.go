package errs

import (
	"errors"
	"net/http"

	"gorm.io/gorm"
)

func NewDatabaseError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return New(http.StatusBadRequest, http.StatusText(http.StatusBadRequest), err)
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return New(http.StatusBadRequest, http.StatusText(http.StatusBadRequest), err)
	case errors.Is(err, gorm.ErrRecordNotFound):
		return New(http.StatusNotFound, http.StatusText(http.StatusNotFound), err)
	default:
		return New(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err)
	}
}
