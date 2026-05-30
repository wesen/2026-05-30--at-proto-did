---
Title: AT Protocol Source Material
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
Summary: "Downloaded and archived AT Protocol specification pages and guides"
LastUpdated: 2026-05-30
WhatFor: "Quick reference to all sourced AT Protocol specification material"
WhenToUse: "When looking up any AT Protocol spec detail during implementation"
---

# AT Protocol Source Material

## Goal

This document catalogs all downloaded AT Protocol specification and guide pages, stored in `sources/` within this ticket workspace. These are the primary reference materials for the DID explorer implementation.

## Source Index

| # | File | Source URL | Content |
|---|------|-----------|---------|
| 01 | `sources/01-spec-did.md` | https://atproto.com/specs/did | DID specification — blessed methods, syntax, DID document parsing |
| 02 | `sources/02-spec-handle.md` | https://atproto.com/specs/handle | Handle specification — syntax, DNS/HTTPS resolution, bidirectional verification |
| 03 | `sources/03-guide-identity.md` | https://atproto.com/guides/identity | Identity guide — handles, DIDs, DID documents, resolution examples |
| 04 | `sources/04-spec-repository.md` | https://atproto.com/specs/repository | Repository specification — MST, commits, CAR files, paths |
| 05 | `sources/05-spec-lexicon.md` | https://atproto.com/specs/lexicon | Lexicon specification — schema definition language for records, APIs, streams |
| 06 | `sources/06-spec-xrpc.md` | https://atproto.com/specs/xrpc | XRPC specification — HTTP-based RPC system |
| 07 | `sources/07-spec-atp.md` | https://atproto.com/specs/atp | AT Protocol overview — four layers, extension mechanism |
| 08 | `sources/08-spec-permission.md` | https://atproto.com/specs/permission | Permission specification — resource types, scope strings, permission sets |
| 09 | `sources/09-spec-label.md` | https://atproto.com/specs/label | Label specification — signed metadata for moderation |
| 10 | `sources/10-spec-sync.md` | https://atproto.com/specs/sync | Sync specification — firehose, repo sync, event streams |
| 11 | `sources/11-guide-data-repos.md` | https://atproto.com/guides/data-repos | Data repos guide — self-authenticating data structures |
| 12 | `sources/12-guide-at-stack.md` | https://atproto.com/guides/the-at-stack | AT Stack guide — PDS, Relay, AppView roles |
| 13 | `sources/13-guide-glossary.md` | https://atproto.com/guides/glossary | Glossary of AT Protocol terms |
| 14 | `sources/14-federation-architecture.md` | https://docs.bsky.app/docs/advanced-guides/federation-architecture | Federation architecture from Bluesky docs |
| 15 | `sources/15-go-oauth-tutorial.md` | https://atproto.com/guides/go-oauth-cli-tutorial | Go OAuth CLI tutorial — DPoP, PKCE flow |
| 16 | `sources/16-did-plc-spec.md` | https://web.plc.directory/spec/v0.1/did-plc | DID PLC specification — operation log, signing, rotation |
| 17 | `sources/17-spec-did-web.md` | (W3C did-method-web) | DID Web method reference |
| 21 | `sources/21-ietf-at-architecture.md` | https://www.ietf.org/archive/id/draft-newbold-at-architecture-00.html | IETF Internet Draft — AT Architecture overview |
| 23 | `sources/23-spec-oauth.md` | https://atproto.com/specs/oauth | OAuth specification — DPoP, PKCE, scopes |
| 24 | `sources/24-spec-cryptography.md` | https://atproto.com/specs/cryptography | Cryptography — key types, signing, Multikey format |
| 25 | `sources/25-spec-record-key.md` | https://atproto.com/specs/record-key | Record Key specification |
| 26 | `sources/26-spec-nsid.md` | https://atproto.com/specs/nsid | NSID specification — namespaced identifiers |
| 27 | `sources/27-spec-tid.md` | https://atproto.com/specs/tid | TID specification — timestamp IDs |
| 28 | `sources/28-indigo-repo.md` | https://github.com/bluesky-social/indigo | Indigo Go SDK README — packages, tools, development |

## Key Facts at a Glance

- **Blessed DID methods**: `did:plc` (self-certifying, transparent log) and `did:web` (domain-based)
- **Handle resolution**: DNS TXT (`_atproto.<handle>`) and HTTPS (`/.well-known/atproto-did`)
- **Verification**: Bidirectional — DID doc must claim handle, handle must resolve back to DID
- **Repository structure**: Merkle Search Tree (MST) with signed commits
- **Key curves**: secp256k1 (rotation keys) and P-256 (signing keys)
- **Key encoding**: Multikey format (multibase base58btc + multicodec prefix)
- **Permission resources**: `repo`, `rpc`, `blob`, `identity`, `account`
- **Go SDK**: `github.com/bluesky-social/indigo` — identity, syntax, repo, atcrypto, atclient packages
