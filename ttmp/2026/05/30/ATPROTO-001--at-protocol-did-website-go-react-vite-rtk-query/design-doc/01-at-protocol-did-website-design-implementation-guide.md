---
Title: AT Protocol DID Website — Design & Implementation Guide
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
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/05/30/ATPROTO-001--at-protocol-did-website-go-react-vite-rtk-query/sources/01-spec-did.md
      Note: Primary DID specification reference
    - Path: ttmp/2026/05/30/ATPROTO-001--at-protocol-did-website-go-react-vite-rtk-query/sources/08-spec-permission.md
      Note: Permission scope syntax and resource types
    - Path: ttmp/2026/05/30/ATPROTO-001--at-protocol-did-website-go-react-vite-rtk-query/sources/28-indigo-repo.md
      Note: Go SDK package reference
ExternalSources:
    - sources/01-spec-did.md
    - sources/02-spec-handle.md
    - sources/03-guide-identity.md
    - sources/04-spec-repository.md
    - sources/05-spec-lexicon.md
    - sources/06-spec-xrpc.md
    - sources/07-spec-atp.md
    - sources/08-spec-permission.md
    - sources/09-spec-label.md
    - sources/10-spec-sync.md
    - sources/11-guide-data-repos.md
    - sources/12-guide-at-stack.md
    - sources/13-guide-glossary.md
    - sources/14-federation-architecture.md
    - sources/15-go-oauth-tutorial.md
    - sources/16-did-plc-spec.md
    - sources/21-ietf-at-architecture.md
    - sources/23-spec-oauth.md
    - sources/24-spec-cryptography.md
    - sources/26-spec-nsid.md
    - sources/28-indigo-repo.md
Summary: Comprehensive design and implementation guide for an AT Protocol DID explorer website built with Go backend and React/Vite/RTK-Query frontend
LastUpdated: 2026-05-30T00:00:00Z
WhatFor: Build a working atproto DID explorer that demonstrates identity, handles, DID documents, repositories, permissions, and the full protocol stack
WhenToUse: Reference when implementing any part of the atproto DID website
---




# AT Protocol DID Website — Design & Implementation Guide

## Executive Summary

This document is the complete design and implementation guide for an **AT Protocol DID Explorer** — a single-page web application that lets you explore the AT Protocol's identity, data, and permission systems in real time. You type a handle or DID, and the app walks you through every resolution step, shows you DID documents, repository structures, AT-URIs, permission scopes, labels, and the cryptographic chain that binds them all together. The backend is Go (using the `indigo` atproto libraries), the frontend is React + Vite + RTK-Query, and the UI is styled as a **macOS 1 retro monochrome terminal** — think original 128K Mac: black background, 1-bit pixel fonts, no window chrome, no menu bar, tiny color accents as foreground text only.

The project serves two purposes: it is a working tool for exploring the atproto network, and it is a learning vehicle. Every screen explains what it's showing and why it matters. The design is evidence-based, anchored in the official AT Protocol specifications (all sourced in `sources/`).

## Problem Statement

The AT Protocol is a complex federated system with many moving parts — DIDs, handles, DID documents, repositories, MSTs, XRPC, lexicons, permissions, labels, firehose events. There is no single interactive tool that ties all of these together and explains them visually. The official docs are excellent but static. The existing Bluesky client (`bsky.app`) is a social app, not a protocol explorer. What's missing is a **didactic explorer** that:

1. Resolves any handle or DID in real time, showing every step
2. Renders DID documents with inline explanations of every field
3. Walks repository MST structures and shows records
4. Visualizes the handle↔DID bidirectional verification chain
5. Displays permission scopes and what they grant
6. Shows labels and their cryptographic signatures
7. Subscribes to the firehose and displays identity-related events
8. Explains the whole system to someone who has never seen it before

## Proposed Solution

### Architecture Overview

```
┌─────────────────────────────────────────────────────┐
│                   Browser (React)                    │
│                                                      │
│  ┌──────────┐  ┌──────────┐  ┌───────────────────┐  │
│  │ Identity │  │  Repo    │  │  Firehose         │  │
│  │ Explorer │  │  Viewer  │  │  Monitor          │  │
│  └────┬─────┘  └────┬─────┘  └────────┬──────────┘  │
│       │              │                 │              │
│  ┌────┴──────────────┴─────────────────┴──────────┐  │
│  │              RTK-Query API Slice                │  │
│  └────────────────────┬───────────────────────────┘  │
│                       │ HTTP / WebSocket             │
└───────────────────────┼──────────────────────────────┘
                        │
┌───────────────────────┼──────────────────────────────┐
│                  Go Backend                           │
│                       │                              │
│  ┌────────────────────┴───────────────────────────┐  │
│  │           http.ServeMux (Go 1.22+)              │  │
│  │  /api/identity/resolve   /api/repo/describe     │  │
│  │  /api/repo/records       /api/firehose/ws       │  │
│  │  /api/permissions/explain  /api/labels/{did}    │  │
│  └────────────────────┬───────────────────────────┘  │
│                       │                              │
│  ┌──────────────┐  ┌──┴──────────┐  ┌─────────────┐  │
│  │ indigo       │  │ go-didplc   │  │ atcrypto    │  │
│  │ atproto/     │  │ DID PLC     │  │ signing &   │  │
│  │ identity     │  │ client      │  │ verification│  │
│  └──────────────┘  └─────────────┘  └─────────────┘  │
│                                                      │
│  ┌──────────────────────────────────────────────┐    │
│  │ go:embed frontend build → serve on /         │    │
│  └──────────────────────────────────────────────┘    │
└──────────────────────────────────────────────────────┘
```

### Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Backend language | Go | `indigo` is the official Go SDK; direct access to `atproto/identity`, `atproto/syntax`, `atproto/repo` packages |
| Frontend framework | React + Vite | Fast HMR, tree-shaking, modern ESM bundling |
| Data fetching | RTK-Query | Built-in caching, invalidation, polling, WebSocket support via `cacheLifecycle` |
| UI style | macOS 1 monochrome | Unique, thematic (identity protocols = serious infrastructure), distraction-free |
| HTTP routing | `net/http.ServeMux` (Go 1.22+) | No third-party router needed; `{...}` pattern matching is sufficient |
| Frontend embedding | `go:embed` | Single binary deployment; no separate static file server |
| API style | REST + WebSocket | XRPC is the protocol's native style but our API is a clean REST wrapper for the frontend |
| DID resolution | `indigo/atproto/identity` | Battle-tested, handles both `did:plc` and `did:web`, bidirectional handle verification |

---

## Part 1: Understanding the AT Protocol

This section is written for someone who has never encountered the AT Protocol before. Read it top to bottom.

### 1.1 What Is the AT Protocol?

The **Authenticated Transfer Protocol** ("AT Protocol" or "atproto") is a federated network protocol for building open social web applications. It was created by Bluesky Social PBC and serves as the foundation of the Bluesky social network. But atproto is not Bluesky — it's the *protocol underneath*. Anyone can run their own services and build their own applications on it.

The protocol is organized in four layers:

```
┌─────────────────────────────────────────────────────────────┐
│  APPLICATION LAYER                                          │
│  Lexicons (app.bsky.*) define posts, follows, likes, etc.   │
│  AppViews provide search, feeds, and other aggregations.    │
├─────────────────────────────────────────────────────────────┤
│  NETWORK LAYER                                             │
│  XRPC (HTTP APIs described by Lexicons)                     │
│  Event streams (WebSocket firehose)                         │
│  AT-URIs for globally referencing records                   │
│  Personal Data Servers (PDS) host accounts                  │
├─────────────────────────────────────────────────────────────┤
│  DATA LAYER                                                 │
│  Content-addressed repositories (Merkle Search Trees)       │
│  CBOR/JSON data model with CID links                        │
│  Signed commits make repositories self-authenticating       │
│  Labels are separate signed metadata objects                 │
├─────────────────────────────────────────────────────────────┤
│  IDENTITY LAYER                                             │
│  DIDs (did:plc, did:web) are persistent account IDs         │
│  Handles are human-readable DNS names                       │
│  DID Documents publish keys and service endpoints            │
│  Bidirectional verification links handles ↔ DIDs            │
└─────────────────────────────────────────────────────────────┘
```

Each layer is independently verifiable. You don't need to trust any single server — you can verify cryptographic signatures yourself. This is what "self-authenticating" means.

### 1.2 Identity: DIDs and Handles

This is the heart of what our explorer will visualize.

**DIDs** (Decentralized Identifiers) are permanent, globally unique identifiers that never change. They follow the W3C DID standard. An example:

```
did:plc:ewvi7nxzyoun6zhxrhs64oiz
```

The `did:plc` method was created specifically for atproto. "PLC" stands for **Public Log of Changes** — every DID has a transparent, append-only log of all operations ever performed on it. The DID identifier itself is derived from the hash of the first ("genesis") operation, making it **self-certifying**: you can prove the DID belongs to whoever created it without trusting any central authority.

The `did:web` method is simpler: the DID is derived from a domain name.

```
did:web:alice.example.com
```

This resolves by fetching `https://alice.example.com/.well-known/did.json`. It's less portable (tied to domain ownership) but doesn't depend on the PLC directory server.

**Handles** are human-readable DNS names that serve as usernames. For example:

```
alice.bsky.social
```

Handles are *mutable* — you can change your handle without changing your DID. This is critical for account portability. The relationship between handles and DIDs is **bidirectional**:

```
                    resolve handle
   alice.bsky.social ─────────────────→ did:plc:ewvi7nxzyoun6zhxrhs64oiz
          │                                      │
          │  claim in alsoKnownAs                │  resolve DID
          │  (DID doc says "I am alice")          │
          └──────────────────────────────────────┘
                    must match!
```

If the DID document claims the handle, AND the handle resolves back to the same DID, the link is verified. If either direction fails, the handle is invalid.

**Handle resolution** uses two methods:

1. **DNS TXT record**: `_atproto.alice.bsky.social` → `did=did:plc:ewvi7nxzyoun6zhxrhs64oiz`
2. **HTTPS well-known**: `GET https://alice.bsky.social/.well-known/atproto-did` → `did:plc:ewvi7nxzyoun6zhxrhs64oiz`

Both can be tried in parallel; DNS takes priority if they disagree.

### 1.3 DID Documents

When you resolve a DID, you get a **DID Document** — a JSON object with these critical fields:

```json
{
  "@context": ["https://www.w3.org/ns/did/v1"],
  "id": "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
  "alsoKnownAs": ["at://alice.bsky.social"],
  "verificationMethod": [{
    "id": "did:plc:ewvi7nxzyoun6zhxrhs64oiz#atproto",
    "type": "Multikey",
    "controller": "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
    "publicKeyMultibase": "zQ3shXjHeiBuRCKmM36cuYnm7YEMzhGnCmCyW92sRJ9pribSF"
  }],
  "service": [{
    "id": "#atproto_pds",
    "type": "AtprotoPersonalDataServer",
    "serviceEndpoint": "https://bsky.social"
  }]
}
```

The fields mean:

- **`id`**: The DID itself. Must match what you asked for.
- **`alsoKnownAs`**: URIs for other names. The `at://` entry is the claimed handle. This is the DID→Handle direction of bidirectional verification.
- **`verificationMethod`**: Public keys. The entry ending `#atproto` is the signing key used to authenticate repository commits. The key is in Multikey format (multibase-encoded, with multicodec prefix).
- **`service`**: Network endpoints. The entry ending `#atproto_pds` tells you where the user's Personal Data Server is. This is how you discover where a user's data lives.

### 1.4 did:plc Internals

The PLC directory (`web.plc.directory`) maintains an append-only log of **operations** for each DID. Every operation is signed by a **rotation key**. The structure is:

```
Genesis Operation (signed by rotation key)
    │
    ├── type: "plc_operation"
    ├── rotationKeys: [did:key:z6Pk..., did:key:z6Mk...]  ← control the DID
    ├── verificationMethods: { atproto: did:key:zQ3s... }  ← signs repo commits
    ├── alsoKnownAs: ["at://alice.bsky.social"]            ← claimed handle
    ├── services: { atproto_pds: { type: ..., endpoint: https://... } }
    ├── prev: null                                         ← first operation
    └── sig: base64url-encoded signature
         │
    Update Operation (signed by a rotation key from above)
    ├── prev: CID of genesis operation
    └── sig: ...
         │
    Another Update ...
```

Key properties:

- **Self-certifying**: The DID is the base32-encoded truncated SHA-256 hash of the genesis operation. No one can forge a DID without the original rotation key.
- **Key rotation**: Rotation keys can be replaced in update operations, enabling recovery from compromised keys.
- **Recovery**: A special recovery window exists where a previous rotation key can override a recent update (anti-takeover protection).
- **Tombstone**: A special operation type that permanently deactivates a DID, clearing all data fields.
- **Transparency**: The PLC directory publishes all operations publicly. Anyone can audit the history of any DID.

### 1.5 Repositories: Self-Authenticating Data

Every atproto account has a **repository** — a Merkle-tree data structure that stores all of the account's public records. Repositories are **self-authenticating**: every mutation is signed, and the signature can be verified against the DID document's signing key.

The data structure is a **Merkle Search Tree (MST)**:

```
                        Commit (signed by DID signing key)
                        ┌───┬───┐
                        │did│rev│sig│
                        └───┴───┘
                            │
                            ▼ data (CID link)
                       MST Root Node
                    ┌──────┼──────┐
                    │      │      │
               ┌────┴─┐ ┌──┴──┐ ┌┴─────┐
               │app.  │ │app. │ │app.  │
               │bsky. │ │bsky.│ │bsky. │
               │feed. │ │act. │ │feed. │
               │post/ │ │pref │ │like/ │
               │3k5...│ │     │ │8ab...│
               └──────┘ └─────┘ └──────┘
```

Repository paths follow the pattern `<collection>/<rkey>`:

- `collection` is a NSID like `app.bsky.feed.post`
- `rkey` (record key) is typically a TID (Timestamp ID) like `3k5qb3hcr3f2c`

These combine into **AT-URIs** — globally unique references to any record:

```
at://did:plc:ewvi7nxzyoun6zhxrhs64oiz/app.bsky.feed.post/3k5qb3hcr3f2c
     ─────────────────────────────────── ─────────────────── ────────────
     authority (DID or handle)           collection (NSID)   rkey (TID)
```

Repositories are exported as **CAR files** (Content Addressable aRchives) — a binary format containing all the blocks (commits, MST nodes, records) referenced by CID.

### 1.6 The Network: PDS, Relay, AppView

```
┌─────────┐       ┌─────────┐       ┌─────────┐
│  Client  │──────▶│   PDS   │◀─────▶│  Relay   │
│ (mobile  │ XRPC  │(Personal│       │(BGS)     │
│  or web) │       │  Data   │       │aggregates│
│          │       │ Server) │       │ firehose │
└─────────┘       └────┬────┘       └────┬─────┘
                       │                  │
                       │                  ▼
                       │           ┌─────────┐
                       └──────────▶│ AppView  │
                         proxied   │(indexing,│
                         XRPC      │ search,  │
                                   │ feeds)   │
                                   └─────────┘
```

- **PDS** (Personal Data Server): Hosts accounts, stores repositories, manages authentication, signs commits, proxies client requests. Every account has exactly one PDS at a time (declared in the DID document).
- **Relay** (BGS, Big Graph Service): Subscribes to all PDS event streams and outputs a unified **firehose** — a single WebSocket stream of all network events.
- **AppView**: Application-specific indexing service. Reads the firehose and builds query indexes (search, feeds, etc.). Clients talk to AppViews through PDS proxying.

### 1.7 XRPC and Lexicons

**XRPC** is the HTTP-based RPC system used throughout the protocol. Every API endpoint is described by a **Lexicon** schema, identified by a **Namespaced ID (NSID)**:

```
com.atproto.identity.resolveHandle
─── ──────── ──────── ──────────────
domain  authority  method  method name
```

Lexicon schemas define:

- **Query/Procedure endpoints**: HTTP GET/POST APIs with typed request/response bodies
- **Record schemas**: Data types stored in repositories
- **Subscription endpoints**: WebSocket event streams
- **Permission sets**: Bundles of OAuth scopes

### 1.8 Permissions and OAuth

Atproto uses **OAuth** (specifically, DPoP-bound OAuth 2.0 with PKCE) for client authorization. Permissions are expressed as **scopes** that grant access to specific resources:

| Resource | Controls | Example Scope |
|----------|----------|---------------|
| `repo` | Write access to records | `repo:app.bsky.feed.post` |
| `rpc` | Authenticated API calls | `rpc:app.bsky.feed.getFeed?aud=did:web:api.bsky.app%23bsky_appview` |
| `blob` | Upload media | `blob:*/*` |
| `identity` | DID and handle changes | `identity:handle` |
| `account` | Email, repo import | `account:email` |

**Permission sets** bundle many granular permissions into user-friendly groups (e.g., "Basic App Functionality") and are published as Lexicon schemas themselves. This allows apps to request `include:com.atproto.authBasic` instead of listing 50 individual scopes.

### 1.9 Labels

Labels are lightweight, individually signed metadata objects that can be attached to any account or content. They are the building blocks of atproto's **decentralized moderation** system:

```
{
  "src": "did:plc:labeler-service...",     ← who issued the label
  "uri": "at://did:plc:target.../...",    ← what is labeled
  "val": "adult-content",                 ← the label value
  "neg": false,                           ← negative label? (removal)
  "sig": base64url-bytes                  ← cryptographic signature
}
```

Labelers sign labels with their own key (a separate `#atproto_label` verification method in their DID document). Anyone can run a labeler. Clients choose which labelers to trust.

### 1.10 Cryptography

Atproto uses two elliptic curves:

- **secp256k1 (k256)**: Used for PLC rotation keys and legacy signing keys
- **NIST P-256 (p256)**: Used for atproto signing keys (the `#atproto` verification method)

Public keys are encoded in **Multikey** format (multibase base58btc with multicodec prefix). Signatures use ECDSA-SHA256 in low-S canonical form, encoded as raw (r,s) bytes in base64url.

Repository commits are signed by hashing the unsigned commit (DRISL CBOR serialization) with SHA-256, then signing the raw hash with the signing key.

---

## Part 2: System Architecture

### 2.1 Go Backend

The backend is a single Go binary that serves both the API and the embedded frontend. It uses Go 1.22+'s enhanced `http.ServeMux` for routing.

#### Package Structure

```
cmd/
  server/           ← main package, starts the HTTP server
internal/
  api/              ← HTTP handler layer
    identity.go     ← /api/identity/{...} handlers
    repository.go   ← /api/repo/{...} handlers
    firehose.go     ← /api/firehose/ws handler
    permissions.go  ← /api/permissions/{...} handlers
    labels.go       ← /api/labels/{...} handlers
  resolver/         ← wraps indigo identity resolution
    directory.go    ← Directory (handle + DID resolution)
    verification.go ← bidirectional verification logic
  repo/             ← repository inspection
    reader.go       ← reads repo CAR, walks MST
  firehose/         ← firehose subscription client
    subscriber.go   ← connects to relay, parses events
  embed/            ← go:embed frontend build output
    frontend.go     ← embed directive + ServeMux handler
```

#### API Endpoints

```
# Identity
GET /api/identity/resolve/{identifier}     ← resolve handle or DID
GET /api/identity/verify/{handle}         ← bidirectional verification chain
GET /api/identity/did-document/{did}      ← fetch and parse DID document
GET /api/identity/handle-resolution/{handle} ← show both DNS + HTTPS methods

# Repository
GET /api/repo/describe/{did}              ← repo metadata (collections, record counts)
GET /api/repo/records/{did}/{collection}   ← list records in a collection
GET /api/repo/record/{did}/{collection}/{rkey} ← single record

# Firehose
WS  /api/firehose/ws                      ← live event stream (filtered)

# Permissions
GET /api/permissions/explain/{scope}      ← parse and explain a scope string
GET /api/permissions/did/{did}            ← show available scopes for DID

# Labels
GET /api/labels/{did}                     ← labels for a DID
```

#### Key Packages from Indigo

| Package | Path | What It Provides |
|---------|------|-----------------|
| `identity` | `github.com/bluesky-social/indigo/atproto/identity` | `Directory` interface, handle→DID, DID→doc, bidirectional verification |
| `syntax` | `github.com/bluesky-social/indigo/atproto/syntax` | `DID`, `Handle`, `ATURI`, `NSID`, `RecordKey`, `TID` parsing types |
| `atclient` | `github.com/bluesky-social/indigo/atproto/atclient` | HTTP API client for XRPC calls |
| `repo` | `github.com/bluesky-social/indigo/atproto/repo` | Repository parsing, MST walking, CAR reading |
| `atcrypto` | `github.com/bluesky-social/indigo/atproto/atcrypto` | Signature verification, key parsing |
| `didplc` | `github.com/did-method-plc/go-didplc/didplc` | PLC operation log client |

#### Identity Resolution Flow (Backend)

```go
// Pseudocode for the resolver layer

func ResolveIdentifier(id string) (*IdentityResult, error) {
    // Parse input: is it a handle or a DID?
    if strings.HasPrefix(id, "did:") {
        return resolveFromDID(id)
    }
    return resolveFromHandle(id)
}

func resolveFromHandle(handle string) (*IdentityResult, error) {
    result := &IdentityResult{}
    
    // Step 1: Try DNS TXT resolution
    txt, err := net.LookupTXT("_atproto." + handle)
    result.DNSResolution = txt  // record what we found
    
    // Step 2: Try HTTPS well-known resolution
    resp, err := http.Get("https://" + handle + "/.well-known/atproto-did")
    result.HTTPSResolution = resp
    
    // Step 3: Resolve the DID
    didDoc, err := directory.ResolveDID(did)
    result.DIDDocument = didDoc
    
    // Step 4: Bidirectional verification
    claimedHandle := extractHandle(didDoc)  // from alsoKnownAs
    resolvedDID := resolveHandle(claimedHandle)
    result.Verified = (resolvedDID == did)
    
    return result, nil
}
```

### 2.2 React Frontend

#### Component Tree

```
<App>
  ├── <TerminalLayout>           ← full-screen terminal aesthetic
  │   ├── <PromptBar>            ← handle/DID input at bottom
  │   └── <ContentArea>          ← scrollable output above
  │       ├── <IdentityView>     ← resolution steps, verification chain
  │       ├── <DIDDocumentView>  ← formatted DID doc with annotations
  │       ├── <RepoView>         ← MST tree, collections, records
  │       ├── <ATURIView>        ← parsed AT-URI with linked exploration
  │       ├── <PermissionView>   ← scope parser with explanations
  │       ├── <LabelView>        ← labels for a DID
  │       └── <FirehoseView>     ← live event stream
  └── <StatusBar>                ← minimal status line (connection state)
```

#### RTK-Query API Slice

```typescript
// Pseudocode for the RTK-Query setup

const atprotoApi = createApi({
  reducerPath: 'atprotoApi',
  baseQuery: fetchBaseQuery({ baseUrl: '/api' }),
  endpoints: (builder) => ({
    resolveIdentity: builder.query<IdentityResult, string>({
      query: (identifier) => `identity/resolve/${encodeURIComponent(identifier)}`,
    }),
    verifyHandle: builder.query<VerificationResult, string>({
      query: (handle) => `identity/verify/${encodeURIComponent(handle)}`,
    }),
    getDIDDocument: builder.query<DIDDocument, string>({
      query: (did) => `identity/did-document/${encodeURIComponent(did)}`,
    }),
    describeRepo: builder.query<RepoDescription, string>({
      query: (did) => `repo/describe/${encodeURIComponent(did)}`,
    }),
    listRecords: builder.query<RecordList, { did: string; collection: string }>({
      query: ({ did, collection }) => 
        `repo/records/${encodeURIComponent(did)}/${collection}`,
    }),
    getRecord: builder.query<Record, { did: string; collection: string; rkey: string }>({
      query: ({ did, collection, rkey }) =>
        `repo/record/${encodeURIComponent(did)}/${collection}/${rkey}`,
    }),
    explainPermission: builder.query<PermissionExplanation, string>({
      query: (scope) => `permissions/explain/${encodeURIComponent(scope)}`,
    }),
    getLabels: builder.query<Label[], string>({
      query: (did) => `labels/${encodeURIComponent(did)}`,
    }),
  }),
});
```

#### Firehose WebSocket

```typescript
// Pseudocode for firehose subscription via RTK-Query cacheLifecycle

const firehoseSlice = createSlice({
  name: 'firehose',
  initialState: { events: [] as FirehoseEvent[], connected: false },
  reducers: {
    addEvent: (state, action) => {
      state.events.unshift(action.payload);
      if (state.events.length > 500) state.events.pop();
    },
    setConnected: (state, action) => { state.connected = action.payload; },
  },
});
```

### 2.3 macOS 1 Retro UI Design

The visual design is inspired by the original 1984 Macintosh: **1-bit monochrome** (black and white only), with tiny color accents used *only* as text foreground color for semantic highlighting.

#### Design Tokens

```
─── Colors ───
  bg-primary:        #000000     (pure black)
  bg-secondary:      #1a1a1a     (slightly lighter black for panels)
  fg-primary:        #ffffff     (white text)
  fg-secondary:      #888888     (gray — labels, metadata)
  fg-dim:            #555555     (dark gray — comments, disabled)
  
  ── Accent colors (TEXT FG ONLY, never background) ──
  accent-did:        #00ff00     (green — DIDs)
  accent-handle:     #00ccff     (cyan — handles)
  accent-uri:        #ffcc00     (yellow — AT-URIs, links)
  accent-key:        #ff66ff     (magenta — keys, signatures)
  accent-error:      #ff3333     (red — errors, invalid)
  accent-success:    #00ff00     (green — verified, valid)
  accent-label:      #ff9900     (orange — labels)
  accent-scope:      #66ffcc     (teal — permission scopes)

─── Typography ───
  font-mono:         "Pixelated", monospace    ← pixel-perfect bitmap font
  font-size-base:    13px       (matches original Mac)
  font-size-sm:      11px
  font-size-lg:      15px
  line-height:       1.4

─── Spacing ───
  spacing-unit:      8px        (consistent 8px grid)
  padding:           8px 12px

─── Borders ───
  border-width:      1px
  border-color:      #333333    (subtle, not distracting)
  border-style:      solid
```

#### Layout

```
┌─────────────────────────────────────────────────────────────────┐
│                                                                 │
│  > resolve alice.bsky.social                                    │
│                                                                 │
│  ┌─ Handle Resolution ────────────────────────────────────────┐  │
│  │                                                           │  │
│  │  Input:    alice.bsky.social                              │  │
│  │                                                           │  │
│  │  Step 1:  DNS TXT _atproto.alice.bsky.social              │  │
│  │           → did=did:plc:ewvi7nxzyoun6zhxrhs64oiz          │  │
│  │           ✓ DNS resolved                                  │  │
│  │                                                           │  │
│  │  Step 2:  HTTPS https://alice.bsky.social                 │  │
│  │            /.well-known/atproto-did                       │  │
│  │           → did:plc:ewvi7nxzyoun6zhxrhs64oiz              │  │
│  │           ✓ HTTPS resolved                                │  │
│  │                                                           │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                 │
│  ┌─ DID Document ─────────────────────────────────────────────┐ │
│  │                                                            │ │
│  │  id:               did:plc:ewvi7nxzyoun6zhxrhs64oiz       │ │
│  │  alsoKnownAs:      at://alice.bsky.social                  │ │
│  │  signing key:      zQ3shXjH...  (#atproto)                │ │
│  │  PDS endpoint:     https://bsky.social  (#atproto_pds)    │ │
│  │                                                            │ │
│  │  ✓ Bidirectional verification PASSED                      │ │
│  │  ✓ Signing key present and valid                          │ │
│  │  ✓ PDS endpoint reachable                                 │ │
│  │                                                            │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                 │
│  > _                                                            │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

No menu bar. No window chrome. No rounded corners. No gradients. No shadows. Just a single monochrome field of text. The cursor is a blinking block. The prompt line at the bottom is where you type commands.

#### Commands

The frontend accepts commands in a CLI-like syntax:

```
resolve <handle-or-did>       ← resolve identity, show full chain
did <did>                     ← show DID document details
handle <handle>               ← show handle resolution steps
verify <handle>               ← bidirectional verification only
repo <did>                    ← describe repository
records <did> <collection>    ← list records in collection
record <at-uri>               ← show a single record
permissions <scope-string>    ← parse and explain a permission scope
labels <did>                  ← show labels for an account
firehose                      ← start/stop firehose stream
at-uri <uri>                  ← parse an AT-URI
help                          ← show available commands
```

---

## Part 3: Implementation Phases

### Phase 1: Project Skeleton and Go Backend Foundation

**Goal**: Get a running Go server that serves a placeholder React app and has the identity resolution API working.

**Files to create/modify**:
- `go.mod` — module definition, indigo dependencies
- `cmd/server/main.go` — entry point, ServeMux setup
- `internal/api/identity.go` — identity resolution handlers
- `internal/resolver/directory.go` — wrap indigo Directory
- `internal/embed/frontend.go` — go:embed directive
- `frontend/` — Vite + React scaffold
- `Makefile` — build targets

**API endpoints**:
- `GET /api/identity/resolve/{identifier}`
- `GET /api/identity/verify/{handle}`
- `GET /api/identity/did-document/{did}`

**Pseudocode**:

```go
// cmd/server/main.go
package main

import (
    "net/http"
    "log"
    
    "atproto-did-explorer/internal/api"
    "atproto-did-explorer/internal/resolver"
    "atproto-did-explorer/internal/embed"
)

func main() {
    dir := resolver.NewDirectory()
    mux := http.NewServeMux()
    
    // API routes
    mux.HandleFunc("GET /api/identity/resolve/{identifier}", api.ResolveIdentity(dir))
    mux.HandleFunc("GET /api/identity/verify/{handle}", api.VerifyHandle(dir))
    mux.HandleFunc("GET /api/identity/did-document/{did}", api.GetDIDDocument(dir))
    
    // Frontend (embedded)
    mux.Handle("/", frontend.Handler())
    
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

```go
// internal/resolver/directory.go
package resolver

import (
    "context"
    
    "github.com/bluesky-social/indigo/atproto/identity"
    "github.com/bluesky-social/indigo/atproto/syntax"
)

type Directory struct {
    inner *identity.Directory
}

func NewDirectory() *Directory {
    dir := identity.NewDefaultDirectory(identity.DirectoryOpts{})
    return &Directory{inner: dir}
}

type IdentityResult struct {
    Input           string        `json:"input"`
    InputType       string        `json:"inputType"`  // "handle" or "did"
    DID             string        `json:"did"`
    Handle          string        `json:"handle"`
    DIDDocument     any           `json:"didDocument"`
    DNSResolution   *DNSResult    `json:"dnsResolution,omitempty"`
    HTTPSResolution *HTTPSResult  `json:"httpsResolution,omitempty"`
    Verified        bool          `json:"verified"`
    SigningKey      string        `json:"signingKey"`
    PDSEndpoint     string        `json:"pdsEndpoint"`
    Errors          []string      `json:"errors,omitempty"`
}
```

### Phase 2: Frontend Foundation — Terminal UI

**Goal**: Build the macOS 1 retro terminal UI shell with the command parser and identity resolution display.

**Files to create/modify**:
- `frontend/src/App.tsx` — root layout
- `frontend/src/components/TerminalLayout.tsx` — full-screen terminal container
- `frontend/src/components/PromptBar.tsx` — command input
- `frontend/src/components/ContentArea.tsx` — scrollable output
- `frontend/src/components/IdentityView.tsx` — identity resolution results
- `frontend/src/components/DIDDocumentView.tsx` — DID document display
- `frontend/src/store/api.ts` — RTK-Query slice
- `frontend/src/store/index.ts` — Redux store setup
- `frontend/src/theme/` — CSS custom properties, retro font

**Key CSS patterns**:

```css
:root {
  --bg-primary: #000000;
  --bg-secondary: #1a1a1a;
  --fg-primary: #ffffff;
  --fg-secondary: #888888;
  --fg-dim: #555555;
  --accent-did: #00ff00;
  --accent-handle: #00ccff;
  --accent-uri: #ffcc00;
  --accent-key: #ff66ff;
  --accent-error: #ff3333;
  --accent-success: #00ff00;
  --font-mono: "PX437 IBM VGA8", "Monaco", "Menlo", monospace;
}

body {
  margin: 0;
  padding: 0;
  background: var(--bg-primary);
  color: var(--fg-primary);
  font-family: var(--font-mono);
  font-size: 13px;
  line-height: 1.4;
  overflow: hidden;
  height: 100vh;
}

.did { color: var(--accent-did); }
.handle { color: var(--accent-handle); }
.at-uri { color: var(--accent-uri); }
.key { color: var(--accent-key); }
.error { color: var(--accent-error); }
.valid { color: var(--accent-success); }
```

### Phase 3: Repository Explorer

**Goal**: Add repository browsing — describe repo, list collections, view records.

**Files to create/modify**:
- `internal/api/repository.go` — repo API handlers
- `internal/repo/reader.go` — repo inspection via PDS XRPC calls
- `frontend/src/components/RepoView.tsx` — repository display
- `frontend/src/components/RecordView.tsx` — individual record viewer
- `frontend/src/components/ATURIView.tsx` — AT-URI parser display

**API endpoints**:
- `GET /api/repo/describe/{did}`
- `GET /api/repo/records/{did}/{collection}`
- `GET /api/repo/record/{did}/{collection}/{rkey}`

**Pseudocode for repo reader**:

```go
// internal/repo/reader.go
// Uses atclient to make XRPC calls to the user's PDS

func (r *Reader) DescribeRepo(ctx context.Context, did syntax.DID) (*RepoDescription, error) {
    // 1. Resolve DID → get PDS endpoint
    identity, err := r.dir.ResolveDID(ctx, did)
    pdsURL := extractPDS(identity)
    
    // 2. Call com.atproto.repo.describeRepo on the PDS
    client := r.clientForPDS(pdsURL)
    resp, err := client.Com.Atproto.Repo.DescribeRepo(ctx, did.String())
    
    // 3. Enrich with MST structure info
    return &RepoDescription{
        DID:         did.String(),
        Handle:      resp.Handle,
        Collections: resp.Collections,
        // ... additional fields
    }, nil
}
```

### Phase 4: Permission Scope Parser

**Goal**: Add a permission scope explainer that parses scope strings and shows what each grants.

**Files to create/modify**:
- `internal/api/permissions.go` — permission parsing handlers
- `internal/permissions/parser.go` — scope string parser
- `frontend/src/components/PermissionView.tsx` — scope display

**API endpoints**:
- `GET /api/permissions/explain/{scope}` — parse and explain a scope string

**Pseudocode for scope parser**:

```go
// Parse a scope string like "repo:app.bsky.feed.post?action=create&action=delete"
func ParseScope(scope string) (*PermissionExplanation, error) {
    parts := strings.SplitN(scope, "?", 2)
    resourcePart := parts[0]
    params := map[string][]string{}
    if len(parts) > 1 {
        // parse query-string style params
    }
    
    // Split resource:positional
    segments := strings.SplitN(resourcePart, ":", 2)
    resource := segments[0]
    positional := ""
    if len(segments) > 1 {
        positional = segments[1]
    }
    
    switch resource {
    case "repo":
        return explainRepoPermission(positional, params)
    case "rpc":
        return explainRPCPermission(positional, params)
    case "blob":
        return explainBlobPermission(positional, params)
    case "identity":
        return explainIdentityPermission(positional, params)
    case "account":
        return explainAccountPermission(positional, params)
    case "include":
        return explainPermissionSet(positional, params)
    default:
        return nil, fmt.Errorf("unknown resource type: %s", resource)
    }
}
```

### Phase 5: Firehose Monitor

**Goal**: Subscribe to the relay firehose and display identity-related events in real time.

**Files to create/modify**:
- `internal/api/firehose.go` — WebSocket handler
- `internal/firehose/subscriber.go` — relay subscription client
- `frontend/src/components/FirehoseView.tsx` — event stream display
- `frontend/src/store/firehoseSlice.ts` — WebSocket management

**API endpoints**:
- `WS /api/firehose/ws` — proxied firehose with identity event filtering

**Pseudocode for firehose subscriber**:

```go
// internal/firehose/subscriber.go
// Connects to wss://bsky.network/xrpc/com.atproto.sync.subscribeRepos

func (s *Subscriber) Start(ctx context.Context, relayURL string) (<-chan Event, error) {
    conn, _, err := websocket.DefaultDialer.Dial(relayURL, nil)
    
    // Read frames: CAR blocks + event headers
    // Parse commit ops: create, update, delete
    // Parse identity events: handle changes, DID updates
    // Filter for identity-related events
    
    ch := make(chan Event, 100)
    go func() {
        defer close(ch)
        for {
            frame, err := readFrame(conn)
            // Parse header (type, seq, commit time)
            // Parse repo commit (did, rev, ops)
            // Emit identity events
            ch <- event
        }
    }()
    return ch, nil
}
```

### Phase 6: Labels Viewer

**Goal**: Show labels attached to an account and verify their signatures.

**Files to create/modify**:
- `internal/api/labels.go` — label query handlers
- `frontend/src/components/LabelView.tsx` — label display with signature verification

**API endpoints**:
- `GET /api/labels/{did}` — query labels for a DID

### Phase 7: Polish and Deployment

**Goal**: Production readiness — error handling, loading states, keyboard navigation, build optimization.

**Tasks**:
- Add comprehensive error boundaries
- Implement keyboard-only navigation (tab, arrow keys, enter)
- Add command history (up/down arrows in prompt)
- Optimize Vite build (code splitting, tree shaking)
- Add `Makefile` targets for `build`, `dev`, `test`
- Write README with usage instructions

---

## Part 4: Data Models and API Contracts

### 4.1 Identity Resolution Response

```json
{
  "input": "alice.bsky.social",
  "inputType": "handle",
  "steps": [
    {
      "step": "dns_resolution",
      "label": "DNS TXT Lookup",
      "query": "_atproto.alice.bsky.social",
      "result": "did=did:plc:ewvi7nxzyoun6zhxrhs64oiz",
      "status": "success",
      "duration_ms": 45
    },
    {
      "step": "https_resolution",
      "label": "HTTPS Well-Known",
      "query": "https://alice.bsky.social/.well-known/atproto-did",
      "result": "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
      "status": "success",
      "duration_ms": 120
    },
    {
      "step": "did_resolution",
      "label": "DID Document Fetch",
      "query": "https://plc.directory/did:plc:ewvi7nxzyoun6zhxrhs64oiz",
      "status": "success",
      "duration_ms": 85
    },
    {
      "step": "handle_verification",
      "label": "Bidirectional Verification",
      "handle_to_did": "match",
      "did_to_handle": "match",
      "status": "verified",
      "detail": "DID document claims alice.bsky.social, handle resolves back to same DID"
    }
  ],
  "did": "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
  "handle": "alice.bsky.social",
  "didDocument": { ... },
  "signingKey": "zQ3shXjH...",
  "pdsEndpoint": "https://bsky.social",
  "verified": true
}
```

### 4.2 DID Document Response

```json
{
  "did": "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
  "document": { ... },
  "parsed": {
    "handle": "alice.bsky.social",
    "signingKey": {
      "id": "#atproto",
      "type": "Multikey",
      "publicKeyMultibase": "zQ3shXjH...",
      "curveType": "p256"
    },
    "pds": {
      "id": "#atproto_pds",
      "type": "AtprotoPersonalDataServer",
      "endpoint": "https://bsky.social"
    },
    "additionalKeys": [],
    "additionalServices": []
  },
  "verification": {
    "handleValid": true,
    "signingKeyPresent": true,
    "pdsEndpointValid": true,
    "overallStatus": "healthy"
  }
}
```

### 4.3 Permission Explanation Response

```json
{
  "scope": "repo:app.bsky.feed.post?action=create&action=delete",
  "resource": "repo",
  "resourceDescription": "Write access to records in the account's public repository",
  "parameters": {
    "collection": {
      "value": "app.bsky.feed.post",
      "description": "The record type (NSID) this permission applies to",
      "isWildcard": false
    },
    "action": {
      "values": ["create", "delete"],
      "description": "Operations allowed on these records",
      "allActions": false
    }
  },
  "summary": "Create and delete posts (app.bsky.feed.post records) in the user's repository",
  "riskLevel": "medium",
  "riskExplanation": "Can create new posts and delete existing ones, but cannot edit existing posts"
}
```

---

## Part 5: Key Reference Tables

### 5.1 AT URI Scheme

```
at://<authority>/<collection>/<rkey>

at://alice.bsky.social/app.bsky.feed.post/3k5qb3hcr3f2c
at://did:plc:ewvi7nxzyoun6zhxrhs64oiz/app.bsky.feed.post/3k5qb3hcr3f2c
at://did:web:alice.com/app.bsky.actor.profile/self
```

| Component | Format | Example |
|-----------|--------|---------|
| authority | Handle or DID | `alice.bsky.social` or `did:plc:...` |
| collection | NSID | `app.bsky.feed.post` |
| rkey | Record Key (TID) | `3k5qb3hcr3f2c` or `self` |

### 5.2 Supported DID Methods

| Method | Resolution | Pros | Cons |
|--------|-----------|------|------|
| `did:plc` | PLC directory server | Self-certifying, key rotation, transparent log | Depends on PLC directory availability |
| `did:web` | HTTPS `/.well-known/did.json` | Simple, no directory dependency | Tied to domain, no portability |

### 5.3 Handle Resolution Methods

| Method | Mechanism | Example |
|--------|-----------|---------|
| DNS TXT | `_atproto.<handle>` TXT record | `did=did:plc:ewvi7nxzyoun6zhxrhs64oiz` |
| HTTPS | `GET https://<handle>/.well-known/atproto-did` | Plain text DID in response body |

### 5.4 Permission Resource Types

| Resource | Controls | Key Parameters |
|----------|----------|----------------|
| `repo` | Public repository records | `collection`, `action` |
| `rpc` | Authenticated API calls | `lxm`, `aud` |
| `blob` | Media uploads | `accept` (MIME types) |
| `identity` | DID and handle | `attr` (handle, *) |
| `account` | Hosting details | `attr` (email, repo), `action` |
| `include` | Reference a permission set | NSID of set, `aud` |

### 5.5 XRPC Methods Used

| NSID | Method | Purpose |
|------|--------|---------|
| `com.atproto.identity.resolveHandle` | GET | Resolve handle → DID |
| `com.atproto.identity.resolveIdentity` | GET | Resolve handle/DID → full identity |
| `com.atproto.repo.describeRepo` | GET | Get repo metadata |
| `com.atproto.repo.listRecords` | GET | List records in collection |
| `com.atproto.repo.getRecord` | GET | Get single record |
| `com.atproto.sync.subscribeRepos` | WS | Firehose event stream |
| `com.atproto.label.queryLabels` | GET | Query labels |

---

## Part 6: Testing and Validation Strategy

### 6.1 Backend Tests

- **Unit tests**: Identity parsing (syntax.DID, syntax.Handle, syntax.ATURI), scope parsing, DID document field extraction
- **Integration tests**: Live resolution against known DIDs (e.g., `did:plc:ewvi7nxzyoun6zhxrhs64oiz`), bidirectional verification
- **Handler tests**: httptest.NewRecorder against each API endpoint

### 6.2 Frontend Tests

- **Component tests**: Render IdentityView, DIDDocumentView with mock data
- **Integration tests**: Command parsing, RTK-Query mock service
- **Visual tests**: Snapshot tests for retro UI consistency

### 6.3 End-to-End Tests

- Start server, navigate to `http://localhost:8080`, type `resolve alice.bsky.social`, verify output contains DID and verification status

---

## Part 7: Risks, Alternatives, and Open Questions

### Risks

1. **PLC directory availability**: The PLC directory (`plc.directory`) could be down or rate-limit. Mitigate with caching and fallback to `com.atproto.identity.resolveHandle` on the PDS.
2. **CORS**: The Go server serves both API and frontend, so CORS is not an issue in production. During development, Vite proxy handles it.
3. **Firehose volume**: The full network firehose is high-volume. Mitigate by filtering to identity events only and capping the client-side buffer.
4. **Indigo API stability**: The `indigo` packages are "under active development" and may change. Pin to a specific commit hash in `go.mod`.

### Alternatives Considered

| Alternative | Why Not |
|-------------|---------|
| Use TypeScript SDK instead of Go | User explicitly requested Go backend |
| Use chi/echo/gin for routing | `net/http.ServeMux` with Go 1.22+ is sufficient and avoids dependencies |
| Server-side rendering | SPA is simpler; the API is the important part |
| GraphQL instead of REST | REST is simpler, maps directly to XRPC semantics |
| SWR/React Query instead of RTK-Query | User explicitly requested RTK-Query |

### Open Questions

1. Should the firehose support filtering by DID/collection on the backend, or send everything and let the frontend filter? (Leaning: backend filter)
2. Should we cache DID documents server-side with TTL? (Leaning: yes, 5-minute TTL with stale-while-revalidate)
3. Should the permission explainer resolve permission set Lexicons dynamically? (Leaning: yes, but with fallback for unresolvable sets)
4. Which bitmap/pixel font to use? Options: PX437 IBM VGA8, Chicago (original Mac), Monaco. (Leaning: try a few, pick the most readable at 13px)

---

## References

- `sources/01-spec-did.md` — AT Protocol DID specification
- `sources/02-spec-handle.md` — Handle specification
- `sources/03-guide-identity.md` — Identity guide
- `sources/04-spec-repository.md` — Repository specification
- `sources/05-spec-lexicon.md` — Lexicon specification
- `sources/06-spec-xrpc.md` — XRPC specification
- `sources/07-spec-atp.md` — ATP specification overview
- `sources/08-spec-permission.md` — Permission specification
- `sources/09-spec-label.md` — Label specification
- `sources/10-spec-sync.md` — Sync specification
- `sources/11-guide-data-repos.md` — Data repos guide
- `sources/12-guide-at-stack.md` — AT Stack guide
- `sources/13-guide-glossary.md` — Glossary
- `sources/14-federation-architecture.md` — Federation architecture
- `sources/15-go-oauth-tutorial.md` — Go OAuth tutorial
- `sources/16-did-plc-spec.md` — DID PLC specification v0.3
- `sources/21-ietf-at-architecture.md` — IETF architecture draft
- `sources/23-spec-oauth.md` — OAuth specification
- `sources/24-spec-cryptography.md` — Cryptography specification
- `sources/26-spec-nsid.md` — NSID specification
- `sources/28-indigo-repo.md` — Indigo repository README
