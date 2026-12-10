# Mini Go Slash

Mini-application Go de création de raccourcis HTTP, inspirée de `go-slash`. Le projet sert à apprendre Go en TDD, de la logique métier jusqu'aux tests end-to-end.

Le [tutoriel](tutorial/README.md) reprend les étapes du projet, les notions Go et les exercices.

## Démarrage

Go 1.27.3 (version du module).

```sh
make setup
make dev
```

Le serveur écoute sur `127.0.0.1:8080`. La page d'accueil permet de créer des raccourcis. Le raccourci `/docs` redirige vers la documentation Go. Le binaire se construit avec `make build`.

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
- [ ] CRUD complet, du Store à l'UI (API : DTO et test d'intégration restants)
- [ ] Frontend TypeScript dédié
- [ ] Inspection des liens et affichage des favicons
- [ ] GitHub Actions et hooks de pre-commit
- [ ] Docker, Caddy et DNS local
