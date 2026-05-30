package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"atproto-did-explorer/internal/resolver"
	"atproto-did-explorer/internal/repo"
	"atproto-did-explorer/internal/labels"
	"atproto-did-explorer/internal/embed"
	api "atproto-did-explorer/internal/api"

	"github.com/bluesky-social/indigo/atproto/syntax"
)

func main() {
	dir, err := resolver.NewDirectory()
	if err != nil {
		log.Fatalf("failed to create identity directory: %v", err)
	}

	mux := http.NewServeMux()

	// Repository reader
	repoReader := repo.NewReader(dir.Base())

	// Label fetcher
	labelFetcher := labels.NewFetcher(dir.Base())

	// Firehose manager
	firehoseMgr := api.NewFirehoseManager()

	// API routes
	mux.HandleFunc("GET /api/identity/resolve/{identifier}", resolveIdentity(dir))
	mux.HandleFunc("GET /api/identity/verify/{handle}", verifyHandle(dir))
	mux.HandleFunc("GET /api/identity/did-document/{did}", getDIDDocument(dir))
	mux.HandleFunc("GET /api/repo/describe/{did}", api.DescribeRepo(repoReader))
	mux.HandleFunc("GET /api/repo/records/{did}/{collection}", api.ListRecords(repoReader))
	mux.HandleFunc("GET /api/repo/record/{did}/{collection}/{rkey}", api.GetRecord(repoReader))
	mux.HandleFunc("GET /api/permissions/explain/{scope}", api.ExplainPermission())
	mux.HandleFunc("GET /api/labels/{did}", api.GetLabels(labelFetcher))
	mux.HandleFunc("GET /api/firehose/status", api.FirehoseStatusHandler(firehoseMgr))
	mux.HandleFunc("GET /api/firehose/ws", firehoseMgr.Handler())

	// Health check
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Frontend (embedded)
	mux.Handle("/", embed.Handler())

	addr := ":8090"
	fmt.Printf("AT Protocol DID Explorer starting on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, corsMiddleware(mux)))
}

// corsMiddleware adds CORS headers for development (Vite dev server proxy)
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func resolveIdentity(dir *resolver.Directory) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identifier := r.PathValue("identifier")
		if identifier == "" {
			http.Error(w, "missing identifier", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		result, err := dir.ResolveIdentifier(ctx, identifier)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{
				"error":  err.Error(),
				"input":  identifier,
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func verifyHandle(dir *resolver.Directory) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handleStr := r.PathValue("handle")
		if handleStr == "" {
			http.Error(w, "missing handle", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		result, err := dir.VerifyHandle(ctx, handleStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{
				"error":  err.Error(),
				"handle": handleStr,
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func getDIDDocument(dir *resolver.Directory) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		didStr := r.PathValue("did")
		if didStr == "" {
			http.Error(w, "missing did", http.StatusBadRequest)
			return
		}

		did, err := syntax.ParseDID(didStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": fmt.Sprintf("invalid DID: %v", err),
				"input": didStr,
			})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		result, err := dir.GetDIDDocument(ctx, did)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{
				"error": err.Error(),
				"did":   didStr,
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
