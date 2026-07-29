# Calculator

A full stack calculator. The arithmetic runs in a Go service; the React frontend
is a keypad that talks to it over a JSON REST API. Written as a take-home
assignment for Sezzle.

Add, subtract, multiply, divide and square root. Adding another operation is a
single entry in one file — see [Adding an operation](#adding-an-operation).

- **Backend:** Go 1.26, standard library only, **no third party dependencies**
- **Frontend:** React 19, TypeScript, Vite
- **Tests:** 134 backend tests, 68 frontend tests
- **Coverage:** backend 90.9% (business logic 98.4–100%), frontend 96.9%

---

## Contents

- [Quick start](#quick-start)
- [Project layout](#project-layout)
- [API reference](#api-reference)
- [Configuration](#configuration)
- [Tests and coverage](#tests-and-coverage)
- [Design decisions](#design-decisions)
- [Assumptions](#assumptions)
- [Adding an operation](#adding-an-operation)
- [Known limitations](#known-limitations)

---

## Quick start

### With Docker (one command)

```bash
docker compose up --build
```

Open **http://localhost:5173**.

Both images run their test suites during the build, so a failing test stops the
build rather than producing a broken image.

If port 8080 or 5173 is already taken on your machine:

```bash
BACKEND_PORT=8081 FRONTEND_PORT=5174 docker compose up --build
```

Stop it with `docker compose down`.

### Without Docker

Two terminals. **Requirements:** Go 1.26+ and Node 20+.

**Terminal 1 — backend:**

```bash
cd backend
ALLOWED_ORIGINS=http://localhost:5173 go run ./cmd/server
# calculator API version dev listening on :8080
```

**Terminal 2 — frontend:**

```bash
cd frontend
npm install
npm run dev
# ➜ Local: http://localhost:5173/
```

Open **http://localhost:5173**. The Vite dev server proxies `/api` to
`localhost:8080`, so the browser only ever talks to one origin.

### Using it

| Keys | Result |
|---|---|
| `1` `0` `÷` `4` `=` | `2.5` |
| `9` `√` | `3` — one operand, no `=` needed |
| `5` `÷` `0` `=` | "Cannot divide by zero." |
| `2` `+` `3` `+` | `5`, then continues into the next addition |

The keyboard works too: digits, `+` `-` `*` `/`, `Enter` to calculate,
`Backspace` to delete, `Esc` to clear.

---

## Project layout

```
.
├── backend/
│   ├── cmd/server/            # main: composition, graceful shutdown
│   └── internal/
│       ├── calculator/        # the arithmetic. Knows nothing about HTTP
│       ├── config/            # the only package that reads the environment
│       └── httpapi/           # routing, JSON, status codes, CORS, middleware
├── frontend/
│   └── src/
│       ├── api/               # typed client, error code translation
│       ├── calculator/        # pure reducer: all the behaviour, no side effects
│       ├── components/        # Display, Keypad, KeyButton
│       ├── hooks/             # connects the reducer to the API
│       └── config.ts          # the only file that reads import.meta.env
├── docker-compose.yml
├── PROMPTS.md                 # the AI prompts used, as the assignment asked
└── README.md
```

**Both sides are split the same way.** The behaviour lives in a layer with no
I/O — `internal/calculator` in Go, `src/calculator/machine.ts` in TypeScript —
and a thin outer layer performs the side effects. That is what makes the
interesting parts testable without a server or a browser: the reducer is tested
as a plain function, the arithmetic as plain function calls.

---

## API reference

Base URL: `http://localhost:8080/api/v1`

### `POST /api/v1/calculate`

```bash
curl -X POST http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","operands":[10,4]}'
```

```json
{ "operation": "divide", "operands": [10, 4], "result": 2.5 }
```

Operands are a **list**, not fields named `a` and `b`, so the same request shape
works for one operand operations:

```bash
curl -X POST http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"root","operands":[9]}'
```

```json
{ "operation": "root", "operands": [9], "result": 3 }
```

Operation names are case insensitive and surrounding spaces are ignored, so
`" ADD "` is accepted as `add`.

### `GET /api/v1/operations`

```bash
curl http://localhost:8080/api/v1/operations
```

```json
{
  "operations": [
    { "operation": "add", "symbol": "+", "arity": 2, "summary": "Adds the second operand to the first." },
    { "operation": "subtract", "symbol": "−", "arity": 2, "summary": "Subtracts the second operand from the first." },
    { "operation": "multiply", "symbol": "×", "arity": 2, "summary": "Multiplies the two operands." },
    { "operation": "divide", "symbol": "÷", "arity": 2, "summary": "Divides the first operand by the second." },
    { "operation": "root", "symbol": "√", "arity": 1, "summary": "Returns the square root of the operand." }
  ]
}
```

The frontend builds its keypad from this. It has no hardcoded list of
operations, so it can never offer a button the backend does not implement.

### `GET /healthz`

```bash
curl http://localhost:8080/healthz
```

```json
{ "status": "ok", "version": "dev" }
```

Used by the Docker healthcheck, which is what `depends_on: service_healthy`
waits on.

### Errors

Every failure has the same shape. The `code` is the contract; the `message` is
for people to read and may change.

```json
{
  "error": {
    "code": "division_by_zero",
    "message": "division by zero is undefined"
  }
}
```

Some errors carry `details` with what a client needs to recover:

```bash
curl -X POST http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"root","operands":[9,4]}'
```

```json
{
  "error": {
    "code": "invalid_arity",
    "message": "operation \"root\" expects 1 operand(s), got 2",
    "details": { "operation": "root", "expected": 1, "received": 2 }
  }
}
```

```bash
curl -X POST http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"modulo","operands":[5,2]}'
```

```json
{
  "error": {
    "code": "unknown_operation",
    "message": "unknown operation",
    "details": { "supported": ["add", "subtract", "multiply", "divide", "root"] }
  }
}
```

| Status | Code | When |
|---|---|---|
| 400 | `invalid_request` | Malformed JSON, empty body, unknown field, wrong type, more than one JSON object |
| 400 | `unknown_operation` | The operation is not registered |
| 400 | `invalid_arity` | Wrong number of operands for that operation |
| 400 | `invalid_operand` | An operand is not a finite number |
| 404 | `not_found` | No such route |
| 405 | `method_not_allowed` | Right path, wrong method. Includes an `Allow` header |
| 413 | `invalid_request` | Body over `MAX_REQUEST_BYTES` |
| 415 | `invalid_request` | `Content-Type` is not `application/json` |
| 422 | `division_by_zero` | The divisor is zero |
| 422 | `negative_square_root` | Square root of a negative number |
| 422 | `result_out_of_range` | The result overflows a float64, e.g. `1e308 × 10` |
| 422 | `undefined_result` | No real answer, e.g. `(-8) ^ 0.5` |
| 500 | `internal_error` | A bug. The real reason goes to the log, never to the client |

**Why 400 and 422 are different.** 400 means "I could not understand the
request". 422 means "I understood it, but the maths has no answer". `1/0` is a
perfectly well formed request; the problem is arithmetic, not syntax.

### Edge cases, as curl

```bash
# division by zero                       -> 422 division_by_zero
-d '{"operation":"divide","operands":[5,0]}'

# square root of a negative number       -> 422 negative_square_root
-d '{"operation":"root","operands":[-9]}'

# overflow                               -> 422 result_out_of_range
-d '{"operation":"multiply","operands":[1e308,10]}'

# missing operand                        -> 400 invalid_arity
-d '{"operation":"add","operands":[1]}'

# typo in a field name                   -> 400 invalid_request, "unknown field \"operand\""
-d '{"operation":"add","operand":[1,2]}'

# operand is a string                    -> 400 invalid_request
-d '{"operation":"add","operands":["five",2]}'

# unfinished JSON                        -> 400 invalid_request
-d '{"operation":"add",'

# wrong method                           -> 405, Allow: POST
curl -X GET http://localhost:8080/api/v1/calculate
```

---

## Configuration

Every tunable value is read in one place per side. Nothing else reads the
environment or hardcodes a limit. A value that cannot be used produces a
**warning** and falls back to its default rather than stopping the service:

```
configuration warning: PORT: 99999 is outside 1-65535, using 8080
configuration warning: READ_TIMEOUT: "30" is not a duration such as 10s or 1m, using 10s
configuration warning: MAX_REQUEST_BYTES: 8 is outside 64-1048576 bytes, using 4096
configuration warning: ALLOWED_ORIGINS: every origin is allowed; set an explicit list of origins before deploying
calculator API version 1.0.0 listening on :8080
```

A calculator running on a default timeout is more useful than one that refuses
to boot — but it must not be silent about it.

### Backend — `backend/.env.example`

Read by `internal/config`.

| Variable | Default | Notes |
|---|---|---|
| `PORT` | `8080` | 1–65535 |
| `APP_VERSION` | `dev` | Reported by `/healthz` |
| `ALLOWED_ORIGINS` | `*` | Comma separated. `*` allows any origin and warns |
| `READ_HEADER_TIMEOUT` | `5s` | Duration, e.g. `500ms`, `10s`, `1m` |
| `READ_TIMEOUT` | `10s` | |
| `WRITE_TIMEOUT` | `10s` | |
| `IDLE_TIMEOUT` | `60s` | |
| `SHUTDOWN_TIMEOUT` | `10s` | How long running requests get after a stop signal |
| `MAX_REQUEST_BYTES` | `4096` | 64–1048576 |

### Frontend — `frontend/.env.example`

Read by `src/config.ts`. Copy to `.env.local` to change them.

| Variable | Default | Notes |
|---|---|---|
| `VITE_API_BASE_URL` | `/api/v1` | Relative by default, so the proxy handles it. Absolute URL to call elsewhere |
| `VITE_REQUEST_TIMEOUT_MS` | `10000` | 500–60000 |
| `VITE_MAX_ENTRY_DIGITS` | `16` | 1–30 |
| `VITE_DISPLAY_PRECISION` | `12` | 1–17. This is what turns `0.30000000000000004` into `0.3` |
| `VITE_API_PROXY_TARGET` | `http://localhost:8080` | Dev server only |

### Docker

| Variable | Default | Notes |
|---|---|---|
| `BACKEND_PORT` | `8080` | Host port for the API |
| `FRONTEND_PORT` | `5173` | Host port for the page |

---

## Tests and coverage

### Backend

```bash
cd backend
go test ./...                              # 134 tests
go test ./... -cover                       # per package coverage
go test ./... -coverprofile=coverage.out   # write a profile
go tool cover -func=coverage.out           # per function report
go tool cover -html=coverage.out           # open it in a browser
go vet ./... && gofmt -l .                 # vet and format check
```

```
ok  .../internal/calculator   coverage: 98.5% of statements
ok  .../internal/config       coverage: 100.0% of statements
ok  .../internal/httpapi      coverage: 98.4% of statements
ok  .../cmd/server            coverage:  0.0% of statements
total:                        (statements) 90.9%
```

### Frontend

```bash
cd frontend
npm test                  # 68 tests
npm run test:coverage     # text + HTML report in coverage/
npm run test:watch        # watch mode
npx tsc -b                # type check
```

```
File               | % Stmts | % Branch | % Funcs | % Lines
All files          |   96.95 |    95.20 |   93.87 |   96.93
 src/api           |     100 |      100 |     100 |     100
 src/calculator    |     100 |      100 |     100 |     100
 src/components    |     100 |      100 |     100 |     100
 src/config.ts     |     100 |      100 |     100 |     100
 src/hooks         |   93.33 |    60.00 |     100 |   93.33
 src/App.tsx       |   89.74 |    92.30 |   75.00 |   89.47
```

### Why it is not 100%

Deliberate, not neglected:

| Where | Why |
|---|---|
| `main()` — 0% | Binds a port and blocks on a signal. Testing it would be an integration test. Everything testable was moved into `config`, which is at 100% |
| `Default()` error branch | `Builtins()` returns constant data, so `Register` cannot fail there. The check stays because it does fire if an operation is registered by hand |
| `writeJSON` write failure | Only reachable if the client drops the connection mid-response |
| `decodeErrorMessage` last branch | Safety net for untyped `encoding/json` errors |
| `useCalculator` unmount guards | Guard against a response arriving after the component is gone |

One related note: `translateError`'s `ErrInvalidOperand` branch **cannot** be
reached over HTTP, because JSON has no way to carry `NaN`. It is unit tested
directly instead of through a request.

### What the tests cover

**Backend.** All five operations with negatives, decimals and zero; division by
zero; square root of a negative; unknown operation; wrong operand count;
non-finite operands; overflow; `-0` normalised to `0`; registry validation
(empty name, missing function, bad arity, duplicate registration); every status
code and error code; CORS for an allowed origin, a rejected origin, `*` and
preflight; 404, 405 with `Allow`; the body size limit; a panicking operation
proving a panic becomes a 500 without leaking its text; and every configuration
value with its bad-input warning.

**Frontend.** The reducer as a pure function (typing, decimals, sign, backspace,
clear, operation selection, chaining, results, failures, ignoring input while
busy); the API client against a mocked `fetch` (success, API error, non-JSON
error body, network failure, unreadable success); error code translation; and
integration tests that press real buttons and assert on what was sent to the
backend, including a division by zero showing "Cannot divide by zero."

Two tests are worth pointing out:

- `TestOperationsFollowsTheInjectedRegistry` starts the API with a registry
  containing only `divide`, and asserts `add` is rejected. This is only possible
  because the registry is injected.
- `stubCalculator` in `options_test.go` proves the HTTP handler does no
  arithmetic of its own — it forwards what it was given and translates the
  answer back.

---

## Design decisions

### Backend

**No framework.** `go.mod` has zero `require` lines. Since Go 1.22 the standard
`ServeMux` supports method-aware patterns (`"POST /api/v1/calculate"`), which is
all a two endpoint API needs. Gin or Echo would add a dependency to maintain and
review for no benefit here.

**The arithmetic knows nothing about HTTP.** `internal/calculator` has no
imports beyond `errors`, `fmt` and `math`. It reports failures as typed errors
and `internal/httpapi` translates them into status codes. The same rules could
be driven from a CLI or a queue consumer without touching them.

**An operation is data, not a case in a switch.** Everything about an operation
lives in one struct — name, symbol, arity, and the function itself — and a
`Registry` holds them. There is no `switch` over operation names anywhere in the
codebase, so adding one cannot mean editing several files and forgetting one.

**The registry is injected, not global.** `httpapi` receives a `Calculator`, and
it declares that interface itself:

```go
// Calculator is what the HTTP layer needs from the calculator package.
type Calculator interface {
	Evaluate(name calculator.Op, operands ...float64) (float64, error)
	List() []calculator.Operation
	Names() []string
}
```

Declaring the interface next to the code that consumes it is the Go convention,
and it inverts the dependency: `httpapi` depends on a description of what it
needs rather than on a concrete type. A test passes a stub; a deployment could
expose a reduced set of operations without a code change.

**Validation happens once.** `Registry.Evaluate` checks that the operation
exists, that the operand count matches its arity, and that every operand is
finite, before calling anything. Each operation implements only its own rule —
`Quotient` rejects a zero divisor, `Root` rejects a negative radicand.

**IEEE-754 sentinels never leave the domain.** Float division by zero returns
`±Inf` in Go rather than failing, and `math.Pow(-8, 0.5)` returns `NaN`. Neither
is valid JSON. `checkResult` converts them into `ErrOutOfRange` and
`ErrUndefinedResult`, so a successful response can never contain a value the
client cannot parse. `-0` is normalised to `0` so `0 × -5` does not display as
`-0`.

**Operands are a list.** `{"operands":[10,4]}` rather than `{"a":10,"b":4}`. One
request shape covers unary and binary operations, and arity is validated in one
place instead of per operation in the handler.

**Input is validated before it reaches the domain.** Content type, a 4 KB body
limit, unknown JSON fields (`DisallowUnknownFields`, so a typo like `operand` is
reported instead of silently becoming `null`), wrong types, and bodies holding
more than one JSON object. Tidying up — lowercasing and trimming the operation
name — happens here, at the boundary, so the domain can stay strict.

**Middleware, outermost first:** `recoverPanic(logRequests(allowCORS(mux)))`.
Recovery is outside everything so a panic anywhere still produces a response
instead of killing the process and every other client's connection.

**Timeouts and graceful shutdown.** Read, write and idle timeouts are set
explicitly, because the zero value means "wait forever" and one stuck client
would hold a connection indefinitely. `SIGTERM` stops accepting new connections
and lets in-flight requests finish — which is exactly the signal Docker sends.

### Frontend

**All the behaviour is in a pure reducer.** `src/calculator/machine.ts` never
calls the API. When a calculation is needed it records the request in state, and
`useCalculator` performs it. Same split as the backend, same benefit: 30-odd
tests run against a plain function with no React and no network.

**The keypad comes from the backend.** `GET /operations` drives the operation
buttons, and `arity` drives their behaviour — square root sends one operand and
calculates on the spot rather than waiting for `=`. The two sides cannot disagree
about which operations exist.

**Error codes are the contract, not messages.** The backend says
`division by zero is undefined`, which reads like a log line.
`src/api/errorMessages.ts` maps the code to "Cannot divide by zero." A message
change on the backend cannot break the frontend, and an unrecognised code falls
back to the backend text rather than hiding the reason.

**The keypad is disabled while a request is in flight.** Prevents two requests
racing and showing the wrong answer. The reducer enforces it too, since buttons
being disabled does not stop the keyboard.

**Rounding is a display decision.** The backend returns
`0.30000000000000004` for `0.1 + 0.2` on purpose — that is what the arithmetic
produced. `formatNumber` shortens it to `0.3` for the screen, using a configured
precision. The API stays honest, the display stays readable.

**Mobile first and accessible.** One column, `clamp()` for the display font,
44px minimum touch targets, a dark mode via `prefers-color-scheme`, and
`prefers-reduced-motion` respected. Buttons carry `aria-label`s because their
visible text is a symbol; the display is an `<output aria-live="polite">` so a
screen reader announces each result; errors are in a `role="alert"`.

### Docker

**Multi stage, tests inside the build.** Each Dockerfile runs its test suite
before producing the final image, so a broken image cannot be built. The
backend compiles with `CGO_ENABLED=0` for a static binary and runs as an
unprivileged user; the frontend's static files are served by nginx. 21 MB and
74 MB.

**nginx proxies `/api`, so CORS never happens.** The browser sees one origin.
`ALLOWED_ORIGINS` is still an explicit list rather than `*` — nothing is
loosened just because it is running in a container.

**Alpine rather than scratch or distroless.** A deliberate trade: alpine
provides the busybox `wget` the healthcheck needs, and the healthcheck is what
lets compose wait with `depends_on: service_healthy` instead of starting the
frontend against a backend that is not listening yet. About 8 MB for that.

**Host ports are variables.** `BACKEND_PORT` and `FRONTEND_PORT`, because 8080
is a popular port and another container may already hold it — which is exactly
what happened on the machine this was developed on.

---

## Assumptions

Things the assignment left open, decided one way and documented rather than
left implicit:

1. **No operator precedence.** `2 + 3 × 4` is `20`, not `14`. This is how a
   physical calculator behaves and what a keypad interface implies. Precedence
   without parentheses would be more surprising than useful.
2. **Two operands per request.** The API evaluates one operation at a time; it is
   not an expression parser. Chaining is the frontend's job, which is why
   `2 + 3 ×` sends `add` before continuing.
3. **`float64`, not decimal.** Results carry IEEE-754 semantics, and the tests
   pin that down explicitly. A money application would need decimals; a
   calculator matching the behaviour of every other calculator does not.
4. **Real numbers only.** `√-9` is an error rather than a complex number.
5. **The service is stateless.** No history, no sessions, nothing to store. The
   frontend keeps the current calculation in memory and that is all the state
   there is.
6. **`root` rather than `sqrt`** as the operation name, and it is unary.
7. **English UI.** The interface, error messages and code comments are in
   English.

---

## Adding an operation

The claim that this is one entry, not a refactor. To add exponentiation, add to
`Builtins()` in [backend/internal/calculator/builtin.go](backend/internal/calculator/builtin.go):

```go
{
	Name:    "power",
	Symbol:  "^",
	Arity:   2,
	Summary: "Raises the first operand to the power of the second.",
	Apply: func(operands []float64) (float64, error) {
		return math.Pow(operands[0], operands[1]), nil
	},
},
```

That is the whole change. The `^` button appears on the keypad, `/operations`
lists it, the `unknown_operation` error starts naming it as supported, and
`Arity: 2` is enough for operand count validation to work. No frontend change,
no new route, no `switch` to update.

If it needs its own rule, add a sentinel error next to `ErrDivisionByZero` and
return it from `Apply`, then one line in
[frontend/src/api/errorMessages.ts](frontend/src/api/errorMessages.ts) to give it
user-facing wording. `math.Pow` returning `NaN` or `±Inf` is already handled —
`checkResult` turns those into `undefined_result` and `result_out_of_range`.

---

## Known limitations

Honest list of what is not there:

- **No expression input.** No `(2+3)×4`; the keypad model does not need it, and
  it would mean a parser.
- **No history or memory keys.** Deliberate scope choice — the assignment asked
  for correctness and clarity over extra features.
- **`main()` has no test.** Covered above; the testable parts were extracted.
- **No rate limiting or auth.** Out of scope for the assignment, and the wrong
  thing to fake. The body size limit and the timeouts are in place as the basic
  protections that cost nothing.
- **No structured logging.** `log.Printf` with one line per request. `log/slog`
  would be the next step if these logs were going anywhere that parsed them.
- **Frontend `App.tsx` at 89%.** The uncovered lines are keyboard guards; the
  logic they guard is covered through the reducer.
