## Summary

What changed and why?

## Checks

- [ ] `go test -count=1 ./internal/... ./tools/...`
- [ ] `go test -tags sqlite_fts5 -count=1 ./internal/... ./tools/...`
- [ ] `go vet ./...`
- [ ] `task check:filelen` and `task check:versions`
- [ ] `cd frontend && npm run check && npm test && npm run build`
- [ ] Docs updated (`docs/PROGRESS.md`, relevant docs, `CHANGELOG.md`)
- [ ] No secrets, `.env`, `opencode.json`, keystores, or local data included

## Screenshots / notes

Add screenshots for UI changes where helpful.
