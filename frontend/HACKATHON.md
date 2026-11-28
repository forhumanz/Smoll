# Hackathon map

```bash
pnpm install
pnpm dev          # http://localhost:3000
```

## Where to edit

| You want to… | Open |
|---|---|
| Change landing copy | `apps/web/src/landing/` |
| Change the phone demo | `apps/web/src/demo/phone-simulation.tsx` |
| Change colors | `apps/web/src/styles.css` (`@theme`) |
| Compose the page | `apps/web/src/routes/index.tsx` |

## Folders

```
apps/web/src/
  landing/     page sections (hero, demo, why, how, faq, nav)
  demo/        iPhone mockup
  lib/         helpers (social meta, GitHub URL)
  ui/          icons
  routes/      TanStack pages
```

Images for the live site live in `apps/web/public/`.
Raw source files are in `assets/raw/`.
