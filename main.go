package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/AcharaChisomSolomon/chirpy-bootdotdev-go/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL must be set")
	}
	log.Println("DBURL set!!!")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}
	log.Println("Database Opened!!!")
	if err := db.Ping(); err != nil {
		log.Fatalf("Error connecting to database: %s", err)
	}
	log.Println("Database Connected!!!")

	apiCfg := &apiConfig{}
	apiCfg.platform = os.Getenv("PLATFORM")
	port := "8080"
	filepathRoot := "."
	apiCfg.dbQueries = database.New(db)

	mux := http.NewServeMux()
	filehandler := http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot)))

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(filehandler))

	mux.HandleFunc("POST /api/users", apiCfg.handleUsersCreate)
	mux.HandleFunc("GET /api/healthz", handleReadiness)
	mux.HandleFunc("POST /api/validate_chirp", handleChirpsValidate)

	mux.HandleFunc("POST /admin/reset", apiCfg.handleReset)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handleMetrics)

	server := &http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Server running on port: %s\n", port)
	log.Fatal(server.ListenAndServe())
}
