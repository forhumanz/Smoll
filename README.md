# Smoll

Application de démo anti-sédentarité pour le Alan AI Health Hackathon : interrompre les longues périodes assises par de petites actions contextualisées, puis apprendre des réponses de l'utilisateur.

Smoll n'est pas un coach sportif. Le frontend envoie un contexte à l'API Go : celle-ci construit une shortlist de 5 actions à partir d'un catalogue statique (LLM avec fallback déterministe), puis un bandit contextualisé simplifié (Thompson Sampling) en présente 2. Les réponses mettent à jour les paramètres Beta et restent inspectables via l'historique et les statistiques.

## Structure

```
.
├── backend/     API Go (catalogue, bandit, LLM, routes, stockage en mémoire)
├── frontend/    interface web (React, Vite, pnpm)
└── .env.example noms de variables, sans valeurs
```

## Configuration

```bash
cp .env.example .env
```

| Variable | Rôle |
|---|---|
| `PORT` | Port de l'API Go. |
| `DATABASE_URL` | Réservé à PostgreSQL ; la démo utilise un stockage en mémoire. |
| `HACKATHON_AI_BASE_URL` | URL de base du gateway LLM du hackathon. |
| `HACKATHON_AI_KEY` | Clé runtime du gateway LLM. |
| `LLM_MODEL` | Modèle utilisé pour la shortlist. |
| `HACKATHON_AI_CODING_KEY` | Identifiant de l'outil de développement uniquement ; jamais exposé à l'application ou au frontend. |
| `DEMO_MODE` | `true` pour enregistrer `POST /api/demo/reset` et `POST /api/demo/seed` (absentes sinon). |
| `CORS_ALLOWED_ORIGINS` | Origines navigateur autorisées, séparées par des virgules ; défaut `http://localhost:3000`. |
| `VITE_API_URL` | Frontend uniquement (`frontend/apps/web/.env.example`) : URL de l'API, défaut `http://localhost:8080`. Publique, jamais un secret. |

Les valeurs réelles sont dans un `.env` local ignoré par Git. Ne jamais committer `.env` ni une clé. Le binaire Go ne lit pas `.env` : les variables doivent être définies dans l'environnement du processus. Sans `HACKATHON_AI_KEY`, le LLM est désactivé et chaque décision utilise le fallback déterministe (`llm_used: false`, `fallback_reason: llm_disabled`).

`VITE_API_URL` est compilé dans le bundle frontend : au build de l'image, l'argument `VITE_API_URL` du `frontend/Dockerfile` doit pointer vers l'API publique.

## Lancer la boucle en local

```bash
# Terminal 1 — API avec les routes reset/seed (mode démo)
cd backend && DEMO_MODE=true go run ./cmd/api          # bash
# PowerShell : $env:DEMO_MODE="true"; go run ./cmd/api

# Terminal 2 — frontend sur http://localhost:3000
cd frontend && pnpm install && pnpm dev
```

La démo (section « Demo » de la page) envoie le contexte, le persona et la durée d'inactivité choisis à `POST /api/decision`, affiche les deux actions renvoyées, puis envoie la réponse à `POST /api/feedback`. Une action choisie est envoyée comme `completed` (simulation de réalisation) ; « Decline » est envoyé sans action nommée, donc sans mise à jour du modèle. L'état se lit avec `GET /api/history?user_id=demo-alex` et `GET /api/stats?user_id=demo-alex`.

## Commandes

```bash
# Backend
cd backend && go test ./... && go vet ./...

# Frontend
cd frontend && pnpm install && pnpm check && pnpm test
```
