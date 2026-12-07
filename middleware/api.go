package middleware

import (
	"github.com/HELP-Studio-D/mrc/internal/core"
)

type API struct{}

func (API) Logger() core.HandlerFunc {
    return Logger()
}

func (API) Recovery() core.HandlerFunc {
    return Recovery()
}