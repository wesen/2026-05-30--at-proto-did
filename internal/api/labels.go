package api

import (
	"encoding/json"
	"net/http"

	"atproto-did-explorer/internal/labels"

	"github.com/bluesky-social/indigo/atproto/syntax"
)

func GetLabels(fetcher *labels.Fetcher) http.HandlerFunc {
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
			})
			return
		}

		result, err := fetcher.FetchLabels(r.Context(), did)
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
