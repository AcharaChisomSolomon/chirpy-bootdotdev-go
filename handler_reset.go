package main

import (
	"log"
	"net/http"
)

func (cfg *apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(
			w,
			http.StatusForbidden,
			"only works in 'development' mode and not in production",
			nil,
		)
		return
	}

	cfg.fileserverHits.Store(0)

	err := cfg.dbQueries.DeleteUsers(r.Context())
	if err != nil {
		respondWithError(
			w,
			http.StatusInternalServerError,
			"could not delete users",
			err,
		)
		return
	}

	log.Println("All users deleted successfully!")
	w.WriteHeader(http.StatusOK)
}
