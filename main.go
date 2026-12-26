package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/AcharaChisomSolomon/chirpy-bootdotdev-go/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)


type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *database.Queries
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) resetMetrics() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		cfg.fileserverHits.Store(0)
		w.WriteHeader(200)
	})
}

func main() {
	godotenv.Load()
	dbURL        := os.Getenv("DB_URL")
	apicfg       := apiConfig{}
	port         := "8080"
	filepathRoot := "."

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Println("Could not connect to database...")
		return
	}
	apicfg.dbQueries = database.New(db)

	mux         := http.NewServeMux()
	filehandler := http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot)))

	mux.Handle(
		"/app/",
		apicfg.middlewareMetricsInc(filehandler),
	)

	mux.HandleFunc(
		"POST /api/users",
		func(w http.ResponseWriter, r *http.Request) {

		},
	)
	mux.HandleFunc(
		"GET /api/healthz",
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Add("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(200)
			w.Write([]byte("OK"))
		},
	)
	mux.HandleFunc(
		"POST /api/validate_chirp", 
		func(w http.ResponseWriter, r *http.Request) {
			type parameters struct {
				Body string `json:"body"`
			}
			type errorMessage struct {
				Error string `json:"error"`
			}
			type outputParam struct {
				Body string `json:"cleaned_body"`
			}

			decoder := json.NewDecoder(r.Body)
			params  := parameters{}
			err     := decoder.Decode(&params)
			if err != nil {
				errorMsg := errorMessage{ Error: "Something went wrong" }
				data, err := json.Marshal(errorMsg)
				if err != nil {
					fmt.Printf("Error marshalling JSON: %s\n", err)
					w.WriteHeader(500)
					return
				}
				fmt.Printf("Error decoding request body: %s\n", err)
				w.Header().Add("Content-Type", "application/json")
				w.WriteHeader(400)
				w.Write(data)
				return
			}

			if len(params.Body) > 140 {
				errorMsg := errorMessage{ Error: "Chirp is too long" }
				data, err := json.Marshal(errorMsg)
				if err != nil {
					fmt.Printf("Error marshalling JSON: %s\n", err)
					w.WriteHeader(500)
					return
				}
				fmt.Println("Chirp is too long")
				w.Header().Add("Content-Type", "application/json")
				w.WriteHeader(400)
				w.Write(data)
				return
			}

			body          := params.Body
			words         := strings.Split(body, " ")
			cleaned_words := []string{}
			for _, word := range words {
				if strings.Trim(word, " ") != "" {
					word_ := strings.ToLower(word)
					if word_ == "kerfuffle" || word_ == "sharbert" || word_ == "fornax" {
						cleaned_words = append(cleaned_words, "****")
					} else {
						cleaned_words = append(cleaned_words, word)
					}
				}
			}
			cleanedBody := strings.Join(cleaned_words, " ")

			output := outputParam{ Body: cleanedBody }
			data, err := json.Marshal(output)
			if err != nil {
				fmt.Printf("Error marshalling JSON: %s", err)
				w.WriteHeader(500)
				return
			}
			w.Header().Add("Content-Type", "application/json")
			w.WriteHeader(200)
			w.Write(data)
		},
	)

	mux.Handle(
		"POST /admin/reset",
		apicfg.resetMetrics(),
	)
	mux.HandleFunc(
		"GET /admin/metrics",
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Add("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(200)
			fmt.Fprintf(
				w,
				`<html>
					<body>
						<h1>Welcome, Chirpy Admin</h1>
						<p>Chirpy has been visited %d times!</p>
					</body>
				</html>`,
				apicfg.fileserverHits.Load(),
			)
		},
	)

	server := &http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
