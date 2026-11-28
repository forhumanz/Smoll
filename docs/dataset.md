# Dataset (non versionné)

Le dataset est situé dans le dossier `dataset/` à la racine du projet. Il est **exclu de Git** (`dataset/` dans `.gitignore`) et ne doit jamais être committé, publié ni transmis : ses conditions d'utilisation l'interdisent et exigent sa suppression après le hackathon.

## Ce que contient le dataset

- 1 000 utilisateurs synthétiques (`U0001` à `U1000`), données de l'année 2025.
- `users.csv` : une ligne par utilisateur (profil synthétique, source de données, types de données disponibles, fichiers).
- `daily/<user_id>.csv` : `day, data_type_id, data_type, value` (pas, sommeil, fréquence cardiaque de repos, VO2max).
- `epoch/<user_id>.csv` : `start, end, data_type_id, data_type, value` (intervalles de 15 min ou intervalles de sommeil).
- Le détail des colonnes et des types est dans `dataset/README.md`. `dataset/LICENSE.txt` contient les conditions.

Les données sont synthétiques, sans personne réelle, et ne contiennent aucun score ni résultat d'évaluation.

## Statut dans la Phase 0

Aucun comportement produit n'est dérivé du dataset dans la Phase 0. Le contrat REST décrit dans `docs/api-contract.md` reste celui du runbook.

L'usage prévu, indiqué par l'équipe, est de **simuler une journée** dans une phase ultérieure. Les features, utilisateurs et scénarios exacts restent à définir avant toute intégration ; ils ne doivent pas être inventés pendant le cadrage.

## Précautions

- Ne pas committer les fichiers du dataset (la règle `dataset/` de `.gitignore` les exclut ; vérifier avec `git status` avant tout commit).
- Ne pas présenter les données comme des mesures réelles dans la démo.
- Ne pas les utiliser pour entraîner un modèle en dehors du hackathon.
