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
RelatedFiles: []
ExternalSources: []
Summary: "Chronological investigation diary for ATPROTO-001"
LastUpdated: 2026-05-30
WhatFor: "Track implementation journey, failures, and decisions"
WhenToUse: "Before resuming work on this ticket, read this diary first"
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
- Upload design doc + source material to reMarkable
- Add detailed tasks to the ticket tasks.md
- Begin Phase 1 implementation (Go backend skeleton + identity API)
- Implement Phase 2 (frontend terminal UI)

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
