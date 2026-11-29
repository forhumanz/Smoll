<h1 align="center">Smoll</h1>

<p align="center"><em>Small moves, right when you need them.</em></p>

> Built for the **Alan AI Health Hackathon**. Smoll breaks up long sitting periods with short, contextual movements.

<table align="center" border="0" cellspacing="0" cellpadding="0"><tr>
  <td align="center" valign="middle" width="50%"><img src="assets/smoll.avif" alt="Smoll" height="220"></td>
  <td align="center" valign="middle" width="50%"><img src="assets/screenshot.png" alt="Smoll demo screenshot" height="220"></td>
</tr></table>

<p align="center">
  <img src="https://badgen.net/badge/Go/1.25/00ADD8" alt="Go 1.25">
  <img src="https://badgen.net/badge/React/19/61DAFB" alt="React 19">
  <img src="https://badgen.net/badge/Vite/8/646CFF" alt="Vite 8">
  <img src="https://badgen.net/badge/license/AGPL%203.0/green" alt="License: AGPL-3.0">
</p>

---

## Quick start

Requires Go 1.25+, Node.js 22+ and pnpm 10+ (`corepack enable`). You can add an API key in `.env` for LLM shortlists; without one, the demo uses a deterministic fallback.

```bash
git clone https://github.com/forhumanz/Smoll.git && cd Smoll
# Terminal 1 — API
cd backend && DEMO_MODE=true go run ./cmd/api
# Terminal 2 — app
cd frontend && pnpm install && pnpm dev
```

Open [http://localhost:3000](http://localhost:3000). In **Demo**, pick a persona and a context, trigger a decision, then choose an action or decline.

## Change the demo

Personas and contexts live in [`backend/internal/demo/config.go`](backend/internal/demo/config.go); actions live in [`backend/internal/catalog/catalog.go`](backend/internal/catalog/catalog.go). The LLM only picks IDs from that catalogue, it never invents an action.

## License

[AGPL-3.0](LICENSE)
