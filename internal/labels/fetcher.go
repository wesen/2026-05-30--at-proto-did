package labels

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/bluesky-social/indigo/atproto/identity"
	"github.com/bluesky-social/indigo/atproto/syntax"
)

// Label represents a moderation label on an account or content.
type Label struct {
	SourceDID string `json:"src"`     // DID of the labeler
	URI       string `json:"uri"`    // AT-URI of the labeled content
	Value     string `json:"val"`    // Label value
	Negative  bool   `json:"neg"`    // True if this is a negation label
	Signature string `json:"sig"`    // Base64url signature
	CreatedAt string `json:"cts"`    // Creation timestamp
}

// LabelResult is the response for a label query.
type LabelResult struct {
	DID    string  `json:"did"`
	Labels []Label `json:"labels"`
}

// Fetcher queries labels from a labeler service or PDS.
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

// FetchLabels queries labels for a DID from the PDS.
func (f *Fetcher) FetchLabels(ctx context.Context, did syntax.DID) (*LabelResult, error) {
	// Resolve DID to get PDS endpoint
	didDoc, err := f.dir.ResolveDID(ctx, did)
	if err != nil {
		return nil, fmt.Errorf("DID resolution failed: %w", err)
	}

	ident := identity.ParseIdentity(didDoc)
	pdsURL := ident.PDSEndpoint()
	if pdsURL == "" {
		return nil, fmt.Errorf("no PDS endpoint found in DID document")
	}

	// Call com.atproto.label.queryLabels on the PDS
	url := fmt.Sprintf("%s/xrpc/com.atproto.label.queryLabels?uriPatterns=%s",
		pdsURL, fmt.Sprintf("at://%s", did.String()))

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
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
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &LabelResult{
		DID:    did.String(),
		Labels: raw.Labels,
	}, nil
}
