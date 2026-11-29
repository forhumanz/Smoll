<p align="center">
  <img src="assets/smoll.avif" alt="Smoll" width="320">
</p>

<h1 align="center">Smoll</h1>

<p align="center">
  Tiny, contextual movement nudges for long sitting sessions.
</p>

---

Smoll is a demo built for the **Alan AI Health Hackathon**. It interrupts sedentary periods with small, everyday movements instead of generic fitness coaching. It is not a fitness tracker and it makes no health claims.

## How it works

1. The demo sends a context (persona, place, time of day, sedentary minutes) to the Go API.
2. The API asks an LLM for **5 candidate actions** from a fixed catalogue, with a deterministic fallback when the LLM is unavailable.
3. A simplified contextual bandit (Thompson Sampling over Beta parameters) selects **2 actions** to present.
4. The user picks one or declines. Feedback updates the model and is recorded in the decision trace, history and stats.

## Stack

- **Backend** — Go HTTP API: context builder, action catalogue, compatibility filters, LLM shortlist and validator, bandit, feedback loop, in-memory store.
- **Frontend** — React, Vite, TanStack Router, Tailwind CSS, in a pnpm workspace.

## Run locally

```bash
# Terminal 1 — API with demo reset/seed routes enabled
cd backend
DEMO_MODE=true go run ./cmd/api          # bash
# PowerShell: $env:DEMO_MODE="true"; go run ./cmd/api

# Terminal 2 — frontend on http://localhost:3000
cd frontend
pnpm install
pnpm dev
```

Open http://localhost:3000, go to the **Demo** section, choose a persona and a context, trigger a decision, then answer or decline. Read the resulting state from `GET /api/history?user_id=demo-alex` and `GET /api/stats?user_id=demo-alex`.

## Configuration

Copy `.env.example` to `.env` for local reference. Real values must stay out of Git. The Go binary does not read `.env`: export variables in the process environment.

| Variable | Purpose |
|---|---|
| `PORT` | API port (default `8080`). |
| `DATABASE_URL` | Reserved for PostgreSQL; this demo uses in-memory storage. |
| `HACKATHON_AI_BASE_URL`, `HACKATHON_AI_KEY` | Hackathon LLM gateway. Without a key, the deterministic fallback is used (`llm_used: false`, `fallback_reason: llm_disabled`). |
| `LLM_MODEL` | Model used for the shortlist. |
| `DEMO_MODE` | `true` enables `POST /api/demo/reset` and `POST /api/demo/seed`. |
| `CORS_ALLOWED_ORIGINS` | Comma-separated browser origins; defaults to `http://localhost:3000`. |
| `VITE_API_URL` | Public frontend URL of the API (see `frontend/apps/web/.env.example`). It is compiled into the bundle, so pass `VITE_API_URL` as a build argument for `frontend/Dockerfile`. Never put a secret in a `VITE_` variable. |

`HACKATHON_AI_CODING_KEY` in `.env.example` is a development-tooling identifier only. It is never exposed to the application or the frontend.

## Checks

```bash
cd backend && go test ./... && go vet ./...
cd frontend && pnpm install && pnpm check && pnpm test
```
