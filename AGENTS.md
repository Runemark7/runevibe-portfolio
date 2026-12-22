# Agent conventions

Read `GLOSSARY.md` before naming a domain concept. Use its words in code, API fields, and UI copy. If a term is vague, sharpen the glossary instead of inventing a synonym.

## Architecture

- `backend/internal/domain` imports only the standard library. No HTTP, no Postgres, no generated API types.
- Ports live in `backend/internal/ports`. Adapters live in `backend/internal/adapters`. `cmd/api` wires them.
- Change the API by editing `api/openapi.yaml`, then run `make generate`. Do not hand-edit `backend/internal/adapters/http/openapi/server.gen.go` or `frontend/src/api/schema.d.ts`.
- Only `frontend/src/ui/` may import `@patternfly/*`. Pages and features import `src/ui`.
- Visual tokens are the `--rv-*` variables in `frontend/src/ui/styles.css`; PatternFly tokens point at them. One accent colour, Schibsted Grotesk and IBM Plex Mono only, self-hosted in `frontend/public/fonts` (OFL). No gradients or glass.
- No colophon or self-referential filler: no font credits, "built with", "designed by", "this site", or process notes in public copy. The footer is name, GitHub, LinkedIn when set, and the year.
- Project screenshots live in `frontend/public/projects` as WebP at full and half width, mapped per slug in `features/portfolio/media.ts`. Capture them from the live sites; never show P&L, win rates, or worker hostnames. DealRadar gets a schematic, not a fake screenshot.

## Content

- Portfolio claims, numbers, and links come from the seed migration. Do not invent metrics, years, proficiency bars, live URLs, or repository URLs.
- Featured projects are only Riksdagsloggen (the main project), Paper Trading Bot, DealRadar (retired), and the Halmstad homes map, in that order. Warehouse is not featured; do not add it back.
- Private projects have no repository link. Do not add one.
- The LinkedIn URL stays null until a real URL is provided. Do not guess it.
- Do not put hostnames, IP addresses, or credentials in the repo. Production database access is `DATABASE_URL` from the environment or the Kubernetes Secret named in the Helm values.
- Riksdagskollen ingestion runs daily, with automated freshness alerting. Vote history starts in 2002/03. Do not call that history complete.
- The paper-trading bot is paper-only. Do not claim profits.

## Tests and deploy

- Domain rules get unit tests. The Postgres adapter test runs when `DATABASE_URL` is set. CI sets `REQUIRE_DB=1`.
- Keep backend memory at 32Mi request / 128Mi limit and frontend nginx at 16Mi / 64Mi unless a measured failure says otherwise.
- The Helm chart and the Argo CD Application are prepared in-repo. Do not apply them, and do not change DNS or the registry, beyond what CI does on merge to main.
- Image-tag commits on main are the CI bot's job and include `[skip ci]`. Do not add that trailer to other commits.

## Decisions

Record an ADR in `docs/adr/` only when a choice is hard to reverse, surprising without the context, and the result of a real trade-off. Keep it to a short paragraph.
