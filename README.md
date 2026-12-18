# Mini Go Slash

Mini-application Go de création de raccourcis HTTP, inspirée de `go-slash`. Le projet sert à apprendre Go en TDD, de la logique métier jusqu'aux tests end-to-end.

Le [tutoriel](tutorial/README.md) reprend les étapes du projet, les notions Go et les exercices.

## Démarrage

Go 1.27.3 (version du module) et Node.js 24.

```sh
make setup
make dev
```

Le serveur affiche son adresse au démarrage (`http://127.0.0.1:8080` par défaut). La page d'accueil React permet de créer, consulter, modifier et supprimer des raccourcis. Le stockage est actuellement en mémoire (les données sont perdues au redémarrage). Aucun raccourci n’est créé automatiquement au démarrage. `make build` construit le frontend et le binaire Go autonome. Pour travailler sur le frontend avec rechargement à chaud, lancer `make frontend-dev` dans un autre terminal (le backend doit tourner).

## Tests

```sh
make test
make test-integration  # nécessite Docker
make test-race
make cover
make check
make e2e-setup
make e2e
```

Avec Docker actif, Testcontainers démarre PostgreSQL automatiquement. Chaque test reçoit son propre schéma, sans variable d'environnement à définir. La flèche de l'éditeur lance le même setup que `make test-integration`.

## Qualité et hooks Git

```sh
make fmt         # formater Go et frontend
make fmt-check   # vérifier le format sans modifier les fichiers
make lint        # lint Go
make frontend-lint
make check       # format, lint, tests, types et go mod tidy -diff
```

Après chaque nouveau clone, installer les dépendances puis activer le hook versionné :

```sh
make setup
make hooks-install
git config --local --get core.hooksPath  # doit afficher .githooks
```

Le hook pre-commit bloque le commit si `make check` échoue. Pour le lancer manuellement : `./.githooks/pre-commit`. GitHub Actions exécute aussi le race detector, le build complet et Playwright sur push vers `main` et pull request.

## Roadmap

- [x] Modules, packages et règles métier en TDD
- [x] Stockage en mémoire, interfaces, DI et doubles de test
- [x] Synchronisation des accès et race detector
- [x] Serveur HTTP, redirection et routeur Chi
- [x] API de création de raccourcis en JSON
- [x] Inspection HTTP des URL et doubles de test réseau
- [x] Makefile et commandes Go
- [x] Formatage et lint avec golangci-lint
- [x] Interface web intégrée au binaire Go
- [x] Tests E2E Playwright
- [x] CRUD Store, Service et API REST (DTO et test d'intégration)
- [x] CRUD dans l'UI et frontend React/TypeScript (Vite)
- [x] GitHub Actions et hooks de pre-commit
- [ ] Persistance PostgreSQL (étape 19 du tutoriel)
  - [x] Séparation des packages de stockage
  - [ ] Configuration et connexion
  - [ ] Migrations SQL et CRUD PostgreSQL
  - [ ] Tests d'intégration PostgreSQL, E2E de persistance et CI
- [ ] Docker, Caddy et DNS local

### Évolutions après MVP

- [ ] Inspection des liens, métadonnées et favicons
