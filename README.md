<h1 align="center">Smoll</h1>

<p align="center"><em>Small moves, right when you need them.</em></p>

> Built for the **Alan AI Health Hackathon**. Smoll interrupts long sitting periods with short, contextual movements, then learns from what you answer.

<table align="center" border="0" cellspacing="0" cellpadding="0"><tr>
  <td align="center" valign="middle" width="50%"><img src="assets/smoll.avif" alt="Smoll" height="220"></td>
  <td align="center" valign="middle" width="50%"><img src="assets/screenshot.png" alt="Smoll demo screenshot" height="220"></td>
</tr></table>

<p align="center">
  <img src="https://badgen.net/badge/Go/1.25/00ADD8" alt="Go 1.25">
  <img src="https://badgen.net/badge/React/19/61DAFB" alt="React 19">
  <img src="https://badgen.net/badge/Vite/8/646CFF" alt="Vite 8">
  <img src="https://badgen.net/badge/state/Hackathon%20demo/5C59F3" alt="State: Hackathon demo">
</p>

---

## Quick start

No API key and no database needed: the demo runs with in-memory storage and falls back to a deterministic shortlist when the LLM is unavailable. Requires Go 1.25+, Node.js 22+ and pnpm 10+ (`corepack enable`).

```bash
git clone https://github.com/forhumanz/Smoll.git && cd Smoll
```

**Terminal 1 — API**

```bash
cd backend && DEMO_MODE=true go run ./cmd/api
```

PowerShell: `$env:DEMO_MODE="true"; go run ./cmd/api`

**Terminal 2 — app**

```bash
cd frontend && pnpm install && pnpm dev
```

Open [http://localhost:3000](http://localhost:3000), go to **Demo**, pick a persona and a context, trigger a decision, then choose an action or decline. State is readable at `GET /api/history?user_id=demo-alex` and `GET /api/stats?user_id=demo-alex`.

## Try a scenario

The demo personas and contexts live in [`backend/internal/demo/config.go`](backend/internal/demo/config.go); the fixed action catalogue is in [`backend/internal/catalog/catalog.go`](backend/internal/catalog/catalog.go). The LLM only picks IDs from that catalogue — it never invents an action.

## Configuration

Copy `.env.example` to `.env` for local reference. Real values must stay out of Git. The Go binary does not read `.env`: export variables in the process environment.

| Variable | Purpose |
|---|---|
| `PORT` | API port (default `8080`). |
| `DATABASE_URL` | Reserved for PostgreSQL; this demo uses in-memory storage. |
| `HACKATHON_AI_BASE_URL`, `HACKATHON_AI_KEY` | Hackathon LLM gateway. |
| `LLM_MODEL` | Model used for the shortlist. |
| `DEMO_MODE` | `true` enables `POST /api/demo/reset` and `POST /api/demo/seed`. |
| `CORS_ALLOWED_ORIGINS` | Comma-separated browser origins; defaults to `http://localhost:3000`. |
| `VITE_API_URL` | Public frontend URL of the API (`frontend/apps/web/.env.example`). Compiled into the bundle, so pass it as a build argument for `frontend/Dockerfile`. Never put a secret in a `VITE_` variable. |

`HACKATHON_AI_CODING_KEY` in `.env.example` is a development-tooling identifier only; it is never exposed to the application or the frontend.

## Checks

```bash
cd backend && go test ./... && go vet ./...
cd frontend && pnpm install && pnpm check && pnpm test
```
