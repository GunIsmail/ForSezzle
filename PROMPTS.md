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

---

*This log is updated as the project progresses.*
