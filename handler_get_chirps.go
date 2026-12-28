package main

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)


func (cfg *apiConfig) handleGetChirps(w http.ResponseWriter, r *http.Request) {
	type chirpParam struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}

	chirps, err := cfg.dbQueries.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not get chirps", err)
		return
	}

	output := make([]chirpParam, 0, len(chirps))
	for _, chirp := range chirps {
		output = append(output, chirpParam{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}
	respondWithJSON(w, http.StatusOK, output)
}
