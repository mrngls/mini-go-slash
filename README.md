# Mini Go Slash

Mini-application Go de création de raccourcis HTTP, inspirée de `go-slash`. Le projet sert à apprendre Go en TDD, de la logique métier jusqu'aux tests end-to-end.

Le [tutoriel](tutorial/README.md) reprend les étapes du projet, les notions Go et les exercices.

## Démarrage

Go 1.27.3 (version du module).

```sh
go mod download
go run ./cmd/mini-go-slash
```

Le serveur écoute sur `127.0.0.1:8080`. Le raccourci `/docs` redirige vers la documentation Go.

## Tests

```sh
go test ./...
go test -v ./...
go test -race ./...
```

## Roadmap

- [x] Modules, packages et règles métier en TDD
- [x] Stockage en mémoire, interfaces, DI et doubles de test
- [x] Synchronisation des accès et race detector
- [x] Serveur HTTP, redirection et routeur Chi
- [ ] API de création de raccourcis en JSON (en cours)
- [ ] Inspection des URL et récupération des favicons
- [ ] Makefile, formatage et lint avec golangci-lint
- [ ] Interface web, build et tests E2E Playwright
