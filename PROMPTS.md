# AI Prompts Used

The assignment asked me to share the prompts I used, so this file is a running
log of them.

**Tool:** Claude Code (Opus 5), used inside VS Code.

**Language:** I worked in Turkish. Each prompt below is given in English, with
the original Turkish underneath, so nothing is lost in translation.

**How I used it:** I did not ask for the finished project in one prompt. I went
stage by stage, reviewed each piece, and pushed back when I did not like the
result — the rejected attempts are recorded here too, because they are part of
how the code ended up looking the way it does.

---

## 1. Framing the task

> They gave me an assignment like this, we need to do this job properly.
> *(followed by the full text of the assignment e-mail)*

> **TR:** "kral benden boyle bı gorev ıstemısler ne yapalım bu işi cok duzgun
> sekılde yapmalıyz"

The assistant started writing backend code straight away. I stopped it:

> Hold on. Tell me first what is being asked and how we are going to do it —
> is that what I asked for? We did not run `git init` at the start of the
> project, start from here. Throw away all the changes you made.

> **TR:** "dur lan bana nasıl yapcagımızı nelerın ıstendıgınbden bahset once
> napıyon boyle mı dedım ben sana bı proje basında git init yapmadık burayla
> baslat bir tum yaptıgın degısıklıklerden vazgec yazdıgımız kodlardan yabi"

Everything written up to that point was deleted, the repository was initialised
against my own remote, and we restarted from a written plan.

**Why this mattered:** the plan is where the API shape, the error format and the
package layout were decided. Committing code before that would have meant
refactoring later.

## 2. Scope decisions

I was asked which UI style to build, whether to include the optional
operations, and how to pace the work. My answers:

> A real calculator interface, without overdoing it.
>
> Let's do the 4 required ones, but let's handle dependency injection really
> well so I can add more comfortably when I want to. I have never built an
> application with Go, so we are going step by step.

> **TR:** "abartılı olmadan gerçek hesap makinesi arayüzü yapalım" /
> "4 zorunlu yapalım fakat eklemek istedigimde dependency injectionu harika
> yonetelım ekleyeyım rahatca. Go ile uygulama hiç geliştirmedim o yuzden adım
> adım gıdıcez"

This is the reason the backend has an `Operation` struct and a `Registry` that
is injected into the HTTP layer, instead of a `switch` statement over operation
names. See the design notes in the README.

## 3. Code style

> Write the code a bit more like a new graduate, you are writing like a senior.
> I don't write `for _`, I write `for i`.

> **TR:** "kodu biraz daha yeni mezun gibi yaz senior gibi yazıyosun for _
> yazmam ben for i yazarım"

The first draft used closure-based adapters (`Binary(fn)` / `Unary(fn)`), a
`MustRegistry` panic helper and long explanatory comments. All of it was
rewritten: indexed `for` loops, plain function literals, short comments. The
code has to be code I can defend line by line.

## 4. Adding an operation myself

To check that the "adding an operation is one line" claim was true, I added
square root to `builtin.go` by hand and asked for a review:

> I added root by hand too, check it. We will add a "cannot be negative" error
> check for square roots.

> **TR:** "rootu da elle ekledım bi kontrol et bakalim kingo bunda hata
> kontrolu ici negatif olamazı ekleyecegiz karesel köklerde"

My version had syntax errors (`float 64` with a space, missing return types, an
opening brace on its own line, a missing comma in the `return`). Those were
explained and fixed, `ErrNegativeRoot` was added, and the hardcoded `"root"`
string was replaced with a `SquareRoot` constant. The registry needed no other
change — `Arity: 1` was enough for the one-operand validation to work.

## 5. Commit hygiene

> No "Claude" in the commits, absolutely not.

> **TR:** "commitlerde claude yazmasın kesinlikle"

A commit carrying a `Co-Authored-By: Claude` trailer was rejected and the
trailer was removed from the earlier commit as well. AI use is disclosed
deliberately, in this file, because the assignment asked for it — not scattered
through the git history.

I also asked for the work to be committed stage by stage, in English, with each
stage reviewed before the next one started:

> Go step by step, with commits, and the commits will be in English.

> **TR:** "devam et adım adım commitli gidicez commitler ingilizce olacak"

## 6. The frontend, in one pass

> Note those branches in memory, commit, and let's do the frontend in one go
> with a proper architecture.

> **TR:** "o dalları not al memorye commiti at ve frontendi tekte yapalim
> düzgün mimariyle"

"Proper architecture" is what produced the reducer split: all the behaviour in
`src/calculator/machine.ts` as a pure function, and `useCalculator` performing
the side effects. It mirrors the backend's calculator/httpapi split, and it is
why the reducer is tested without React.

Earlier I had also asked which uncovered branches existed and why, and they were
written down rather than glossed over — the "Why it is not 100%" table in the
README comes from that.

## 7. Configuration and design patterns

> Let's write a config and warnings for all of these, the whole application
> should use configs instead of values. We did follow design patterns and OOP,
> didn't we?

> **TR:** "bunların hepsini bir cofig ve warning yazalım tum uygulamada degerler
> yerıne configler olmalı. design pattern ve oopye uyduk degıl mı"

This prompt caused the biggest refactor. Hardcoded values — a 4096 byte body
limit, four timeouts, a 16 digit entry length, a display precision of 12 — moved
into `internal/config` and `src/config.ts`, each the only place on its side that
reads the environment, each validating its values and warning instead of failing
to start.

The design pattern question got an honest answer rather than a yes. Already in
place: Strategy (`Operation.Apply`), Registry, Dependency Injection, Decorator
(middleware), Adapter (`translateError`), Reducer, layered architecture. Two
things were missing and were fixed in the same change:

- **Dependency Inversion was incomplete.** `httpapi` depended on
  `*calculator.Registry`, a concrete type. It now declares the `Calculator`
  interface it needs, next to the code that uses it.
- **Parameter Object.** `NewRouter(registry, version, origins)` became
  `NewRouter(Options{...})`.

The honest part of the answer: Go is not an OOP language and inheritance was not
faked. Composition and interfaces are the idiomatic tools, and the frontend is
functional because that is what React expects.

## 8. Docker, and seeing it run

> When you finish, open an exe so I can see the application.

> **TR:** "bıtırdıgınde bı exe ac da su uygulamayı goreyım ben de"

Both servers were started and the app opened in a browser at each milestone, then
the whole thing was containerised:

> Do the Docker part too and let's finish.

> **TR:** "yap dockerı da bıtırek"

Two real problems surfaced while verifying the containers, and both changed the
code:

1. **Port 8080 was already taken** by an unrelated container on my machine.
   Rather than stopping it, the compose host ports became variables
   (`BACKEND_PORT`, `FRONTEND_PORT`) — the same conflict could happen on a
   reviewer's machine.
2. **nginx returned 502 while the backend was healthy.** A leftover Vite process
   still held `[::1]:5173` while Docker held `0.0.0.0:5173`; because `localhost`
   resolves to IPv6 first, requests were reaching the old dev server, whose own
   proxy pointed at a port nothing was listening on any more. The clue was that
   the requests never appeared in the nginx access log at all.

---

## What the AI was and was not used for

Used for: writing code to a specified design, Go syntax and idioms since this is
my first Go service, exhaustive table-driven test cases, and explaining what each
Go concept does as it appeared.

Not used for: deciding the scope, the API shape or the architecture. Those were
my calls, sometimes against the first suggestion — the rejected first attempt,
the "write it like a new graduate" instruction, keeping the scope at four
required operations, and the commit trailer are all in this log.

The most useful thing it did was explain rather than just produce. When I added
square root to `builtin.go` myself, the five syntax errors in it were pointed out
one by one with the reason for each — an opening brace on its own line breaks in
Go because of automatic semicolon insertion, which is not obvious coming from
other languages.
