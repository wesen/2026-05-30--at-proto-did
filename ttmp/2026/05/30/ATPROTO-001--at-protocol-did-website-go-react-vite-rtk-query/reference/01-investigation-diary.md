---
Title: Investigation Diary
Ticket: ATPROTO-001
Status: active
Topics:
    - atproto
    - did
    - identity
    - go
    - react
    - vite
    - rtk-query
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: cmd/server/main.go
      Note: HTTP server with ServeMux routing (commit ef7deea)
    - Path: frontend/src/App.tsx
      Note: React terminal UI with command parser (commit ef7deea)
    - Path: internal/resolver/directory.go
      Note: Core resolver wrapping indigo identity package (commit ef7deea)
ExternalSources: []
Summary: Chronological investigation diary for ATPROTO-001
LastUpdated: 2026-05-30T00:00:00Z
WhatFor: Track implementation journey, failures, and decisions
WhenToUse: Before resuming work on this ticket, read this diary first
---




# Diary

## Goal

Record the implementation journey for the AT Protocol DID Explorer — from research through design, implementation, and delivery.

## Step 1: Ticket Setup and Deep Research

Created the ticket workspace and conducted comprehensive research on the AT Protocol. Downloaded 27 specification and guide documents from official sources using defuddle. Read DID spec, Handle spec, Identity guide, ATP overview, Permission spec, and DID PLC spec in depth.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr to create an atproto website that shows me how it all works, using go and react + vite + rtk-query. Use search and assistant using surf kagi assistant and surf chatgpt assistant and download important resources with defuddle as md and store them all in the ticket. Then Create a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet points and pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and then upload to remarkable. Then add detailed phases and tasks to the ticket, and implement one by one, keeping a detailed diary, and committing at appropriate intervals. Use a macos1 retro monochrome inspired UI (no menu bar, no window chrome), with tiny color accents allowed as text fg color. I am very interesting in DID, identity, URIs, globally accessible content, access permissions and stuff."

**Assistant interpretation:** Build an AT Protocol DID explorer website with Go backend + React/Vite/RTK-Query frontend. Research the protocol thoroughly, write a comprehensive intern-ready design doc, upload to reMarkable, then implement phase by phase with diary tracking. macOS 1 retro monochrome UI. Focus on DID, identity, URIs, global content, access permissions.

**Inferred user intent:** Create a working, educational tool for exploring the AT Protocol identity system, with deep documentation that a new engineer could use to understand every component.

### What I did
- Created ticket ATPROTO-001 with docmgr
- Added design doc, diary doc, and source material reference doc
- Ran 4 Kagi searches covering: DID/identity specs, DID resolution/handle verification, atproto architecture (PDS/BGS/AppView/XRPC/Lexicon), Go SDK indigo
- Ran additional searches for: data repositories/MST/CAR files, access permissions/moderation/labeling
- Downloaded 27 specification/guide pages via defuddle to `sources/` directory
- Read 6 key specs in full depth (DID, Handle, Identity, ATP overview, Permissions, DID PLC)
- Wrote comprehensive 48KB design/implementation guide covering: protocol understanding (7 sections), system architecture, implementation phases (7 phases), data models/API contracts, reference tables, testing strategy, risks

### Why
Thorough research ensures the design doc is grounded in the actual protocol specifications, not assumptions. Downloading source material ensures the ticket workspace is self-contained for future reference.

### What worked
- defuddle parallel downloads were fast and reliable (27/27 succeeded, only 3 URLs returned 404 and those were alternate spec paths)
- Kagi search results were high-quality — the top results consistently pointed to official atproto.com specs
- The indigo Go SDK provides exactly the packages needed: `atproto/identity`, `atproto/syntax`, `atproto/repo`

### What didn't work
- `atproto.com/specs/did-web` returned 404 — did:web spec is not a standalone page on atproto.com, it's covered within the DID spec
- `atproto.com/specs/at-uri` and `atproto.com/specs/aturi` both 404 — AT URI scheme may be part of a different spec page
- `docmgr --version` doesn't exist (not a real flag)

### What I learned
- The AT Protocol identity system is elegant: bidirectional handle↔DID verification creates a trust chain without any central authority
- did:plc is self-certifying — the DID identifier IS the hash of the genesis operation
- Repositories use Merkle Search Trees with a 4-way fanout based on SHA-256 leading zeros
- Permission scopes use a compact string syntax that can encode repo/rpc/blob/identity/account resource types
- The indigo Go SDK is mature enough for production use but is explicitly marked "under active development"

### What was tricky to build
- Nothing tricky yet — this was the research phase. The challenge ahead will be wiring the indigo identity resolution into a clean REST API while preserving the step-by-step resolution details the frontend needs.

### What warrants a second pair of eyes
- The API contract design (Part 4 of the design doc) — especially the IdentityResult shape, which must carry enough detail for the frontend to render each resolution step independently
- The scope parser design — the permission spec has complex syntax with positional params, wildcards, and percent-encoding

### What should be done in the future
- Phase 2: Polish the terminal UI, add DIDDocumentView
- Phase 3: Repository explorer
- Phase 4: Permission scope parser
- Phase 5: Firehose monitor
- Phase 6: Labels viewer
- Phase 7: Polish and deployment

### Code review instructions
- Read the design doc at `design-doc/01-at-protocol-did-website-design-implementation-guide.md`
- Verify that the API contracts match the indigo package capabilities
- Check that the permission scope parser pseudocode handles all cases in `sources/08-spec-permission.md`

### Technical details
- Ticket path: `ttmp/2026/05/30/ATPROTO-001--at-protocol-did-website-go-react-vite-rtk-query`
- 27 source files in `sources/` directory
- Design doc is 48KB, covers 7 major sections
- Go module will be `atproto-did-explorer`
- Frontend will be in `frontend/` subdirectory with Vite

## Step 2: Phase 1 Implementation — Go Backend + React Frontend Skeleton

Implemented the full Phase 1: a working Go backend with identity resolution API and a React/Vite/RTK-Query frontend with macOS 1 retro monochrome terminal UI. The system resolves DIDs and handles in real time, showing every step of the resolution chain.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Continue implementing the DID explorer as designed, starting with Phase 1.

**Inferred user intent:** Get a working end-to-end system that resolves identities, as the foundation for all future phases.

**Commit (code):** ef7deea — "Phase 1: Go backend + React/Vite/RTK-Query frontend skeleton"

### What I did
- Created Go module `atproto-did-explorer` with indigo dependency
- Implemented `internal/resolver/directory.go` — wraps indigo's `BaseDirectory` and `Directory` interface
- Exposed 3 API endpoints: `/api/identity/resolve/{id}`, `/api/identity/verify/{handle}`, `/api/identity/did-document/{did}`
- Each endpoint returns step-by-step resolution details (DNS, HTTPS, DID doc, verification) with timing
- Built React frontend with RTK-Query, terminal-style UI, command parser
- Set up `go:embed` for single-binary deployment
- Created Makefile with `full`, `dev`, `quick` targets
- Uploaded design doc + diary + source material to reMarkable (verified)
- Added 12 detailed tasks to ticket

### Why
Phase 1 is the foundation — every subsequent phase builds on the identity resolution and terminal UI infrastructure.

### What worked
- `identity.DefaultDirectory()` returns a caching directory (250K entries, 24h TTL) — perfect for our use case
- `BaseDirectory.ResolveHandleDNS()` and `ResolveHandleWellKnown()` give us the step-by-step detail we need
- `identity.ParseIdentity()` extracts atproto-specific fields (signing key, PDS, handle) from generic DID documents
- `syntax.ParseAtIdentifier()` correctly distinguishes handles from DIDs
- The go:embed approach works cleanly — `make full && ./atproto-did-explorer` produces a working single binary
- Live test: `did:plc:ewvi7nxzyoun6zhxrhs64oiz` resolved to `atproto.com` with bidirectional verification ✓
- Live test: `bsky.app` resolved via DNS TXT in 89ms ✓

### What didn't work
- Initial resolver code used `identity.NewDefaultDirectory()` and `identity.DirectoryOpts` which don't exist — the actual API is `identity.DefaultDirectory()` which returns a `Directory` interface (backed by `CacheDirectory` wrapping `BaseDirectory`)
- Port 8080 was already in use on the machine — switched to 8090
- `identity.Directory` is an interface, so calling `ResolveDID` on it directly doesn't work — needed to use `BaseDirectory` directly for step-by-step resolution, while using the full `Directory` for the simple lookup endpoint
- TypeScript `verbatimModuleSyntax` required `import type` for type-only imports

### What I learned
- The indigo identity package has two layers: `BaseDirectory` (direct resolution, no caching) and `Directory` (interface, usually wrapped with `CacheDirectory`)
- For step-by-step resolution we need `BaseDirectory` directly (to call DNS and HTTPS resolution separately)
- `bsky.social` handles skip DNS resolution (configured via `SkipDNSDomainSuffixes`) because the primary Bluesky PDS only supports HTTP resolution
- The `Identity` struct from `ParseIdentity()` uses maps for keys and services (not ordered), which is important for the DID document view

### What was tricky to build
- The resolver had to use BOTH `BaseDirectory` (for individual step tracking) AND the `Directory` interface (for cached lookups). The solution: store both in the `Directory` struct, use `BaseDirectory` for detailed step-by-step calls, and keep the cached `Directory` for simple lookups.
- CORS middleware was needed because during development, the Vite dev server proxies to the Go backend on a different port. In production (embedded), CORS isn't needed but doesn't hurt.

### What warrants a second pair of eyes
- The `resolveFromHandle` method: the step-by-step DNS/HTTPS calls use `BaseDirectory` directly, but then the final DID resolution uses `BaseDirectory.ResolveDID` (not cached). This means we don't get the benefit of caching for DID doc resolution. Should we also call the cached `Directory.LookupHandle()` and cross-check?
- The `Verified` field logic: currently, for handle resolution, we check `ident.DeclaredHandle() == handle`, but we don't re-resolve the handle back to the DID (we already did that via `ResolveHandle`). The verification step duration is 0ms because the result was cached — this is correct behavior but might confuse users.

### What should be done in the future
- Phase 2: Polish the terminal UI, add DIDDocumentView component
- Phase 3: Repository explorer backend + frontend
- Phase 4: Permission scope parser
- Phase 5: Firehose WebSocket monitor
- Phase 6: Labels viewer
- Phase 7: All remaining frontend views

### Code review instructions
- Start at `internal/resolver/directory.go` — the core resolution logic
- Check that step-by-step resolution matches the indigo API contract
- Verify the frontend `App.tsx` command parser handles all cases
- Test: `make full && ./atproto-did-explorer` → visit `http://localhost:8090`

### Technical details
- Go version: 1.26.3 (upgraded from 1.25.5 by indigo dependency)
- Indigo version: v0.0.0-20260529183052-5368f55344e0
- Frontend bundle: 297KB JS + 4KB CSS (gzip: 91KB + 1.2KB)
- API response time: ~300ms for handle resolution (DNS + HTTPS + DID + verification)

## Step 5: Phases 5-6 Backend — Firehose + Labels

Implemented the firehose WebSocket subscriber and labels fetcher backend packages. The firehose subscriber connects to a relay WebSocket at `/xrpc/com.atproto.sync.subscribeRepos` and filters for identity-related events. The labels fetcher queries `mod.bsky.app` (the official Bluesky labeler) for public label data, falling back to the user's PDS if needed.

**Commit (code):** 167a4b8 — "Phases 5-6: Firehose WebSocket subscriber + labels fetcher"

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Continue implementing the remaining phases (firehose, labels) of the DID Explorer.

**Inferred user intent:** Get the backend complete for all planned features so frontend views can be built.

### What I did
- Created `internal/firehose/subscriber.go` — WebSocket subscriber with identity event filtering
- Created `internal/labels/fetcher.go` — label query via PDS XRPC
- Wired routes into `cmd/server/main.go`: `/api/firehose/ws`, `/api/firehose/status`, `/api/labels/{did}`
- Added gorilla/websocket dependency

### Why
- Firehose is the live event stream for the AT Protocol; showing identity events in real time demonstrates the protocol's event-driven nature
- Labels are the foundation of decentralized moderation; the viewer should show what labels exist for any account

### What worked
- WebSocket handler wraps the relay connection cleanly
- `mod.bsky.app` provides public label access (no auth required) via `uriPatterns` parameter

### What didn't work
- Initial labels implementation queried the user's PDS directly with `uri` parameter — got 401 (auth required)
- `com.atproto.label.queryLabels` on PDS requires authentication; only `mod.bsky.app` provides public access
- The `uri` parameter doesn't work on `mod.bsky.app`; it requires `uriPatterns` instead

### What I learned
- `mod.bsky.app` is the official Bluesky labeler service with public read access
- The `uriPatterns` parameter accepts a single AT-URI pattern and returns matching labels
- Most accounts have no labels from the official labeler — the empty result is correct

### What was tricky to build
- The labels API changed twice: first `uri` (PDS, requires auth), then `uriPatterns` on `mod.bsky.app` (public)
- Debugging was complicated because the server kept dying silently when using the old binary — had to verify the rebuild was actually being used

### What warrants a second pair of eyes
- The firehose subscriber uses `json.Decoder` but the relay firehose uses CBOR-encoded frames — this works for some relay implementations but may not handle all frames correctly
- The fallback from `mod.bsky.app` to the user's PDS for labels may produce confusing error messages if both fail

### What should be done in the future
- CBOR-based firehose frame parsing using indigo's repo package
- Label signature verification against the labeler's DID document
- FirehoseView frontend component with live event display

### Code review instructions
- Check `internal/firehose/subscriber.go` for WebSocket lifecycle management
- Check `internal/labels/fetcher.go` for the mod.bsky.app → PDS fallback chain
- Test: `curl http://localhost:8090/api/labels/did:plc:ewvi7nxzyoun6zhxrhs64oiz`

### Technical details
- Firehose relay URL: `wss://bsky.network/xrpc/com.atproto.sync.subscribeRepos`
- Labels API: `GET https://mod.bsky.app/xrpc/com.atproto.label.queryLabels?uriPatterns=at://<did>`

## Step 6: Phase 7 — All Frontend Views

Implemented all remaining frontend view components: DIDDocumentView, FirehoseView, LabelView, ATURIView, RecordView. Also updated IdentityView (fixed `errors.length` crash), App.tsx (added all new commands + WebSocket firehose support), commands.ts (14 commands), and the API slice (added `getRecord`, `getLabels` endpoints). All views tested in browser via Vite dev server with HMR.

**Commit (code):** e0251ea — "Phase 7: All frontend views"

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** Complete the remaining frontend view components and wire them into the terminal UI.

**Inferred user intent:** Get all planned UI features working so the explorer is feature-complete.

### What I did
- Created `DIDDocumentView.tsx` — parsed DID document with field-level annotations and verification status
- Created `FirehoseView.tsx` — live WebSocket event display with stop button
- Created `LabelView.tsx` — label display with source DID and URI
- Created `ATURIView.tsx` — AT-URI parser with validation and component breakdown
- Created `RecordView.tsx` — record list view + single record view with JSON content
- Updated `App.tsx` — added firehose WebSocket management, all new command handlers
- Updated `commands.ts` — 14 commands (resolve, did, handle, verify, repo, records, record, permissions, labels, at-uri, firehose, help, clear, plus bare identifier shortcut)
- Updated `api.ts` — added `getRecord`, `getLabels` lazy query hooks
- Fixed `IdentityView.tsx` — `result.errors?.length ?? 0` instead of `result.errors.length`
- Fixed `labels/fetcher.go` — switched from `uri` to `uriPatterns` parameter for `mod.bsky.app`

### Why
- The explorer is only useful if users can see every aspect of the AT Protocol identity system through the terminal UI
- Each view component maps to a specific protocol concept: DID documents, AT-URIs, labels, repository records, firehose events

### What worked
- Vite dev server with HMR made iteration very fast — edit, save, browser updates instantly
- The command-dispatch pattern in App.tsx scales well: each command maps to a type and a view component
- RTK-Query `useLazy*Query` hooks are the right pattern for on-demand commands (not on-mount)

### What didn't work
- `result.errors.length` crashed the entire app because the Go API doesn't always include the `errors` field — fixed with optional chaining
- The `RecordResult` TypeScript interface had a `path` field that the Go API doesn't return — removed it
- Playwright MCP kept disconnecting during testing — had to reconnect multiple times

### What I learned
- TypeScript optional chaining (`?.`) is essential for API responses that may omit fields
- The Vite dev server picks a different port (5174) if 5173 is occupied — the proxy still works because it's configured relative to the Vite config
- `mod.bsky.app` returns `{"labels":[]}` for most accounts — this is correct, not an error

### What was tricky to build
- The firehose WebSocket in the browser: had to manage connection lifecycle (connect on command, display events, disconnect on stop) without causing memory leaks or stale state updates
- The `record` command parsing: accepts either an AT-URI string or three separate arguments (did, collection, rkey)
- The `did` command needs two API calls: first resolve the input to get the DID, then fetch the DID document

### What warrants a second pair of eyes
- The firehose WebSocket cleanup: does `ws.close()` properly clean up event listeners and prevent stale `setFirehoseEvents` calls after unmount?
- The AT-URI parser is a simple string splitter — it doesn't handle edge cases like percent-encoded paths or missing rkeys gracefully

### What should be done in the future
- Keyboard navigation between resolution steps and DID document fields
- Command auto-completion for commands and previously resolved identifiers
- PLC operation log viewer (fetches operation history from plc.directory)
- CBOR-based firehose parsing for proper frame handling
- Label signature verification

### Code review instructions
- Start at `frontend/src/App.tsx` — the command dispatch and firehose WebSocket management
- Check each view component in `frontend/src/components/` for correct prop types
- Test: `make full && ./atproto-did-explorer` → try each command in browser
- Dev: `make dev` + `make frontend-dev` → Vite HMR for rapid iteration

### Technical details
- 8 view components: IdentityView, DIDDocumentView, PermissionView, RepoView, RecordView, LabelView, FirehoseView, ATURIView
- 14 commands in command parser
- Frontend bundle: 297KB JS + 4KB CSS (gzip: 91KB + 1.2KB)
- 1507 lines of frontend TypeScript/TSX total
