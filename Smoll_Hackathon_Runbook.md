# Smoll — Hackathon Runbook

> **Document de référence pour le build (9 h).**  
> Objectif : livrer une démo crédible, fonctionnelle et différenciante, qui illustre la détection contextuelle de l'inactivité, la sélection personnalisée de micro-actions et l'apprentissage à partir des réponses.
>
> **Priorité :** produit démontrable + moteur explicable + déploiement accessible.  
> **Ne pas confondre :** ce runbook est un plan de build et une proposition d'architecture, pas la preuve que chaque composant est déjà implémenté.

---

## 0. Objectif et proposition

Smoll n'est pas un coach sportif ni un tracker de performance. Il cherche à interrompre la sédentarité avec de petites actions adaptées à la situation, et à apprendre progressivement ce qui fonctionne pour chaque personne.

**Boucle centrale :**
1. Une période d'inactivité est détectée (dans la démo, simulée).
2. Le système construit un contexte à partir de signaux disponibles et de l'historique.
3. Un LLM sélectionne **5 actions pertinentes** depuis un catalogue fixe.
4. Le bandit contextualisé sélectionne **2 options** parmi ces 5.
5. L'utilisateur choisit l'une des deux ou refuse.
6. La réponse est enregistrée; le modèle met à jour ses estimations.
7. Le contexte et les préférences estimées évoluent au fil des interactions.

### Ce que la démo doit prouver
- Deux personas et/ou contextes différents peuvent conduire à des recommandations différentes.
- Les options proposées sont pertinentes, admissibles et issues du catalogue.
- Thompson Sampling est réellement exécuté (pas une animation factice).
- Un feedback modifie réellement l'état du modèle.
- La trace d'une décision peut être inspectée.
- Le site permet de piloter le scénario sans outils développeur.

### Périmètre de démo
- 3 contextes préconfigurés et 3 personas, sélectionnables.
- Contextes et profils modifiables dans la simulation si le frontend déjà réalisé le permet.
- Catalogue d'environ 25 actions statiques.
- 5 candidats produits par le LLM à chaque nouvelle intervention.
- 2 actions présentées + refus.
- Apprentissage individuel et contextualisé, limité à une démonstration simple.
- Historique et trace des décisions.
- Reset / seed pour garantir une démo reproductible.
- Fallback sans LLM.

---

## 1. Architecture proposée

```mermaid
flowchart TD
    FE[Frontend de simulation] --> API[API Go]
    API --> CTX[Context Builder]
    CTX --> LLM[LLM: shortlist de 5 actions]
    LLM --> VAL[Validation / normalisation]
    VAL --> BANDIT[Contextual Bandit]
    CAT[Catalogue fixe: ~25 actions] --> LLM
    CAT --> VAL
    BANDIT --> STORE[(PostgreSQL)]
    API --> STORE
    FB[Feedback utilisateur] --> API
    API --> UPDATE[Update du modèle]
    UPDATE --> STORE
    API --> TRACE[Decision trace / stats]
    TRACE --> FE
```

### Responsabilités

| Composant | Responsabilité | À garder simple |
|---|---|---|
| API Go | Routes, validation, orchestration | Pas de logique métier dans les handlers |
| Context builder | Normaliser le contexte courant | Valeurs explicites; inférences marquées comme incertaines |
| Action catalog | Source de vérité des actions | Catalogue statique versionné |
| LLM candidate selector | Choisir 5 actions du catalogue | IDs seulement ou payload strict |
| Response validator | Valider, réparer/normaliser, fallback | Ne jamais faire confiance au JSON du LLM |
| Bandit | Sélectionner 2 options parmi les 5 | Modèle simple, testable |
| Feedback service | Associer réponse à la décision et update | Ne pas traiter silence comme refus |
| Storage | Users, actions, décisions, feedbacks, paramètres | PostgreSQL si disponible; sinon fallback local |
| Decision trace | Expliquer les étapes observées | Montrer des données réelles du moteur |

---

## 2. Contrat de décision

### Pipeline de décision

**A. Construire le contexte**
Exemple de contexte (à adapter au frontend) :

```json
{
  "user_id": "demo-alex",
  "timestamp": "2026-11-28T14:30:00+01:00",
  "time_of_day": "afternoon",
  "location": "office",
  "availability": "available",
  "energy": "medium",
  "sedentary_minutes": 90,
  "recent_activity": "none"
}
```

Les champs non disponibles doivent être `unknown`/absents, pas inventés. Le contexte peut contenir des **hypothèses** d'habitude à long terme, mais celles-ci doivent être représentées comme probabilités/tendances, et ne pas devenir des faits (ex. supposer que la personne n'a pas de travail à partir de ses réponses).

**B. LLM — sélectionner 5 candidats**
- Le LLM ne crée pas de nouvelles activités.
- Il sélectionne uniquement les IDs dans le catalogue.
- Il prend en compte le contexte, les contraintes, les actions récemment proposées et le profil.
- Il retourne un format strict, validé côté Go.
- Si résultat invalide, timeout ou erreur : fallback déterministe.

**C. Bandit — sélectionner 2 options**
- Il ne travaille que sur les 5 candidats validés.
- Il est personnalisé par utilisateur et par contexte.
- Pour chaque candidat, tirer un score depuis une distribution Beta, puis retenir les 2 candidats dont les tirages sont les plus élevés (sous réserve de règles de diversité/compatibilité).
- Le modèle doit rester simple et expliquer ses décisions.
- Les actions choisies doivent être distinctes et ne pas être répétées inutilement.

**D. Interaction**
- L'interface affiche les 2 actions et une option de refus.
- L'utilisateur peut choisir une action, refuser, ou laisser la proposition sans réponse.
- Le feedback est relié au `decision_id`.

**E. Mise à jour**
- La récompense doit être définie de façon explicite, et ne pas sur-interpréter un refus ou une absence de réponse.
- Pour la démo, utiliser une règle simple et clairement documentée.
- Le streak peut être un élément de produit, mais n'est pas central dans le pitch algorithmique.

---

## 3. Modèle d'apprentissage (version hackathon)

### Choix recommandé : contextualisation discrète + Beta par action
Pour une implémentation en 9 h, éviter une implémentation complexe à paramètres partagés. Créer une clé de contexte discrète et maintenir des paramètres Beta par utilisateur, contexte et action.

Exemple de clé :
`office|afternoon|long_sedentary_period`

Cette approche est un **bandit contextualisé simplifié à contextes discrétisés**, pas un contextual bandit à paramètres partagés ou une politique de production.

### Paramètres
Pour chaque couple `(user_id, context_key, action_id)` :
- `alpha` : accumulation de feedbacks positifs.
- `beta` : accumulation de feedbacks négatifs.

Initialisation :
- `alpha = 1`
- `beta = 1`

Thompson Sampling :
1. Pour chacune des 5 actions candidates, tirer `theta ~ Beta(alpha, beta)`.
2. Classer les actions selon le tirage.
3. Sélectionner les deux meilleures, après application des règles de compatibilité et de diversité.

### Récompense — proposition simple
Définir et implémenter une table de mapping, ne pas improviser pendant la démo. Exemple à discuter/figer :
- Action choisie et complétée : feedback positif (`alpha += 1`).
- Refus explicite : feedback négatif sur les options présentées, avec une règle claire (éviter de pénaliser indistinctement deux options si l'utilisateur n'a pas précisé laquelle).
- Silence / expiration : **aucune update**.
- Choix d'une option sans indication de réalisation : distinguer choix et réalisation; ne pas prétendre qu'elle est terminée.

**Note :** la récompense doit refléter l'événement réellement observé. Ne pas faire passer la simulation de feedback pour des données réelles.

### Traces à exposer
- Context key.
- Candidate IDs reçus du LLM.
- Candidats validés/rejetés.
- Valeurs alpha/beta avant sélection (pour les 5 candidats).
- Échantillons tirés (si la trace est affichée).
- Deux actions sélectionnées.
- Feedback reçu.
- Paramètres après update.

---

## 4. Catalogue d'activités

**~25 activités statiques**, créées par l'équipe. Le LLM ne doit pas inventer une activité; il choisit parmi le catalogue.

### Champs recommandés
```json
{
  "id": "walk_short",
  "title": "Petite marche",
  "description": "Marche quelques minutes à un rythme confortable.",
  "duration_minutes": 5,
  "location": ["indoors", "outdoors"],
  "intensity": "low",
  "equipment": [],
  "categories": ["walking", "movement"],
  "constraints": [],
  "tags": ["short", "quiet"]
}
```

Enrichir selon les besoins du système, sans remplir de champs inutiles. Chaque activité doit être appropriée, non coercitive, et offrir des alternatives accessibles.

### Contraintes de sélection
- ID présent dans le catalogue.
- Compatible avec contexte/contraintes déclarées.
- Durée et matériel cohérents.
- Pas de répétition récente excessive.
- Aucune action exigeant une capacité ou un contexte non déclaré.

---

## 5. Contexte et personas de démo

### 3 contextes de démonstration
Les valeurs exactes à utiliser seront choisies et implémentées demain. Exemples de dimensions:
- lieu (bureau, maison, famille/autre);
- moment de la journée;
- durée d'inactivité;
- disponibilité;
- énergie.

### 3 personas
Chaque persona doit avoir des préférences et contraintes distinctes, sans données personnelles réelles.
- Activités appréciées/évitées.
- Durée préférée.
- Intensité préférée.
- Contraintes de lieu ou de matériel.
- Historique simulé (si utilisé).

Le persona influence le filtrage ou les paramètres du modèle réellement implémentés. Ne pas créer de préférences fictives dans l'affichage qui ne sont pas utilisées.

### Inférences longitudinales
Un historique de réponses peut faire évoluer des **hypothèses** (ex. plages où les nudges semblent mieux reçus). Elles ne doivent pas être présentées comme des faits certains, ni déduire une situation professionnelle ou personnelle sensible. Pour le hackathon, limiter les inférences globales à des tendances simulées et transparentes.

---

## 6. API — contrat initial

Routes proposées; elles peuvent être ajustées, mais se mettre d'accord avant l'intégration frontend/backend.

### `GET /health`
Retourne l'état du serveur.

### `GET /api/actions`
Retourne le catalogue d'activités.

### `GET /api/demo/config`
Retourne contextes/personas de démo disponibles (si configurés dans le backend).

### `POST /api/decision`
Entrée :
```json
{
  "user_id": "demo-alex",
  "context": {
    "location": "office",
    "time_of_day": "afternoon",
    "sedentary_minutes": 90,
    "availability": "available",
    "energy": "medium"
  }
}
```

Retour :
```json
{
  "decision_id": "uuid",
  "candidate_actions": ["walk_short", "mobility_2m", "water_break", "stairs_easy", "stretch_upper"],
  "presented_actions": [
    {
      "id": "walk_short",
      "title": "Petite marche",
      "description": "..."
    },
    {
      "id": "mobility_2m",
      "title": "Mobilité 2 min",
      "description": "..."
    }
  ],
  "reason": "Explication courte, fondée sur le contexte et les actions réellement retenues.",
  "trace": {
    "context_key": "office|afternoon|long",
    "llm_used": true
  }
}
```

### `POST /api/feedback`
Entrée :
```json
{
  "decision_id": "uuid",
  "response": "completed",
  "selected_action_id": "walk_short"
}
```

Réponses possibles à figer :
- `completed`
- `selected`
- `declined`
- `expired`

Ne pas traiter `selected` comme `completed` si le système n'a pas observé la réalisation.

### `GET /api/history?user_id=demo-alex`
Retourne les décisions récentes du persona.

### `GET /api/stats?user_id=demo-alex`
Retourne des statistiques du modèle utiles à la page d'apprentissage/trace.

### `POST /api/demo/reset`
Reset du modèle ou de l'état de démo (protégé/limité au mode démo).

### `POST /api/demo/seed`
Charge des données fictives de départ pour rendre la démo plus lisible.

**Contrat de réponse uniforme**
- JSON, avec structures/types documentés.
- Erreurs avec `code`, `message` et, si pertinent, `details`.
- IDs stables pour actions; UUID pour décisions.
- Dates en ISO-8601.
- Ne pas renvoyer des objets arbitraires de fournisseur LLM au frontend.

---

## 7. LLM : sélection des candidats et normalisation

### Principe
L'application envoie au fournisseur LLM le contexte, le profil pertinent, les contraintes, les actions récemment proposées et le catalogue (ou un catalogue compact).

Le modèle doit répondre sous forme structurée, idéalement avec :
- exactement 5 IDs d'actions;
- une explication concise;
- aucune action inventée.

### Validateur Go (à implémenter)
Le validateur ne doit pas faire confiance au modèle. Il doit :
1. Parser le JSON.
2. Vérifier le nombre de candidats.
3. Vérifier l'unicité des IDs.
4. Vérifier que les IDs existent.
5. Vérifier les contraintes et la compatibilité.
6. Enlever les candidats invalides.
7. Compléter via fallback déterministe si nécessaire.
8. Retourner une structure Go canonique.

**OpenCode Go / coding agent :** l'agent peut aider à écrire le code, les types, le prompt, les tests et le validateur, mais ne pas supposer que l'abonnement coding-agent donne une clé API ou un accès runtime à un modèle depuis votre application. Vérifier la disponibilité et les conditions du fournisseur avant d'intégrer. OpenCode Go est votre outil de développement; le runtime de Smoll doit utiliser une API/credential explicitement disponible.

### Prompt LLM — brouillon de contrat
```text
Tu sélectionnes exactement 5 activités parmi le catalogue fourni.
Tu ne crées jamais d'activité.
Tu respectes le contexte, les contraintes, les préférences et les actions récentes.
Tu renvoies exclusivement un JSON valide conforme au schéma demandé.
Les IDs doivent être distincts et issus du catalogue.
Si le contexte est insuffisant, favorise des activités courtes, accessibles et à faible risque.
```

---

## 8. Fallback sans LLM

En cas de timeout, d'erreur, de quota ou de réponse invalide :
1. Filtrer le catalogue par compatibilité.
2. Éliminer ou pénaliser les actions proposées récemment.
3. Trier selon les préférences explicites du persona.
4. Sélectionner 5 actions déterministes (avec un tie-breaker stable ou seed de démo).
5. Passer les 5 au bandit normalement.

La démo doit continuer. Le fallback doit être visible dans la trace (ex. `llm_used: false`, `fallback_reason`).

---

## 9. PostgreSQL et déploiement Qovery / AWS

**À vérifier tôt, pas à la dernière heure.**

### Plan minimal
1. Inspecter le projet/compte Qovery et les instructions du hackathon.
2. Déterminer comment AWS est fourni/accessible et quelles ressources sont préconfigurées.
3. Vérifier le déploiement d'une application minimale (hello world) dès que possible.
4. Vérifier les secrets et variables d'environnement.
5. Déployer l'API Go et confirmer l'accès.
6. Connecter PostgreSQL si une instance est disponible/provisionnable rapidement.
7. Tester depuis l'URL frontend.
8. Prévoir un fallback de persistance locale ou en mémoire pour la démo si le cloud prend trop de temps.

### Variables d'environnement (noms indicatifs)
```text
PORT
DATABASE_URL
LLM_PROVIDER
LLM_API_KEY
LLM_MODEL
```

Ne jamais committer secrets, tokens ou fichiers `.env`. Prévoir un `.env.example`.

### Risque
Qovery/AWS peuvent consommer du temps en configuration, permissions, build ou réseau. Déployer un serveur minimal au début du build, puis continuer le produit pendant que l'infrastructure est vérifiée.

---

## 10. Organisation Git et coding agents

### Repo
- Repo commun.
- Branches de tâches courtes; PR ou merge rapide.
- Une branche par tâche, pas de modifications concurrentes au même fichier sans coordination.
- `main` doit rester déployable.
- Commit fréquent, petits changements.

### Contrat de travail pour agents
Chaque tâche envoyée à un coding agent doit contenir :
1. **Contexte** : rôle du composant et fichiers concernés.
2. **Scope** : ce qui doit être fait.
3. **Hors scope** : ce qu'il ne doit pas toucher.
4. **Contrat** : types, API, invariants.
5. **Tests** : comment vérifier.
6. **Livrable** : code + tests + résumé + limites.

### Prompt de tâche type
```text
Contexte:
Tu travailles sur Smoll, une démo de hackathon. Consulte AGENTS.md et le contrat API avant modification.

Objectif:
[une tâche unique, testable]

Scope:
[les fichiers/composants à modifier]

Hors scope:
Ne change pas les contrats API, le frontend ou les autres composants sans demander.

Contraintes:
- Code simple et maintenable.
- Gestion des erreurs explicite.
- Tests unitaires.
- Pas de dépendance ajoutée sans justification.
- Ne pas inventer les comportements non spécifiés.

Validation:
Exécute les tests et commandes indiquées.

À la fin:
Résumé, fichiers modifiés, tests exécutés, limites et éventuelles questions.
```

### Agents et parallélisme
Paralléliser seulement des tâches dont les fichiers et interfaces sont séparés. Une personne doit être responsable de l'intégration. Éviter trois agents qui inventent simultanément le contrat API ou modifient le même service.

---

## 11. Découpage en tâches atomiques

Les tâches ci-dessous sont à assigner en fonction des disponibilités. Elles sont volontairement petites. **Ne pas commencer toutes les tâches en parallèle** : les contrats et interfaces doivent être figés en premier.

### Phase 0 — 30 à 45 min : cadrage technique
- [x] T0.1 : Créer `AGENTS.md` avec conventions, commandes, architecture et limites.
- [x] T0.2 : Définir les structs Go et contrats JSON (decision, feedback, action, context, trace).
- [x] T0.3 : Définir les routes et leurs payloads.
- [x] T0.4 : Créer le repo, branches, README et `.env.example` (repo existant ; convention de branches documentée, pas de branches vides).
- [x] T0.5 : Tester une API minimale et l'accès Qovery/AWS (hello world) — Qovery/AWS validé par l'équipe ; aucun serveur ajouté en Phase 0.

### Phase 1 — backend cœur
- [x] T1.1 : Initialiser le serveur Go, config et health endpoint.
- [x] T1.2 : Créer types/context et validation.
- [x] T1.3 : Créer le catalogue statique d'environ 25 actions.
- [x] T1.4 : Implémenter le filtrage de compatibilité.
- [x] T1.5 : Implémenter context key et tests.
- [x] T1.6 : Implémenter sampler Beta/Thompson Sampling et tests.
- [x] T1.7 : Implémenter sélection des 2 options parmi les 5 candidates.
- [x] T1.8 : Implémenter les updates de paramètres et tests.

### Phase 2 — LLM et fallback
- [x] T2.1 : Choisir le fournisseur runtime et tester un appel minimal.
- [x] T2.2 : Écrire prompt et schéma de shortlist.
- [x] T2.3 : Implémenter client LLM avec timeout.
- [x] T2.4 : Implémenter parser/normalisateur/validateur.
- [x] T2.5 : Implémenter fallback déterministe.
- [x] T2.6 : Tests : JSON invalide, IDs inconnus, doublons, moins de 5, timeout.

### Phase 3 — orchestrateur/API
- [x] T3.1 : Implémenter service `Decision`.
- [x] T3.2 : `POST /api/decision`.
- [x] T3.3 : `POST /api/feedback`.
- [x] T3.4 : Persister la trace et les paramètres (store mémoire, le fallback documenté ; PostgreSQL non fait).
- [x] T3.5 : `GET /api/history`.
- [x] T3.6 : `GET /api/stats`.
- [x] T3.7 : Reset/seed mode démo.

### Phase 4 — intégration
- [x] T4.1 : Connecter le frontend au `/decision`.
- [x] T4.2 : Connecter feedbacks.
- [ ] T4.3 : Vérifier les contextes et personas.
- [ ] T4.4 : Vérifier trace/history.
- [ ] T4.5 : Tester fallback avec LLM désactivé.
- [ ] T4.6 : Test end-to-end d'un cycle complet.

### Phase 5 — déploiement et demo
- [ ] T5.1 : Déployer API minimale.
- [ ] T5.2 : Configurer secrets et DB.
- [ ] T5.3 : Déployer API complète.
- [ ] T5.4 : Tester URL publique.
- [ ] T5.5 : Préparer reset/seed.
- [ ] T5.6 : Répéter la démo.
- [ ] T5.7 : Préparer pitch, captures/backup et fallback.

### Priorité en cas de retard
1. Décision réelle, sans LLM, avec shortlist déterministe.
2. Feedback et update réellement fonctionnels.
3. Frontend connecté au cycle.
4. LLM shortlist + validation.
5. Trace et stats.
6. DB/deploiement public si le chemin est déjà maîtrisé.
7. Polish, mode auto, fonctionnalités secondaires.

---

## 12. Plan de build — 9 heures

Le timing est une cible, pas un calendrier rigide. Replanifier en fonction du blocage réel.

| Temps | Objectif | Résultat attendu |
|---|---|---|
| 0:00–0:40 | Cadrage, contracts, repo, deploy hello-world | interfaces et risques validés |
| 0:40–2:00 | Catalogue, context, bandit et tests | moteur local fonctionnel |
| 2:00–3:00 | API décision/feedback, stockage minimal | cycle API local |
| 3:00–4:00 | LLM shortlist, validation, fallback | 5 candidats fiables |
| 4:00–5:00 | Connecter frontend | boucle décision-feedback |
| 5:00–6:00 | Historique, trace, stats | moteur visible et explicable |
| 6:00–7:00 | Qovery/AWS/DB | déploiement fonctionnel ou fallback stable |
| 7:00–8:00 | Tests end-to-end, bugfix | démo répétable |
| 8:00–9:00 | Pitch, scénario, reset, polish | présentation maîtrisée |

**À faire en parallèle au début si possible :** une personne vérifie Qovery/AWS/DB et déploie une API hello-world pendant que les interfaces backend sont cadrées. Ne pas laisser l'infrastructure pour la dernière heure.

---

## 13. Test plan

### Unit tests
- Context key stable et correcte.
- Beta sampler : valeurs/paramètres, seed si possible.
- Bandit : choisit 2 IDs distincts parmi candidats admissibles.
- Update : feedback modifie les paramètres attendus.
- Filtres : éliminent les actions incompatibles.
- LLM validator : refuse IDs inconnus, doublons, JSON mal formé.
- Fallback : renvoie 5 candidats admissibles lorsque possible.

### Integration / end-to-end
1. Reset de la démo.
2. Sélection d'un persona et contexte.
3. POST decision.
4. Vérifier 5 candidates validées et 2 actions.
5. Répondre par feedback.
6. Vérifier stockage.
7. Vérifier paramètres après update.
8. Relancer dans un contexte similaire.
9. Vérifier trace et stats.
10. Couper le LLM et refaire le cycle fallback.

### Demo reliability
- Seed connu.
- Reset rapide.
- Réponses LLM avec timeout.
- Fallback fonctionnel.
- Une démo locale de secours.
- Ne pas dépendre d'un résultat aléatoire précis pour le pitch : montrer le mécanisme et la trace.

---

## 14. Scénario de présentation (3 minutes, proposition)

1. **Problème (20–30 s)** : les rappels génériques sont faciles à ignorer; Smoll adapte de petites interventions à la situation et aux préférences.
2. **Persona (20 s)** : sélectionner un persona et montrer ses préférences.
3. **Contexte (20 s)** : configurer une situation d'inactivité.
4. **Décision (30 s)** : déclencher, voir les 5 candidates du LLM puis les 2 options choisies par le bandit.
5. **Feedback (30 s)** : terminer ou refuser une action, montrer l'update.
6. **Adaptation (30 s)** : relancer dans un contexte pertinent et visualiser la trace/statistiques.
7. **Technique (20–30 s)** : shortlist validée, Thompson Sampling contextualisé, feedback, garde-fous/fallback.

Le pitch doit rester honnête : une démo de prototype et une simulation d'apprentissage ne constituent pas une preuve d'efficacité clinique ou de réduction réelle de la sédentarité.

---

## 15. Répartition de travail — à assigner au départ

Le frontend est déjà réalisé; le backend/API est pris en charge par le membre qui le maîtrise. Assignation finale à faire selon les disponibilités.

| Piste | Tâches | Responsable |
|---|---|---|
| Core bandit | context key, sampler, select 2, update, tests | à assigner (backend lead) |
| Catalogue + LLM | catalogue, shortlist prompt/client, validation/fallback | à assigner |
| API + persistence | routes, orchestration, PostgreSQL, trace | à assigner |
| Cloud/deployment | Qovery/AWS, secrets, health checks, URL | à assigner |
| Integration/demo | frontend API, scénario, reset, pitch/test | à assigner |

**Coordination :**
- Backend lead fixe les structs/routes avant que les autres codent.
- Chaque piste a un responsable et un livrable testable.
- Synchronisation courte à chaque jalon.
- Les tâches de cloud/deployment doivent commencer tôt.
- Éviter les modifications simultanées aux mêmes fichiers.
- Une seule personne valide les merges.

---

## 16. Checklist de départ (à lire avant de coder)

- [ ] Le contrat API est figé.
- [ ] Le format JSON du LLM est fixé.
- [ ] Le catalogue et les IDs sont définis.
- [ ] La clé contextuelle et le modèle Beta sont définis.
- [ ] La règle de récompense est documentée.
- [ ] Le fallback est prévu.
- [ ] Le repo et branches sont prêts.
- [ ] Qovery/AWS sont testés tôt.
- [ ] Chaque tâche a un responsable.
- [ ] Les tâches ont des critères de validation.

## 17. Règles de discipline

- Ne pas changer le scope sans discussion.
- Ne pas construire des fonctionnalités non nécessaires à la démo.
- Ne pas faire confiance aux réponses LLM non validées.
- Ne pas confondre sélection, réalisation, refus et silence.
- Ne pas afficher des stats fictives comme si elles provenaient du moteur réel.
- Ne pas faire de données simulées passer pour de vraies données utilisateur.
- Commencer les tests et le déploiement tôt.
- Si une tâche bloque plus de 20 minutes, simplifier, isoler ou utiliser le fallback.
- **À la fin, une démo fiable vaut davantage qu'une architecture ambitieuse inachevée.**

---

## Glossaire

| Terme | Définition |
|---|---|
| Candidate shortlist | Les 5 actions retenues par le LLM depuis le catalogue |
| Context key | Représentation discrète du contexte pour le modèle |
| Thompson Sampling | Stratégie probabiliste d'exploration/exploitation |
| Beta distribution | Distribution utilisée pour représenter l'incertitude d'un taux de récompense binaire |
| Reward | Signal de feedback choisi pour mettre à jour le modèle |
| Decision trace | Enregistrement des étapes réellement exécutées lors d'une décision |
| Fallback | Chemin déterministe si le LLM ou le cloud est indisponible |
| Seed | Données initialisées pour rendre la démo reproductible |
