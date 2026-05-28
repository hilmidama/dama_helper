package main

import (
	"log"
	"net/http"
	"os"

	appdb "dama-helper/db"
	"dama-helper/handlers"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	if err := appdb.Init(); err != nil {
		log.Fatalf("DB init failed: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/config", handlers.ConfigHandler)
	mux.HandleFunc("/api/jira/my-tickets", handlers.GetMyTickets)
	mux.HandleFunc("/api/jira/search", handlers.SearchTickets)
	mux.HandleFunc("/api/jira/stories", handlers.GetStories)
	mux.HandleFunc("/api/jira/link-types", handlers.GetLinkTypes)
	mux.HandleFunc("/api/jira/link", handlers.LinkTicket)
	mux.HandleFunc("/api/jira/ticket/", handlers.GetTicket)
	mux.HandleFunc("/api/jira/advice", handlers.GetAdvice)
	mux.HandleFunc("/api/oncall/sync", handlers.StartSync)
	mux.HandleFunc("/api/oncall/sync/status", handlers.SyncStatus)
	mux.HandleFunc("/api/oncall/search", handlers.SearchOnCall)
	mux.HandleFunc("/api/oncall/explain", handlers.ExplainOnCall)
	mux.HandleFunc("/api/oncall/debug", handlers.DebugSync)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Dama Helper backend running on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, corsMiddleware(mux)))
}
