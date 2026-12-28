package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/AcharaChisomSolomon/chirpy-bootdotdev-go/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handleChirpsCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}
	type chirpParam struct {
		ID        uuid.UUID `json:"id"`
		Body      string    `json:"body"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		UserID    uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong", err)
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	chirp, err := cfg.dbQueries.CreateChirp(
		r.Context(), 
		database.CreateChirpParams{
			Body:   cleanSentence(params.Body),
			UserID: params.UserID,
		},
	)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "could no create chirp", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, chirpParam{
		ID:        chirp.ID,
		Body:      chirp.Body,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		UserID:    chirp.UserID,
	})
}

func cleanSentence(sentence string) string {
	words := strings.Split(sentence, " ")

	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	for i, word := range words {
		if _, ok := badWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
	}

	return strings.Join(words, " ")
}
