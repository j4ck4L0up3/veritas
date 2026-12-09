package handlers

import (
	"github.com/j4ck4L0up3/veritas/db"
	"github.com/j4ck4L0up3/veritas/internal/config"
	// "github.com/j4ck4L0up3/veritas/internal/helpers"
	// "encoding/json/v2"
	"github.com/j4ck4L0up3/veritas/internal/logger"
	"net/http"
)

func PutManifestHandler(lgr logger.Logger, qry *db.Queries, cfg *config.Config) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Body == nil {
				return
			}

		},
	)
}
