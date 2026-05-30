package labels

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/bluesky-social/indigo/atproto/identity"
	"github.com/bluesky-social/indigo/atproto/syntax"
)

// Label represents a moderation label on an account or content.
type Label struct {
	SourceDID string `json:"src"`    // DID of the labeler
	URI       string `json:"uri"`   // AT-URI of the labeled content
	Value     string `json:"val"`   // Label value
	Negative  bool   `json:"neg"`   // True if this is a negation label
	Signature string `json:"sig"`   // Base64url signature
	CreatedAt string `json:"cts"`   // Creation timestamp
}

// LabelResult is the response for a label query.
type LabelResult struct {
	DID    string  `json:"did"`
	Labels []Label `json:"labels"`
}

// Fetcher queries labels from a labeler service.
type Fetcher struct {
	dir    *identity.BaseDirectory
	client *http.Client
}

// NewFetcher creates a new label fetcher.
func NewFetcher(dir *identity.BaseDirectory) *Fetcher {
	return &Fetcher{
		dir: dir,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchLabels queries labels for a DID.
// Uses the Bluesky official labeler service (mod.bsky.app) which provides
// public read access to labels via the uriPatterns parameter.
func (f *Fetcher) FetchLabels(ctx context.Context, did syntax.DID) (*LabelResult, error) {
	didStr := did.String()

	// Query mod.bsky.app — the official Bluesky labeler, publicly accessible
	result, err := f.queryLabels(ctx, "https://mod.bsky.app", didStr)
	if err == nil {
		return result, nil
	}

	// Fallback: try the user's own PDS (may require auth)
	didDoc, resolveErr := f.dir.ResolveDID(ctx, did)
	if resolveErr != nil {
		return nil, fmt.Errorf("label query failed (%v) and DID resolution failed: %w", err, resolveErr)
	}

	ident := identity.ParseIdentity(didDoc)
	pdsURL := ident.PDSEndpoint()
	if pdsURL == "" {
		return nil, fmt.Errorf("label query failed (%v) and no PDS endpoint found", err)
	}

	pdsResult, pdsErr := f.queryLabelsFromPDS(ctx, pdsURL, didStr)
	if pdsErr != nil {
		return nil, fmt.Errorf("label query from both mod.bsky.app (%v) and PDS (%v) failed", err, pdsErr)
	}

	return pdsResult, nil
}

func (f *Fetcher) queryLabels(ctx context.Context, serviceURL, didStr string) (*LabelResult, error) {
	u := fmt.Sprintf("%s/xrpc/com.atproto.label.queryLabels?uriPatterns=%s",
		serviceURL, url.QueryEscape(fmt.Sprintf("at://%s", didStr)))

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("label service request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("label service %s returned status %d", serviceURL, resp.StatusCode)
	}

	var raw struct {
		Labels []Label `json:"labels"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding label response: %w", err)
	}

	return &LabelResult{
		DID:    didStr,
		Labels: raw.Labels,
	}, nil
}

func (f *Fetcher) queryLabelsFromPDS(ctx context.Context, pdsURL, didStr string) (*LabelResult, error) {
	u := fmt.Sprintf("%s/xrpc/com.atproto.label.queryLabels?uriPatterns=%s",
		pdsURL, url.QueryEscape(fmt.Sprintf("at://%s", didStr)))

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PDS request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PDS returned status %d", resp.StatusCode)
	}

	var raw struct {
		Labels []Label `json:"labels"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding label response: %w", err)
	}

	return &LabelResult{
		DID:    didStr,
		Labels: raw.Labels,
	}, nil
}
