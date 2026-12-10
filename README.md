# Mini Go Slash

Mini-application Go de création de raccourcis HTTP, inspirée de `go-slash`. Le projet sert à apprendre Go en TDD, de la logique métier jusqu'aux tests end-to-end.

Le [tutoriel](tutorial/README.md) reprend les étapes du projet, les notions Go et les exercices.

## Démarrage

Go 1.27.3 (version du module) et Node.js 24.

```sh
make setup
make dev
```

Le serveur affiche son adresse au démarrage (`http://127.0.0.1:8080` par défaut). La page d'accueil React permet de créer, consulter, modifier et supprimer des raccourcis. Le stockage est actuellement en mémoire (les données sont perdues au redémarrage). Le raccourci `/docs` redirige vers la documentation Go. `make build` construit le frontend et le binaire Go autonome. Pour travailler sur le frontend avec rechargement à chaud, lancer `make frontend-dev` dans un autre terminal (le backend doit tourner).

## Tests

```sh
make test
make test-race
make cover
make check
make e2e-setup
make e2e
```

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
- [ ] GitHub Actions et hooks de pre-commit (en cours)
- [ ] Persistance SQLite
- [ ] Docker, Caddy et DNS local

### Évolutions après MVP

- [ ] Inspection des liens, métadonnées et favicons
