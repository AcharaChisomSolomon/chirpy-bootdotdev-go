package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AcharaChisomSolomon/chirpy-bootdotdev-go/internal/auth"
	"github.com/google/uuid"
)


func (cfg *apiConfig) handleUsersLogin(w http.ResponseWriter, r *http.Request) {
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

	user, dbErr := cfg.dbQueries.GetUserByEmail(r.Context(), params.Email)
	if dbErr != nil {
		respondWithError(
			w, 
			http.StatusUnauthorized, "incorrect email or password", dbErr)
			return
	}

	passwordmatch, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if !passwordmatch {
		respondWithError(
			w, 
			http.StatusUnauthorized, "incorrect email or password", err)
			return
	}

	respondWithJSON(w, http.StatusOK, output{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
	})
}
