package main


import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)


type apiConfig struct {
	fileserverHits atomic.Int32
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
	apicfg := apiConfig{}
	port := "8080"
	filepathRoot := "."

	mux := http.NewServeMux()
	filehandler := http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot)))

	mux.Handle(
		"/app/",
		apicfg.middlewareMetricsInc(filehandler),
	)
	mux.Handle(
		"POST /reset",
		apicfg.resetMetrics(),
	)
	mux.HandleFunc(
		"GET /healthz",
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Add("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(200)
			w.Write([]byte("OK"))
		},
	)
	mux.HandleFunc(
		"GET /metrics",
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Add("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(200)
			fmt.Fprintf(w, "Hits: %v", apicfg.fileserverHits.Load())
		},
	)


	server := &http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
