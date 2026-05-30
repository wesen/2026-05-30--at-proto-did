package repo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/bluesky-social/indigo/atproto/identity"
	"github.com/bluesky-social/indigo/atproto/syntax"
)

// Reader fetches repository information from PDS instances via XRPC.
type Reader struct {
	dir    *identity.BaseDirectory
	client *http.Client
}

// NewReader creates a new repository reader.
func NewReader(dir *identity.BaseDirectory) *Reader {
	return &Reader{
		dir: dir,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// RepoDescription contains repository metadata.
type RepoDescription struct {
	DID             string              `json:"did"`
	Handle          string              `json:"handle"`
	DidDoc          json.RawMessage     `json:"didDoc,omitempty"`
	Collections     []CollectionInfo    `json:"collections"`
	HandleVerified  bool                `json:"handleVerified"`
}

// CollectionInfo describes a collection within a repository.
type CollectionInfo struct {
	Name   string `json:"name"`   // NSID of the collection
	Count  int    `json:"count"`  // Number of records (approximate)
	Rev    string `json:"rev"`    // Latest revision
}

// RecordList is a page of records from a collection.
type RecordList struct {
	DID           string           `json:"did"`
	Collection    string           `json:"collection"`
	Records       []RecordEntry    `json:"records"`
	Cursor        string           `json:"cursor,omitempty"`
}

// RecordEntry is a single record summary in a listing.
type RecordEntry struct {
	URI string          `json:"uri"`   // AT-URI
	CID string          `json:"cid"`   // Content CID
	Val json.RawMessage `json:"val"`   // Record body (JSON)
}

// RecordResult is a single record fetched by AT-URI.
type RecordResult struct {
	URI    string          `json:"uri"`
	CID    string          `json:"cid"`
	Val    json.RawMessage `json:"val"`
	Path   string          `json:"path"`   // collection/rkey
}

// DescribeRepo fetches repository metadata from the user's PDS.
func (r *Reader) DescribeRepo(ctx context.Context, did syntax.DID) (*RepoDescription, error) {
	// Resolve DID to get PDS endpoint
	didDoc, err := r.dir.ResolveDID(ctx, did)
	if err != nil {
		return nil, fmt.Errorf("DID resolution failed: %w", err)
	}

	ident := identity.ParseIdentity(didDoc)
	pdsURL := ident.PDSEndpoint()
	if pdsURL == "" {
		return nil, fmt.Errorf("no PDS endpoint found in DID document")
	}

	// Call com.atproto.repo.describeRepo on the PDS
	url := fmt.Sprintf("%s/xrpc/com.atproto.repo.describeRepo?repo=%s", pdsURL, did.String())
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PDS request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PDS returned status %d", resp.StatusCode)
	}

	var raw map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding PDS response: %w", err)
	}

	result := &RepoDescription{
		DID: did.String(),
	}

	// Extract handle
	if h, ok := raw["handle"]; ok {
		var handleStr string
		json.Unmarshal(h, &handleStr)
		result.Handle = handleStr
	}

	// Extract collections
	if cols, ok := raw["collections"]; ok {
		var collectionNames []string
		json.Unmarshal(cols, &collectionNames)
		for _, name := range collectionNames {
			result.Collections = append(result.Collections, CollectionInfo{
				Name: name,
			})
		}
	}

	// Try to get record counts by listing each collection
	for i, col := range result.Collections {
		records, err := r.listRecordsFromPDS(ctx, pdsURL, did.String(), col.Name, 1)
		if err == nil && len(records.Records) > 0 {
			result.Collections[i].Count = -1 // count not available without full scan
		}
	}

	// Handle verification
	declaredHandle, declErr := ident.DeclaredHandle()
	if declErr == nil {
		resolvedDID, resolveErr := r.dir.ResolveHandle(ctx, declaredHandle)
		result.HandleVerified = resolveErr == nil && resolvedDID == did
	}

	return result, nil
}

// ListRecords fetches records from a collection in a repository.
func (r *Reader) ListRecords(ctx context.Context, did syntax.DID, collection string, limit int, cursor string) (*RecordList, error) {
	// Resolve DID to get PDS endpoint
	didDoc, err := r.dir.ResolveDID(ctx, did)
	if err != nil {
		return nil, fmt.Errorf("DID resolution failed: %w", err)
	}

	ident := identity.ParseIdentity(didDoc)
	pdsURL := ident.PDSEndpoint()
	if pdsURL == "" {
		return nil, fmt.Errorf("no PDS endpoint found in DID document")
	}

	return r.listRecordsFromPDS(ctx, pdsURL, did.String(), collection, limit)
}

func (r *Reader) listRecordsFromPDS(ctx context.Context, pdsURL, didStr, collection string, limit int) (*RecordList, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	url := fmt.Sprintf("%s/xrpc/com.atproto.repo.listRecords?repo=%s&collection=%s&limit=%d",
		pdsURL, didStr, collection, limit)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PDS request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PDS returned status %d", resp.StatusCode)
	}

	var raw struct {
		Records []struct {
			URI string          `json:"uri"`
			CID string          `json:"cid"`
			Val json.RawMessage `json:"value"`
		} `json:"records"`
		Cursor string `json:"cursor"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding PDS response: %w", err)
	}

	result := &RecordList{
		DID:        didStr,
		Collection: collection,
		Cursor:     raw.Cursor,
	}

	for _, rec := range raw.Records {
		result.Records = append(result.Records, RecordEntry{
			URI: rec.URI,
			CID: rec.CID,
			Val: rec.Val,
		})
	}

	return result, nil
}

// GetRecord fetches a single record by its AT-URI components.
func (r *Reader) GetRecord(ctx context.Context, did syntax.DID, collection, rkey string) (*RecordResult, error) {
	// Resolve DID to get PDS endpoint
	didDoc, err := r.dir.ResolveDID(ctx, did)
	if err != nil {
		return nil, fmt.Errorf("DID resolution failed: %w", err)
	}

	ident := identity.ParseIdentity(didDoc)
	pdsURL := ident.PDSEndpoint()
	if pdsURL == "" {
		return nil, fmt.Errorf("no PDS endpoint found in DID document")
	}

	url := fmt.Sprintf("%s/xrpc/com.atproto.repo.getRecord?repo=%s&collection=%s&rkey=%s",
		pdsURL, did.String(), collection, rkey)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PDS request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PDS returned status %d", resp.StatusCode)
	}

	var raw struct {
		URI string          `json:"uri"`
		CID string          `json:"cid"`
		Val json.RawMessage `json:"value"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding PDS response: %w", err)
	}

	return &RecordResult{
		URI:  raw.URI,
		CID:  raw.CID,
		Val:  raw.Val,
		Path: fmt.Sprintf("%s/%s", collection, rkey),
	}, nil
}
