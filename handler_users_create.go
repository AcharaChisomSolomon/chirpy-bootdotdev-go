package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AcharaChisomSolomon/chirpy-bootdotdev-go/internal/auth"
	"github.com/AcharaChisomSolomon/chirpy-bootdotdev-go/internal/database"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handleUsersCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	type output struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	params := parameters{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	passwordHash, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(
			w, 
			http.StatusInternalServerError, 
			"Couldn't hash user password", 
			err,
		)
		return
	}

	user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: passwordHash,
	})
	if err != nil {
		respondWithError(
			w, 
			http.StatusInternalServerError, 
			"Couldn't create user", 
			err,
		)
		return
	}

	respondWithJSON(w, http.StatusCreated, output{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
}
