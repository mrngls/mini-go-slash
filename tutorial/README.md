# Apprendre Go avec Mini Go Slash

Ce projet guidé complète la track Go sur Exercism et prépare la reprise de `go-slash`. Il introduit progressivement les conventions du langage, une architecture avec injection de dépendances, les tests et le fonctionnement de l'outillage Go.

À chaque étape, écrire un test, vérifier qu'il détecte le comportement manquant, implémenter le minimum nécessaire, puis refactorer. Les extraits correspondent à l'état du projet au moment de l'exercice. Les étapes suivantes font évoluer les signatures et l'emplacement des fichiers.

Le tutoriel et la roadmap du [README principal](../README.md) sont mis à jour au fil des étapes.

## 1. Initialiser le module et écrire un premier test

Depuis un dossier vide `mini-go-slash` :

```sh
go mod init github.com/mrngls/mini-go-slash
cat go.mod
```

Le chemin du module identifie le projet et préfixe les imports de ses packages. Un dépôt GitHub est facultatif. À ce stade, seules des dépendances de la bibliothèque standard sont nécessaires.

### Red — Valider une destination

Dans `destination_test.go` à la racine :

```go
package main

import "testing"

func TestValidateDestinationRejectsRelativeURL(t *testing.T) {
    input := "/docs"
    if err := validateDestination(input); err == nil {
        t.Fatalf("validateDestination(%q) = %v, want a non-nil error", input, err)
    }
}
```

Dans `destination.go` :

```go
package main

func validateDestination(raw string) error {
    return nil
}
```

```sh
go test -v ./...
```

Go découvre automatiquement les fonctions `Test...` dans les fichiers `*_test.go`. Le package `testing` expose notamment `t.Errorf` pour signaler un échec et poursuivre le test, et `t.Fatalf` pour arrêter immédiatement le test en cours.

La convention de cette suite est d'afficher l'entrée, la valeur réellement obtenue (`got`), puis la valeur attendue (`want`). Le panneau Testing de VS Code affiche les résultats par test.

### Green — Erreurs et validation d'URL

Une erreur est une valeur retournée par une fonction. `nil` indique le succès. Les bibliothèques standard `errors` et `fmt` permettent de créer et d'envelopper des erreurs.

```go
var ErrInvalidDestination = errors.New("invalid destination")

// Retourner une erreur connue.
return ErrInvalidDestination

// Ajouter du contexte tout en conservant l'erreur d'origine.
return fmt.Errorf("invalid URL: %w", ErrInvalidDestination)
```

`errors.Is(err, ErrInvalidDestination)` reconnaît aussi les erreurs enveloppées avec `%w`. Pour identifier un type d'erreur personnalisé et récupérer ses champs, utiliser `errors.As`. `panic` est réservé aux situations exceptionnelles et aux erreurs de programmation.

Le package `net/url` fournit `url.Parse(raw)`, qui retourne `(*url.URL, error)`.

| Entrée | `Scheme` | `Hostname()` |
| --- | --- | --- |
| `https://go.dev/doc/` | `https` | `go.dev` |
| `http://localhost:8080` | `http` | `localhost` |
| `/docs` | `""` | `""` |
| `https://` | `https` | `""` |

`Host` inclut le port éventuel. `Hostname()` renvoie uniquement l'hôte. Le parsing accepte les URL relatives et n'effectue aucun appel réseau.

Pour la règle métier, accepter uniquement les schemes `http` et `https`, avec un hôte présent.

```go
switch u.Scheme {
case "http", "https":
    // Vérifier aussi u.Hostname().
default:
    return ErrInvalidDestination
}
```

Go permet également de définir des constantes typées pour représenter un ensemble de valeurs, et de vérifier leur appartenance avec `slices.Contains`.

### Refactor — Tests tabulaires

Regrouper les cas dans `destination_test.go` :

```go
func TestValidateDestination(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        wantErr error
    }{
        {"relative_url", "/docs", ErrInvalidDestination},
        {"valid_https", "https://go.dev/docs", nil},
        {"valid_http", "http://go.dev/docs", nil},
        {"missing_host", "https://", ErrInvalidDestination},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got := validateDestination(tc.input)
            if !errors.Is(got, tc.wantErr) {
                t.Errorf("validateDestination(%q) = %v, want %v",
                    tc.input, got, tc.wantErr)
            }
        })
    }
}
```

Importer `errors` et `testing`. Chaque entrée de la slice de structs constitue un sous-test indépendant.

## 2. Structurer le service de raccourcis

Déplacer les deux premiers fichiers dans `internal/links/` et remplacer `package main` par `package links`.

```sh
mkdir -p internal/links
mv destination.go destination_test.go internal/links/
go test ./...
```

`internal` est une convention imposée par Go qui restreint les imports à l'arborescence parente. Un package regroupe les fichiers Go d'un même dossier.

### Red — Créer et résoudre un raccourci

Dans `internal/links/service_test.go` :

```go
func TestServiceCreateAndResolve(t *testing.T) {
    service := NewService()
    alias := "docs"
    want := "https://go.dev/doc/"

    if err := service.Create(alias, want); err != nil {
        t.Fatalf("Create(%q, %q) = %v, want nil", alias, want, err)
    }

    got, err := service.Resolve(alias)
    if err != nil {
        t.Fatalf("Resolve(%q) error = %v, want nil", alias, err)
    }
    if got != want {
        t.Errorf("Resolve(%q) = %q, want %q", alias, got, want)
    }
}
```

Dans `service.go`, créer les signatures nécessaires pour faire compiler le test :

```go
type Service struct{}

func NewService() *Service {
    return &Service{}
}

func (s *Service) Create(alias, destination string) error {
    return nil
}

func (s *Service) Resolve(alias string) (string, error) {
    return "", nil
}
```

### Green — Structs, méthodes, pointeurs et maps

```go
type Service struct {
    links map[string]string
}

func NewService() *Service {
    return &Service{
        links: make(map[string]string),
    }
}
```

- Le `struct` contient les attributs. Une majuscule rend un nom exporté hors du package.
- `NewService` est un constructeur par convention.
- `*Service` est un pointeur vers un `Service`. `&Service{...}` retourne son adresse.
- `func (s *Service)` définit une méthode avec un pointer receiver qui accède à l'instance originale. Un value receiver reçoit une copie du struct.
- `make` initialise la map pour permettre les écritures.

| Opération | Syntaxe |
| --- | --- |
| Insertion | `s.links[alias] = destination` |
| Lecture | `destination := s.links[alias]` |
| Lecture avec existence | `destination, exists := s.links[alias]` |
| Suppression | `delete(s.links, alias)` |

Implémenter les deux méthodes et faire passer le test.

## 3. Compléter les règles métier

Les erreurs métier partagées servent également à définir le contrat de la future API.

| Erreur | Signification | Statut HTTP |
| --- | --- | --- |
| `ErrInvalidDestination` | URL invalide | 400 |
| `ErrInvalidAlias` | Alias malformé | 400 |
| `ErrLinkNotFound` | Alias inexistant | 404 |
| `ErrAliasAlreadyUsed` | Alias déjà enregistré | 409 |

### Red — Entrées invalides

```go
func TestServiceCreateInvalidInput(t *testing.T) {
    tests := []struct {
        name        string
        alias       string
        destination string
        wantErr     error
    }{
        {"invalid_destination", "docs", "/docs", ErrInvalidDestination},
        {"empty_alias", "", "https://go.dev", ErrInvalidAlias},
        {"alias_with_slash", "go/docs", "https://go.dev", ErrInvalidAlias},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            service := NewService()
            got := service.Create(tc.alias, tc.destination)
            if !errors.Is(got, tc.wantErr) {
                t.Errorf("Create(%q, %q) = %v, want %v",
                    tc.alias, tc.destination, got, tc.wantErr)
            }
        })
    }
}
```

### Green — Validation de l'alias

Autoriser uniquement les lettres, chiffres, tirets et underscores. Déclarer la regex au niveau du package pour la compiler une seule fois.

```go
var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
```

`^` et `$` encadrent toute la chaîne, `+` exige au moins un caractère et le tiret final de la classe est littéral. Utiliser `aliasPattern.MatchString(alias)` pour la validation.

Exercices :

- Appeler `validateAlias` et `validateDestination` avant d'enregistrer un lien.
- Tester un doublon et vérifier que sa destination initiale est conservée.
- Tester la résolution d'un alias inexistant.
- Utiliser `errors.Is` pour les erreurs attendues.

## 4. Dependency Injection et SOLID

Séparer les responsabilités du service et du stockage (SRP). Le service dépend d'une abstraction, conformément au Dependency Inversion Principle (DIP).

```mermaid
flowchart TD
    S["Service métier"] --> I["Store"]
    M["MemoryStore"] -.->|Implémente| I
    T["Double de test"] -.->|Implémente| I
```

Dans `internal/links/store.go` :

```go
type Store interface {
    Insert(alias, destination string) error
    Find(alias string) (string, error)
}
```

Un type implémente une interface dès qu'il possède les méthodes requises. L'implémentation est implicite. Ici, les méthodes de stockage auront un pointer receiver, donc `*MemoryStore` implémentera `Store`.

Dans `service.go` :

```go
type Service struct {
    store Store
}

func NewService(store Store) *Service {
    return &Service{store: store}
}
```

Dans `memory_store.go` :

```go
type MemoryStore struct {
    links map[string]string
}

func NewMemoryStore() *MemoryStore {
    return &MemoryStore{links: make(map[string]string)}
}
```

Implémenter `Insert` et `Find` sur `MemoryStore` avec la logique précédente. Le stockage doit vérifier l'unicité lors de l'insertion. Le service valide les entrées, puis appelle le stockage.

Mettre à jour les tests existants avec `NewService(NewMemoryStore())` et vérifier qu'ils passent.

### Tester une dépendance défaillante

Dans `service_test.go` :

```go
type failingStore struct {
    err error
}

func (s failingStore) Insert(alias, destination string) error {
    return s.err
}

func (s failingStore) Find(alias string) (string, error) {
    return "", s.err
}

func TestServicePropagatesStoreError(t *testing.T) {
    want := errors.New("storage unavailable")
    service := NewService(failingStore{err: want})
    got := service.Create("docs", "https://go.dev/doc/")

    if !errors.Is(got, want) {
        t.Errorf("Create() error = %v, want %v", got, want)
    }
}
```

Reproduire le test pour `Resolve`.

## 5. Doubles de test et interactions

| Double | Usage |
| --- | --- |
| Fake | Implémentation simplifiée et fonctionnelle |
| Stub | Réponse prédéfinie, par exemple une erreur de stockage |
| Spy | Enregistrement des interactions |
| Mock | Vérification des interactions attendues |

Un test qui vérifie uniquement l'erreur retournée peut manquer une écriture effectuée avant la validation. On teste donc aussi les interactions.

```go
type storeSpy struct {
    insertCalls int
    alias       string
    destination string
}

func (s *storeSpy) Insert(alias, destination string) error {
    s.insertCalls++
    s.alias = alias
    s.destination = destination
    return nil
}

func (s *storeSpy) Find(alias string) (string, error) {
    return "", ErrLinkNotFound
}

func TestServiceCreateDoesNotWriteInvalidDestination(t *testing.T) {
    store := &storeSpy{}
    service := NewService(store)
    got := service.Create("docs", "/docs")

    if !errors.Is(got, ErrInvalidDestination) {
        t.Fatalf("Create() = %v, want %v", got, ErrInvalidDestination)
    }
    if store.insertCalls != 0 {
        t.Errorf("Insert() calls = %d, want 0", store.insertCalls)
    }
}
```

Exercice complémentaire, écrire `TestServiceCreateCallsStore` et vérifier une seule insertion avec le bon alias et la bonne destination pour une entrée valide.

```sh
go test ./... -run '^TestServiceCreateDoesNotWriteInvalidDestination$' -v
```

`-run` sélectionne les tests par expression régulière.

## 6. Concurrence et race detector

Le serveur HTTP traitera plusieurs requêtes simultanément. Une map Go ordinaire nécessite une synchronisation si plusieurs goroutines y accèdent et qu'au moins une écrit.

### Red — Accès simultanés au stockage

Dans `memory_store_test.go` :

```go
package links

import (
    "errors"
    "sync"
    "testing"
)

func TestMemoryStoreConcurrentInsert(t *testing.T) {
    store := NewMemoryStore()
    const workers = 8
    const destination = "https://go.dev/doc/"

    var wg sync.WaitGroup
    var results [workers]error

    wg.Add(workers)
    for i := range results {
        go func(index int) {
            defer wg.Done()
            results[index] = store.Insert("docs", destination)

            got, err := store.Find("docs")
            if err != nil || got != destination {
                t.Errorf("Find() = (%q, %v), want (%q, nil)",
                    got, err, destination)
            }
        }(i)
    }
    wg.Wait()

    successes := 0
    for _, err := range results {
        switch {
        case err == nil:
            successes++
        case errors.Is(err, ErrAliasAlreadyUsed):
        default:
            t.Errorf("Insert() = %v, want nil or %v", err, ErrAliasAlreadyUsed)
        }
    }
    if successes != 1 {
        t.Errorf("successful inserts = %d, want 1", successes)
    }
}
```

```sh
go test -race -count=1 ./...
```

`go` lance une goroutine. `WaitGroup.Add` définit le nombre de tâches, `Done` signale la fin d'une tâche et `Wait` attend qu'elles soient terminées. `-race` détecte les accès mémoire concurrents non synchronisés qui surviennent pendant les tests.

### Green — Mutex

Ajouter un `sync.RWMutex` à `MemoryStore` :

```go
type MemoryStore struct {
    mu    sync.RWMutex
    links map[string]string
}
```

Au début de `Insert` :

```go
s.mu.Lock()
defer s.mu.Unlock()
```

Le verrou couvre la vérification du doublon et l'écriture, afin de les rendre atomiques vis-à-vis des autres accès au stockage.

Au début de `Find` :

```go
s.mu.RLock()
defer s.mu.RUnlock()
```

Plusieurs lecteurs peuvent acquérir un verrou de lecture simultanément. Un écrivain doit obtenir un accès exclusif.

`defer` programme un appel à la sortie de la fonction courante, y compris lorsqu'un retour anticipé survient. Plusieurs appels différés s'exécutent dans l'ordre inverse de leur enregistrement.

Relancer la suite avec `-race`.

## 7. Premier serveur HTTP et redirection

La couche HTTP convertit une requête en appel au service métier.

```mermaid
flowchart TD
    R["Routeur HTTP"] --> H["Handler"]
    H --> S["Service métier"]
    S --> M["Store"]
```

### Créer le handler et sa dépendance

Dans `internal/handler/handler.go` :

```go
package handler

import "net/http"

type LinkService interface {
    Resolve(alias string) (string, error)
}

type Handler struct {
    links LinkService
}

func NewHandler(links LinkService) *Handler {
    return &Handler{links: links}
}

func (h *Handler) Routes() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /{alias}", h.redirect)
    return mux
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
}
```

`http.Request` contient la requête, `http.ResponseWriter` permet d'écrire la réponse et `http.Handler` expose la méthode `ServeHTTP`. Le routeur standard associe une route à une fonction.

L'interface `LinkService` est définie dans le package qui la consomme. Le service existant l'implémente déjà.

### Tester une requête HTTP

Dans `internal/handler/handler_test.go` :

```go
package handler

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

type linkServiceStub struct {
    resolve func(alias string) (string, error)
}

func (s linkServiceStub) Resolve(alias string) (string, error) {
    return s.resolve(alias)
}

func TestRedirect(t *testing.T) {
    want := "https://go.dev/doc/"
    service := linkServiceStub{
        resolve: func(alias string) (string, error) {
            if alias != "docs" {
                t.Errorf("Resolve() alias = %q, want %q", alias, "docs")
            }
            return want, nil
        },
    }

    req := httptest.NewRequest(http.MethodGet, "/docs", nil)
    rec := httptest.NewRecorder()

    NewHandler(service).Routes().ServeHTTP(rec, req)

    if rec.Code != http.StatusFound {
        t.Errorf("status = %d, want %d", rec.Code, http.StatusFound)
    }
    if got := rec.Header().Get("Location"); got != want {
        t.Errorf("Location = %q, want %q", got, want)
    }
}
```

`httptest.NewRequest` crée une requête de test, `httptest.NewRecorder` capture la réponse. Le test appelle le routeur directement, sans ouvrir de port réseau. Un champ de type fonction permet de configurer le comportement du stub au cas par cas.

### Implémenter la redirection et traduire les erreurs

```go
func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
    alias := r.PathValue("alias")
    destination, err := h.links.Resolve(alias)

    if err != nil {
        writeLinkError(w, err)
        return
    }
    http.Redirect(w, r, destination, http.StatusFound)
}
```

Dans `internal/handler/error.go`, centraliser la correspondance entre erreurs métier et statuts avec un `switch` sans expression et `errors.Is`.

```go
func writeLinkError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, links.ErrInvalidAlias):
        http.Error(w, "invalid alias", http.StatusBadRequest)
    case errors.Is(err, links.ErrInvalidDestination):
        http.Error(w, "invalid destination", http.StatusBadRequest)
    case errors.Is(err, links.ErrAliasAlreadyUsed):
        http.Error(w, "alias already used", http.StatusConflict)
    case errors.Is(err, links.ErrLinkNotFound):
        http.Error(w, "link not found", http.StatusNotFound)
    default:
        log.Printf("unexpected error: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
    }
}
```

Tester aussi un lien absent (404) et une erreur inattendue (500).

### Démarrer l'application

Créer `cmd/mini-go-slash/main.go`, le point d'entrée chargé d'assembler les dépendances :

```go
package main

import (
    "log"
    "net/http"

    "github.com/mrngls/mini-go-slash/internal/handler"
    "github.com/mrngls/mini-go-slash/internal/links"
)

func main() {
    store := links.NewMemoryStore()
    service := links.NewService(store)

    if err := service.Create("docs", "https://go.dev/doc/"); err != nil {
        log.Fatal(err)
    }

    h := handler.NewHandler(service)
    log.Fatal(http.ListenAndServe("127.0.0.1:8080", h.Routes()))
}
```

```sh
go run ./cmd/mini-go-slash
curl -i http://localhost:8080/docs
```

Le navigateur redirige vers la documentation Go. `curl -i` affiche notamment le statut 302 et l'en-tête `Location`. Lancer ces deux commandes dans des terminaux séparés.

## 8. Chi, dépendances externes et API REST

### Ajouter une dépendance et comprendre les modules

Utiliser la même version de Chi que `go-slash` :

```sh
go get github.com/go-chi/chi/v5@v5.2.1
```

Observer `go.mod` et `go.sum` :

- `go.mod` déclare le chemin du module, la version minimale de Go et les exigences de versions des dépendances.
- `go.sum` contient les sommes de contrôle utilisées pour vérifier l'intégrité des modules téléchargés.
- Une dépendance ajoutée avant son import apparaît généralement avec `// indirect`.

Importer `github.com/go-chi/chi/v5` et remplacer le routeur standard :

```go
func (h *Handler) Routes() http.Handler {
    r := chi.NewRouter()
    r.Get("/{alias}", h.redirect)
    return r
}
```

`r.PathValue("alias")` fonctionne également avec cette version de Chi.

```sh
go mod tidy
go test ./...
```

`go mod tidy` met en cohérence les dépendances déclarées avec les imports du projet. Chi devient une dépendance directe. Les fichiers `go.mod` et `go.sum` sont à versionner.

### Ajouter la création de liens en JSON

Contrat de l'API :

| Méthode | Route | Comportement |
| --- | --- | --- |
| GET | `/{alias}` | Rediriger vers la destination |
| POST | `/api/links/{alias}` | Créer un raccourci |

Compléter l'interface du handler :

```go
type LinkService interface {
    Resolve(alias string) (string, error)
    Create(alias, destination string) error
}
```

Enregistrer `r.Post("/api/links/{alias}", h.create)` dans `Routes()`. Ajouter un handler vide `create(w http.ResponseWriter, r *http.Request)`. Ajouter également un champ fonction `create` et une méthode `Create` au `linkServiceStub`.

### Red — Tester la création

```go
func TestCreateLink(t *testing.T) {
    calls := 0
    service := linkServiceStub{
        create: func(alias, destination string) error {
            calls++
            if alias != "docs" || destination != "https://go.dev/doc/" {
                t.Errorf("Create(%q, %q), want (%q, %q)",
                    alias, destination, "docs", "https://go.dev/doc/")
            }
            return nil
        },
    }

    body := strings.NewReader(`{"url":"https://go.dev/doc/"}`)
    req := httptest.NewRequest(http.MethodPost, "/api/links/docs", body)
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder()

    NewHandler(service).Routes().ServeHTTP(rec, req)

    if got := rec.Code; got != http.StatusCreated {
        t.Errorf("status = %d, want %d", got, http.StatusCreated)
    }
    if calls != 1 {
        t.Errorf("Create() calls = %d, want 1", calls)
    }
}
```

### Green — Struct tags et décodage

```go
type createLinkRequest struct {
    URL string `json:"url"`
}

// Dans create.
var input createLinkRequest
err := json.NewDecoder(r.Body).Decode(&input)
```

Le struct tag décrit le nom du champ dans le JSON. Le décodeur du package `encoding/json` reçoit un pointeur vers le struct à remplir.

Implémenter le handler en récupérant l'alias, en décodant le JSON et en appelant `h.links.Create`. Réutiliser `writeLinkError` pour les erreurs métier et appeler `w.WriteHeader(http.StatusCreated)` en cas de succès.

| Cas à tester | Statut |
| --- | --- |
| Création réussie | 201 |
| JSON invalide | 400 |
| Destination invalide | 400 |
| Doublon | 409 |
| Erreur inattendue | 500 |

Une fois les tests verts, essayer l'API sur le serveur :

```sh
curl -i -X POST http://localhost:8080/api/links/example \
    -H "Content-Type: application/json" \
    -d '{"url":"https://example.com"}'

curl -i http://localhost:8080/example
```

## 9. Inspection des liens et requêtes HTTP sortantes

La disponibilité d'un site est distincte de la validité syntaxique de son URL. On va vérifier son statut HTTP avec un client injectable. La création d'un raccourci reste indépendante de cette vérification.

### Créer le service d'inspection

Dans `internal/inspector/inspector.go` :

```go
package inspector

import (
    "context"
    "net/http"
)

type Inspector struct {
    client *http.Client
}

func NewInspector(client *http.Client) *Inspector {
    return &Inspector{client: client}
}

func (i *Inspector) Check(ctx context.Context, destination string) (int, error) {
    return 0, nil
}
```

`http.Client` est injectable et réutilisable entre les requêtes. Son transport repose sur l'interface `http.RoundTripper`, ce qui permet de simuler des échanges réseau.

`context.Context` propage l'annulation et les échéances. Dans un futur handler, on pourra transmettre `r.Context()` au service.

#### Comprendre context.Context

Un contexte représente la durée de vie d'une opération et transporte éventuellement des informations liées à la requête, comme un identifiant de traçage. Il s'agit d'une interface de la bibliothèque standard.

| Méthode | Rôle |
| --- | --- |
| `ctx.Deadline()` | Retourne l'échéance éventuelle |
| `ctx.Done()` | Canal fermé lorsque le contexte est annulé |
| `ctx.Err()` | Retourne la cause de l'annulation, ou nil |
| `ctx.Value(key)` | Récupère une valeur associée à la requête |

`context.Background()` crée un contexte racine sans délai ni annulation. On peut en dériver un contexte avec `context.WithCancel` ou `context.WithTimeout`.

```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

status, err := inspector.Check(ctx, destination)
```

Le contexte dérivé est annulé après trois secondes au maximum, ou plus tôt si son parent est annulé. `defer cancel()` libère les ressources associées à l'opération même en cas de retour anticipé.

`http.NewRequestWithContext` transmet ce signal au client HTTP. Si le contexte expire, l'échange peut s'arrêter et l'erreur se reconnaît avec `errors.Is(err, context.DeadlineExceeded)`. Une annulation explicite produit généralement `context.Canceled`. L'annulation est coopérative, donc une fonction doit utiliser le contexte pour pouvoir y réagir.

La convention Go consiste à passer `ctx context.Context` en premier argument des fonctions concernées. Dans un handler HTTP, `r.Context()` porte déjà la durée de vie de la requête entrante. Le transmettre permet d'annuler les appels en aval si la requête se termine. Les valeurs du contexte servent aux informations propres à une requête.

`http.Client.Timeout` limite la durée d'une requête du client. Le contexte permet à l'appelant de partager une échéance entre plusieurs opérations.

### Red — Simuler un serveur HTTP distant

Dans `internal/inspector/inspector_test.go` :

```go
package inspector

import (
    "context"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestCheckHTTPStatus(t *testing.T) {
    for _, want := range []int{http.StatusOK, http.StatusNotFound} {
        t.Run(http.StatusText(want), func(t *testing.T) {
            server := httptest.NewServer(http.HandlerFunc(
                func(w http.ResponseWriter, r *http.Request) {
                    if r.Method != http.MethodGet {
                        t.Errorf("method = %q, want GET", r.Method)
                    }
                    w.WriteHeader(want)
                },
            ))
            defer server.Close()

            client := server.Client()
            inspector := NewInspector(client)

            got, err := inspector.Check(context.Background(), server.URL+"/docs")
            if err != nil {
                t.Fatalf("Check() error = %v, want nil", err)
            }
            if got != want {
                t.Errorf("status = %d, want %d", got, want)
            }
        })
    }
}
```

`httptest.NewServer` démarre un serveur local sur un port libre. Le client fait une véritable requête HTTP vers ce serveur contrôlé par le test. `defer server.Close()` libère ses ressources.

Avec la version de Go de ce projet, `httptest.NewTestServer(t, handler)` constitue également une option utilisant un réseau simulé en mémoire par défaut et fermant le serveur à la fin du test.

#### Déroulement de TestCheckHTTPStatus

1. La boucle parcourt les statuts attendus 200 et 404. `range` renvoie l'indice et la valeur, et `_` ignore l'indice.
2. `t.Run(http.StatusText(want), ...)` crée un sous-test nommé d'après chaque statut.
3. `httptest.NewServer` reçoit un `http.Handler`. `http.HandlerFunc` adapte la fonction anonyme à cette interface en lui fournissant la méthode `ServeHTTP`. La fonction capture la valeur de `want` et écrit ce statut dans la réponse.
4. Chaque serveur possède sa propre URL locale, avec un port choisi automatiquement. `server.Client()` retourne un client HTTP configuré pour dialoguer avec lui.
5. `inspector.Check(context.Background(), server.URL+"/docs")` réalise un GET vers le serveur de test une fois l'implémentation terminée.
6. Les assertions distinguent une erreur de transport d'une réponse HTTP reçue. Même une réponse 404 doit produire `err == nil`.
7. Le serveur est fermé à la sortie du sous-test grâce à `defer server.Close()`.

```mermaid
sequenceDiagram
    participant T as Test
    participant I as Inspector
    participant S as Serveur de test
    T->>S: NewServer(handler)
    T->>I: Check(ctx, URL)
    I->>S: GET /docs
    S-->>I: HTTP 404
    I-->>T: (404, nil)
```

`httptest.NewRequest` avec `NewRecorder` permet de tester directement un handler entrant. `httptest.NewServer` permet à un vrai client HTTP de dialoguer avec un service distant simulé et teste ainsi la couche réseau sortante.

### Green — Envoyer la requête

Implémenter la méthode `Check` avec les primitives suivantes :

- `http.NewRequestWithContext(ctx, http.MethodGet, destination, nil)` prépare une requête sortante.
- `i.client.Do(req)` envoie la requête et retourne une réponse ou une erreur.
- `defer resp.Body.Close()` libère le corps de la réponse après un appel réussi.
- `resp.StatusCode` contient le statut HTTP.

Une réponse 404 est une réponse HTTP valide et `Client.Do` peut donc retourner `nil` comme erreur. Une panne réseau retourne une erreur. Le contrat de `Check` est de conserver cette distinction.

Toujours vérifier `err` avant d'accéder à `resp`. Lors d'une panne réseau, `resp` peut être `nil`. Retourner alors `0, err`, puisqu'aucun statut HTTP n'a été reçu. Placer `defer resp.Body.Close()` après la vérification de l'erreur. Les arguments et le receiver de l'appel différé sont évalués immédiatement, donc accéder à `resp.Body` avant de traiter l'erreur peut déclencher un panic.

Pour le futur client réel, choisir un délai maximal explicite avec `&http.Client{Timeout: 3 * time.Second}`.

### Simuler une panne de transport

Ajouter l'import `errors` et les éléments suivants au fichier de test :

```go
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
    return f(r)
}

func TestCheckNetworkError(t *testing.T) {
    want := errors.New("network unavailable")
    client := &http.Client{
        Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
            return nil, want
        }),
    }

    inspector := NewInspector(client)
    _, got := inspector.Check(context.Background(), "https://example.com/docs")

    if !errors.Is(got, want) {
        t.Errorf("Check() error = %v, want %v", got, want)
    }
}
```

Ici, un type fonction implémente une interface grâce à sa méthode `RoundTrip`. Le client ne contacte aucun serveur externe pendant le test. Il enveloppe l'erreur de transport, que `errors.Is` permet de retrouver.

```sh
go test -race -count=1 ./...
```

Avant d'exposer l'inspection aux entrées utilisateur, définir une politique explicite des destinations réseau que le serveur peut contacter (y compris après une redirection) pour prévenir les SSRF. Cette étape travaille avec des serveurs de test et des transports simulés.

La découverte des favicons et l'intégration de l'inspection sont reportées. On passe à l'outillage du projet.

## 10. Makefile et commandes Go

Un Makefile définit des cibles à exécuter et leurs dépendances. GNU Make peut aussi décider si un fichier doit être reconstruit en fonction de ses prérequis. Dans un projet Go, il sert notamment à donner des points d'entrée simples et reproductibles pour le développement, les tests et le build.

### Syntaxe d'une règle

```makefile
check: vet test
	go mod tidy -diff
```

- `check` est le nom de la cible.
- `vet` et `test` sont ses prérequis, exécutés avant sa recette.
- La deuxième ligne est la recette, précédée d'une véritable tabulation.

`.PHONY` déclare les cibles qui représentent des actions, afin qu'un fichier portant le même nom ne les rende pas à jour. `.DEFAULT_GOAL` choisit la cible exécutée par `make` sans argument.

### Écrire le premier Makefile

Créer un fichier `Makefile` à la racine du projet :

```makefile
.DEFAULT_GOAL := check

APP := mini-go-slash
PKG := ./cmd/$(APP)
BIN := bin/$(APP)

.PHONY: setup dev build test test-race cover fmt vet check

setup:
	go mod download

dev:
	go run $(PKG)

build:
	mkdir -p bin
	go build -o $(BIN) $(PKG)

test:
	go test ./...

test-race:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

fmt:
	go fmt ./...

vet:
	go vet ./...

check: vet test
	go mod tidy -diff
```

Une affectation `:=` évalue sa valeur immédiatement. `?=` définit une valeur par défaut si la variable n'est pas déjà définie. `$(APP)` lit une variable Make. Dans une recette, écrire `$$` pour transmettre un dollar au shell.

### Utiliser les cibles

| Cible | Rôle |
| --- | --- |
| `make setup` | Télécharger les dépendances du module |
| `make dev` | Compiler et lancer temporairement l'application |
| `make build` | Produire l'exécutable `bin/mini-go-slash` |
| `make test` | Tester tous les packages du module |
| `make test-race` | Tester avec le détecteur de data races |
| `make cover` | Générer et afficher la couverture des tests |
| `make fmt` | Formater les fichiers Go |
| `make vet` | Rechercher certains problèmes par analyse statique |
| `make check` | Exécuter les tests, vet et vérifier les fichiers du module |

```sh
make -n check
make setup
make check
make build
./bin/mini-go-slash
```

`make -n` affiche les recettes qui seraient exécutées. `go build` produit un binaire exécutable. `go run` compile un binaire temporaire et le lance immédiatement. `go mod tidy -diff` affiche les changements qui seraient nécessaires et échoue si les fichiers du module sont désynchronisés.

Pour visualiser la couverture dans le navigateur :

```sh
make cover
go tool cover -html=coverage.out
```

Ajouter les fichiers générés au `.gitignore` :

```gitignore
/bin/
/coverage.out
```

Exercice, écrire le Makefile et exécuter `make check`, `make build`, `make test-race` et `make cover`. La prochaine étape remplacera le formatage simple par une configuration commune de formatter et de lint avec golangci-lint.

## 11. Golangci-lint, formatage et configuration de l'éditeur

Golangci-lint rassemble plusieurs analyseurs Go et des formatteurs dans une seule commande. On utilise sa version v2.15.0, comme dans `go-slash`.

### Choisir les outils

| Outil | Rôle |
| --- | --- |
| `gofmt` | Formatage officiel Go |
| `goimports` | Formatage standard et organisation automatique des imports |
| `gofumpt` | Formatage plus strict que gofmt |
| `gopls` | Serveur de langage utilisé par l'éditeur pour la navigation, le formatage et les diagnostics |
| `golangci-lint` | Exécution coordonnée des linters et des formatteurs |

Pour maintenir une convention commune avec `go-slash`, choisir `goimports` dans la configuration du projet.

### Configurer les linters

Créer `.golangci.yaml` à la racine :

```yaml
version: "2"

linters:
  default: standard
  enable:
    - bodyclose
    - nilerr

formatters:
  enable:
    - goimports
```

Les linters standard incluent `errcheck` (erreurs ignorées), `govet` (constructions suspectes), `staticcheck`, `ineffassign` et `unused`. On ajoute `bodyclose` pour vérifier la fermeture des corps de réponses HTTP et `nilerr` pour repérer certains retours d'erreur incohérents.

### Installer un outil à une version précise

Ajouter au Makefile :

```makefile
LINTER_VERSION := v2.15.0
LINTER := .local/bin/golangci-lint

tools: $(LINTER)

$(LINTER): Makefile
	mkdir -p .local/bin
	GOBIN="$(CURDIR)/.local/bin" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINTER_VERSION)
```

`go install package@version` installe un exécutable à la version demandée indépendamment des dépendances de l'application. La commande avec un suffixe de version ne modifie pas `go.mod` ni `go.sum`. `GOBIN` détermine le dossier d'installation.

`tools` est une cible phony. Le chemin `$(LINTER)` est une vraie cible de fichier. Make déclenche son installation lorsque le binaire manque ou que le Makefile, son prérequis, est plus récent.

Ajouter `tools` et `lint` à `.PHONY`, puis remplacer les cibles concernées :

```makefile
setup: tools
	go mod download

fmt: tools
	./$(LINTER) fmt

lint: tools
	./$(LINTER) run ./...

check: lint test
	go mod tidy -diff
```

La cible `vet` peut être conservée pour un lancement manuel, puisque `govet` est déjà exécuté par golangci-lint lors de `make check`.

Ajouter `/.local/` à `.gitignore` pour exclure le binaire téléchargé.

### Exécuter et interpréter les diagnostics

```sh
make tools
.local/bin/golangci-lint version
.local/bin/golangci-lint config verify
make fmt
make lint
make check
```

`golangci-lint fmt` applique le formatage. `golangci-lint run` analyse le code et signale également les violations de formatage. `make check` sert de contrôle global avant un commit ou dans une CI.

Deux diagnostics concrets rencontrés dans le projet :

- `errcheck` détecte l'erreur ignorée de `service.Create(alias, dest)` dans le test de doublon. Vérifier cette erreur avec `t.Fatalf` avant de poursuivre le test.
- `errcheck` détecte le résultat ignoré de `resp.Body.Close()`. Dans le cas d'un corps de réponse HTTP utilisé uniquement pour son statut, on peut explicitement ignorer cette erreur de fermeture :

```go
defer func() {
    _ = resp.Body.Close()
}()
```

Pour une opération dont l'erreur peut affecter le résultat, la traiter explicitement. Corriger les diagnostics, puis relancer `make check` jusqu'à ce qu'il passe.

### Configurer VS Code

Installer l'extension Go officielle et `gopls` via la commande **Go: Install/Update Tools**. Dans `.vscode/settings.json`, on peut reprendre les réglages de `go-slash` :

```json
{
  "[go]": {
    "editor.defaultFormatter": "golang.go",
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": "explicit"
    }
  },
  "go.formatTool": "default",
  "go.lintOnSave": "package",
  "go.lintTool": "golangci-lint-v2",
  "go.alternateTools": {
    "golangci-lint-v2": "${workspaceFolder}/.local/bin/golangci-lint"
  },
  "go.testOnSave": true
}
```

Le formatage de l'éditeur passe par gopls et l'organisation des imports. Le lint utilise le même binaire local et la même configuration que Make.

## 12. Interface web et build autonome

On ajoute une page HTML minimale permettant de créer un raccourci via l'API existante et de suivre sa redirection. L'interface sera directement incluse dans le binaire Go avec `embed`, pour que l'exécutable soit utilisable depuis n'importe quel dossier.

### Red — Tester la page d'accueil

Ajouter dans `internal/handler/handler_test.go` :

```go
func TestHome(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/", nil)
    rec := httptest.NewRecorder()

    NewHandler(linkServiceStub{}).Routes().ServeHTTP(rec, req)

    if got := rec.Code; got != http.StatusOK {
        t.Errorf("status = %d, want %d", got, http.StatusOK)
    }
    if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
        t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
    }
    if !strings.Contains(rec.Body.String(), `<form id="create-link">`) {
        t.Errorf("home body = %q, want link creation form", rec.Body.String())
    }
}
```

Le test échoue tant que la route `GET /` n'existe pas.

### Green — Ajouter le formulaire HTML

Créer `internal/handler/web/index.html` :

```html
<!doctype html>
<html lang="fr">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Mini Go Slash</title>
    <style>
        body { font-family: system-ui; max-width: 32rem; margin: 3rem auto; padding: 0 1rem; }
        label { display: block; margin-top: 1rem; }
        input { box-sizing: border-box; width: 100%; padding: .6rem; }
        button { margin-top: 1rem; padding: .6rem 1rem; }
    </style>
</head>
<body>
    <main>
        <h1>Mini Go Slash</h1>
        <form id="create-link">
            <label for="alias">Alias</label>
            <input id="alias" required>

            <label for="destination">Destination</label>
            <input id="destination" type="url" required>

            <button type="submit">Créer le raccourci</button>
        </form>
        <p id="message" role="status"></p>
        <a id="shortcut" hidden></a>
    </main>
    <script>
        const form = document.getElementById("create-link");
        const message = document.getElementById("message");
        const shortcut = document.getElementById("shortcut");
        const button = form.querySelector("button");

        form.addEventListener("submit", async (event) => {
            event.preventDefault();
            const alias = document.getElementById("alias").value;
            const destination = document.getElementById("destination").value;
            const path = encodeURIComponent(alias);

            message.textContent = "";
            shortcut.hidden = true;
            button.disabled = true;

            try {
                const response = await fetch("/api/links/" + path, {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ url: destination })
                });

                if (!response.ok) {
                    message.textContent = await response.text();
                    return;
                }

                message.textContent = "Raccourci créé.";
                shortcut.href = "/" + path;
                shortcut.textContent = "/" + alias;
                shortcut.hidden = false;
            } catch {
                message.textContent = "Service indisponible.";
            } finally {
                button.disabled = false;
            }
        });
    </script>
</body>
</html>
```

Le JavaScript intercepte la soumission du formulaire, transmet le JSON à l'API `POST /api/links/{alias}` avec `fetch`, puis affiche le lien créé ou l'erreur renvoyée. Les labels du formulaire et le texte du lien permettront de cibler les éléments dans les futurs tests Playwright.

### Intégrer les ressources au binaire

Dans `internal/handler/home.go` :

```go
package handler

import (
    _ "embed"
    "net/http"
)

//go:embed web/index.html
var homePage []byte

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    _, _ = w.Write(homePage)
}
```

`//go:embed` est une directive du compilateur. Elle lit le fichier au moment du build et initialise `homePage` avec son contenu. Le chemin est relatif au package, donc ici à `internal/handler`. L'import vide `_ "embed"` est obligatoire lorsqu'on utilise la directive avec une variable `[]byte` ou `string`. Go peut également intégrer plusieurs fichiers avec `embed.FS`.

Enregistrer la route d'accueil dans `Routes()` :

```go
r.Get("/", h.home)
```

Les routes déjà présentes de redirection et de création restent utilisables. L'écriture de la page donne une réponse HTML 200.

### Vérifier l'application complète

```sh
make fmt
make check
make build
./bin/mini-go-slash
```

Ouvrir `http://127.0.0.1:8080/`, créer un alias avec le formulaire et cliquer sur le lien généré. L'interface et l'API fonctionnent sur le même serveur.

La prochaine étape automatise ce parcours avec Playwright en démarrant le binaire construit et en vérifiant la redirection dans Chromium.

## 13. Tests end-to-end avec Playwright

Le test E2E démarre le véritable exécutable, ouvre la page d'accueil dans Chromium, crée un raccourci via le formulaire et vérifie que le navigateur atteint la destination. La destination de test est une page locale pour éviter de dépendre d'un site externe.

```mermaid
sequenceDiagram
    participant P as Playwright
    participant A as Application Go
    P->>A: Démarrer le binaire
    P->>A: GET /
    P->>A: POST /api/links/alias
    A-->>P: HTTP 201
    P->>A: GET /alias
    A-->>P: HTTP 302
    P->>A: GET /?e2e=destination
    A-->>P: HTTP 200
```

### Rendre le port configurable

Dans `cmd/mini-go-slash/main.go`, ajouter l'import `flag` et initialiser ces paramètres au début de `main` :

```go
addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
flag.Parse()
```

Remplacer l'adresse codée en dur au démarrage :

```go
log.Fatal(http.ListenAndServe(*addr, h.Routes()))
```

`flag.String` retourne un pointeur vers la valeur du paramètre. Après `flag.Parse()`, `*addr` contient la valeur fournie en ligne de commande ou la valeur par défaut. L'application pourra ainsi utiliser le port 8080 en développement et le port 18080 pour les tests.

### Installer Playwright

À la racine du projet, créer un `package.json` minimal :

```json
{
  "name": "mini-go-slash",
  "private": true,
  "scripts": {
    "test:e2e": "playwright test"
  }
}
```

```sh
npm install --save-dev --save-exact @playwright/test@1.61.1
npx playwright install chromium
```

`package.json` déclare les dépendances et les scripts Node.js. `package-lock.json` fixe l'arbre des dépendances installé. Versionner ces deux fichiers, puis utiliser `npm ci` pour les installations reproductibles.

### Configurer le serveur de test

Créer `playwright.config.ts` à la racine :

```ts
import { defineConfig } from '@playwright/test';

const addr = '127.0.0.1:18080';
const baseURL = 'http://' + addr;

export default defineConfig({
    testDir: './e2e',
    use: {
        baseURL,
        browserName: 'chromium',
        trace: 'retain-on-failure',
    },
    reporter: [['list'], ['html', { open: 'never' }]],
    webServer: {
        command: 'make build && ./bin/mini-go-slash -addr ' + addr,
        url: baseURL + '/',
        reuseExistingServer: false,
        timeout: 60_000,
    },
});
```

`webServer` construit et lance l'application avant la suite, attend que la page d'accueil réponde, puis arrête son processus à la fin des tests. `reuseExistingServer: false` garantit l'utilisation d'une nouvelle instance, avec un stockage en mémoire initialisé pour la suite. Le port 18080 doit être libre.

### Écrire un test navigateur

Créer `e2e/links.spec.ts` :

```ts
import { randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';

test('crée et suit un raccourci', async ({ page, baseURL }) => {
    const alias = 'e2e-' + randomUUID();
    const destination = new URL('/?e2e=destination', baseURL).href;

    await page.goto('/');
    await page.getByLabel('Alias').fill(alias);
    await page.getByLabel('Destination').fill(destination);
    await page.getByRole('button', { name: 'Créer le raccourci' }).click();

    await expect(page.getByRole('status')).toHaveText('Raccourci créé.');
    const shortcut = page.getByRole('link', { name: '/' + alias });
    await expect(shortcut).toBeVisible();
    await expect(shortcut).toHaveAttribute('href', '/' + alias);

    await shortcut.click();

    await expect(page).toHaveURL(destination);
    await expect(page.getByRole('heading', { name: 'Mini Go Slash' })).toBeVisible();
});
```

`page` est une page Chromium contrôlée par Playwright. Les locators basés sur les labels et les rôles reproduisent une interaction utilisateur. Les assertions `expect` attendent automatiquement que le résultat attendu apparaisse. L'UUID rend le test indépendant des raccourcis créés par d'autres tests ou exécutions.

### Exécuter les tests

```sh
npm run test:e2e
npx playwright test --headed
npx playwright test --ui
npx playwright show-report
```

`--headed` affiche Chromium, `--ui` ouvre l'interface de test interactive et le rapport HTML détaille les résultats. Le serveur est démarré automatiquement par Playwright dans chaque mode d'exécution.

### Intégrer Playwright au Makefile

Ajouter `e2e-setup` et `e2e` à `.PHONY`, puis les cibles :

```makefile
e2e-setup:
	npm ci
	npx playwright install chromium

e2e:
	npm run test:e2e
```

Le build de l'application est géré par `webServer` pendant les tests. La cible `check` conserve le contrôle Go, et `make e2e` lance la suite navigateur.

Compléter `.gitignore` :

```gitignore
/node_modules/
/playwright-report/
/test-results/
```

### Exercice complémentaire

Écrire un test qui soumet deux fois le même alias, puis vérifie que le formulaire affiche l'erreur `alias already used`. La suite peut également tester un alias inexistant et une destination invalide.

Playwright fournit aussi la fixture `request` pour effectuer des requêtes HTTP vers le vrai serveur sans lancer Chromium. Elle permet, par exemple, de vérifier le statut 302 avec `request.get("/" + alias, { maxRedirects: 0 })` et son en-tête `Location`.

## 14. CRUD — Étendre le stockage

On poursuit le projet avec davantage d'exercices à réaliser à partir d'un contrat et de cas de test. Le CRUD sera construit couche par couche, en commençant par le stockage, puis le service, l'API et l'interface web.

### Définir le contrat du CRUD

Le raccourci possède un alias unique et une destination. Créer `internal/links/link.go` :

```go
package links

type Link struct {
    Alias       string
    Destination string
}
```

Le stockage conservera sa map interne. À terme, son interface exposera :

```go
type Store interface {
    Insert(alias, destination string) error
    Find(alias string) (string, error)
    List() ([]Link, error)
    Update(alias, destination string) error
    Delete(alias string) error
}
```

| Opération | Comportement attendu |
| --- | --- |
| Insert | Crée un alias unique. Doublon : ErrAliasAlreadyUsed |
| Find | Récupère la destination. Alias absent : ErrLinkNotFound |
| List | Retourne un instantané des liens, triés par alias |
| Update | Modifie seulement un alias existant. Absent : ErrLinkNotFound |
| Delete | Supprime un alias existant. Absent : ErrLinkNotFound |

Une liste vide retourne une slice non nil de longueur zéro, ce qui permettra de sérialiser le résultat JSON en `[]` lors de l'étape API.

### Red — Modifier un lien

Commencer par la méthode `Update` de `MemoryStore` et son test, avant d'étendre l'interface `Store`. Cela limite les erreurs de compilation liées aux doubles de test pendant le cycle TDD.

Dans `internal/links/memory_store_test.go` :

```go
func TestMemoryStoreUpdateExisting(t *testing.T) {
    store := NewMemoryStore()
    alias := "docs"

    if err := store.Insert(alias, "https://go.dev/"); err != nil {
        t.Fatalf("Insert(%q) = %v, want nil", alias, err)
    }

    want := "https://go.dev/doc/"
    if err := store.Update(alias, want); err != nil {
        t.Fatalf("Update(%q, %q) = %v, want nil", alias, want, err)
    }

    got, err := store.Find(alias)
    if err != nil {
        t.Fatalf("Find(%q) error = %v, want nil", alias, err)
    }
    if got != want {
        t.Errorf("Find(%q) = %q, want %q", alias, got, want)
    }
}
```

Dans `memory_store.go`, créer une méthode vide avec la signature `Update(alias, destination string) error` qui retourne `nil`. Lancer le test et constater qu'il échoue.

```sh
go test ./internal/links -run '^TestMemoryStoreUpdateExisting$' -v
```

### Exercices TDD

Écrire les tests suivants avant leur implémentation, un comportement à la fois.

| Test | Résultat attendu |
| --- | --- |
| Update d'un alias existant | La destination est remplacée |
| Update d'un alias absent | ErrLinkNotFound, aucun lien créé |
| Delete d'un alias existant | Find renvoie ErrLinkNotFound par la suite |
| Delete d'un alias absent | ErrLinkNotFound |
| List sur un store vide | Slice non nil de longueur zéro |
| List après plusieurs insertions | Tous les liens sont présents, triés par alias |
| Modification de la slice retournée | Le stockage reste intact |

Pour un exercice supplémentaire de concurrence, créer plusieurs goroutines travaillant sur leurs propres alias, avec insertion, mise à jour, lecture de la liste et suppression. Vérifier que le store est vide à la fin et que `go test -race` passe.

### Vérifier la concurrence des opérations CRUD

Il faut utiliser `Lock/Unlock` dans `Update` et `Delete`, car ces deux méthodes modifient la map. `Find` et `List` peuvent utiliser `RLock/RUnlock`. Une série de tests séquentiels peut réussir malgré l'utilisation d'un verrou de lecture pendant une écriture.

Pour reproduire le problème, préremplir le store avec plusieurs alias distincts, puis lancer plusieurs goroutines qui modifient, listent et suppriment leurs alias. Utiliser un canal `start := make(chan struct{})` comme barrière. Chaque goroutine attend `<-start`, puis `close(start)` les libère toutes. Exécuter ce nouveau test avec `-race`.

Le race detector a signalé des accès concurrents lors des écritures protégées par `RLock`. Les mêmes tests passent après la correction des verrous.

Le test `TestMemoryStoreConcurrentCRUD` dans `internal/links/memory_store_test.go` vérifie ce scénario sur huit alias, avec `Find` et `List` entre la mise à jour et la suppression. Pour répéter le test sous le race detector :

```bash
go test -race -count=20 -run '^TestMemoryStoreConcurrentCRUD$' ./internal/links
```

### Green — Indices Go

- `Update` et `Delete` doivent verrouiller ensemble la vérification d'existence et l'écriture avec `Lock` et `defer Unlock`.
- La fonction intégrée `delete(map, key)` supprime une clé d'une map.
- Pour `List`, protéger la lecture avec `RLock` et construire une nouvelle slice avec `make([]Link, 0, len(s.links))`.
- Parcourir la map avec `for alias, destination := range s.links` et utiliser `append`.
- Trier les liens avec `slices.SortFunc` et `strings.Compare`. L'ordre d'itération d'une map Go est indéterminé.
- `slices.Equal(got, want)` compare deux slices de `Link`, car leurs éléments sont comparables.

### Refactor — Étendre l'interface Store

Quand les tests de `MemoryStore` passent, ajouter les trois méthodes à l'interface `Store`. Les doubles `failingStore` et `storeSpy` de `service_test.go` doivent également satisfaire ce nouveau contrat.

Pour `failingStore`, chaque méthode retourne l'erreur configurée. Pour `storeSpy`, ajouter les méthodes nécessaires et définir leurs réponses de test.

```sh
make fmt
make check
make test-race
```

## 15. CRUD — Service et API REST (terminé)

### Étendre le service

Après le stockage, ajouter les signatures suivantes à `Service` dans `internal/links/service.go` :

```go
func (s *Service) Get(alias string) (Link, error)
func (s *Service) List() ([]Link, error)
func (s *Service) Update(alias, destination string) error
func (s *Service) Delete(alias string) error
```

Le service applique les règles métier. `Update` valide l'alias et la destination avant d'appeler le stockage. `Delete` valide l'alias avant de le supprimer. `List` transmet le résultat du stockage. Les erreurs du stockage sont propagées.

`Get` et `Resolve` utilisent tous deux `Store.Find`. `Resolve` renvoie uniquement la destination pour la redirection, tandis que `Get` renvoie un `Link` pour la consultation via l'API. Il n'est pas nécessaire d'ajouter de méthode au store à ce stade.

### Exercices de service

Écrire les tests suivants avant d'implémenter chaque méthode :

| Test | Résultat attendu |
| --- | --- |
| Update avec une destination valide | Resolve renvoie la nouvelle destination |
| Update avec une destination invalide | ErrInvalidDestination et destination initiale conservée |
| Update avec un alias invalide | ErrInvalidAlias |
| Update d'un alias absent | ErrLinkNotFound |
| Delete d'un lien | Resolve renvoie ErrLinkNotFound |
| Delete avec un alias invalide | ErrInvalidAlias |
| Delete d'un alias absent | ErrLinkNotFound |
| Get d'un lien existant ou absent | Link complet ou ErrLinkNotFound |
| List | Tous les liens du stockage, dans leur ordre |
| Get, List, Update et Delete sur un failingStore | Propagation de l'erreur de stockage |

Exercice complémentaire, étendre `storeSpy` avec un compteur d'appels à Update et vérifier qu'une entrée invalide ne déclenche aucune écriture.

### Définir le contrat REST

Compléter `LinkService` dans le package handler et adapter le stub HTTP avec les nouveaux champs fonctions et méthodes. Les types de données provenant du package links sont importés dans le handler.

| Méthode | Route | Réponse en cas de succès |
| --- | --- | --- |
| POST | `/api/links/{alias}` | 201 Created |
| GET | `/api/links` | 200 et liste JSON |
| GET | `/api/links/{alias}` | 200 et objet JSON |
| PUT | `/api/links/{alias}` | 204 No Content |
| DELETE | `/api/links/{alias}` | 204 No Content |
| GET | `/{alias}` | 302 et en-tête Location |

PUT modifie une destination existante, et un alias inconnu renvoie 404. DELETE renvoie également 404 pour un alias absent. Les erreurs métier continuent de passer par `writeLinkError`.

`GET /api/links/{alias}` sert à récupérer les données d'un lien (par exemple pour préremplir un formulaire de modification), sans déclencher de redirection. `GET /{alias}` conserve son comportement de navigation.

Enregistrer les quatre nouvelles routes dans `Routes()` :

```go
r.Get("/api/links", h.list)
r.Get("/api/links/{alias}", h.get)
r.Put("/api/links/{alias}", h.update)
r.Delete("/api/links/{alias}", h.delete)
```

### DTO et sérialisation JSON

Les handlers GET encodaient directement `links.Link`, avec les champs JSON `Alias` et `Destination`. L'introduction du DTO sépare désormais le contrat public `alias` / `url` du modèle métier.

Dans `internal/handler`, représenter les liens de l'API avec un DTO :

```go
type linkResponse struct {
    Alias string `json:"alias"`
    URL   string `json:"url"`
}
```

Le modèle métier `links.Link` contient `Alias` et `Destination`. Le DTO expose les champs `alias` et `url` attendus par le frontend. Pour une réponse contenant plusieurs liens, construire une slice de DTO non nil, même si elle est vide.

`createLinkRequest` est déjà un DTO de requête. Les tags `json:"..."` définissent les noms des champs du contrat JSON. Regrouper dans `internal/handler/dto.go` les DTO et une fonction de mapping `toLinkResponse(link links.Link) linkResponse`. Le handler effectue cette conversion avant de sérialiser sa réponse ; le service et le store continuent de manipuler le modèle métier.

Pour convertir la liste, réserver une capacité de `len(items)` avec une longueur initiale de zéro :

```go
linkResponseItems := make([]linkResponse, 0, len(items))
for _, link := range items {
    linkResponseItems = append(linkResponseItems, toLinkResponse(link))
}
```

`append` renvoie la slice résultante. Il faut toujours récupérer ce résultat, car la longueur et éventuellement le tableau sous-jacent changent. Une slice vide initialisée avec `make` est encodée en `[]`, même si `items` est nil.

Le helper `writeJSON` définit `Content-Type` avant d'encoder la réponse. La première écriture du corps envoie implicitement le statut 200, donc il ne faut pas appeler `WriteHeader` après `Encode`. Si l'encodage échoue pendant l'écriture, l'erreur est journalisée, car la réponse peut déjà être partiellement envoyée. PUT réutilise le DTO de requête de POST, avec la destination dans le champ `url`.

### Red — Adapter le test de la liste au DTO

Le stub du handler et les tests des nouvelles routes sont déjà en place. Adapter le test existant `TestListLinks` au nouveau contrat JSON, en s'inspirant des assertions suivantes :

```go
func TestListLinks(t *testing.T) {
    service := linkServiceStub{
        list: func() ([]links.Link, error) {
            return []links.Link{
                {Alias: "docs", Destination: "https://go.dev/"},
            }, nil
        },
    }
    req := httptest.NewRequest(http.MethodGet, "/api/links", nil)
    rec := httptest.NewRecorder()

    NewHandler(service).Routes().ServeHTTP(rec, req)

    if rec.Code != http.StatusOK {
        t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
    }

    var got []map[string]string
    if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
        t.Fatalf("decode response: %v", err)
    }

    if len(got) != 1 {
        t.Fatalf("list length = %d, want 1", len(got))
    }
    if got[0]["alias"] != "docs" || got[0]["url"] != "https://go.dev/" {
        t.Errorf("link = %v, want docs and https://go.dev/", got[0])
    }
}
```

Le test adapté échouera tant que `list` encode le modèle métier directement. Encoder ensuite les DTO dans la réponse JSON et rendre le test vert. Faire de même pour `TestGetLink`. Les tests finaux comparent les maps décodées aux champs attendus du contrat public avec `reflect.DeepEqual`, sans dépendre du mapper de production.

### Tests HTTP réalisés

- Tester une liste vide, dont le corps JSON doit représenter `[]`, et une panne de stockage (500).
- Tester GET d'un lien, ainsi que le 404 quand il est absent.
- Tester PUT avec un spy ou un stub qui vérifie l'alias et la destination reçus, puis les cas 400, 404 et 500.
- Tester DELETE avec un stub qui vérifie l'alias transmis, puis les cas 404 et 500.
- Vérifier que les réponses GET sont JSON et que les réponses 204 ont un corps vide.

### Test d'intégration — parcours CRUD

Créer `internal/handler/handler_integration_test.go` et un `TestIntegrationCRUD`. Go reconnaît tous les fichiers `*_test.go` ; le suffixe `_integration_test.go` sert uniquement à les organiser. Utiliser `package handler_test` pour tester l'interface publique du package, sans accéder à ses fonctions privées.

Créer un handler avec `handler.NewHandler(links.NewService(links.NewMemoryStore()))`. Enchaîner POST, GET, PUT, GET de redirection, DELETE et GET final avec le même routeur et les mêmes outils `httptest.NewRequest` / `httptest.NewRecorder`. Cette fois, vérifier la cohérence des données à travers toutes les couches sans remplacer le service par un double. Chaque test indépendant crée son propre store.

`TestIntegrationCRUD` couvre 13 étapes séquentielles, dont la liste vide, la création, le doublon, la modification, le rejet d'une destination invalide, la redirection et la disparition du lien après suppression. Chaque étape est un sous-test `t.Run`. Si l'une échoue, on arrête le parcours car les suivantes dépendent de l'état précédent.

Ces tests rapides tournent avec `go test ./...`. Pour cibler uniquement les tests nommés `TestIntegration...` :

```sh
go test -v -count=1 -run '^TestIntegration' ./...
```

Pour des intégrations coûteuses ou requérant une infrastructure externe, `testing.Short()`, les build tags (`//go:build integration`) ou une variable d'environnement avec `t.Skip` permettent de séparer les exécutions. Un dossier `integration/` dédié peut aussi convenir pour des scénarios transverses plus nombreux. Une telle séparation n'est pas nécessaire pour notre store en mémoire.

```sh
make fmt
make check
make test-race
```

La prochaine étape ajoutera au formulaire HTML la liste des liens, leur modification et leur suppression, puis couvrira le parcours CRUD avec Playwright.

## 16–17. CRUD dans le frontend React/TypeScript

Les étapes 16 et 17 sont fusionnées : nous abandonnons le HTML/JavaScript inline pour éviter de développer deux fois le CRUD. L'interface reste volontairement sobre ; ses fonctionnalités, sa gestion de l'état et son client HTTP sont indépendants du design.

### Organisation et responsabilités

```text
frontend/
├── index.html
├── vite.config.ts
├── tsconfig.json
└── src/
    ├── main.tsx
    ├── App.tsx
    ├── api/links.ts
    ├── hooks/useLinks.ts
    ├── components/
    │   ├── Header.tsx
    │   ├── Icon.tsx
    │   ├── LinkEditor.tsx
    │   └── LinkList.tsx
    └── styles.css
```

- `api/links.ts` définit le DTO TypeScript `Link` (`alias`, `url`), les opérations HTTP et `ApiError`. Les requêtes vérifient `response.ok`, encodent l'alias et distinguent les réponses JSON des réponses sans contenu (`204`). Le typage TypeScript n'effectue pas de validation du JSON à l'exécution : le contrat est établi par les tests du backend.
- `useLinks` charge la liste, gère les erreurs, l'état de chargement et les mutations. Après un POST, PUT ou DELETE réussi, il recharge la liste depuis le serveur, source de vérité. Une mutation réussie n'est pas présentée comme échouée si le rafraîchissement échoue.
- `App` compose les composants et choisit le mode création ou modification. `LinkEditor` est un formulaire contrôlé réutilisé pour les deux modes ; l'alias est en lecture seule en modification, puisqu'il identifie le lien dans l'API. `LinkList` reçoit les données et les callbacks en props : elle ne fait pas de requêtes.
- `styles.css` contient les règles visuelles. Les composants peuvent évoluer sans réécrire le client API ni les opérations métier.

On garde un seul `package.json` et un seul lockfile à la racine pour Vite, React, TypeScript et Playwright. Le `tsconfig.json` active notamment `strict`, et `tsc --noEmit` vérifie le typage indépendamment du bundler.

### Intégrer le frontend au serveur Go

Vite compile le frontend en `internal/handler/web/dist/` (ignoré par Git). Le bundle n'a pas besoin d'un serveur Node en production.

Dans `home.go`, la directive `//go:embed all:web` embarque les fichiers générés dans le binaire Go. Le placeholder `web/.gitkeep` permet toujours de compiler les tests Go avant le build frontend. `fs.Sub` fournit une vue enracinée dans `web/dist`. `http.FileServerFS` sert l'index à `/` et les ressources à `/assets/*`. Si le frontend n'a pas été construit, `/` répond 503 avec un message explicite ; les endpoints API restent utilisables. Aucun fallback SPA ne doit intercepter `/{alias}`, réservé aux redirections.

Les tests Go injectent un `fstest.MapFS` dans `newFrontendHandler` : on peut vérifier les fichiers statiques et leurs erreurs sans dépendre des artefacts générés. Le test E2E utilise le vrai bundle et l'application complète.

### Développement et build

```sh
make setup            # outils Go + go mod download + npm ci
make dev              # build frontend, puis serveur Go sur :8080
make frontend-dev     # autre terminal : serveur Vite avec HMR sur :5173
make frontend-typecheck
make frontend-build
make build            # frontend puis binaire Go autonome
```

En développement, le proxy Vite transmet `/api/links` et les URL de raccourcis au backend local. Le navigateur peut ainsi utiliser les mêmes chemins relatifs qu'en production, sans configuration CORS. `make check` inclut le typecheck TypeScript.

Le serveur crée son listener avec `net.Listen`, affiche l'adresse HTTP réellement ouverte, puis appelle `http.Serve`. Le lien est directement accessible depuis le terminal. Le composant `Icon` centralise les SVG utilisés pour les actions sans ajouter de dépendance ; les boutons icônes conservent leurs noms accessibles.

### Test E2E — un seul scénario de cycle de vie

Dans `e2e/links.spec.ts`, on regroupe le parcours dans quatre `test.step` lisibles, avec un alias unique pour ne pas dépendre des autres exécutions. Les destinations sont des URL locales distinctes, afin de vérifier les redirections sans dépendre d'un site tiers.

| Étape | Assertions |
| --- | --- |
| État initial | L’API renvoie une liste vide et l’interface affiche « Aucun raccourci pour le moment. ». |
| Create | Le lien apparaît dans la liste avec sa destination, et le clic redirige vers celle-ci. |
| Update | La liste présente la nouvelle URL, l'ancienne disparaît, et le lien redirige vers la nouvelle destination. |
| Delete | Le lien disparaît de la liste, y compris après rechargement, et l'accès à l'alias renvoie 404 sans redirection. |

Depuis l’étape 19.2, le scénario part d’un stockage vide, crée son propre raccourci et vérifie qu’il est de nouveau vide après suppression. Aucun seed au démarrage n’est nécessaire. Playwright lance `make build` puis le vrai binaire Go. Les locators accessibles (`getByRole`, `getByLabel`) résistent aux changements de CSS. Les assertions attendent les mises à jour asynchrones sans utiliser de délais fixes.

Le parcours a été vérifié dans un navigateur réel sur le binaire construit, avec un 404 HTTP après suppression. L'exécution du runner Playwright depuis la session de développement reste à confirmer : le lancement des navigateurs headless est bloqué par les permissions macOS de cette session.

```sh
make check
make test-race
make build
make e2e
```

### Périmètre du MVP

Le CRUD, la redirection et le frontend sont fonctionnels. Avant un déploiement durable, on automatise les contrôles (étape 18), puis on ajoute une persistance PostgreSQL (le store mémoire perd ses données au redémarrage), Docker, Caddy et le DNS local. Les métadonnées de liens et favicons sont des évolutions après MVP. L'application reste réservée à un usage local tant qu'elle n'intègre pas de contrôle d'accès.

## 18. GitHub Actions et hooks Git (terminé)

Le Makefile reste la source de vérité : les mêmes commandes doivent fonctionner à la main, dans GitHub Actions et dans les hooks Git.

### Exercice 1 — compléter les outils de qualité frontend

Installer des versions compatibles avec Node 24 et TypeScript 6 (vérifiées sur une copie de travail) :

```sh
npm install --save-dev --save-exact eslint@10.4.1 @eslint/js@10.0.1 typescript-eslint@8.61.0 eslint-plugin-react-hooks@7.1.1 prettier@3.8.4
```

ESLint analyse les règles de code, Prettier le format et `tsc --noEmit` vérifie les types. Créer `eslint.config.mjs` à la racine :

```js
import js from '@eslint/js';
import { defineConfig } from 'eslint/config';
import tseslint from 'typescript-eslint';
import reactHooks from 'eslint-plugin-react-hooks';

export default defineConfig([
    {
        files: ['frontend/**/*.{ts,tsx}', 'e2e/**/*.ts', 'playwright.config.ts'],
        extends: [js.configs.recommended, tseslint.configs.recommended],
    },
    {
        files: ['frontend/src/**/*.{ts,tsx}'],
        extends: [reactHooks.configs.flat.recommended],
    },
]);
```

Ajouter `.prettierrc.json` (`singleQuote: true`, `tabWidth: 4`, `printWidth: 100`, `trailingComma: "all"`) et les scripts npm `lint`, `format` et `format:check`. Le lint cible `frontend`, `e2e` et `playwright.config.ts`. Les deux scripts Prettier ciblent `"frontend/**/*.{ts,tsx,css,html,json}" "e2e/**/*.ts" playwright.config.ts eslint.config.mjs .prettierrc.json ".github/workflows/*.yml"`, avec respectivement `--write` et `--check`. Les glob patterns sont entre guillemets pour laisser Prettier les développer et parcourir les sous-dossiers.

Le contrôle de format échoue initialement : exécuter `npm run format` une fois, puis vérifier `npm run lint`, `npm run format:check`, `make frontend-typecheck`. Versionner `package.json` et `package-lock.json` ensemble.

### Exercice 2 — rendre les contrôles locaux non destructifs

Ajouter `fmt-check` (golangci-lint `fmt --diff` et `npm run format:check`), `frontend-lint` (`npm run lint`), compléter `fmt` (`npm run format`) et faire dépendre `check` des cibles `fmt-check`, `lint`, `frontend-lint`, `test`, `frontend-typecheck`. Conserver `go mod tidy -diff` dans la recette de `check`. Déclarer les nouvelles cibles dans `.PHONY`.

`fmt` corrige les fichiers ; `fmt-check` les contrôle sans les modifier. `go mod tidy -diff` échoue si des changements de modules sont nécessaires, sans réécrire `go.mod` ou `go.sum`. Vérifier `make check`, puis mal formater temporairement un fichier et vérifier que le contrôle échoue. Corriger avec `make fmt`.

Les commandes Go sont limitées à `GO_PACKAGES := ./cmd/... ./internal/...` : certaines dépendances npm contiennent des fichiers Go que `./...` parcourrait également. Ajouter les nouveaux packages applicatifs à cette variable si la structure évolue.

### Exercice 3 — écrire la CI

Créer `.github/workflows/ci.yml`. Un workflow regroupe les événements déclencheurs, les jobs et leurs steps. Les actions `uses:` réutilisent des actions versionnées, les étapes `run:` exécutent des commandes. Pour commencer, utiliser un seul job Linux (`ubuntu-latest`) avec un timeout de 15 minutes et des permissions `contents: read`.

Déclencher sur push vers `main`, pull_request et workflow_dispatch. Initialiser les étapes suivantes : checkout (`actions/checkout@v7`), Go (`actions/setup-go@v7` avec `go-version-file: go.mod`), Node (`actions/setup-node@v7` avec `node-version: '24'` et `cache: npm`). Les versions des bibliothèques proviennent de `go.mod`/`go.sum` et `package-lock.json`.

Puis exécuter dans l'ordre :

1. `make setup` (dépendances et outils).
2. `make check` (format, lint, tests, types et modules).
3. `make test-race`.
4. `make build` (frontend et backend).
5. `npx playwright install --with-deps chromium`.
6. `make e2e` (le webServer de Playwright reconstruit aussi le binaire et démarre le vrai serveur).

En cas d'échec, publier `playwright-report/` et `test-results/` avec `actions/upload-artifact@v7`, `if: failure()` et `if-no-files-found: ignore`. Les rapports sont des artefacts de CI, pas des fichiers à commiter. Ne pas utiliser de secrets pour les jobs de test. Les contrôles ne doivent pas modifier le dépôt.

Après avoir versionné et poussé le workflow, observer l'onglet Actions et vérifier les logs. Provoquer un échec sur une branche de test (par exemple une erreur de formatage), puis corriger : la CI doit passer de rouge à vert. Quand le workflow fonctionne, définir son check comme requis pour la branche main si les règles GitHub du dépôt le permettent.

### Exercice 4 — hook pre-commit natif

Créer `.githooks/pre-commit` :

```sh
#!/bin/sh
set -eu
cd "$(git rev-parse --show-toplevel)"
make check
```

Rendre le fichier exécutable (`chmod +x .githooks/pre-commit`) et activer le dossier pour le dépôt local : `git config --local core.hooksPath .githooks`. Versionner le script, sans écrire dans `.git/hooks`. Chaque clone doit activer la configuration locale. La cible `make hooks-install` réalise ces deux commandes ; après `make setup`, l'exécuter puis vérifier avec `git config --local --get core.hooksPath`.

Tester le hook avec `./.githooks/pre-commit`. Un code de sortie non nul bloque le commit. On ne lance pas de formatage automatique, de modification du lockfile ou de `git add` depuis un hook ; corriger explicitement le code, puis recommiter. Le hook vérifie le working tree et n'est pas une garantie en cas de staging partiel. La CI valide ce qui est réellement commité, et reste la protection de référence.

Les tests E2E et le race detector restent dans la CI pour préserver des commits rapides. Un hook local est contournable (`git commit --no-verify`) : ce n'est pas un substitut à la CI.

## 19. Persistance PostgreSQL (en cours)

Objectif : remplacer le stockage en mémoire en fonctionnement normal par PostgreSQL, sans coupler le métier à la base. On conserve le store mémoire pour les tests rapides et éventuellement le développement sans base. PostgreSQL, plutôt que SQLite, permet de découvrir une base client-serveur, les connexions réseau, les migrations et les environnements de test dès le MVP.

### Architecture cible

```text
cmd/mini-go-slash/main.go    # composition et démarrage
internal/
├── config/                 # configuration à l'exécution
│   ├── config.go
│   └── config_test.go
├── links/                  # domaine et service métier
│   ├── link.go
│   ├── store.go            # interface consommée par Service
│   ├── service.go
│   └── ...
├── storage/                # implémentations du contrat links.Store
│   ├── memory_store.go
│   ├── memory_store_test.go
│   ├── postgres_store.go
│   └── postgres_store_integration_test.go
├── handler/
└── inspector/
migrations/                 # migrations SQL versionnées
compose.test.yml            # PostgreSQL isolé pour les tests
e2e/                        # parcours CRUD et persistance
```

```mermaid
flowchart TD
    H[Handler HTTP] --> S[links.Service]
    S --> I[links.Store]
    M[storage.MemoryStore] -.->|implémente| I
    P[storage.PostgresStore] -.->|implémente| I
    P --> D[(PostgreSQL)]
```

### 19.1 — Séparer le métier des implémentations de stockage (terminé)

**Exercice 1 — déplacer le store mémoire sans changer son comportement.**

On part de tests verts. Il s'agit d'un refactoring : pas de nouveau comportement ni de nouveau test métier à inventer.

1. Créer `internal/storage/`. Déplacer `memory_store.go` et `memory_store_test.go` depuis `internal/links/`, puis changer leur déclaration en `package storage`.
2. Laisser `Store`, `Link`, `Service` et les erreurs métier dans `links`. Importer le package `links` dans `storage` et qualifier les références : `links.Link`, `links.ErrAliasAlreadyUsed`, `links.ErrLinkNotFound`. Les types de retour doivent toujours correspondre exactement à l'interface.
3. Ajouter une assertion de conformité dans `memory_store.go` :

```go
var _ links.Store = (*MemoryStore)(nil)
```

Cette déclaration est vérifiée à la compilation. Elle ne crée pas de store fonctionnel : elle vérifie que le type pointeur `*MemoryStore` satisfait l'interface. Le compilateur produit une erreur s'il manque une méthode ou si sa signature diffère.

**Exercice 2 — résoudre le cycle de dépendances des tests.**

Le package `storage` importe `links` : il utilise les types du domaine. Le fichier `service_test.go`, actuellement en `package links`, ne peut donc pas importer `storage` sans créer le cycle `links -> storage -> links`.

Passer `service_test.go` en `package links_test` (package de tests externe), importer `links` et `storage`, puis qualifier les références exportées. Par exemple :

```go
service := links.NewService(storage.NewMemoryStore())
```

Les doubles `failingStore` et `storeSpy` restent dans ce fichier. Adapter leurs signatures si nécessaire, notamment le type retourné par `List` : `[]links.Link`. Ne pas déplacer les tests de validation qui accèdent directement à des fonctions non exportées : ils restent en `package links`.

Mettre aussi à jour le point d'entrée `cmd/mini-go-slash/main.go` et `internal/handler/handler_integration_test.go` pour qu'ils instancient `storage.NewMemoryStore()`.

Dépendances : `storage -> links`, `handler -> links`, et `main -> storage, links, handler`. Le service ne connaît pas ses implémentations de stockage. Les interfaces Go restent près du code qui les consomme.

```sh
go test -v ./internal/storage ./internal/links ./internal/handler
make fmt
make check
make test-race
```

Le Makefile couvre déjà `./internal/...`. Critère de validation : même comportement HTTP et même suite de tests verte, sans cycle d'import ni changement fonctionnel.

### 19.2 — Configuration et connexion PostgreSQL (en cours)

Objectif : propager le contexte des requêtes, charger une configuration testée, démarrer une base de test et exécuter `SELECT 1` depuis Go. Le CRUD PostgreSQL et le branchement du nouveau store dans `main` viendront en 19.3. L'application reste donc en mémoire pendant cet exercice.

#### Exercice 1 — propager le contexte

Faire évoluer le contrat de `internal/links/store.go` :

```go
import "context"

type Store interface {
    Insert(ctx context.Context, alias, destination string) error
    Find(ctx context.Context, alias string) (string, error)
    List(ctx context.Context) ([]Link, error)
    Update(ctx context.Context, alias, destination string) error
    Delete(ctx context.Context, alias string) error
}
```

Le contexte est conventionnellement le premier argument. Il transporte notamment les signaux d'annulation et les deadlines ; il ne doit pas être stocké dans le service. Adapter dans l'ordre les signatures de `MemoryStore` (argument ignoré `_ context.Context`), `Service`, `LinkService` dans le handler et les doubles de test. Le service transmet le même contexte au store :

```go
func (s *Service) Resolve(ctx context.Context, alias string) (string, error) {
    return s.store.Find(ctx, alias)
}
```

Dans les handlers, passer `r.Context()` à chaque appel. Pour les tests, utiliser `t.Context()`. Supprimer le seed automatique de `/docs` au démarrage et adapter le scénario E2E pour partir d’un stockage vide. Adapter aussi les fonctions de rappel des stubs de handler pour qu'elles puissent recevoir le contexte. Vérifier `make test` après le refactoring.

Ajouter un exercice TDD : un store spy capture le contexte reçu par `Find`. Le test appelle `Resolve` avec un contexte identifiable (par exemple un contexte issu de `context.WithCancel(t.Context())` avec `defer cancel()`) puis vérifie que le spy reçoit ce contexte. Si le service le remplace par `context.Background()`, le test doit échouer. Le handler doit transmettre le contexte de la requête, y compris ses signaux d'annulation. Voir [la documentation Go](https://go.dev/doc/database/cancel-operations).

#### Exercice 2 — configuration d'exécution en TDD

Créer `internal/config/config.go` et `config_test.go`. L'API cible :

```go
package config

type StoreKind string

const (
    StoreMemory   StoreKind = "memory"
    StorePostgres StoreKind = "postgres"
)

type Config struct {
    Store       StoreKind
    Addr        string
    DatabaseURL string
}

func Load() (Config, error) {
    // À implémenter.
    return Config{}, nil
}
```

La configuration finale sera consommée dans `main`, sans changer le binaire selon l'environnement :

| Variable | Règle |
| --- | --- |
| APP_STORE | `postgres` par défaut ; `memory` autorisé explicitement ; toute autre valeur est une erreur |
| APP_ADDR | `127.0.0.1:8080` par défaut ; surcharge possible |
| DATABASE_URL | obligatoire en mode postgres (non vide/non blanche) ; ignorée en mode memory |
| TEST_DATABASE_URL | uniquement lue par la suite d'intégration ; ne doit jamais être utilisée implicitement par Load |

Écrire les tests avant l'implémentation. Exemple de test Red :

```go
func TestLoadMemoryDefaults(t *testing.T) {
    t.Setenv("APP_STORE", "memory")
    t.Setenv("APP_ADDR", "")
    t.Setenv("DATABASE_URL", "")
    got, err := Load()
    if err != nil {
        t.Fatalf("Load() error = %v, want nil", err)
    }
    want := Config{Store: StoreMemory, Addr: "127.0.0.1:8080"}
    if got != want {
        t.Errorf("Load() = %+v, want %+v", got, want)
    }
}
```

Cas à couvrir : mode mémoire sans DSN, postgres avec DSN de test factice, valeur par défaut postgres avec DSN, absence de DSN quand postgres est demandé, DSN de test seule sans DATABASE_URL (doit échouer), valeur de store invalide, adresse personnalisée. Définir au besoin des erreurs sentinelles et les vérifier avec `errors.Is`.

Utiliser `os.Getenv` et une validation simple ; `pgx` validera ensuite la syntaxe de la DSN. `t.Setenv` restaure l'environnement à la fin du test et ne se combine pas avec `t.Parallel` (l'environnement est global au processus). Réinitialiser les variables pertinentes dans chaque test pour ne pas dépendre de l'environnement réel.

Les vraies DSN sont confidentielles : ne pas les afficher, les inscrire dans les sources ou les commiter. Si on utilise un fichier local de configuration, l'ignorer dans Git (`.env`, `.env.*`, exception `!.env.example`) ; Go ne charge pas automatiquement un fichier .env. On conservera `-addr` en surcharge de `Config.Addr` lors du branchement dans main. Il ne faut pas basculer silencieusement sur la mémoire si PostgreSQL n'est pas disponible.

```sh
go test -v ./internal/config
```

#### Exercice 3 — démarrer PostgreSQL de test

Créer `compose.test.yml` à la racine :

```yaml
name: mini-go-slash-test
services:
    postgres:
        image: postgres:17-alpine
        environment:
            POSTGRES_USER: mini_test
            POSTGRES_PASSWORD: mini_test
            POSTGRES_DB: mini_go_slash_test
        ports:
            - "127.0.0.1:55432:5432"
        tmpfs:
            - /var/lib/postgresql/data
        healthcheck:
            test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "mini_test", "-d", "mini_go_slash_test"]
            interval: 2s
            timeout: 3s
            retries: 15
```

PostgreSQL 17 est une version majeure supportée ; conserver la même majeure pour la future production. Le port 55432 évite le port PostgreSQL habituel de la machine ; 5432 est le port interne du conteneur. Les credentials fixes sont réservés à ce conteneur de test. Le stockage `tmpfs` disparaît à l'arrêt du conteneur, mais reste disponible si l'on redémarre seulement l'application Go. La base de test sera isolée de toute base réelle.

```sh
docker compose -f compose.test.yml up -d --wait
docker compose -f compose.test.yml ps
docker compose -f compose.test.yml exec postgres psql -U mini_test -d mini_go_slash_test -c 'SELECT 1;'
```

Pour exécuter nos futurs tests Go :

```sh
export TEST_DATABASE_URL='postgres://mini_test:mini_test@127.0.0.1:55432/mini_go_slash_test?sslmode=disable'
```

`sslmode=disable` est réservé à cet environnement local isolé. Pour arrêter le service et supprimer les données de test éphémères : `docker compose -f compose.test.yml down`. Ne jamais exécuter de nettoyage de test sur une base de production.

#### Exercice 4 — ouvrir un pool de connexions

Ajouter le driver PostgreSQL :

```sh
go get github.com/jackc/pgx/v5/stdlib
```

Le package `database/sql` fait partie de la bibliothèque standard ; le driver pgx fournit le protocole PostgreSQL. Commencer par créer `internal/storage/postgres.go` avec le squelette suivant :

```go
package storage

import (
    "context"
    "database/sql"
)

func OpenPostgres(ctx context.Context, dsn string) (*sql.DB, error) {
    // À implémenter.
    return nil, nil
}
```

Avant d'implémenter, créer `internal/storage/postgres_integration_test.go` :

```go
//go:build integration

package storage

import (
    "context"
    "os"
    "testing"
    "time"
)

func TestOpenPostgres(t *testing.T) {
    dsn := os.Getenv("TEST_DATABASE_URL")
    if dsn == "" {
        t.Fatal("TEST_DATABASE_URL is required")
    }
    ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
    defer cancel()

    db, err := OpenPostgres(ctx, dsn)
    if err != nil {
        t.Fatalf("OpenPostgres() error = %v, want nil", err)
    }
    if db == nil {
        t.Fatal("OpenPostgres() = nil, want a database pool")
    }
    t.Cleanup(func() {
        if err := db.Close(); err != nil {
            t.Errorf("Close() error = %v, want nil", err)
        }
    })

    var got int
    if err := db.QueryRowContext(ctx, "SELECT 1").Scan(&got); err != nil {
        t.Fatalf("SELECT 1 error = %v, want nil", err)
    }
    if got != 1 {
        t.Errorf("SELECT 1 = %d, want 1", got)
    }
}
```

```sh
go test -tags=integration -count=1 -v ./internal/storage -run '^TestOpenPostgres$'
```

Le build tag sélectionne ce fichier seulement avec `-tags=integration`. Le flag `-count=1` désactive le cache des résultats ; les tests d'intégration doivent réellement interroger la base à chaque exécution. Le test doit être rouge avec le squelette.

Pour passer au vert :

1. Importer `_ "github.com/jackc/pgx/v5/stdlib"` : cet import exécute l'initialisation du driver pour l'enregistrer auprès de database/sql.
2. Refuser une DSN vide (ne pas autoriser une connexion implicite via les variables PostgreSQL du processus). Appeler `sql.Open("pgx", dsn)`. Gérer l'erreur.
3. Appeler `db.PingContext(ctx)` : `sql.Open` peut créer un pool sans établir immédiatement de connexion réseau.
4. Si le ping échoue, fermer le pool puis retourner une erreur. Sinon retourner `db, nil`. Ne pas fermer le pool dans le cas de succès : il appartient à l'appelant.
5. Envelopper les erreurs avec `fmt.Errorf` et `%w` quand pertinent, sans afficher la DSN ou les credentials. Le driver peut utiliser plusieurs connexions : `*sql.DB` est un pool partageable entre goroutines, pas une unique connexion.

Ajouter deux tests supplémentaires : DSN vide rejetée sans base (test unitaire normal), et appel avec un contexte déjà annulé (test d'intégration). Vérifier que `OpenPostgres` ne retourne pas de pool utilisable en cas d'échec. Voir [la documentation du driver](https://pkg.go.dev/github.com/jackc/pgx/v5/stdlib).

```sh
go mod tidy
make fmt
make check
make test-race
go test -tags=integration -count=1 -v ./internal/storage
```

À ce stade, le programme en production tourne toujours sur MemoryStore. À l'étape suivante : migrations, PostgresStore et composition à partir de Config. Le seed automatique de /docs a déjà été retiré. Les commandes Compose et d'intégration seront alors ajoutées au Makefile et au README du projet.

### 19.3 — Migrations et CRUD PostgreSQL en TDD (à faire)

Première migration : table `links`, colonne `alias TEXT PRIMARY KEY` et colonne `destination TEXT NOT NULL`. Une migration décrit une évolution du schéma de la base. La clé primaire garantit l'unicité, même si deux insertions arrivent simultanément. Préférer des migrations SQL versionnées à la simple création de tables à chaque démarrage.

Écrire `PostgresStore` injecté avec un `*sql.DB`. Pour chaque méthode, écrire un test qui échoue, puis implémenter la requête :

| Méthode | Points à découvrir |
| --- | --- |
| Insert | `ExecContext`, paramètres `$1, $2`, gestion du SQLSTATE 23505 avec `errors.As` vers `links.ErrAliasAlreadyUsed` |
| Find | `QueryRowContext`, `Scan`, `sql.ErrNoRows` vers `links.ErrLinkNotFound` |
| List | `QueryContext`, `rows.Next`, `Scan`, `rows.Close`, `rows.Err`, ordre stable (`ORDER BY alias COLLATE "C"`) et slice vide non nil |
| Update / Delete | `ExecContext`, `RowsAffected` et gestion de l'alias absent |

Toujours utiliser des paramètres SQL (jamais de concaténation d'entrées utilisateur). Le contrat et les erreurs métier restent identiques à ceux du MemoryStore ; le handler HTTP ne doit pas dépendre de pgx. Pour une panne technique, conserver l'erreur causale en l'enveloppant avec `%w` sans exposer les détails de la base au client HTTP.

### 19.4 — Tests d'intégration sur la vraie base (à faire)

Créer une suite dédiée `postgres_store_integration_test.go`, avec le build tag `//go:build integration`. Les tests rapides et le hook pre-commit continuent de fonctionner sans Docker. La cible dédiée `make test-integration` lance les tests avec `-tags=integration -count=1` et échoue si la configuration de test manque.

Tester le contrat complet : liste initiale vide, création, doublon, lecture, ordre de liste, mise à jour et suppression, alias absent, insertions concurrentes, annulation d'une requête, fermeture puis réouverture du pool avec conservation des données. Utiliser `t.Cleanup` pour isoler et nettoyer les données de test (par exemple un schéma distinct par test), uniquement sur la base de test. Mutualiser les tests de contrat entre les deux stores lorsque c'est utile.

### 19.5 — E2E de persistance et CI (à faire)

Conserver le scénario Playwright CRUD actuel, autonome et démarrant sur un stockage vide. Ajouter un scénario ciblé avec un vrai PostgreSQL et plusieurs instances successives du même binaire :

1. Créer un raccourci depuis l'UI, vérifier la liste et la redirection.
2. Arrêter le processus Go, sans arrêter PostgreSQL ; redémarrer le binaire et vérifier la présence et la redirection.
3. Modifier la destination, redémarrer et vérifier la nouvelle redirection.
4. Supprimer le raccourci, redémarrer et vérifier liste, absence et HTTP 404.

Le scénario gère le cycle de vie des processus et attend la disponibilité du serveur. Il utilise une base de test isolée et nettoie les processus et fixtures. Une simple actualisation de page ne suffit pas à prouver la persistance.

Ajouter les commandes dédiées au Makefile et au README. Dans GitHub Actions, démarrer PostgreSQL avec un service container et un healthcheck, passer la configuration de test aux suites d'intégration et E2E et conserver les rapports Playwright en cas d'échec. Pas de credentials de production en CI.

## Étapes à venir

1. **Déploiement local.** Dockerfile multi-stage, Compose, volume persistant, Caddy, DNS local (pas d'exposition publique sans contrôle d'accès).

### Évolutions après MVP

- **Inspection et favicons.** Intégrer le service Inspector, récupérer les métadonnées et les favicons, les afficher dans le frontend, tester les appels sortants et définir les règles d'accès réseau.
