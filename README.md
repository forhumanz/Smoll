# Smoll

Application de démo anti-sédentarité pour le Alan AI Health Hackathon : interrompre les longues périodes assises par de petites actions-contextuelles, puis apprendre des réponses de l'utilisateur.

Smoll n'est pas un coach sportif. **Le runbook est la source de vérité** : produit, architecture, priorités et découpage en phases.

## Références

- [`AGENTS.md`](AGENTS.md) — conventions de travail et limites.
- [`Smoll_Hackathon_Runbook.md`](Smoll_Hackathon_Runbook.md) — source de vérité.
- [`docs/api-contract.md`](docs/api-contract.md) — routes, payloads et règle de récompense (Phase 0).
- [`docs/dataset.md`](docs/dataset.md) — dataset synthétique utilisé plus tard pour simuler une journée.
- `frontend/HACKATHON.md` — repères pour l'interface existante.

## Structure

```
.
├── backend/            API Go (contrats Phase 0, services à partir de la Phase 1)
│   └── internal/contracts/
├── dataset/            données synthétiques (non versionné)
├── docs/               cadrage Phase 0
├── frontend/           interface existante (dépôt Git propre)
├── .env.example        noms de variables, sans valeurs
├── AGENTS.md
└── Smoll_Hackathon_Runbook.md
```

## État de la Phase 0

| Tâche | État |
|---|---|
| T0.1 — `AGENTS.md` | Fait (présent avant cette itération) |
| T0.2 — Structs Go et contrats JSON | Fait (`backend/internal/contracts`, `docs/api-contract.md`) |
| T0.3 — Routes et payloads | Fait (`docs/api-contract.md`) |
| T0.4 — Repo, README, `.env.example` | Fait (le repo existait ; pas de branches vides créées) |
| T0.5 — API minimale et accès Qovery/AWS | Qovery/AWS considéré fait par l'équipe ; aucun serveur ajouté en Phase 0 |

Convention Git : `main` reste la branche par défaut. Les branches de phase (`phase-1-core`, etc.) seront créées lors du premier commit concerné, sans branches vides aujourd'hui. Aucun commit n'a été effectué dans cette itération.

## Configuration

```bash
cp .env.example .env
```

Variables utilisées par le projet :

| Variable | Rôle |
|---|---|
| `PORT` | Port de l'API Go (Phase 1). |
| `DATABASE_URL` | PostgreSQL si disponible, sinon fallback local (Phase 3). |
| `HACKATHON_AI_BASE_URL` | URL de base du gateway LLM du hackathon (Phase 2). |
| `HACKATHON_AI_KEY` | Clé runtime du gateway LLM (Phase 2). |
| `LLM_MODEL` | Modèle à utiliser, à fixer lors du test T2.1. |
| `HACKATHON_AI_CODING_KEY` | Identifiant de l'outil de développement uniquement ; jamais exposé à l'application ou au frontend. |

Les valeurs réelles sont dans un `.env` local ignoré par Git. Ne jamais committer `.env` ni une clé.

## Commandes

```bash
# Vérifier les contrats Go (Phase 0)
cd backend && go test ./... && go vet ./...

# Interface existante
cd frontend && pnpm install && pnpm dev
```

## Dataset

Le dataset se trouve dans `dataset/` mais n'est pas versionné (ignoré par `.gitignore`) ; voir [`docs/dataset.md`](docs/dataset.md). Il servira ultérieurement à simuler une journée. Ses conditions d'utilisation interdisent la publication.
