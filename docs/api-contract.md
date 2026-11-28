# Contrat API — Phase 0 (cadrage)

Ce document fige les types et les routes pour l'intégration frontend/backend. Il découle directement du runbook (sections 2, 6, 7 et 16). Les structs Go correspondants sont dans `backend/internal/contracts/types.go`.

## Conventions générales

- JSON UTF-8. Dates au format ISO-8601 (ex. `2026-11-28T14:30:00+01:00`).
- IDs d'actions : identifiants stables du catalogue statique. IDs de décision : UUID.
- Signaux de contexte absents : `unknown` ou champ absent. Aucune valeur inférée n'est présentée comme un fait.
- Erreurs : `{ "code": string, "message": string, "details"?: any }`.
- Aucun objet brut de fournisseur LLM n'est renvoyé au frontend.
- Le LLM en échec n'est pas une erreur API : le fallback déterministe est utilisé et tracé (`llm_used: false`, `fallback_reason`).

## Types partagés

La source de vérité est le package Go `contracts`. Types principaux : `Action`, `Context`, `DecisionRequest`, `DecisionResponse`, `PresentedAction`, `DecisionTrace`, `BetaParams`, `FeedbackEvent`, `FeedbackRequest`, `FeedbackAck`, `APIError`, `DecisionSummary`, `HistoryResponse`, `ActionStats`, `StatsResponse`, `DemoConfig`, `DemoAck`.

Valeurs admissibles pour le contexte (à utiliser par le frontend et le validateur) :

| Champ | Valeurs |
|---|---|
| `time_of_day` | `morning`, `afternoon`, `evening`, `night`, `unknown` |
| `location` | `office`, `home`, `other`, `unknown` |
| `availability` | `available`, `busy`, `unknown` |
| `recent_activity` | `none`, `light`, `moderate`, `unknown` |
| `sedentary_minutes` | entier >= 0 ; absent si inconnu |
| `outdoor_access` | `yes`, `no`, `unknown` — la personne peut sortir maintenant |
| `with_other_people` | `yes`, `no`, `unknown` — une autre personne est présente |

Filtre de compatibilité (T1.4, `internal/compatibility`) : une action n'est admissible que si ses contraintes sont vérifiables dans le contexte déclaré. Une action réservée à l'extérieur exige `outdoor_access = yes`. `needs_other_person` exige `with_other_people = yes`. Les contraintes `needs_hands_free` et `needs_stairs` ne peuvent pas être vérifiées (pas de signal) : leurs actions sont donc rejetées. Un signal `unknown` ne rend jamais une action admissible.

Il n'existe pas de signal d'énergie ni de position debout : l'intensité (`low` ou `medium`) n'est pas un critère de filtrage, elle est transmise au LLM avec chaque action, et aucune action n'a de contrainte de place debout (signaux `energy` et `can_stand` supprimés du contrat à la demande de l'équipe ; une requête qui les envoie est refusée en `invalid_request`). Toutes les actions du catalogue durent entre 1 et 5 minutes (imposé par le test du catalogue). `availability` n'a aujourd'hui aucun effet sur le filtre. Aucune activité ne demande de matériel : le filtre rejette toute action dont `equipment` n'est pas vide.

Clé de contexte : `location|time_of_day|sedentary_bucket`. `sedentary_bucket` vaut :
- `short` si `sedentary_minutes` < 60 ;
- `medium` si 60 <= `sedentary_minutes` < 120 ;
- `long` si `sedentary_minutes` >= 120 ;
- `unknown` si `sedentary_minutes` est absent.

Les seuils reprennent les paliers 60 et 120 de la démo frontend (décision validée pour T1.5).

## Routes

| Méthode et chemin | Requête | Réponse (200 sauf indication) | Notes |
|---|---|---|---|
| `GET /health` | — | `{"status":"ok"}` | État du serveur. |
| `GET /api/actions` | — | `{"actions": Action[]}` | Catalogue statique (37 actions). |
| `GET /api/demo/config` | — | `DemoConfig` | 3 contextes (`office`, `home`, `family`) et 3 personas (`intense`, `calm`, `social`), `{id, label}` chacun. Toujours disponible, y compris hors mode démo. |
| `POST /api/decision` | `DecisionRequest` | `DecisionResponse` | Shortlist LLM validée (5), puis 2 actions choisies par le bandit + refus. |
| `POST /api/feedback` | `FeedbackRequest` | `FeedbackAck` | Lie la réponse au `decision_id`. |
| `GET /api/history?user_id=...` | — | `HistoryResponse` | Décisions récentes du persona. |
| `GET /api/stats?user_id=...` | — | `StatsResponse` | Paramètres Beta réels du modèle. |
| `POST /api/demo/reset` | — | `DemoAck` | Reset de l'état de démo (mode démo uniquement). |
| `POST /api/demo/seed` | — | `DemoAck` | Données fictives de départ reproductibles (mode démo uniquement). |

Erreurs courantes : `invalid_request` (400), `not_found` (404), `internal_error` (500).

### Mode démo et CORS (exécution)

- `POST /api/demo/reset` et `POST /api/demo/seed` n'existent que si la variable d'environnement `DEMO_MODE` vaut `true` au démarrage de l'API (sinon 404). Exemple : `DEMO_MODE=true go run ./cmd/api` (bash) ou `$env:DEMO_MODE="true"; go run ./cmd/api` (PowerShell). Le binaire ne lit pas `.env` : les variables doivent être présentes dans l'environnement du processus.
- Le navigateur appelle l'API depuis une autre origine. L'API répond aux requêtes préliminaires et ajoute `Access-Control-Allow-Origin` uniquement pour les origines listées dans `CORS_ALLOWED_ORIGINS` (liste séparée par des virgules ; défaut : `http://localhost:3000`, le serveur de dev du frontend). Aucune origine n'est autorisée par joker.
- Le frontend lit l'URL de l'API dans `VITE_API_URL` (défaut : `http://localhost:8080`). Ce n'est pas un secret : aucune clé ne doit être placée dans une variable `VITE_*`.

### `POST /api/decision`

```json
{
  "user_id": "demo-alex",
  "context": {
    "location": "office",
    "time_of_day": "afternoon",
    "sedentary_minutes": 90,
    "availability": "available",
    "recent_activity": "none"
  },
  "persona_id": "intense"
}
```

`persona_id` est optionnel : `intense`, `calm` ou `social` (identifiants de `internal/persona`). Absent, aucune préférence de persona n'est appliquée aux candidats.

Réponse : `decision_id`, `candidate_actions` (5 IDs validés), `presented_actions` (2 objets `{id,title,description}` distincts), `reason`, `trace`. La trace contient au minimum `context_key`, `llm_used`, `candidate_ids`, `validated_ids`, `beta_before`, `selected_ids`. `samples`, `rejected_ids`, `fallback_reason`, `llm_validated_ids`, `fallback_filled_ids` et `recent_action_ids` sont optionnels. `feedback` et `beta_after` sont absents à ce stade : ils apparaissent dans `GET /api/history` après le feedback.

#### Sémantique de la trace de shortlist

| Champ | Sens |
|---|---|
| `candidate_ids`, `validated_ids` | La shortlist finale : les 5 IDs admissibles transmis au bandit, quelle que soit leur origine (identiques entre eux). |
| `llm_validated_ids` | Les IDs de la shortlist finale qui viennent du LLM et ont passé la validation, dans l'ordre du modèle. Absent sans LLM. |
| `fallback_filled_ids` | Les IDs de la shortlist finale ajoutés par le fallback déterministe. Absent quand la shortlist du LLM est intacte. |
| `rejected_ids` | Les IDs du LLM retirés par la validation : inconnus, doublons ou inadmissibles. |
| `recent_action_ids` | Les actions récemment présentées à l'utilisateur prises en compte, de la plus récente à la plus ancienne. |
| `llm_used` | `true` uniquement si la shortlist finale est exactement les 5 IDs validés renvoyés par le LLM (`fallback_filled_ids` vide). Une shortlist complétée par le fallback, ou obtenue sans LLM, a `llm_used: false` et un `fallback_reason`. |
| `fallback_reason` | Absent quand `llm_used` est `true`. Sinon : `llm_disabled`, `llm_refused`, `llm_truncated`, `llm_empty`, `llm_timeout`, `llm_error`, `invalid_llm_response` ou `partial_llm_shortlist` (réponse valide mais incomplète, complétée par le fallback). |

#### Actions récentes et diversité

- Sont « récentes » les actions présentées (`selected_ids`) lors des 3 dernières décisions de l'utilisateur (`GET /api/history`), tous contextes confondus.
- Le LLM choisit librement parmi toutes les actions admissibles (filtre de compatibilité uniquement, ordre du catalogue). Il reçoit, en JSON structuré, le contexte, le persona appliqué (`id`, `label`, `description`, le même texte que dans le frontend) et `recent_action_ids`. Le code ne réordonne, n'exclut ni ne remplace aucun de ses choix valides, y compris pour les actions récentes ou celles qu'un persona évite.
- Le champ `reason` du LLM est destiné à la trace : le frontend ne l'affiche pas.
- Le fallback déterministe (sans LLM, ou pour compléter une réponse partielle) suit les préférences explicites du persona : actions préférées d'abord, actions évitées en dernier recours ; les actions récentes passent après les autres. Il y a toujours 5 candidats distincts quand au moins 5 actions sont admissibles.
- Le bandit présente la meilleure action tirée, puis la meilleure action restante dont la catégorie principale (première valeur de `categories`) diffère ; si toutes les actions restantes ont la même catégorie, la deuxième meilleure est présentée.

### `POST /api/feedback`

```json
{
  "decision_id": "uuid",
  "response": "completed",
  "selected_action_id": "walk_short"
}
```

`response` est l'unique enum suivant : `completed`, `selected`, `declined`, `expired`.

## Règle de récompense (à figer ainsi pour la démo)

| Événement observé | Update Beta |
|---|---|
| `completed` avec `selected_action_id` | `alpha += 1` pour cette action dans `(user_id, context_key)` |
| `selected` | aucun update : le choix n'est pas une réalisation observée |
| `declined` avec `selected_action_id` | `beta += 1` pour l'action refusée uniquement |
| `declined` sans `selected_action_id` | aucun update : ne pas pénaliser indistinctement les deux options |
| `expired` / silence | aucun update |

Le feedback est toujours enregistré dans la trace, y compris quand il ne modifie pas les paramètres. Ces valeurs correspondent à une simulation de feedback, pas à des données réelles d'efficacité.

## Format de shortlist LLM (Phase 2, T2.2)

Le modèle doit renvoyer exclusivement :

```json
{ "candidate_ids": ["walk_short", "mobility_2m", "water_break", "stairs_easy", "stretch_upper"], "reason": "Explication courte." }
```

Le validateur Go rejette : JSON invalide, IDs absents du catalogue, doublons, nombre d'IDs différent de 5, actions incompatibles avec le contexte. Il complète via fallback déterministe si nécessaire et expose le résultat dans la trace (voir « Sémantique de la trace de shortlist »).
