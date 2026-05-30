package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"atproto-did-explorer/internal/repo"

	"github.com/bluesky-social/indigo/atproto/syntax"
)

func DescribeRepo(reader *repo.Reader) http.HandlerFunc {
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
				"error": "invalid DID: " + err.Error(),
				"input": didStr,
			})
			return
		}

		ctx, cancel := contextWithTimeout(r)
		defer cancel()

		result, err := reader.DescribeRepo(ctx, did)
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

func ListRecords(reader *repo.Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		didStr := r.PathValue("did")
		collection := r.PathValue("collection")

		if didStr == "" || collection == "" {
			http.Error(w, "missing did or collection", http.StatusBadRequest)
			return
		}

		did, err := syntax.ParseDID(didStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "invalid DID: " + err.Error(),
			})
			return
		}

		limit := 50
		if l := r.URL.Query().Get("limit"); l != "" {
			if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 100 {
				limit = parsed
			}
		}
		cursor := r.URL.Query().Get("cursor")

		ctx, cancel := contextWithTimeout(r)
		defer cancel()

		result, err := reader.ListRecords(ctx, did, collection, limit, cursor)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{
				"error": err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func GetRecord(reader *repo.Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		didStr := r.PathValue("did")
		collection := r.PathValue("collection")
		rkey := r.PathValue("rkey")

		if didStr == "" || collection == "" || rkey == "" {
			http.Error(w, "missing did, collection, or rkey", http.StatusBadRequest)
			return
		}

		did, err := syntax.ParseDID(didStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "invalid DID: " + err.Error(),
			})
			return
		}

		ctx, cancel := contextWithTimeout(r)
		defer cancel()

		result, err := reader.GetRecord(ctx, did, collection, rkey)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{
				"error": err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func contextWithTimeout(r *http.Request) (context.Context, func()) {
	return r.Context(), func() {}
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
