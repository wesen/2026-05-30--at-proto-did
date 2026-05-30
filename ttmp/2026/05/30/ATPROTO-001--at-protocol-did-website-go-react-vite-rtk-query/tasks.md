# Tasks

## TODO

- [x] Add tasks here

- [x] Phase 1: Go backend skeleton — go.mod, cmd/server/main.go, internal/api/identity.go, internal/resolver/directory.go, internal/embed/frontend.go, Makefile
- [x] Phase 1: Identity resolution API — GET /api/identity/resolve/{id}, GET /api/identity/verify/{handle}, GET /api/identity/did-document/{did}
- [ ] Phase 1: Frontend scaffold — Vite + React + RTK-Query setup, proxy config for /api
- [ ] Phase 2: Terminal UI shell — TerminalLayout, PromptBar, ContentArea, command parser, retro CSS theme
- [ ] Phase 2: IdentityView component — resolution steps display, DID document annotations, verification chain
- [ ] Phase 2: DIDDocumentView component — parsed DID document with field-level annotations and verification status
- [ ] Phase 3: Repository explorer — RepoView, RecordView, ATURIView, backend /api/repo/* endpoints
- [ ] Phase 4: Permission scope parser — PermissionView, backend /api/permissions/explain/{scope}
- [ ] Phase 5: Firehose monitor — WebSocket subscription, identity event filtering, FirehoseView component
- [ ] Phase 6: Labels viewer — LabelView, signature verification, /api/labels/{did}
- [ ] Phase 7: Polish — error handling, keyboard navigation, command history, build optimization, README
- [ ] Upload design doc + source material to reMarkable
