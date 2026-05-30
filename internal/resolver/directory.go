package resolver

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bluesky-social/indigo/atproto/identity"
	"github.com/bluesky-social/indigo/atproto/syntax"
)

// Directory wraps the indigo identity directory and provides
// high-level resolution methods that return step-by-step results
// suitable for the DID explorer frontend.
type Directory struct {
	inner  identity.Directory
	base   *identity.BaseDirectory
}

// Base returns the underlying BaseDirectory for use by other packages.
func (d *Directory) Base() *identity.BaseDirectory {
	return d.base
}

// NewDirectory creates a new resolver with the default indigo identity directory.
func NewDirectory() (*Directory, error) {
	base := &identity.BaseDirectory{
		PLCURL:              identity.DefaultPLCURL,
		TryAuthoritativeDNS: true,
		SkipDNSDomainSuffixes: []string{".bsky.social"},
	}
	dir := identity.NewCacheDirectory(base, 250_000, time.Hour*24, time.Minute*2, time.Minute*5)

	return &Directory{
		inner: dir,
		base:  base,
	}, nil
}

// ResolutionStep represents a single step in the identity resolution process.
type ResolutionStep struct {
	Step       string `json:"step"`       // e.g., "dns_resolution", "https_resolution", "did_resolution"
	Label      string `json:"label"`      // Human-readable step name
	Query      string `json:"query"`      // What was queried
	Result     string `json:"result"`     // What was found (empty string if failed)
	Status     string `json:"status"`     // "success", "failed", "skipped"
	Detail     string `json:"detail"`     // Additional explanation
	DurationMs int64  `json:"durationMs"` // How long this step took
}

// IdentityResult is the complete result of resolving an identifier.
type IdentityResult struct {
	Input           string           `json:"input"`
	InputType       string           `json:"inputType"` // "handle" or "did"
	DID             string           `json:"did"`
	Handle          string           `json:"handle"`
	Steps           []ResolutionStep `json:"steps"`
	DIDDocument     json.RawMessage  `json:"didDocument"`
	SigningKey      string           `json:"signingKey,omitempty"`
	PDSEndpoint     string           `json:"pdsEndpoint,omitempty"`
	Verified        bool             `json:"verified"`
	Errors          []string         `json:"errors,omitempty"`
}

// VerificationResult shows the bidirectional verification chain.
type VerificationResult struct {
	Handle          string `json:"handle"`
	DID             string `json:"did"`
	HandleToDID     string `json:"handleToDid"`     // What the handle resolves to
	DIDToHandle     string `json:"didToHandle"`     // What the DID document claims
	HandleMatch     bool   `json:"handleMatch"`     // handle→DID matches
	DIDMatch        bool   `json:"didMatch"`        // DID→handle matches
	Verified        bool   `json:"verified"`        // Both directions match
	DNSResolution   string `json:"dnsResolution"`   // DNS TXT result
	HTTPSResolution string `json:"httpsResolution"` // HTTPS well-known result
}

// DIDDocumentResult is the parsed DID document with extracted atproto fields.
type DIDDocumentResult struct {
	DID        string          `json:"did"`
	Document   json.RawMessage `json:"document"`
	Handle     string          `json:"handle"`
	SigningKey *SigningKeyInfo `json:"signingKey,omitempty"`
	PDS        *PDSServiceInfo `json:"pds,omitempty"`
	Verified   bool            `json:"handleVerified"`
}

// SigningKeyInfo holds the extracted atproto signing key.
type SigningKeyInfo struct {
	ID                 string `json:"id"`
	Type               string `json:"type"`
	PublicKeyMultibase string `json:"publicKeyMultibase"`
}

// PDSServiceInfo holds the extracted PDS endpoint.
type PDSServiceInfo struct {
	ID              string `json:"id"`
	Type            string `json:"type"`
	ServiceEndpoint string `json:"serviceEndpoint"`
}

// ResolveIdentifier resolves a handle or DID to a full identity result,
// recording every step of the process.
func (d *Directory) ResolveIdentifier(ctx context.Context, identifier string) (*IdentityResult, error) {
	result := &IdentityResult{
		Input:  identifier,
		Steps:  []ResolutionStep{},
		Errors: []string{},
	}

	// Determine input type using syntax package
	atid, err := syntax.ParseAtIdentifier(identifier)
	if err != nil {
		return nil, fmt.Errorf("not a valid handle or DID: %s", identifier)
	}

	handle, handleErr := atid.AsHandle()
	did, didErr := atid.AsDID()

	if handleErr == nil {
		result.InputType = "handle"
		result.Handle = handle.String()
		return d.resolveFromHandle(ctx, result, handle)
	}

	if didErr == nil {
		result.InputType = "did"
		result.DID = did.String()
		return d.resolveFromDID(ctx, result, did)
	}

	return nil, fmt.Errorf("identifier is neither a valid handle nor DID: %s", identifier)
}

func (d *Directory) resolveFromHandle(ctx context.Context, result *IdentityResult, handle syntax.Handle) (*IdentityResult, error) {
	handle = handle.Normalize()

	// Step 1: DNS TXT resolution
	start := time.Now()
	dnsDID, dnsErr := d.base.ResolveHandleDNS(ctx, handle)
	dur := time.Since(start).Milliseconds()
	dnsStep := ResolutionStep{
		Step:       "dns_resolution",
		Label:      "DNS TXT Lookup",
		Query:      fmt.Sprintf("_atproto.%s", handle),
		Status:     "failed",
		DurationMs: dur,
	}
	if dnsErr == nil {
		dnsStep.Result = dnsDID.String()
		dnsStep.Status = "success"
	} else {
		dnsStep.Detail = dnsErr.Error()
	}
	result.Steps = append(result.Steps, dnsStep)

	// Step 2: HTTPS well-known resolution
	start = time.Now()
	httpsDID, httpsErr := d.base.ResolveHandleWellKnown(ctx, handle)
	dur = time.Since(start).Milliseconds()
	httpsStep := ResolutionStep{
		Step:       "https_resolution",
		Label:      "HTTPS Well-Known",
		Query:      fmt.Sprintf("https://%s/.well-known/atproto-did", handle),
		Status:     "failed",
		DurationMs: dur,
	}
	if httpsErr == nil {
		httpsStep.Result = httpsDID.String()
		httpsStep.Status = "success"
	} else {
		httpsStep.Detail = httpsErr.Error()
	}
	result.Steps = append(result.Steps, httpsStep)

	// Resolve handle to DID using the full directory (which tries DNS then HTTPS)
	start = time.Now()
	resolvedDID, resolveErr := d.base.ResolveHandle(ctx, handle)
	dur = time.Since(start).Milliseconds()

	if resolveErr != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("handle resolution failed: %v", resolveErr))
		return result, nil
	}

	result.DID = resolvedDID.String()

	// Step 3: DID document resolution
	start = time.Now()
	didDoc, didErr := d.base.ResolveDID(ctx, resolvedDID)
	dur = time.Since(start).Milliseconds()
	didStep := ResolutionStep{
		Step:       "did_resolution",
		Label:      "DID Document Fetch",
		Query:      resolvedDID.String(),
		Status:     "failed",
		DurationMs: dur,
	}
	if didErr == nil {
		didStep.Status = "success"
		didStep.Result = fmt.Sprintf("DID document with %d verification methods, %d services",
			len(didDoc.VerificationMethod), len(didDoc.Service))
	} else {
		didStep.Detail = didErr.Error()
	}
	result.Steps = append(result.Steps, didStep)

	if didErr != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("DID resolution failed: %v", didErr))
		return result, nil
	}

	// Extract atproto fields from the parsed identity
	ident := identity.ParseIdentity(didDoc)
	if key, ok := ident.Keys["atproto"]; ok {
		result.SigningKey = key.PublicKeyMultibase
	}
	result.PDSEndpoint = ident.PDSEndpoint()

	// Step 4: Bidirectional verification
	start = time.Now()
	verified := false
	declaredHandle, declErr := ident.DeclaredHandle()
	if declErr == nil && declaredHandle == handle {
		// Handle matches what the DID document claims
		// We already verified handle→DID above via ResolveHandle
		verified = true
	}
	dur = time.Since(start).Milliseconds()

	verificationStep := ResolutionStep{
		Step:       "handle_verification",
		Label:      "Bidirectional Verification",
		Query:      fmt.Sprintf("%s ↔ %s", handle, resolvedDID),
		Status:     "failed",
		DurationMs: dur,
	}
	if verified {
		verificationStep.Status = "success"
		verificationStep.Result = "verified"
		verificationStep.Detail = "DID document claims handle, handle resolves back to same DID"
	} else {
		verificationStep.Detail = "Verification failed: handle and DID do not link bidirectionally"
		if declErr != nil {
			verificationStep.Detail = fmt.Sprintf("Verification failed: %v", declErr)
		} else if declaredHandle != handle {
			verificationStep.Detail = fmt.Sprintf("Verification failed: DID document claims %s, not %s", declaredHandle, handle)
		}
	}
	result.Steps = append(result.Steps, verificationStep)
	result.Verified = verified

	// Attach raw DID document
	docBytes, _ := json.Marshal(didDoc)
	result.DIDDocument = docBytes

	return result, nil
}

func (d *Directory) resolveFromDID(ctx context.Context, result *IdentityResult, did syntax.DID) (*IdentityResult, error) {
	// Step 1: DID document resolution
	start := time.Now()
	didDoc, didErr := d.base.ResolveDID(ctx, did)
	dur := time.Since(start).Milliseconds()

	didStep := ResolutionStep{
		Step:       "did_resolution",
		Label:      "DID Document Fetch",
		Query:      did.String(),
		Status:     "failed",
		DurationMs: dur,
	}
	if didErr == nil {
		didStep.Status = "success"
		didStep.Result = fmt.Sprintf("DID document with %d verification methods, %d services",
			len(didDoc.VerificationMethod), len(didDoc.Service))
	} else {
		didStep.Detail = didErr.Error()
	}
	result.Steps = append(result.Steps, didStep)

	if didErr != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("DID resolution failed: %v", didErr))
		return result, nil
	}

	// Extract atproto fields
	ident := identity.ParseIdentity(didDoc)
	if key, ok := ident.Keys["atproto"]; ok {
		result.SigningKey = key.PublicKeyMultibase
	}
	result.PDSEndpoint = ident.PDSEndpoint()

	// Step 2: Handle verification (if handle exists)
	declaredHandle, declErr := ident.DeclaredHandle()
	if declErr == nil {
		result.Handle = declaredHandle.String()

		start = time.Now()
		resolvedDID, resolveErr := d.base.ResolveHandle(ctx, declaredHandle)
		dur = time.Since(start).Milliseconds()

		verified := resolveErr == nil && resolvedDID == did

		verificationStep := ResolutionStep{
			Step:       "handle_verification",
			Label:      "Bidirectional Verification",
			Query:      fmt.Sprintf("%s ↔ %s", declaredHandle, did),
			DurationMs: dur,
		}
		if verified {
			verificationStep.Status = "success"
			verificationStep.Result = "verified"
			verificationStep.Detail = "DID document claims handle, handle resolves back to same DID"
		} else {
			verificationStep.Status = "failed"
			if resolveErr != nil {
				verificationStep.Detail = fmt.Sprintf("Handle resolution failed: %v", resolveErr)
			} else {
				verificationStep.Detail = fmt.Sprintf("Handle resolves to %s, not %s", resolvedDID, did)
			}
		}
		result.Steps = append(result.Steps, verificationStep)
		result.Verified = verified
	} else {
		// No handle declared in DID document
		result.Handle = "handle.invalid"
		result.Steps = append(result.Steps, ResolutionStep{
			Step:   "handle_verification",
			Label:  "Bidirectional Verification",
			Status: "skipped",
			Detail: "No handle declared in DID document",
		})
	}

	// Attach raw DID document
	docBytes, _ := json.Marshal(didDoc)
	result.DIDDocument = docBytes

	return result, nil
}

// VerifyHandle performs bidirectional handle verification and returns detailed results.
func (d *Directory) VerifyHandle(ctx context.Context, handleStr string) (*VerificationResult, error) {
	handle, err := syntax.ParseHandle(handleStr)
	if err != nil {
		return nil, fmt.Errorf("invalid handle: %w", err)
	}
	handle = handle.Normalize()

	result := &VerificationResult{
		Handle: handle.String(),
	}

	// DNS resolution
	dnsDID, dnsErr := d.base.ResolveHandleDNS(ctx, handle)
	if dnsErr == nil {
		result.DNSResolution = dnsDID.String()
		result.HandleToDID = dnsDID.String()
	}

	// HTTPS resolution
	httpsDID, httpsErr := d.base.ResolveHandleWellKnown(ctx, handle)
	if httpsErr == nil {
		result.HTTPSResolution = httpsDID.String()
		if result.HandleToDID == "" {
			result.HandleToDID = httpsDID.String()
		}
	}

	if result.HandleToDID == "" {
		return result, fmt.Errorf("handle resolution failed: both DNS and HTTPS methods returned no result")
	}

	result.DID = result.HandleToDID

	// Resolve DID document
	did, parseErr := syntax.ParseDID(result.DID)
	if parseErr != nil {
		return result, fmt.Errorf("invalid DID from handle resolution: %w", parseErr)
	}

	didDoc, err := d.base.ResolveDID(ctx, did)
	if err != nil {
		return result, fmt.Errorf("DID resolution failed: %w", err)
	}

	ident := identity.ParseIdentity(didDoc)
	declaredHandle, declErr := ident.DeclaredHandle()
	if declErr == nil {
		result.DIDToHandle = declaredHandle.String()
	}

	result.HandleMatch = result.HandleToDID == result.DID
	result.DIDMatch = result.DIDToHandle == handle.String()
	result.Verified = result.HandleMatch && result.DIDMatch

	return result, nil
}

// GetDIDDocument fetches and parses a DID document, extracting atproto fields.
func (d *Directory) GetDIDDocument(ctx context.Context, did syntax.DID) (*DIDDocumentResult, error) {
	didDoc, err := d.base.ResolveDID(ctx, did)
	if err != nil {
		return nil, fmt.Errorf("DID resolution failed: %w", err)
	}

	ident := identity.ParseIdentity(didDoc)

	result := &DIDDocumentResult{
		DID: did.String(),
	}

	// Extract handle
	declaredHandle, declErr := ident.DeclaredHandle()
	if declErr == nil {
		result.Handle = declaredHandle.String()
		// Verify bidirectionally
		resolvedDID, resolveErr := d.base.ResolveHandle(ctx, declaredHandle)
		result.Verified = resolveErr == nil && resolvedDID == did
	} else {
		result.Handle = "handle.invalid"
	}

	// Extract signing key
	if key, ok := ident.Keys["atproto"]; ok {
		result.SigningKey = &SigningKeyInfo{
			ID:                 fmt.Sprintf("%s#atproto", did),
			Type:               key.Type,
			PublicKeyMultibase: key.PublicKeyMultibase,
		}
	}

	// Extract PDS
	if pdsURL := ident.PDSEndpoint(); pdsURL != "" {
		if svc, ok := ident.Services["atproto_pds"]; ok {
			result.PDS = &PDSServiceInfo{
				ID:              "#atproto_pds",
				Type:            svc.Type,
				ServiceEndpoint: svc.URL,
			}
		}
	}

	// Raw document
	docBytes, _ := json.Marshal(didDoc)
	result.Document = docBytes

	return result, nil
}
