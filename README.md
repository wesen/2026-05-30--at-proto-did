# AT Protocol DID Explorer

An interactive web tool for exploring the AT Protocol's identity, data, and permission systems in real time. Built with Go + React/Vite/RTK-Query.

## Quick Start

```bash
# Build everything (frontend + Go binary)
make full

# Run the server
./atproto-did-explorer

# Open in browser
open http://localhost:8090
```

## Development

```bash
# Terminal 1: Go backend with hot-reload
make dev

# Terminal 2: Vite frontend dev server (proxies /api to :8090)
make frontend-dev
```

## Architecture

```
Browser (React/Vite/RTK-Query)  →  Go Server (net/http.ServeMux)  →  AT Protocol Network
                                        ↓
                                  indigo Go SDK
                                  (atproto/identity, atproto/syntax)
```

- **Single binary**: Frontend is embedded via `go:embed`
- **Identity resolution**: DNS TXT + HTTPS well-known + DID document + bidirectional verification
- **Repository exploration**: PDS XRPC calls via `com.atproto.repo.*`
- **Permission parsing**: Full scope string parser for all 6 resource types

## Commands

| Command | Description |
|---------|-------------|
| `resolve <handle-or-did>` | Resolve identity, showing all steps |
| `repo <did>` | Describe a repository's collections |
| `permissions <scope>` | Parse and explain a permission scope |
| `verify <handle>` | Bidirectional handle verification |
| `help` | Show all commands |
| `clear` | Clear terminal output |

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/identity/resolve/{identifier}` | Resolve handle or DID with steps |
| GET | `/api/identity/verify/{handle}` | Bidirectional verification |
| GET | `/api/identity/did-document/{did}` | Parsed DID document |
| GET | `/api/repo/describe/{did}` | Repository metadata |
| GET | `/api/repo/records/{did}/{collection}` | List records |
| GET | `/api/repo/record/{did}/{collection}/{rkey}` | Single record |
| GET | `/api/permissions/explain/{scope}` | Parse permission scope |

## UI

macOS 1 retro monochrome inspired — black background, white text, tiny color accents:
- 🟢 Green: DIDs
- 🔵 Cyan: Handles
- 🟡 Yellow: AT-URIs
- 🟣 Magenta: Keys/Signatures
- 🔴 Red: Errors
- 🟠 Orange: Labels

## Testing

```bash
go test ./... -count=1 -v
```

11 permission scope parser tests passing.
