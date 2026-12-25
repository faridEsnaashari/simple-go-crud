# Kharj — Project Overview for Claude

## What is Kharj?

Kharj is a multi-user personal wealth management system. Users manage assets across
multiple accounts, record payments and incomes, track shared ownership, and settle
debts automatically. The name "خرج" means "expense" in Persian.

---

## Status — Go Rewrite in Progress

- This repository is the **Go rewrite** of an existing NestJS backend. The **API contract is
  frozen**: same routes, same `{ success, message, data }` envelope, same paginated shape, same
  error message strings — so existing API clients and their tests keep working unchanged.
- This repository is backend only.
- The repo started as a copy of the learning todo project (`projects/go/3`). The module path
  `a.com/test` is a **placeholder** to be renamed.
- Implemented so far: `POST /auth/signin`, `GET /user/related-user`, `GET /unit`, `GET /bank`,
  the five `/payment` routes and the six `/account` routes, plus the shared infrastructure
  (database, generic repository, middleware chain, modules and injection).
- Sections marked **(target)** describe what is being built, not what exists yet. Update the
  marker when the code lands.

---

## Known Gaps (code vs. this file)

Places where the code is unfinished or differs from what this file describes. Remove an entry
when it is fixed.

- **`GET /user/related-user` order.** The NestJS backend returns the caller first
  (`[user, ...relatedUsers]`); `FindRelatedUsersService` appends the caller last.
- **`GET /unit` and `GET /bank` return every row.** `ReadAllUnitsService` and
  `ReadAllBanksService` list the whole table ordered by `id`. The contract is "general + own, or
  a related user's book via `?userId=`": rows where `user_id IS NULL` or equals the target user,
  resolved through `ResolveTargetUserID`. The other bank and unit routes (`GET /:id`, `POST`,
  `PUT`, `DELETE`) are not implemented.
- **Payment routes.** Not exercised against real rows: STAGE has no accounts or payments, so
  a real allocation, update and delete were checked only through the unit cases of the logic,
  the DTO mapping and the generated SQL. Not-found messages go through `errorx.NotFoundError`,
  so they read `no-accounts-found not found`, `uncomplete-payment-not-found not found`,
  `target-user-not-found not found` and `payment not found`; NestJS sends `no-accounts-found`,
  `uncomplete-payment-not-found`, `target-user-not-found` and `not found`. `POST /payment`
  answers `200`; NestJS answers `201`. A response always carries `description`,
  `uncompletePaymentId`, `remain` and `paidAt` (as `null` when empty). `UpdatePayment` cannot
  set `description` back to `NULL`. `Repository.Update` does not set `updated_at`.
- **Account routes.** Not exercised against real rows: STAGE has no accounts, so the populated
  list/detail/statistic responses and a successful create/delete were only checked through the
  generated SQL and the DTO mapping. `POST /account` answers `200`; NestJS answers `201`.
  Dates are RFC 3339 with the `+03:30` offset; NestJS sends UTC ISO strings. `?page=0` and a
  non-numeric query value are rejected with `400`; NestJS treats `page=0` as page 1.
  Validation failures report the Go field name for `validate` tags (`OwnedBy`) but the wire
  name for query parse errors (`page`).
- **Response envelope.** The middleware returns `{ success, message, httpStatus, data }` with an
  empty `message` on success. The frozen contract is `{ success, message: "OPERATION_DONE",
  data }`, with no `httpStatus` field.
- **Route registration is in `main.go`**, not behind an exported constructor. The E2E plan needs
  `main` and the tests to build the HTTP handler through the same function.
- **Passwords are compared in plaintext** (inherited from the NestJS backend).
- **No tests yet**, no `pre-push` hook, no `APP_ENV` switch (the code reads
  `MYSQL_*` only).
- **Small leftovers:** `internal/database/connector.go` contains code comments, which the no-comments rule forbids.

---

## Treat this as a production app

- **Do not treat this as a learning or toy project.** Treat it as a complete production
  application used by many users and developed by many developers.
- Every recommendation should be what a production team would do: enforced tooling (linters,
  formatters, CI), reproducible builds, consistent conventions, error handling, context
  propagation, connection pooling, migrations, testing, observability, graceful shutdown.
- Don't suggest skipping a practice because "it's just a small project". If a practice is
  optional, say what it costs and when a team needs it.

## About the user

- Experienced backend engineer (TypeScript/Node.js, NestJS, MySQL, Redis, Elasticsearch,
  RabbitMQ) who is learning Go. This project is the rewrite of their own NestJS system.
- Compare with Node/TypeScript/NestJS equivalents when it helps.

---

## Working Rules

- **Update `CLAUDE.md` on every change, in the same turn.** Whenever anything changes — a
  business rule, an API route, a schema, or a code-design decision (package layout, a module, an
  injection, a renamed package or function, a moved type, a new convention) — update the matching
  section of this file before reporting the work as finished. This applies when the user makes
  the change themselves and asks for a review, too. See "Maintaining This File".
- **Update the Yaak collection on every route change, in the same turn.** Whenever a route is
  added, removed, renamed, or its method, path, body, query parameters or auth requirement
  changes — by Claude or by the user — update the matching request in Yaak through the Yaak MCP
  server before reporting the work as finished. See "Yaak Collection" for the layout. If the Yaak
  tools are not available (Yaak closed, plugin missing), say so and list the changes that still
  have to be made there.
- **Do not change any file except `CLAUDE.md`.** The user writes all the code themselves to
  learn. Instead of editing, print the code in the chat, explain it, and review code the user
  writes.
- **Don't run commands that modify the project** (installs, `go get`, `go mod tidy`,
  generators, migrations) unless the user explicitly asks for that specific command.
- **Never commit or push** unless explicitly asked.
- **Confirm the full absolute working directory (`pwd`) before referencing a file, on every
  prompt.** Two near-identical workspaces exist on disk: `projects/go/3` (the learning todo
  project) and `projects/go/4` (this project). It is easy to silently read or write the wrong one.
- **Database access for testing/development: STAGE only, never production.** Use the
  `STAGE_MYSQL_*` variables from `.env` — never the plain `MYSQL_*` variables, which back the
  real production database. See "Production vs STAGE" below: a command's environment must be
  chosen explicitly, and `.env` alone cannot tell you which database a command will hit.
- **Never run database migrations or one-off commands yourself** (`go tool goose ... up`,
  anything under `cmd/`, anything that changes schema or rewrites stored data) — not even
  against STAGE. Write the migration/command, verify it builds, and stop; the user runs it
  when ready. Read-only queries and starting the app against STAGE are fine. If the user
  explicitly authorizes a one-off exception for a specific command on STAGE, it covers STAGE
  only, never production, and does not carry over to later requests.
- **Every change updates the tests in the same change** — logic unit tests and E2E specs. A
  push is blocked by the pre-push hook if either fails (see Tooling). For any change to an
  endpoint, DTO, service behaviour, validation, response shape or business rule:
  1. Update the affected `*_test.go` files and the E2E helpers under `test/`; a removed or
     changed rule must not leave an assertion that still expects the old one.
  2. Follow the conventions under "Testing > E2E tests".
  3. Verify with `go build ./...`, `go vet ./...`, `golangci-lint run ./...` and `go test ./...`.
     **Do not run the E2E suite yourself unless the user asks** — it creates and deletes real
     rows in STAGE. Say which specs were added or changed and that they haven't been run.
  4. Mention any STAGE precondition the new tests rely on (for example a migration the user
     still has to run).
- **Never kill a server you didn't start yourself** — the user may have their own backend
  running (default port from `APP_PORT`). If a default port is taken, that is a signal it is
  probably the user's, not an obstacle to clear.
- **Run your own verification servers on a different port and shut them down when done**:
  `APP_PORT=4006 ...`. Build a binary to a temp path and run that, so the PID you started is the
  server itself (with `go run` the server is a child of the `go` process, and killing the wrong
  PID can leave it listening). Kill only PIDs you started, then confirm the port is free with
  `lsof -nP -iTCP:<port> -sTCP:LISTEN`.
- **Do not add comments to code.** No doc comments, no inline "why" notes. Explain in chat
  instead. The only exception is compiler/linter directives that must be comments
  (`//go:build e2e`, `//nolint:...`). This applies to existing files you are reviewing too.

---

## Maintaining This File

After any change to the project (code, schema, migrations, API routes, conventions, tooling),
update `CLAUDE.md` in the same change so it stays accurate. Treat this file as part of the
deliverable — if what changed makes anything here wrong or incomplete, fix it.

This file records **two kinds of knowledge, and both are kept current**:

- **Business rules** — what the system does: allocation, debts, exchange, parsers, the API.
- **Code design** — how the code is built: package layout, modules and injection, naming, the
  middleware chain, repository and entity patterns, tooling.

When the user makes a design decision (a new pattern, a renamed package, a moved type, a changed
function signature), write it here in the same change, and remove what it replaces. Record the
decision and its reason, not the history of how it was reached. When code and this file
disagree and the code is the user's deliberate choice, the code wins and this file is corrected;
when the code is unfinished, list it under "Known Gaps".

---

## Yaak Collection

The API requests for this project live in Yaak (the user's API client), reached through the
`yaak` MCP server (`http://127.0.0.1:64343/mcp`, available only while Yaak is open).

- **Location:** workspace `Yaak`, folder `go-kharj`. Other folders in that workspace (`kharj` for
  the NestJS backend, `drnext`, `dr-sina`) belong to other projects and are never touched.
- **One subfolder per module**, named after the domain package: `auth`, `user`, `unit`, `bank`, `payment`, `account`. A new
  domain gets a new subfolder.
- **One request per route**, named after its handler in plain words: `SigninHandler` → `Sign in`,
  `FindRelatedUsersHandler` → `Find related users`, `ReadAllUnitsHandler` → `Read all units`.
- **Variables, never literal values.** The URL is `${[ host ]}<path>`. A protected route
  (`needAuth = true`) uses bearer auth with the token `${[ token ]}`; a public route has no auth.
  Never write a host or a token into a request.
- **Environment:** `kharj-go-local` defines `host` (`http://localhost:8000`) and `token`. The
  environments `kharj-local` and `kharj-Production` define the same two names for the NestJS
  backend, so the environment selected in Yaak decides which server a request reaches.
- **The MCP cannot create or edit environments or variables.** When a variable is needed or its
  value must change, tell the user the name and value to set.
- **Do not send requests** from Yaak unless the user asks: they hit whichever server the selected
  environment points at.

Current requests:

| Subfolder | Name               | Request                       | Auth   |
|-----------|--------------------|-------------------------------|--------|
| `auth`    | Sign in            | `POST ${[ host ]}/auth/signin`  | none   |
| `user`    | Find related users | `GET ${[ host ]}/user/related-user` | bearer |
| `unit`    | Read all units     | `GET ${[ host ]}/unit`          | bearer |
| `bank`    | Read all banks     | `GET ${[ host ]}/bank`          | bearer |
| `payment` | Get payment categories | `GET ${[ host ]}/payment/categories` | bearer |
| `payment` | Get all payments | `GET ${[ host ]}/payment` (query: page, size, bankId, unitId, ownedBy, category) | bearer |
| `payment` | Create payment | `POST ${[ host ]}/payment` (JSON body) | bearer |
| `payment` | Update payment | `PUT ${[ host ]}/payment/1` (JSON body) | bearer |
| `payment` | Delete payment | `DELETE ${[ host ]}/payment/1` | bearer |
| `account` | Find all accounts | `GET ${[ host ]}/account` (query: page, size, ownedBy, bankId, unitId, userId) | bearer |
| `account` | Get accounts grouped by unit | `GET ${[ host ]}/account/static/group-by-unit` (query: unitId) | bearer |
| `account` | Get weekly payment and income | `GET ${[ host ]}/account/static/weekly-payment-income` (query: unitId) | bearer |
| `account` | Find one account | `GET ${[ host ]}/account/1` | bearer |
| `account` | Create account | `POST ${[ host ]}/account` (JSON body) | bearer |
| `account` | Delete account | `DELETE ${[ host ]}/account/1` | bearer |

---

## Repository Structure

A single Go module, one git repository. The module path is currently `a.com/test`
(placeholder — to be renamed).

```
go/4/                          this repo
├── main.go                    HTTP server entry point
├── cmd/                       (target) one-off maintenance commands, one binary per command
├── internal/                  all application code (not importable from outside the module)
├── test/                      (target) E2E helpers and specs, behind the `e2e` build tag
├── docker/                    compose.yaml and the local MySQL volume
├── .githooks/                 versioned git hooks (core.hooksPath)
├── .golangci.yml              lint + format configuration
└── CLAUDE.md                  this file
```

---

## Stack

- **Language:** Go (`go.mod` pins the toolchain)
- **HTTP:** standard library `net/http` with `http.ServeMux` (method + path patterns)
- **ORM:** GORM, using the generics API (`gorm.G[T]`) behind a generic repository
- **Database:** MySQL via `go-sql-driver/mysql`, pool configured in `internal/database/connector.go`
- **Validation:** `go-playground/validator/v10` through a shared `ValidateDto` helper (singleton validator)
- **Auth:** JWT with `golang-jwt/jwt/v5` (HS256), no framework
- **Money:** `shopspring/decimal` mapped to `DECIMAL(20,8)` (target) — never `float64`
- **Migrations:** goose, pinned in `go.mod` as a Go tool (`go tool goose`)
- **Logging:** `log/slog` JSON through the project's `logx` wrapper (event-named records)
- **Config:** environment variables, `.env` loaded by `godotenv` at startup, read once by the
  `common` module and injected (see Configuration)
- **Lint/format:** golangci-lint v2 (`gofumpt` + `goimports`), see Tooling
- **Testing:** standard `testing` package, table-driven tests

### Project Layout

`internal/` holds three kinds of packages:

1. **Domain packages.** One folder per domain, and **one Go package per folder** (the package name
   equals the folder name). Everything the domain owns lives flat in that one package: DTOs,
   configuration, logic, service, handlers and routes. Files are named `<domain>.<layer>.go`.
2. **`models`.** One shared package that holds **every entity and every repository**, whatever
   domain it belongs to. Files are named `<entity>.model.go` and `<entity>.repository.go`.
3. **`<domain>type` leaf subpackages.** A small package under a domain folder that holds only the
   types other packages must name (`internal/auth/authtype` holds `UserPayload`). Created only
   when needed.

Why `models` is separate: entities (and the repositories that load them) reference each other in
both directions, for example payment and uncomplete payment. Go forbids import cycles and a package
is its folder, so per-domain model packages would form a cycle. A single shared leaf package cannot
be part of a cycle, and its types can point at each other freely. `model` is not used as the name
because `struct` is a Go keyword and the package holds more than structs; it is `models`.

```
internal/
├── models/                 every entity and repository, one package (package models)
│   ├── user.model.go           User, UpdateUser (ParseForUpdate), enums
│   └── user.repository.go      var UserRepository = database.NewRepository[User, UpdateUser]("users")
└── <domain>/               one package per domain (package <domain>)
    ├── <domain>.module.go      Module struct and NewModule
    ├── <domain>.route.go       GenerateRoutes(configModule, mux)
    ├── <domain>.dto.go         request and response DTOs with validate tags
    ├── <domain>.config.go      Configs struct and GetConfigs(): the domain's own environment values
    ├── <domain>.logic.go       business functions with no database or HTTP access (unit-tested)
    ├── <domain>.service.go     orchestration: call repositories and logic; returns domain data
    ├── <domain>.handlers.go    HTTP handlers: parse input, call the service, build the response
    └── <domain>type/           leaf subpackage for types other packages must name (only when needed)
```

A domain only has the files it needs. Domains that exist today:

- `auth` — sign-in and JWT: module, config, dto, logic, service, handlers, routes, plus
  `auth/authtype`.
- `user` — module, dto, service, handlers, route.
- `unit` — module, service, handlers, route.
- `bank` — module, service, handlers, route.
- `payment` — module (injects common as `CommonInjects` for the time zone, loaded once in
  `NewModule`, which returns an error), dto, logic, service, handlers, route, plus
  `payment/paymenttype` (`PaymentCategoryEnum` constants, `PaymentCategories()`, the
  `PaymentCategory` struct and the logic result type `SelectedAccount`). Five routes:
  categories, list, create, update, delete.

- `account` — module (injects the user module as `UserInjects`), dto, logic, service, handlers,
  route. Six routes: list, group-by-unit, weekly-payment-income, find one, create, delete.

Entities and repositories that exist today: `User`, `UserRelation`, `Unit`, `Bank`, `Payment`,
`Account`, `Income`, `AccountDebt`, `UncompletePayment` (`Income` and `UncompletePayment` have
no update fields and untyped `Category`/`Source`/`Type` yet).

Shared infrastructure, with no domain code:

```
internal/
├── bootstrap/     logger, .env, database and GORM startup, then module wiring (Modules)
├── common/        the configuration module: its own Configs plus every module's Configs
│                  (see Configuration)
├── database/      the database module (Module, NewModule), Configs and GetConfigs (MYSQL_*),
│                  connector, GORM setup, generic repository, error translation, migrations/
└── httpx/
    ├── dto/           ValidateDto, ValidateQuery, BodyParser, QueryParser, PathParser; dto/dtotype holds DtoValidationFailed, Amount, PaginatedResponseDto, DateTimeLayout
    ├── errors/        HandledError and its constructors
    ├── logs/          logx wrapper over slog
    └── middlewares/   middleware.module.go (AuthInjects, Module, NewModule), config.go (Config).
                       Chain (unexported): withAuthenticate -> withSafeCall -> withHandleError
                       -> withResponser -> withLogger
```

Planned domains use the same layout (`bank` will also get the BankProvider enum): `account`
(logic: GroupAccountsByUnit), `payment` (logic: SelectAccountsForPayment, SortAccounts, GetPrice,
RestoreBalance, DeductBalance, HasSufficientBalance; hardcoded categories map), `income` (logic:
CalculateUpdatedBalance), `exchange`, `accountdebt`, `debt` (logic: GroupDebts, NetDebtGroups,
BuildDebtSummary), `transaction` (logic: MergeAndSortByDate, SlicePage, FetchLimitForPage),
`uncompletepayment` (logic: parsers for resalat, pasargad and mely) and `file` (xlsx helpers,
upload handler). Their entities and repositories (`Bank`, `Unit`, `Account`, `Payment`, `Income`,
`Exchange`, `AccountDebt`, `UncompletePayment`) go into `models`, not into the domain package.

### Modules and Injection

This replaces NestJS modules and its dependency injection. `bootstrap.BootStrap()` plays the role
of `AppModule`: it builds every module and wires them together.

**A domain is a `Module`.** Each domain package declares `type Module struct` and
`func NewModule(...) *Module`. Everything the domain does is a **method on `*Module`**, named
with a layer suffix:

| Layer   | Method name      | Example                                     |
| ------- | ---------------- | ------------------------------------------- |
| logic   | `<Verb>Logic`    | `VerifyUserTokenLogic`, `CreateUserTokenLogic` |
| service | `<Verb>Service`  | `SigninService`, `FindRelatedUsersService`  |
| handler | `<Verb>Handler`  | `FindRelatedUsersHandler`                   |
| routes  | `GenerateRoutes` | `GenerateRoutes(configModule, mux)`         |

They are methods so that another package can receive the module and call them through an
interface. A standalone function cannot be injected that way.

**A consumer declares what it needs, one interface per provider.** A package that needs
another module declares a small interface in its own package, named after the module that
provides it (`<Provider>Injects`), listing only the methods it calls, and stores it in its
`Module` in a field of the same name:

```go
type AuthInjects interface {
	GetBearerTokenLogic(authorization string) string
	VerifyUserTokenLogic(token string) (authtype.UserPayload, error)
}

type Module struct {
	authInjects AuthInjects
}

func NewModule(authInjects AuthInjects) *Module {
	return &Module{authInjects: authInjects}
}
```

The consumer never imports the provider. Any type with those methods satisfies the interface.

**Never merge two providers into one interface.** A Go value satisfies an interface only if it
has *every* method in it, and `NewModule` receives one value per parameter. An interface that
mixed `auth` methods with `user` methods could be satisfied by neither `*auth.Module` nor
`*user.Module`. So a consumer that needs a second module adds a second interface, a second
field and a second `NewModule` parameter:

```go
type UserInjects interface {
	GetUserWithPermissionsService(ctx context.Context, id int) (models.User, error)
}

type Module struct {
	authInjects AuthInjects
	userInjects UserInjects
}

func NewModule(authInjects AuthInjects, userInjects UserInjects) *Module
```

and `bootstrap` passes both: `middlewares.NewModule(authModule, userModule)`. Each call site
names its provider (`module.authInjects.VerifyUserTokenLogic(...)`), so it is always clear which
module a call goes to.

**`bootstrap` wires everything.** `BootStrap()` starts the logger, loads `.env`, builds the
`common` module (all configuration), builds the `database` module (which opens the connection
and GORM), then builds the other modules in dependency order and returns them in one struct:

```go
type Modules struct {
	CommonModule     *common.Module
	DatabaseModule   *database.Module
	UserModule       *user.Module
	AuthModule       *auth.Module
	MiddlewareModule *middlewares.Module
}

commonModule, commonErr := common.NewModule()
databaseModule, dbErr := database.NewModule(ctx, commonModule)

authModule := auth.NewModule(commonModule)
userModule := user.NewModule()
middlewareModule := middlewares.NewModule(authModule)
```

`main` then only registers routes and starts the server:

```go
modules := bootstrap.BootStrap()

mux = modules.UserModule.GenerateRoutes(modules.MiddlewareModule, mux)
mux = modules.AuthModule.GenerateRoutes(modules.MiddlewareModule, mux)

config := modules.CommonModule.MainConfigs
```

`bootstrap` and `common` are the only packages that import the domains (`common` only to call
`GetConfigs`), and only `main` (and later the commands under `cmd/` and the E2E tests) imports
`bootstrap`. A new domain is added in three
places: its `NewModule` call and its `Modules` field in `bootstrap`, and its `GenerateRoutes`
call in `main`. The middleware module is passed to `GenerateRoutes` as an argument, so no
module has to store it.

**The middleware chain.** `middlewares.Config(configModule, handler, needAuth)` wraps a handler
`func(r *http.Request, user models.User) (T, *errorx.HandledError)`. `Config` is a generic
**function** taking the module as its first argument, not a method, because Go methods cannot
have their own type parameters. `needAuth = false` skips token verification and passes an empty
`models.User` (used by `POST /auth/signin`).

**Types in an injected interface** must live in a package both sides can import, because two
same-shaped structs in different packages are different types and a method returning one does
not satisfy an interface asking for the other. Put such a type in `models` (entities) or in the
owning domain's `<domain>type` leaf subpackage. A `<domain>type` package imports no project
package.

**Two modules that need each other.** A constructor cannot take both directions. `BootStrap`
builds both, then hands the second to the first through a setter (`moduleA.Inject(moduleB)`). A
forgotten setter call compiles and fails at runtime with a nil pointer, so prefer passing the
dependency as an argument (as `GenerateRoutes` does) or moving the shared piece into a leaf
package. If the provider's type must stay private to its package, `bootstrap` may wrap the provider
in a small adapter that returns the consumer's own type.

### Configuration

Every environment value is read **once, at startup**, and then injected. Nothing reads
`os.Getenv` during a request.

- **Each module owns its configuration.** A module that needs environment values declares a
  `Configs` struct and a `GetConfigs()` function in its own package (`auth.GetConfigs()` reads
  `JWT_SECRET`; `database.GetConfigs()` reads `MYSQL_*`). `common.GetConfigs()` returns the
  application's own `common.Configs` (`APP_PORT`, `HAS_LOG`, `TIMEZONE`).
- **Required values fail startup; secrets never have a default.** A `GetConfigs` that reads a
  required value returns `(Configs, error)` and returns the error when the value is missing
  (`JWT_SECRET`, every `MYSQL_*`). Only non-secret settings may default (`APP_PORT` `8000`,
  `HAS_LOG` `true`, `TIMEZONE` `Asia/Tehran`).
- **Only `common.NewModule()` calls the `GetConfigs` functions.** It stores every result on
  `common.Module` (`MainConfigs`, `AuthConfigs`, `DatabaseConfigs`) and returns an error if any
  loader fails; `BootStrap` then logs `MAIN_CONFIG_ERROR` and exits. Adding configuration for a
  new module means a `GetConfigs` in that module, a field on `common.Module`, and one call in
  `common.NewModule`.
- **The whole `common` module is injected, not single values.** `bootstrap` passes
  `commonModule` itself to every module that needs configuration:
  `database.NewModule(ctx, commonModule)`, `auth.NewModule(commonModule)`. A module never
  receives a loose list of config values.
- **The consumer declares what it reads as a `CommonInjects` interface**, because it cannot import
  `common` (see Import consequence). `*common.Module` satisfies it through getter methods:

  ```go
  type CommonInjects interface {
  	GetDatabaseConfigs() Configs
  	GetTimeZone() string
  	GetHasLog() bool
  }
  ```

  The module stores it (`module.commonInjects`) and reads through it:
  `module.commonInjects.GetAuthConfigs().JwtSecret`. `auth.CommonInjects` has
  `GetAuthConfigs() Configs`. The name follows the one-interface-per-provider rule (see Modules
  and Injection): the provider here is `common`.
- **Getter rules on `common.Module`.** A module's own configs are returned as its own struct
  (`GetAuthConfigs() auth.Configs`, `GetDatabaseConfigs() database.Configs`). A value from the
  main configs is returned by a getter of a plain type (`GetTimeZone() string`,
  `GetHasLog() bool`), because no other package can name `common.Configs`. A new value needed by
  a module means a getter on `common.Module` and a line in that module's `CommonInjects`.
- **Import consequence.** `common` imports every package whose `GetConfigs` it calls (`auth`,
  `database`), so **none of those packages, nor anything they import, may import `common`** —
  that would be an import cycle (`database` → `common` → `database`). For the same reason
  `common` must not hold shared helpers that domains call (time helpers, for example); those go
  in their own leaf package.

### The Database Module

`database.NewModule(ctx, commonInjects)` is the only way the connection is opened; `bootstrap`
passes the `common` module as `commonInjects`. It stores it on `database.Module`, then runs two unexported
methods: `open` (builds the MySQL DSN, pings, sets the pool limits) and `newGorm` (creates the
GORM handle, with SQL logging at `Info` when `GetHasLog()` is true and `Error` otherwise). It returns an error
instead of exiting; `BootStrap` logs `MAIN_DATABASE_ERROR` and exits.

The GORM handle itself is still a **package-level variable** (`repo`) that `newGorm` sets, read
through `database.GetRepo[T](tx)`. Repositories are package-level values in `models`, created
before `main` runs, so they cannot hold a module; they reach the handle through that variable.
The database module is therefore not passed to the domains.

### Import Direction

- **`models`** imports only `internal/database`, `<domain>type` leaves (for a typed column such
  as `paymenttype.PaymentCategoryEnum` on `Payment.Category`), the standard library and
  third-party packages. It never imports a domain package or `httpx`. This keeps it a leaf, so
  entities may reference each other in both directions.
- **`<domain>type`** packages import no project package at all. This includes
  `httpx/dto/dtotype`.
- **`httpx/dto`** imports `httpx/errors` and `dtotype`. **`httpx/errors`** imports `database`
  and `dtotype`, and never `httpx/dto`.
- **`bootstrap`** is the composition root. No domain, `models`, `httpx` or `database` package
  ever imports `bootstrap`.
- **`common`** imports the packages whose `GetConfigs` it calls (`auth`, `database`). Besides
  `bootstrap`, it is the only package allowed to import a domain, and only for `GetConfigs`.
  **Nothing except `bootstrap` imports `common`**; a package that needs configuration declares
  a `CommonInjects` interface and receives the `common` module through its `NewModule` (see
  Configuration).
- **`database`** imports only `httpx/logs`. It never imports `common`, a domain or `models`.
- **Domain packages** import `models`, `httpx/*`, `database` and `<domain>type` leaves. A domain
  **never imports another domain**; it receives what it needs through injection (see Modules
  and Injection).
- **`httpx/middlewares`** imports `models` and `<domain>type` leaves, never a domain package.
  Domain routes import the middlewares, so a middleware that imported a domain would create a
  cycle. It receives `auth`'s token functions through `middlewares.AuthInjects`.
- **Import names:** packages are imported without an alias when the package name equals the
  folder name (`"a.com/test/internal/auth/authtype"`, not `authtype "..."`). Do not name a
  variable after an imported package (`auth`, `models`, `user`): it shadows the import.
- **Checks:** `go list -deps ./...` fails on any import cycle, and
  `go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./...` prints the graph.

### Naming Conventions

- Files: dot-separated lowercase (`payment.service.go`); packages: short lowercase single words
  with no capitals or underscores, and the package name equals the folder name (`authtype`).
- Route patterns are `"METHOD /path"` and the path **always starts with `/`**
  (`"GET /user/related-user"`). `http.ServeMux` treats anything before the first `/` as a host
  name, so a missing slash compiles and registers but never matches a normal request.
- Module methods carry a layer suffix: `SigninService`, `FindRelatedUsersHandler`,
  `VerifyUserTokenLogic` (see Modules and Injection).
- Exported identifiers `PascalCase`, unexported `camelCase`; initialisms uppercase (`ItemID`, `UserID`).
- Entity struct per table (`Account`), update struct with pointer fields (`UpdateAccount`),
  request DTOs `CreateXDto` / `UpdateXDto` / `GetAllXDto`.
- JSON tags are **camelCase** (the frozen API contract); database columns are `snake_case`.
  GORM's naming turns `ItemID` into `item_id` with no tag.
- Sentinel errors are `ErrXxx` variables; error messages on the wire are the existing
  hyphenated strings (`unit-not-found`, `insufficient-balance`).

### Entity Pattern

```go
type Account struct {
	ID       int             `json:"id"`
	UserID   int             `json:"userId"`
	OwnedBy  int             `json:"ownedBy"`
	Ballance decimal.Decimal `json:"ballance"`
	Priority int             `json:"priority"`
	BankID   int             `json:"bankId"`
	Bank     *Bank           `json:"bank,omitempty"`
}

type UpdateAccount struct {
	Priority *int `json:"priority"`
}

func (u UpdateAccount) ParseForUpdate() map[string]any {
	changes := make(map[string]any)

	if u.Priority != nil {
		changes["priority"] = *u.Priority
	}

	return changes
}
```

- Amount columns are `decimal.Decimal` (`*decimal.Decimal` when nullable, as `Payment.Remain`).
  On its own it encodes to JSON as a **string**, so an entity with an amount is never returned
  directly: the response DTO declares the field as `dtotype.Amount`, which encodes as an unquoted
  number (`"ballance":1500.5`), as the contract requires.
- An enum column uses its typed constant type from the domain's `<domain>type` leaf
  (`Category paymenttype.PaymentCategoryEnum`).
- A `bool` field has no `omitempty`, otherwise `false` would disappear from the response.
- A nullable column is a pointer field (`*int`); a loaded relation is a pointer (`*Bank`, same `models` package).
- The relation foreign key follows GORM's convention (`BankID` for relation `Bank`), so no
  `gorm` tag is needed. If a tag is needed, settings are separated by **semicolons**:
  `gorm:"foreignKey:ItemID;references:ID"`.

### Startup and Graceful Shutdown

- `main` only calls `run()` and is the single place that calls `os.Exit`, so the deferred
  calls in `run` always execute.
- `run` starts `server.ListenAndServe` in a goroutine that reports on a **buffered** error
  channel, then waits in a `select` for either a server error or `SIGINT`/`SIGTERM`
  (`signal.NotifyContext`).
- On a signal: `server.Shutdown` with a 5-second timeout (running requests may finish, new ones
  are refused), then `DatabaseModule.Close()`; both errors are returned with `errors.Join`.
- On a server error (for example the port is in use) the database is closed too and the
  process exits with status 1.
- The database module keeps the `*sql.DB` it opens so that `Close()` can release the pool.
- The server sets only `ReadHeaderTimeout`; `ReadTimeout`, `WriteTimeout` and `IdleTimeout` are
  still missing. A deploy must allow more than 5 seconds between `SIGTERM` and `SIGKILL`.

### Amounts, Query Strings and Pagination

- **`dtotype.Amount`** wraps `decimal.Decimal` for DTOs. It decodes only a JSON number (a quoted
  string is rejected) and encodes as an unquoted number. `IsSafe()` is the NestJS
  `isSafeAmount` rule: at most 15 significant digits and 8 decimals. A request DTO checks it with
  the `amount` validate tag (`validate:"required,amount"`), registered on the shared validator
  in `dtox`; a failure is reported with the tag `amount-precision-exceeded`. A required amount,
  number or bool is a pointer field with `validate:"required"`, so that `0` and `false` are
  accepted.
- **`EnumValidation` is only for enums.** A DTO with an enum field implements
  `EnumValidation() *dtotype.DtoValidationFailed` and returns
  `dtox.ValidateEnum(valids, value, "field")`, which builds the failure through the generic
  `errorx.EnumFailed[T ~string](field, valids)`. An optional enum returns `nil` when empty.
  The list of valid values comes from the type leaf (`paymenttype.PaymentCategories()`).
- **Date-times on the wire** are `YYYY-MM-DD HH:mm:ss` in the configured time zone. A request
  field is a `string` with `validate:"omitempty,datetimedto"`; the service parses it with
  `time.ParseInLocation(dtotype.DateTimeLayout, ...)`. A response field is a `string` built
  with `dtotype.FormatDateTime(value, location)`. (Account responses still send RFC 3339.)
- **Response DTO functions live in the dto file** (`ToPaymentResponseDto`,
  `ToGetAllPaymentsResponseDto`); a handler only validates, calls one service and calls them.
- **Where clauses:** one condition per `Where` call, chained; never `AND` inside one string.
  A column is qualified with its table (`payments.id`) only when the query has a join that
  makes the name ambiguous; a joined association is addressed by its alias (`Account.user_id`).
- **Query strings:** `dtox.ValidateQuery(req.URL.Query(), dto)` fills fields tagged
  `query:"name"` (`int`, `*int`, `string`), then runs the same `validate` tags as a body DTO.
  Defaults are the values already in the DTO passed in
  (`GetAllAccountsDto{Page: 1, Size: 20}`); an optional filter is a `*int`.
- **Pagination:** `Repository.Paginate(ctx, query, page, size)` returns
  `database.Paginated[Model]{Rows, Count}`, ordered by `<table>.id`. The handler maps it to
  `dtotype.PaginatedResponseDto[T]` (`{ rows, paginationData: { total } }`).
- **A query with joins must qualify its columns** (`accounts.user_id`), because `banks` and
  `units` also have `user_id`.
- **`Repository.Delete(ctx, query)`** returns the number of deleted rows and refuses a nil query.
- **Error constructors:** `errorx.NotFoundError(ctx)` (message `<ctx> not found`),
  `errorx.ForbiddenError("user-not-related")`, `errorx.ConflictError("account-exist")`,
  `errorx.UnprocessableError("insufficient-balance")`. `NotFoundMessageError` is to be deleted.
- **A logic result type lives in the `<domain>type` leaf** (`paymenttype.SelectedAccount`), built
  from plain fields so the leaf imports no project package. (`account.AccountStatisticItem` is
  still in `account.logic.go`; see the todo.)
- **Logic knows nothing about infrastructure:** no `net/http`, no DTO or validation packages.
  Every method on a module ends with `Handler`, `Service` or `Logic`; there are no unsuffixed
  helper methods.

### Repository Pattern (target)

Each entity declares one generic repository in `internal/models` (`<entity>.repository.go`):
`database.NewRepository[Model, UpdateModel](table)`.
It holds only the table name — nothing runtime-dependent is captured at package
initialization (a package-level `var` runs before `main`, so a stored database handle would be nil).

- `Query(tx)` returns GORM's chainable builder bound to the table; services add `Where`,
  `Or`, `Order`, `Joins`, `Preload`, `Limit` directly on it.
- Terminal methods own error translation: `FindAll(ctx, query)`, `FindOne(ctx, query)`,
  `Create(ctx, tx, entity)`, `Update(ctx, query, changes)` (updates the non-nil fields from
  `ParseForUpdate`), `Delete(ctx, query)`, `Count(ctx, query)`.
- Exists today: `Query`, `FindOne`, `FindOneById`, `FindAll`, `Create`, `Update`, `UpdateById`,
  `DeleteById`, `Delete(ctx, query)`, `Paginate` and `database.WithTransaction(ctx, fn)`.
  `Count` is still a target.
- `tx *gorm.DB` is passed explicitly; `nil` means the shared pool. Methods that receive a
  query do not also take a `tx` — the transaction is bound when `Query(tx)` is called.
- A missing row is `ErrNotFound` (through `CreateGromError`); services map it to a 404.
- **Rule:** never do a `Find` + manual existence check. Use `FindOne` and branch on `ErrNotFound`.
- `UpdateModel` must implement `ParseForUpdate() map[string]any` (enforced by a type
  constraint). Column names in that map are hardcoded in code, never taken from request keys.
- Multi-step writes use a transaction helper (`database.WithTransaction`); never a bare `Begin()`.

### Response Format (target)

This is the frozen contract from the NestJS backend. The Go middleware does not produce it yet
(see Known Gaps). All responses go through the response middleware:

```json
{ "success": true, "message": "OPERATION_DONE", "data": { } }
```

Paginated responses return `{ rows, count }` from the service and are serialized as:

```json
{ "success": true, "message": "OPERATION_DONE", "data": { "rows": [], "paginationData": { "total": 100 } } }
```

Failures use the same envelope with `success: false`, the HTTP status from `HandledError`, and
a short error-message string. 5xx details are logged, never sent to the client.

### Authentication

- `POST /auth/signin` — returns `{ token }` (no signup endpoint yet). It lives in the `auth`
  domain and is registered with `needAuth = false`.
- The token is a JWT signed with HS256. Its claims are `authtype.UserPayload` (`ID`, `Name`,
  plus the registered claims). There is no expiry, matching the NestJS backend.
- `auth.Module` owns the token functions: `CreateUserTokenLogic`, `VerifyUserTokenLogic`,
  `GetBearerTokenLogic`. The middlewares receive the last two through `middlewares.AuthInjects`.
- A protected route is registered with `needAuth = true`. `withAuthenticate` reads
  `Authorization: Bearer <token>`, verifies it, loads the user by ID from `models.UserRepository`
  on every request, and passes it to the handler as its second parameter
  (`user models.User`). A handler that does not use
  the user names the parameter `_` (`_ models.User`): on a public route the value is an empty
  `models.User{}`, and `_` makes reading it a compile error. Handlers never read the user from a
  global or from the context. Any
  failure is a 401 `invalid token`.

### Coding Rules (strictly enforced)

1. **Errors are values.** Return `error`, wrap with `fmt.Errorf("...: %w", err)`, match with
   `errors.Is` / `errors.As` (never `==` on a possibly wrapped error). No panics for expected
   failures; `recover` lives only in the safe-call middleware. A panic in a goroutine you start
   is not caught by it — recover inside the goroutine.
2. **`context.Context` is the first parameter** of everything that does I/O. Handlers pass
   `req.Context()` down; nothing uses `context.Background()` inside a request path.
3. **No `any` / `interface{}`** except at true boundaries (JSON decoding, `ParseForUpdate`).
   Prefer generics and concrete types.
4. **Always braces, no clever one-liners.** `cmp.Or`, `min`/`max`, and `if v, ok := ...; ok`
   are fine. No generic `If[T]` ternary helper (it evaluates both branches).
5. **Optional filters** are built with `if` blocks adding to the query chain, never by
   concatenating SQL.
6. **Logic in `.logic.go` files.** Business calculation and data transformation are `...Logic`
   methods on the domain `Module`: data in, data out, no database, no HTTP, no logging. They do
   not use the receiver for state, so they are tested as pure functions. **A logic function
   never returns `errorx.HandledError`**; when it can fail it returns a plain `error`, and the
   service that called it decides which HTTP error that becomes.
7. **Services only orchestrate**: `...Service` methods call repositories and logic, and return
   results. **A service never returns a response DTO**: it returns domain data (entities from
   `models`, primitives such as a token string, or a plain result struct). When it can fail, its
   error return is `*errorx.HandledError`; a service that cannot fail returns only its data
   (see Layer Contracts). **A service returns full entities**; it
   does not trim columns for one endpoint.
8. **`PUT` for full updates** (all fields required), **`PATCH`** for partial (pointer-field DTO;
   `nil` means "not provided").
9. **SQL safety.** Values go through `?` placeholders. Any `ORDER BY` fragment must come from a
   whitelist, never from a request value. Group an OR with one parenthesized `Where`, because
   `Where(A).Where(B).Or(C)` means `A AND B OR C`.
10. **Logging goes through `logx`** with an UPPER_SNAKE event name; `fmt.Print*`, `log.*` and
    direct `slog.*` calls are blocked by `forbidigo`.
11. **Formatting** is `golangci-lint fmt` (gofumpt + goimports with the module path as the local
    prefix). The editor and the linter must agree.
12. **File names in code blocks** — every filename in a chat answer goes in a code block.
13. **Entities and repositories live in `internal/models`**, never in a domain package, and
    `models` imports no domain. A new import must keep `go list -deps ./...` free of cycles (see
    Import Direction).
14. **A domain never imports another domain.** It declares one `<Provider>Injects` interface per module it
    needs and receives the module from `bootstrap`. A type named in an injected interface lives in
    `models` or a `<domain>type` leaf (see Modules and Injection).

### Layer Call Direction

Calls go one way, from the outside in:

```
route  ->  handler  ->  service  ->  logic
                                 ->  repository (models)
```

- **A lower layer never calls an upper layer.** Logic never calls a service, a handler or a
  repository. A service never calls a handler. A repository calls nothing above it. Nothing
  calls a route.
- **A handler calls exactly one service.** It parses and validates the request, makes one
  `...Service` call, and builds the response from the result. When an endpoint needs data from
  two services, that composition is a new service (which calls the other two), never two calls
  in the handler. A handler never calls logic or a repository directly.
- **A service may call** repositories, logic, and other services — its own module's, or another
  module's through injection (see Modules and Injection).
- **Logic may call** other logic only. It stays pure: data in, data out.
- **Middlewares are outside these layers.** They wrap handlers, and may call logic through an
  injected interface (`authInjects.VerifyUserTokenLogic`) and read a repository
  (`models.UserRepository`).

This keeps every business decision in services and logic, where it is testable without HTTP, and
makes a handler readable in one glance: validate, one call, shape the response.

### Layer Contracts

What each layer may return. The error type changes exactly once, in the service.

| Layer   | Returns                              | Error type             |
| ------- | ------------------------------------ | ---------------------- |
| logic   | data                                 | `error` (plain)        |
| service | domain data, never a response DTO    | `*errorx.HandledError`, or none if it cannot fail |
| handler | the response (DTO or entities)       | `*errorx.HandledError` |

- **Logic returns `error`.** Logic knows nothing about HTTP, so it cannot choose a status code.
  `CreateUserTokenLogic(name, id) (string, error)`.
- **The service converts.** It wraps a failure with the `errorx` constructor that carries the
  right status: `errorx.DatabaseError(e)`, `errorx.AuthError(err)`, `errorx.InternalError(err)`,
  `errorx.NotFoundError(ctx)`.
- **`*errorx.HandledError`, and `nil` means success.** Every `errorx` constructor returns a
  pointer. A service returns `value, nil` on success, and callers test `if err != nil`. Never
  return or compare against an empty `errorx.HandledError{}`.
- **A service that cannot fail returns no error.** `GetPaymentCategoriesService()` only returns
  a hardcoded map, so its signature is `map[string]paymenttype.PaymentCategory` with no error.
  The handler still returns `(response, *errorx.HandledError)` because the middleware requires
  that shape, and passes `nil`. Add the error return the day the service gains a step that can
  fail (a database call, a call to another service).
- **The handler builds the response.** It parses and validates the request, calls the service,
  and shapes what the client receives. Response DTO types (`SigninResponseDto`) are named only
  in handlers:

  ```go
  func (module *Module) SigninService(ctx context.Context, dto SigninDto) (string, *errorx.HandledError)

  func (module *Module) SigninHandler(req *http.Request, _ models.User) (SigninResponseDto, *errorx.HandledError) {
  	token, signinErr := module.SigninService(req.Context(), data)
  	if signinErr != nil {
  		return SigninResponseDto{}, signinErr
  	}

  	return SigninResponseDto{Token: token}, nil
  }
  ```

  A handler may return entities directly (`[]models.Unit`) when the response is the entity
  list unchanged. A request DTO (`SigninDto`) may be passed into a service; the rule is about
  response DTOs.
- **Services return full data; the response DTO decides what leaves the server.** A service may
  be reused by other handlers and other services, so it loads and returns complete entities and
  does not narrow its query to what one response needs. Hiding or dropping fields (`password`,
  `relatedCode`, timestamps) is done only by the handler, when it maps the result to the response
  DTO. `FindRelatedUsersService` returns `[]models.User` with every column, and
  `FindRelatedUsersHandler` maps them to `RelatedUserResponseDto` (`id`, `name`). Because of
  this, a handler never returns an entity that has a sensitive field without mapping it first.
- **Why a pointer and not the `error` interface.** `*errorx.HandledError` does not implement
  `error`, on purpose: a nil `*HandledError` stored in an `error` interface is not `== nil`, a
  classic Go trap. Keeping the concrete pointer type end to end avoids it, and the middleware
  reads `ErrorStatus` without a type assertion.
- **The middleware chain uses the same pointer.** `withAuthenticate`, `withSafeCall` and
  `withHandleError` all carry `*errorx.HandledError`. `withHandleError` treats `nil` as success;
  a non-nil error with no status is answered as 500.

### Conventions Already Decided

- Logic, services, handlers and routes are **methods on the domain `Module`**, so a module can
  be injected into another package. Shared infrastructure helpers (`dtox`, `errorx`, `logx`,
  `database`) stay standalone functions; the generic repository struct holds just a table name.
- Repositories are package-level variables in `models` and are used directly, not injected.
  They sit in a leaf package, so they cause no cycle. The cost is that a service cannot be
  unit-tested with a fake repository; database behaviour is covered by the E2E layer.
- **Values by default** for DTOs, entities and results; **pointers** for handles
  (`*gorm.DB`), out-parameters, uncopyable types, and "absent" fields (PATCH, nullable columns).
- **One receiver kind per type.** A value receiver is required where a value is type-asserted
  to an interface (for example `EnumValidation` on a DTO).
- **Optional argument:** variadic if one, an options struct if more, a pointer only when `nil`
  is conventional.
- Timestamps are `DATETIME` in `Asia/Tehran`: the driver `Loc`, the MySQL session time zone
  and API formatting (`2006-01-02 15:04:05`) all use that zone.
- **Validation helpers return the handled error themselves.**
  `dtox.ValidateDto(body, dto, parser)` returns `(data, *errorx.HandledError)` and
  `dtox.PathParser(path)` returns `(int, *errorx.HandledError)`; `nil` means valid. A handler
  only passes the error on:

  ```go
  data, err := dtox.ValidateDto(req.Body, dto, dtox.BodyParser)
  if err != nil {
  	return SigninResponseDto{}, err
  }
  ```

  Handlers never build a validation or server error for these helpers.
- **`errorx.ValidationError(failures, serverErr)` decides the status.** A non-nil `serverErr`
  (a failure of the validator itself, not of the input) becomes a 500 through
  `errorx.InternalError`; otherwise the failures become a 400.
- **`DtoValidationFailed` lives in the leaf `internal/httpx/dto/dtotype`**, because `dtox`
  imports `errorx` (to return the error) and `errorx` names the type (in `HandledError.DtoErrors`).
  With the type in either of the two packages they would import each other.
- The validator is created once at package level.

### Key Business Logic

#### Banks and Units — Hybrid Model

Both follow the same pattern:

- **General** (`userID = nil`) — seeded in the DB, available to all users, not editable via API.
- **User-defined** (`userID = <id>`) — created by the user, editable, deletable (if unused).
- `GET /bank` and `GET /unit` return both merged for the requesting user (or, with
  `?userId=<id>`, merged for a related user's own book — see `ResolveTargetUserID`).

#### Accounts and Shared Ownership

- Each account belongs to a `userId` (the managing user) and has an `ownedBy` (the owner of
  that share).
- A single bank+unit combination can have multiple accounts with different `ownedBy` values —
  this is how shared ownership is modelled.
- `priority` determines which account/share is drawn from first during a payment.

#### Cross-Book Lookups (`user.ResolveTargetUserID`)

Implemented as `user.ResolveTargetUserIdService`; today only `GET /account` uses it (the
account module receives the user module as `account.UserInjects`).

`GET /account`, `GET /bank` and `GET /unit` accept an optional `?userId=<id>` filter that
looks up that data in a *related* user's own book. Each service resolves it through
`ResolveTargetUserID(ctx, requestedUserID, user)`:

- No `userId`, or `userId == user.ID` → returns `user.ID`, no DB lookup.
- Any other `userId` → looked up in `user_relations` (`{ userId: user.ID, relatedTo: userId }`);
  if no such relation exists, the call fails with `forbidden: user-not-related`. This stops the
  filter from leaking an arbitrary user's data.

It exists for Exchange's destination side (`toUser`): a client must be able to resolve a
destination account balance, and the bank/unit it uses, in a different related user's book
before submitting.

#### Payment Allocation Logic (`payment.logic.go`)

When a payment is created:

1. All accounts matching `{ userId, bankId, unitId }` are fetched, sorted by `priority`.
2. `SortAccounts` moves the target owner's account to the front.
3. `SelectAccountsForPayment` deducts from accounts in order until the price is covered.
4. If an account belonging to a different owner is used, an `AccountDebt` record is created:
   - `fromUserId` = the account owner whose balance was used
   - `toUserId` = the payment's target owner (who spent the money)

The whole allocation (balances, payment rows, debts) runs in **one transaction**.

`SelectAccountsForPayment` returns *every* account it considered, including ones it did not
draw from (`minus: 0`), and `CreatePayment` creates a `Payment` row for each. So the response
contains a row for the debited account and a zero-amount row for an untouched account.

#### Update Payment

- Reverses the original amount back to the account (`RestoreBalance`).
- Checks the new amount fits (`HasSufficientBalance`).
- Applies the new amount (`DeductBalance`).
- Updates the existing `AccountDebt` amount if one exists.
- `bankId`, `unitId`, `ownerId` are not updatable (would require full re-allocation).

#### Update Income

- Reverses the original amount from the account (`CalculateUpdatedBalance`) and re-applies the
  new amount in the same call. No debt logic involved.

#### Exchange

Transfers `fromAmount` out of the caller's own account and `toAmount` into a destination
account, creating a `Payment` (category `EXCHANGE`) on the source side and an `Income`
(category `EXCHANGE`) on the destination side.

- The source account is always looked up with `userId: user.ID` — you can only exchange money
  out of an account **you** manage.
- `uncompletePaymentId` (optional) is set on the created source-side `Payment`, which makes
  a pending import converted through Exchange stop appearing in `GET /uncomplete-payments`.
- The destination account is looked up with `userId: toUser`, not `user.ID`, so the destination
  can live in a different related user's book, as long as `ownedBy: toOwner` still matches.
- `toUser` is not persisted on `exchanges`; it is recoverable later through
  `income.account.userId`.

#### UncompletePayments

Raw bank data (SMS text or xlsx file) is parsed into `UncompletePayment` records. The user
reviews them and converts them into real `Payment` or `Income` records. Parser dispatch is a
`switch` on the bank's symbol (`BankProvider`) inside the service — currently `RESALAT` and
`PASARGAD` for text and xlsx, `MELY` for xlsx upload.

xlsx upload is two calls: `POST /file/upload/bank-payment` (multipart, field `file`) saves the
file under `./uploads/bank-upload/` and returns its generated filename; that filename is then
passed as `uploadedFile` to `POST /uncomplete-payments/upload/bank-export` (with `bankId`),
which reads the file back off disk and parses it. There is no combined upload+parse endpoint.

`GET /uncomplete-payments` includes each row's `account` (with nested `bank`/`unit`/`owner`).
Converting a pending row is not a dedicated endpoint: a client calls the ordinary
`POST /payment` or `POST /income` (chosen by the row's `type`) with `uncompletePaymentId`
set. The list query already excludes any row with a linked payment/income, so a converted row
simply stops appearing — there is no separate "mark resolved" step.

**Amounts are stored and transmitted raw.** `GetPrice` only floors its input, no scaling. An old
convention trimmed Rial amounts (÷10000) at storage time; that was removed, and display trimming,
if any, is a client concern. The one-off backfill commands from the NestJS version
(`fill-amount-scale*`) are not part of this rewrite.

- **RESALAT** text: 4-line SMS (`account\namount±\nMM/DD_HH:mm\nمانده: remain`), the Jalali
  month/day assumed to be in the current Jalali year. xlsx: positional columns (the export
  has no header names); the sign of one column distinguishes payment from income.
- **PASARGAD** text: the same 4-line SMS shape, same parsing logic. xlsx: the Wepod "account
  bill" export with named JSON columns — `issuanceDate` (ISO with offset, converted to
  `Asia/Tehran` before formatting), `amount`, `debtor` (`true` = income, `false` = payment),
  `afterTxAmount` (→ `remain`), `description` (source CARD/ONLINE guessed by keyword, else UNKNOWN).
- **MELY** xlsx: the "account turnover" export — 3 metadata rows plus a Persian header row
  first; transaction rows are recognised by a numeric first column. Jalali date+time → `paidAt`;
  the type column (`برداشت`/`واریز`) picks payment/income; comma-separated rial strings →
  `amount`/`remain` (floored); source keywords matched after normalising Arabic `ي`/`ك` to
  Persian `ی`/`ک`.

#### Recent Activity (Transactions)

`GET /transaction/recent-activity` merges payments and incomes from all of the user's accounts,
sorted by `paidAt` descending. Since two tables are merged, pagination is manual: fetch
`page * size` from each source, merge and sort, then slice the requested page. An optional
`type` (`PAYMENT` | `INCOME`) restricts the feed to one source — the other repository is
skipped entirely (no query, count `0`). Optional `bankId` / `unitId` / `ownedBy` narrow the
underlying account lookup; `bankId`+`unitId`+`ownedBy` together identify exactly one account.

#### Account Statistic (Unit Cards)

Two independent endpoints, kept separate so a caller that only needs balances doesn't pay for
the weekly Payment/Income queries:

- `GET /account/static/group-by-unit` — accounts grouped by unit (`unitId, unit, total,
  accountCount`), sorted by `total` descending. There is no server-side "top N units"; a caller
  takes the first N of this sorted array.
- `GET /account/static/weekly-payment-income` — `unitId, weeklyIncome, weeklyPayment`, summing
  that unit's income/payment rows with `paidAt` in the last 7 days. Every unit the user has an
  account in is present even with zero activity, so a caller can merge by `unitId`.

Both accept the same optional `unitId` filter.

#### Debts (read-only — there is no create-debt endpoint)

`AccountDebt` rows are only created as a side effect of payment allocation. The Debt package
only lists and summarizes them. Both endpoints scope to debts the requesting user is part of
(`fromUserId = user OR toUserId = user`) and narrow by the underlying payment's account with the
same `bankId` / `unitId` condition.

- `GET /debt` — paginated, ungrouped, ordered `createdAt` descending. Filters: `fromUserId`,
  `toUserId` (each ANDed on top of the self-involvement scope), `bankId`, `unitId`.
- `GET /debt/summary` — grouped and netted. The service fetches *all* matching rows (grouping
  needs the full set) and hands them to `debt.logic.go`:
  - `GroupDebts(rows, groupBy)` — sums `amount` per `(bank?, unit, fromUserId, toUserId)`;
    `groupBy: "bank"` keys on bank+unit, `"unit"` collapses across banks. Default `"bank"`.
  - `NetDebtGroups(groups)` — for each `(bank?, unit)` and unordered user pair, nets the forward
    amount against its reverse and emits **one** row in whichever direction the net lands; a
    pair that nets to exactly `0` is dropped.
  - `BuildDebtSummary` combines both and returns `totals: { owedToYou, youOwe }` from the
    current user's perspective, plus the netted rows sorted by `amount` descending.

### API Reference

| Method | Route                                     | Description                                                                              |
| ------ | ----------------------------------------- | ---------------------------------------------------------------------------------------- |
| POST   | `/auth/signin`                            | Sign in, returns token                                                                   |
| GET    | `/user/related-user`                      | Get related users                                                                        |
| GET    | `/bank`                                   | List banks (general + own, or a related user's book via `userId`)                        |
| GET    | `/bank/{id}`                              | Get one bank                                                                             |
| POST   | `/bank`                                   | Create user bank                                                                         |
| PUT    | `/bank/{id}`                              | Update own bank                                                                          |
| DELETE | `/bank/{id}`                              | Delete own bank (if unused)                                                              |
| GET    | `/unit`                                   | List units (general + own, or a related user's book via `userId`)                        |
| GET    | `/unit/{id}`                              | Get one unit                                                                             |
| POST   | `/unit`                                   | Create user unit                                                                         |
| PUT    | `/unit/{id}`                              | Update own unit                                                                          |
| DELETE | `/unit/{id}`                              | Delete own unit (if unused)                                                              |
| GET    | `/account`                                | List accounts (filters: ownedBy, bankId, unitId, userId — see Cross-Book Lookups)       |
| GET    | `/account/static/group-by-unit`           | Balance totals grouped by unit, sorted by balance descending                             |
| GET    | `/account/static/weekly-payment-income`   | Weekly income/payment totals grouped by unit (last 7 days)                               |
| GET    | `/account/{id}`                           | Get one account with owner/bank/unit info                                                |
| POST   | `/account`                                | Create account                                                                           |
| GET    | `/payment/categories`                     | Payment categories as a map of `{ key, value }` (hardcoded)                              |
| GET    | `/payment`                                | List payments (filters: bankId, unitId, ownedBy, category)                               |
| POST   | `/payment`                                | Create payment (runs allocation logic)                                                   |
| PUT    | `/payment/{id}`                           | Update payment (reverses + re-applies)                                                   |
| GET    | `/income/categories`                      | Income categories as a map of `{ key, value }` (hardcoded)                               |
| GET    | `/income`                                 | List incomes (filters: bankId, unitId, ownedBy, category)                                |
| GET    | `/income/{id}`                            | Get one income                                                                           |
| POST   | `/income`                                 | Create income                                                                            |
| PUT    | `/income/{id}`                            | Update income (reverses + re-applies)                                                    |
| POST   | `/exchange`                               | Transfer between accounts (destination may be a different related user's book via `toUser`) |
| GET    | `/debt`                                   | List debts, paginated (filters: fromUserId, toUserId, bankId, unitId)                    |
| GET    | `/debt/summary`                           | Grouped + netted debt totals (filters: groupBy=`bank`\|`unit`, bankId, unitId)           |
| GET    | `/transaction/recent-activity`            | Merged payment+income feed (filters: `type`, `bankId`, `unitId`, `ownedBy`)              |
| GET    | `/uncomplete-payments`                    | List pending imports (filters: bankId), includes account/bank/unit                       |
| POST   | `/uncomplete-payments/text`               | Parse SMS text into a pending import                                                     |
| POST   | `/uncomplete-payments/upload/bank-export` | Parse an already-uploaded xlsx file (`uploadedFile`) into pending imports                |
| POST   | `/file/upload/bank-payment`               | Upload the raw xlsx file (multipart, field `file`), returns the saved filename           |
| DELETE | `/uncomplete-payments/{id}`               | Delete a pending import                                                                  |

---

## Testing

Two layers: unit tests (pure logic, no database) and E2E tests (the real handler chain over
in-process HTTP against the real STAGE database).

### Unit tests

- `*_test.go` files sit beside the code under test, in table-driven form with `t.Run` subtests.
- `.logic.go` files and the parsers are pure functions, so they are tested directly with no
  mocks. Parser fixtures (SMS strings, sample xlsx files) live in a `testdata/` directory.
- GORM and the repository are never mocked; behaviour that needs a database is covered by the
  E2E layer.

```bash
go test ./...                                          # all unit tests (no database)
go test ./internal/payment -run TestSelectAccountsForPayment -v
go test -race ./...                                    # with the race detector
go test -cover ./...                                   # with coverage
```

### E2E tests (target)

Files live in `test/`, are named `*_e2e_test.go`, and start with the build constraint
`//go:build e2e`, so a plain `go test ./...` never compiles them. Run:

```bash
APP_ENV=stage go test -tags=e2e -p 1 ./test/...
```

`-p 1` runs test packages one at a time, and E2E tests never call `t.Parallel()`: every spec signs
in as the same fixture "owner" STAGE user and mutates the same account/payment/income rows, so
concurrent specs would race each other. The E2E bootstrap refuses to run unless `APP_ENV=stage`.

E2E tests hit the real STAGE database and are **not** read-only. Isolation is **self-cleanup,
not rollback**: every spec removes exactly what it created, through the same API, using
`t.Cleanup`.

- **One handler factory.** `main.go` and the tests build the HTTP handler through the same
  exported constructor, so a test goes through the exact middleware chain a real request does.
  Tests call it in-process (`httptest.NewRecorder` + `handler.ServeHTTP`) — no TCP port.
- **Fixture users.** Specs authenticate through `POST /auth/signin` with real STAGE credentials
  from `E2E_TEST_USER_NAME` / `E2E_TEST_USER_PASSWORD` / `E2E_TEST_OTHER_USER_NAME` /
  `E2E_TEST_OTHER_USER_PASSWORD`. The `owner` user must already have exactly two related users
  in STAGE; the first related row is the owner themself and the second is the real other user.
- **Request helper.** `makeReq(t, handler, method, url, body, token)` wraps the recorder, sets
  `Authorization: Bearer <token>` when a token is given, and returns the parsed
  `{ success, message, data }` envelope.
- **Per-domain helpers** live in `test/helpers/<domain>.go`. Each creates through the real
  endpoints, asserts, and returns what later steps need. Everything a step needs (signed-in
  users, created accounts, config) is passed in explicitly — never read from ambient state.
- **Register cleanup the moment something is created, before asserting on it.** If an assertion
  fails first, the row would otherwise leak into STAGE permanently.
- **Cleanup order falls out of `t.Cleanup` being LIFO.** Create accounts first and payments
  later, and payments are deleted before the accounts they reference. Cleanup functions are
  independent DELETEs; one failing cleanup logs with `t.Errorf` and must not stop the others.
- **Fresh state per test.** Every test creates its own helpers and fixtures; nothing is shared
  across tests, so a test never sees another's leftovers and never needs a bank the earlier
  tests have not used.
- **Payment helper** reads balances from `POST /payment`'s own response: every account the
  allocation considered appears, with `amount: 0` for an untouched one, so no extra
  `GET /account/{id}` is needed. It covers three shapes: pulling from another owner's account
  (a debt is created), the owner paying from their own funded account (no debt), and a payment
  for a related user whose own account already covers it (no debt).
- **Exchange helper** does a fresh `GET /account/{id}` immediately before and after the mutating
  call, because `POST /exchange` creates a single row and returns no per-account balance.
- Compare against typed constants (`paymenttype.PaymentCategoryFood`), not string literals.
- Assert on absent optional fields as absent, not as an explicit zero value.

Current spec coverage: sign-in, account creation (duplicate bank+unit+owner rejected), income,
payment, exchange (plain, converting an Inbox row, an 8-digit amount, amount validation), and
uncomplete-payment parsing.

---

## Production vs STAGE

The environment is chosen by one variable, `APP_ENV` (target): `stage` or `production`. It is
**required, with no default** — startup fails if it is missing or unknown. It selects the
`STAGE_MYSQL_*` variables (database `stage_kharjdb`) or the plain `MYSQL_*` variables (database
`kharjdb`, the real one). Until the switch exists, the code reads `MYSQL_*` only.

**The trap: `.env` does not decide which database a command hits.** `godotenv.Load()` never
overrides a variable that is already in the process environment (the same as Node's dotenv). A
`APP_ENV=production` prefix in a script, Makefile target, shell alias or CI step silently beats
whatever `.env` says. The only reliable way to know the target is to read the actual command
line, prefixes included, not `.env`.

- Development, testing and verification commands always spell `APP_ENV=stage` explicitly.
- Production commands are deliberate user actions, never run by Claude.
- Unit tests (`go test ./...`) use no database at all.
- E2E (`-tags=e2e`) refuses to run unless `APP_ENV=stage`.

**Migrations** are separate from the app config. goose reads `GOOSE_DRIVER`, `GOOSE_DBSTRING`
and `GOOSE_MIGRATION_DIR` from the environment. Stage and production use **separate
scripts**; the production script forces `main` first as a safety check before touching real
data. The two scripts must be built from the same variables as the app config and kept in sync
by hand. The first migration is a **baseline** captured from the existing STAGE schema — the
existing tables are never rebuilt.

---

## Tooling

- **goose** is pinned in `go.mod` as a Go tool: `go tool goose -dir internal/database/migrations status`.
- **golangci-lint v2** (`.golangci.yml`): `default: standard` plus `lll` (120 columns) and
  `forbidigo` (no `fmt.Print*`, `log.*` or direct `slog.*`; use `logx`). Formatters `gofumpt`
  and `goimports` with the module path as the local prefix. Run `golangci-lint run ./...`
  and `golangci-lint fmt ./...`.
- **Git hooks** live in `.githooks/` and are enabled with `git config core.hooksPath .githooks`:
  - `pre-commit` — `golangci-lint run ./...`
  - `pre-push` (target) — `go test ./...`, then `APP_ENV=stage go test -tags=e2e -p 1 ./test/...`.
    A push blocks until both pass, so expect pushes to take longer than commits.
  - `commit-msg` (target) — Conventional Commits; the enforcement tool is not chosen yet.
- **One-off commands (target)** live under `cmd/<name>/main.go`, one binary per command, run with
  `go run ./cmd/<name>`. Each loads the same configuration and database setup as `main`,
  requires an explicit `APP_ENV`, and never hardcodes one. Per the Working Rules, Claude never
  runs a schema- or data-mutating command: write it, confirm it builds, and stop.
- **MySQL** runs from `docker/compose.yaml`.
- **Debugging** uses Delve (`dlv`).

---

## Running the Backend

```bash
go run .                        # development
go build -o bin/kharj .         # production build
```

Environment variables (`.env`). Variables marked (target) are not read by the code yet.

```
# APP
APP_ENV=stage                   # (target) stage | production, required
APP_PORT=8000
HAS_LOG=true
TIMEZONE=Asia/Tehran

# MYSQL — production database (target: read only when APP_ENV=production)
MYSQL_HOST=...
MYSQL_PORT=...
MYSQL_DATABASE=...
MYSQL_USERNAME=...
MYSQL_PASSWORD=...

# STAGE MYSQL (target: read when APP_ENV=stage; the database for development and testing)
STAGE_MYSQL_HOST=...
STAGE_MYSQL_PORT=...
STAGE_MYSQL_DATABASE=...
STAGE_MYSQL_USERNAME=...
STAGE_MYSQL_PASSWORD=...

# GOOSE
GOOSE_DRIVER=mysql
GOOSE_DBSTRING=...
GOOSE_MIGRATION_DIR=internal/database/migrations

# SECRET — required; startup fails with MAIN_CONFIG_ERROR when it is unset.
# Target name: JWT_SECRET_KEY (the NestJS name).
JWT_SECRET=...

# E2E TEST (target) — must be a real STAGE user (plaintext password), and the owner must
# already have exactly two related users set up in STAGE
E2E_TEST_USER_NAME=...
E2E_TEST_USER_PASSWORD=...
E2E_TEST_OTHER_USER_NAME=...
E2E_TEST_OTHER_USER_PASSWORD=...
```

---

## Shared Conventions

- Amount columns (`amount`, `remain`, `ballance`, `fromAmount`, `toAmount`) are `DECIMAL(20,8)`,
  not `FLOAT` (a 32-bit float silently rounds anything past about 7 digits, for example
  `51043170` → `51043200`). In Go they are `decimal.Decimal`, never `float64`. To keep the
  existing API contract they are serialized as unquoted JSON numbers, and every amount input is
  validated to at most 15 significant digits and 8 decimals, else `amount-precision-exceeded`.
  Don't add a plain number field for an amount.
- Amounts in the DB are stored as raw numbers (no currency formatting) and transmitted raw.
- Dates are `DATETIME` in `Asia/Tehran`, formatted as `YYYY-MM-DD HH:mm:ss` on the wire.
- Persian (Jalali) calendar input is supported through time helpers (target; they need their own
  leaf package, not `internal/common` — see Configuration).
- `ballance` (note the spelling) is the field name used throughout — do not correct it.
- Error messages are hyphenated strings, for example `unit-not-found`, `insufficient-balance`.
- Payment/income categories are served by `GET /payment/categories` and `GET /income/categories`
  from a hardcoded list. For payments: the typed constants live in
  `internal/payment/paymenttype` (`PaymentCategoryEnum`, named `PaymentCategory<Name>`, for
  example `PaymentCategoryGymFood = "GYM_FOOD"`), and `GetPaymentCategoryOptionsLogic` in
  `payment.logic.go` returns them as a `map[string]paymenttype.PaymentCategory` keyed by a
  camelCase name (`"gymFood": { key: "GYM_FOOD", value: "gym food" }`), which encodes to the same
  JSON object the NestJS backend returns. Go encodes map keys in alphabetical order, so the key
  order differs from NestJS; clients must not depend on it. Adding a category means adding the
  typed constant *and* the map entry.
  Income follows the same pattern (target).
