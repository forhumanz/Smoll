<h1 align="center">Smoll</h1>

> Built for the **Alan AI Health Hackathon 2**.

<table align="center" border="0" cellspacing="0" cellpadding="0"><tr>
  <td align="center" valign="middle" width="50%"><img src="assets/smoll.avif" alt="Smoll" height="220"></td>
  <td align="center" valign="middle" width="50%"><img src="assets/screenshot.png" alt="Smoll demo screenshot" height="220"></td>
</tr></table>

<p align="center">
  <img src="https://badgen.net/badge/Go/1.25/00ADD8" alt="Go 1.25">
  <img src="https://badgen.net/badge/React/19/61DAFB" alt="React 19">
  <img src="https://badgen.net/badge/Vite/8/646CFF" alt="Vite 8">
  <img src="https://badgen.net/badge/license/AGPL%203.0/green" alt="License: AGPL-3.0">
  <a href="https://github.com/forhumanz/Smoll/actions/workflows/ci.yml"><img src="https://github.com/forhumanz/Smoll/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
</p>

---

## Quick start

Requires Go 1.25+, Node.js 22+ and pnpm 10+ (`corepack enable`). You can add an API key in `.env` for LLM shortlists; without one, the demo uses a deterministic fallback.

```bash
git clone https://github.com/forhumanz/Smoll.git && cd Smoll
```

In one terminal, start the API:

```bash
cd app/api && DEMO_MODE=true go run ./cmd/api
```

In another, start the app:

```bash
cd app/web && pnpm install && pnpm dev
```

Open [http://localhost:3000](http://localhost:3000). In **Demo**, pick a persona and a context, trigger a decision, then choose an action or decline.

## Change the demo

Personas and contexts live in [`app/api/internal/demo/config.go`](app/api/internal/demo/config.go); actions live in [`app/api/internal/catalog/catalog.go`](app/api/internal/catalog/catalog.go). The LLM only picks IDs from that catalogue, it never invents an action.

## Deploy

The web app runs on Cloudflare Workers. The Go API is a long-lived HTTP server, so it needs a container host and is deployed separately.

### Web (Cloudflare Workers)

Releases are cut from `main` and deployed by [`.github/workflows/release.yml`](.github/workflows/release.yml) when a `v*` tag is pushed:

1. Bump the version in [`app/web/apps/web/package.json`](app/web/apps/web/package.json), commit and push to `main`.
2. Tag the commit and push the tag:

```bash
git tag v0.2.1
git push origin v0.2.1
```

The workflow refuses a tag that does not match the package version, runs the same checks as CI, builds with `VITE_API_URL`, runs `wrangler deploy`, then publishes a GitHub Release with generated notes. A failed deploy leaves the previous Worker version live.

One-time setup in the GitHub repository:

- `CLOUDFLARE_API_TOKEN` secret: an API token created from the **Edit Cloudflare Workers** template.
- `CLOUDFLARE_ACCOUNT_ID` secret: your Cloudflare account ID.
- `VITE_API_URL` variable: the public URL of the Go API. It is compiled into the browser bundle, so it is not a secret.

If `VITE_API_URL` is missing, the workflow still deploys but adds a warning: the bundle falls back to `http://localhost:8080`. Once the variable is set, run the workflow manually on the existing tag (**Actions → Release → Run workflow**, input `v0.2.0`) to rebuild and redeploy without cutting a new release.

To deploy by hand instead:

```bash
cd app/web
pnpm install
pnpm --filter web exec wrangler login
pnpm --filter web build          # with VITE_API_URL set
pnpm --filter web exec wrangler deploy --tag v0.2.1 --message v0.2.1
```

The Worker is configured by [`wrangler.jsonc`](app/web/apps/web/wrangler.jsonc) and named `smoll`; the first deploy prints its `*.workers.dev` URL. Add a custom domain from the Cloudflare dashboard if needed.

### API (container)

Build the image from [`app/api/Dockerfile`](app/api/Dockerfile) and run it on a container host such as Fly.io, Railway, Render, or Cloudflare Containers. Set:

- `HACKATHON_AI_BASE_URL`, `HACKATHON_AI_KEY`, `LLM_MODEL` for the LLM.
- `CORS_ALLOWED_ORIGINS=https://<worker-host>` so the browser can call the API.
- `TRUST_PROXY_HEADERS=true` only when the API sits behind a trusted proxy or CDN, so the rate limiter sees the real client IP.
- `DEMO_MODE=true` for a public demo, `false` otherwise.

## License

[AGPL-3.0](LICENSE)
