# Tram Vision

> **How to read this doc.** This is the constitution: what we are building, why, and how to decide. It changes only when Drew changes it. Individual design decisions are not recorded here. They go in `DECISIONS.md`, each with the reason it was made. Every decision should follow from this doc. When one doesn't, the vision has a gap: decide with the tie-breakers in section 9, log it, and flag the gap to Drew.

## 1. North Star

Tram is a **framework dub** of Ruby on Rails in idiomatic Go. Our ambition is to preserve the extraordinary productivity of Rails throughout the life of an application, from the first afternoon to the day someone inherits it fifteen years later.

Extend the **One Person Framework** to the next person, too. Keep the full-stack conventions that let one person build and ship an entire application. A Rails developer should recognize the layout, the CLI and the way the pieces fit together. A Go developer should recognize the code. Use Go’s types and compiler to catch mistakes early. Use its concurrency and tooling to keep more of the application in one executable. Let applications grow in traffic and in code without losing the simplicity that made them productive.

Learn from the best examples of how Rails applications are built and the hardest lessons of how they age. When teams keep solving the same problem, ask what the framework could have done from the beginning to prevent it. Make the complexity that remains easy to find, understand and verify.

Design for a future in which people direct the work and agents do much of the implementation. A new maintainer, human or agent, should be able to trace a request, change a rule and show how they know the change is correct.

Give teams with large, long-lived Rails applications a path to the same advantages. They should be able to move one feature at a time, keep shipping and turn back safely. Preserve the data and behavior users depend on. Help the team retire old workarounds. Once a feature has moved, **the next change should be as straightforward as if the feature had started in Tram.**

**Keep the database.** Teams on SQLite, PostgreSQL or MySQL should be able to adopt Tram without changing database engines. Both new applications and established Rails applications should be able to use MySQL as their primary production database indefinitely.

### The Core Promise
Build, test, and deploy a full-stack web application—database, migrations, background jobs, mailers, file storage, real-time UI updates, and auth—as a **single static binary** with sub-second dev reloads.

**Scale horizontally.** Start with one binary and one database. As traffic grows, a team should be able to run more copies of that same binary against a shared database that can handle the load, without redesigning the app. Keep extra services to a minimum. Make each copy earn its cost in useful work.

---

## 2. The Central Problem

For each Rails convention, start with the work it saves the developer. What becomes difficult as the app grows? Which part could Go make simpler, cheaper or impossible to get wrong? Keep the convenience even when the implementation changes completely.

One difference shapes many of those decisions. **Rails decides late, Go decides early.**

Rails feels effortless because Ruby resolves things at runtime. Classes can be reopened from anywhere, so the framework adds methods to your model. Constants load by name. A model learns its columns by asking the database. There is no build step, so a half-finished app still boots, and `rails db:migrate` runs inside the same app it is about to change.

Go has none of this, and it has rules Ruby doesn't:

* **A type's methods all live in the package that declares the type.** Nothing outside can add to it.
* **Packages cannot import each other in a cycle.**
* **Nothing runs until everything it imports compiles.** One stale reference anywhere means no server, no tests, no console.
* **Names are resolved at compile time.** There is no `method_missing` and no finding a controller from a string, except through reflection or generated code.

These are physics. No design may depend on getting around them.

So a dub cannot translate Rails feature by feature. For each Rails convenience, find what Ruby was resolving at runtime, then answer four questions:

1. **When** is it resolved now: generate time, compile time, boot, or per request?
2. **Where** does the result live: which package, which file, and who imports whom?
3. **From what** single source of truth is it derived?
4. **What if it's stale?** When the source changes and the rest of the app hasn't caught up, which commands still work, and how does the user get back to an app that builds?

Most hard decisions ahead are one of these four questions in disguise. Question 4 is the one Rails never had to ask, and the easiest to forget: in a compiled framework, "the app doesn't build right now" is a normal state between two commands, not an error case.

---

## 3. Target Developer Experience (The Golden Path)

All framework internals exist to make *application code* read like this. If an internal design would make app code noisier than these snippets, the internal design is wrong.

These snippets were written before any code existed. Treat them as the intended feel, not as verified code. The binding version is the reference app (section 4). If a snippet turns out not to compile, or contradicts an invariant, change the snippet to the closest thing that works and log why.

### CLI Workflow
```bash
tram new billing_app
tram generate scaffold Invoice account:references amount_cents:integer status:string
tram db:migrate   # Runs SQL migration AND regenerates typed models/queries
tram dev          # Live-reloading server + embedded job worker + asset watcher
tram test         # Fast, parallel, isolated test suite
```

### Migrations (Schema as Source of Truth)
```go
func init() {
	db.Migration("2026121101_create_invoices", func(m *db.Migrator) error {
		return m.CreateTable("invoices", func(t *db.Table) {
			t.References("account").Null(false).ForeignKey(true)
			t.Integer("amount_cents").Null(false)
			t.String("status").Default("draft").Null(false)
			t.Timestamps()
		})
	})
}
```

### Controllers & Models (Explicit Errors, Zero Ceremony)
```go
func (c *InvoicesController) Create(ctx *app.Context, params InvoiceParams) error {
	invoice, err := c.CurrentAccount(ctx).Invoices().Create(ctx, params)
	if err != nil {
		return err // Framework maps validation/not-found errors to HTTP responses
	}

	if err := invoice.PDF().Attach(ctx, ctx.File("pdf")); err != nil {
		return err
	}

	if err := mailers.InvoiceReceipt(invoice).DeliverLater(ctx); err != nil {
		return err
	}

	return ctx.Redirect(routes.InvoicePath(invoice.ID))
}
```

### Views (Markup Written as Markup)

No snippet is given here on purpose: the template syntax is a build-or-wrap decision (section 6). What binds is the feel:

* A view file is mostly HTML. Someone who knows HTML can read it and edit it without reading Go string literals.
* Values are inserted with a short expression syntax and are escaped by default (invariant 10).
* A misspelled field, a wrong argument, or a path helper that does not exist is a compile error.
* Layouts and partials are shared across the app, not copied per resource.

### First-Party Testing (Zero Boilerplate)
```go
func TestCreateInvoice(t *testing.T) {
	s := apptest.New(t) // Isolated database state + fake mailer, jobs, and storage; nothing leaks between tests
	account := s.Fixtures().Account("acme")

	res := s.As(account).Post(routes.InvoicesPath(), apptest.Form{
		"amount_cents": "4900",
		"pdf":          apptest.File("testdata/sample.pdf"),
	})

	invoice := apptest.Last(s, account.Invoices()) // Harness helpers fail the test on error
	res.AssertRedirect(routes.InvoicePath(invoice.ID))
	s.AssertEmailEnqueued(mailers.InvoiceReceipt, 1)
	s.AssertStored(invoice.PDF())
}
```

---

## 4. The Reference App (The Golden Path, Executable)

The blog from section 10 is the reference for ordinary application code. Keep the one-person experience visible even as we learn from larger applications.

* **It exists before the generators do.** Its first version is written by hand, including every file the generators will later emit. Writing it by hand is how the questions in section 2 get answered: the compiler says where types must live and who can import whom, and walking the CLI steps shows what happens when the app is stale.
* **The hand-written output is the generators' target.** A generator is done when it reproduces those files exactly from a clean repo.
* **It builds and passes on every commit**, on SQLite and on PostgreSQL.
* **Show everyday work in the blog.** A change to the ordinary development experience lets the blog do something new or do the same thing with less app code.
* **Test other promises where they can break.** For maintainability, scale, upgrades or adoption, use the smallest reproducible exercise that exposes the problem (section 13). Keep the blog passing. A new app should need no setup for infrastructure it does not use.
* **It grows with the phases.** Phase 2 and Phase 3 features are added to the same app, not to new examples.

If the reference app and this doc disagree about what app code looks like, one of them is wrong. Resolve it and log it; don't build on the disagreement.

The blog stays beside the framework. Before a public release, a separate app must show that a developer can install Tram, deploy the app and upgrade it without a framework checkout or any loss of app data.

---

## 5. Architectural Invariants

Agents and contributors MUST preserve these invariants across all packages.

Each invariant states a promise and the reason for it. The reason is the part to think with: when a case comes up that the rule doesn't name, apply the reason. Invariants describe guarantees, not mechanisms. Where one seems to name a mechanism, the guarantee is what binds.

1. **Codegen replaces runtime magic.** The framework never uses runtime reflection to discover the shape of the app: schema columns, associations, or routes. The CLI writes that knowledge out as plain, readable, strongly typed `.go` files.
   *Why:* a typo in a column, route, or template should be a compile error, and a user should be able to open a file and read exactly what the framework did for them.
   *Boundary:* standard-library packages that use reflection internally (`encoding/json`, `database/sql`) are fine for their normal job. Where generated files live is decided by Go's package rules (section 2), not fixed here.

2. **Users extend models with ordinary Go; generated code is inspectable, never edited.** Business logic lives in `app/models/`, `app/controllers/`, `app/jobs/`, and `app/mailers/`. A user adds behaviour to a model by writing a normal Go method, and that method is there everywhere the framework hands the model back: finders, associations, fixtures. Regenerating never overwrites a file the user wrote.
   *Why:* users must be able to regenerate at any moment without fear, and add behaviour without learning framework internals.

3. **The tools work when the app doesn't build.** Generated code and hand-written code fall out of step all the time: after a scaffold, after a migration, after a dropped column. The commands that bring them back in step never depend on the app compiling. After they run, anything still broken is a compile error in the user's own code, pointing at the line to fix.
   *Why:* if the command that fixes the build needs the build, the user is stuck. Rails never had this problem; a compiled framework has it every day.

4. **Single-binary deployment by default. Horizontal scalability by design.** HTTP routing, Turbo Streams/WebSockets, scheduled cron jobs, and the database-backed job queue run inside one Go binary using goroutines. External brokers (Redis, Sidekiq) are optional adapters, never V1 requirements.
   *Why:* "copy one file to a server" is the deployment story. For one copy, anything that needs a second process, a C toolchain on the build machine, or a shared library at runtime breaks it.

   When a team chooses to add copies, requests and jobs may land on different machines. Show what must be shared and what can stay local. A file uploaded through one copy should be readable through another even when their local disks are separate. Before adding a dependency or complicating the default, reproduce the limit and compare the gain with the cost of running and recovering the app.

5. **Idiomatic Go boundaries.** Every I/O call accepts `context.Context` and returns an explicit `error`. Never hide request state in goroutine-local hacks or panic for expected control flow (like 404s or validation failures).
   *Why:* a Go developer should be able to read and debug app code with the habits they already have. Hidden state and surprise panics are what make Go developers distrust frameworks.
   *Boundary:* test helpers that hold `*testing.T` may fail the test instead of returning an error. That is normal Go test style and hides nothing.

6. **Keep the database choice open.** SQLite stays the zero-configuration default and a production option. PostgreSQL remains first-class. Application code must see the same behavior and guarantees from every database feature on SQLite and PostgreSQL. Our long-term commitment is first-class MySQL with the same developer experience, behavior and guarantees, including migrations, schema dumps, generated queries, transactions, jobs, cache and test isolation.
   *Why:* a team should be able to adopt Tram without also taking on a database migration. A new app should need no setup for databases it does not use.
   *Boundary:* hold the guarantees constant while using each engine’s strengths. The V1 database requirements remain SQLite and PostgreSQL. Prove MySQL support incrementally. Validate Aurora MySQL as a deployment target in its own right.

7. **Batteries are first-party contracts.** Storage (local/S3), Mailers, Jobs, Auth, and Test Fakes expose cohesive first-party APIs. Never leak third-party library types into application code.
   *Why:* app code written today should survive the framework replacing what is underneath, and users should learn one API, not a dozen libraries.

8. **Sub-second dev loop.** Edit, save, refresh takes under one second on the reference app, on Linux. Codegen and compilation stay incremental; avoid heavyweight build graphs that break the flow.
   *Why:* the fast loop is half of why Rails feels like Rails. Once it slows down, people stop experimenting.
   *Boundary:* Linux is the reference environment, including WSL2. The edit budget applies to every Linux save. Native Windows is outside Tram’s support and testing scope.

9. **Every promise is checked by something that can fail.** Each invariant and each acceptance criterion is enforced by a test, a lint, a benchmark, or a script in the repo. A promise with no check is a wish: add the check before relying on the promise. Never weaken a check to make work pass. If a check is wrong, change it in the open and log why. If a promise cannot be met, report it with numbers.
   *Why:* prose drifts, and many agents will each read this doc a little differently. Checks are the one reading everyone shares.

10. **Safe by default.** The easy way to write app code is the safe way. Values written into a view are escaped unless the author marks them as trusted. Forms that change data carry forgery protection. Queries are parameterized. Only the fields an app names can be set from a request. Anything unsafe has to be asked for by name, so it stands out in review. Reading an existing Rails app’s data must not require running Tram migrations. By default, Tram’s migration commands stop before writing if the target schema already has application tables and no Tram migration history.
    *Why:* Rails's defaults protect apps when their authors forget, and a Rails developer assumes those defaults are there. A dub that drops one of them looks the same and is less safe.
    *Boundary:* this is about what app code gets without asking. It does not mean unsafe things are impossible.

---

## 6. What We Build vs. What We Wrap

What makes Rails Rails is not its template engine or its database driver. It is that everything arrives already integrated, under one set of conventions. So the product here is the **seams**: the conventions, the CLI, the code generators, and the first-party API that app code touches.

For everything beneath that surface, in order of preference:

1. **The Go standard library.**
2. **A well-maintained library, wrapped** so that none of its types reach app code.
3. **Our own implementation**, only when wrapping would break an invariant (it leaks types, needs cgo, slows the dev loop, or discovers the app by reflection), or when the piece *is* the seam (model and route generation, for example).

*Why:* every subsystem written from scratch is effort not spent on integration, which is the actual product. A wrapped library can be replaced later without touching app code; a hand-rolled one has to be maintained forever.

Watch for scope hiding in short phrases. "Type-safe templates" or "typed queries" can each mean writing a compiler. Before starting any row of the parity map (section 8), say which of the three options it is, and log it.

---

## 7. Explicit Anti-Goals (Do Not Build)

To prevent architectural drift, explicitly reject:

* **No reflection-based ORM.** Do not wrap GORM or build dynamic `interface{}` query builders that fail at runtime.
* **No Rails monkey-patching cosplay.** Do not force awkward Go hacks to imitate `3.days.ago` or `ActiveSupport::Concern` mixins. Use clean package helpers (`time.Days(3).Ago()`) and Go struct composition.
* **No implicit callback spaghetti.** Prefer explicit lifecycle hooks or service calls over hidden chains of `before_validation` / `after_commit` side effects.
* **No SPA/Node.js requirement.** Server-rendered HTML templates plus Hotwire/Turbo Streams are the default frontend story. Do not require Webpack, Vite, or a Node runtime to boot an app.
* **No microservice scaffolding.** Optimize relentlessly for the majestic monolith.
* **No external-dependency sprawl in user tests.** App developers should never have to hand-wire `httptest`, `testify`, or manual mock structs to test a controller action.

---

## 8. Subsystem Parity Map

Build in vertical slices. Do not start Phase N+1 until Phase N passes its acceptance benchmark.

The table sets the minimum for each phase. Each slice crosses the rows needed to deliver one visible outcome. Keep proving the phase journeys in the blog. Beyond those requirements, prioritize the hardest unproven promises in sections 1 and 13. Preventing a recurring problem in a mature app can matter more than matching another Rails feature.

*Why:* subsystems built apart agree with their own tests and disagree with each other, and the disagreements show up last, when they cost the most. A thin slice through every row shows them first.

| Rails Concept | Tram Equivalent | Phase |
| :--- | :--- | :---: |
| `rails new` / `rails g` / `rails s` | Single CLI binary + live-reload dev server | **1** |
| ActiveRecord Migrations + Schema | Go migration DSL -> SQL + typed Go codegen | **1** |
| ActionController + Routes | Convention router, typed params, error-to-HTTP mapper | **1** |
| ActionView + Hotwire/Turbo | Type-safe compiled HTML templates + Turbo Frames | **1** |
| Minitest + Fixtures | Isolated `apptest` harness with HTTP & DB assertions | **1** |
| Solid Queue / ActiveJob | DB-backed goroutine worker pool + cron scheduler | **2** |
| ActionMailer | First-party mailer API + dev preview + test assertions | **2** |
| ActiveStorage | Unified local/S3 storage interface + test fake | **2** |
| Rails 8 Auth Generator | Session/cookie auth + password reset generator | **2** |
| ActionCable + Turbo Streams | Native Go WebSocket hub + broadcast helpers | **3** |
| Solid Cache | DB-backed / in-memory cache store | **3** |
| Kamal-ready Packaging | Static binary + minimal scratch Dockerfile generator | **3** |

---

## 9. How to Decide

Most design questions are not answered in this doc, and are not meant to be. When one comes up:

1. **Write the app code first.** Show the desired code or command in the blog or the relevant exercise (section 4). For an existing app, describe the destination and the steps needed to get there separately.
2. **Make it compile for real.** Trace every name in it to a package. The compiler will tell you things a design sketch won't (section 2, questions 1 to 3).
3. **Walk the workflow from a clean repo.** Run the CLI steps a user would run, in order, and look at the state between each step. Does the app build? If not, does the next command still work? (section 2, question 4)
4. **Name the guarantee before the mechanism.** Check database features on SQLite and PostgreSQL. Prove each operation claimed for MySQL on MySQL itself. Apply the same rule to additional adapters. Reading a source owned by another app proves only that read. Schema ownership, writes, jobs and recovery each need their own evidence.
5. **Check it against every invariant, not only the nearest one.** Contradictions between two promises are where the real decisions hide.
6. **If two valid designs remain, use the tie-breakers below, in order.**
7. **Log it** in `DECISIONS.md`: the question, the options, the choice, and the part of this doc it follows from.

Make structural decisions in the example before generators and parallel work depend on them. Show where types live, who imports whom and what each command needs to run.

### Learn from the life of an application

Study how people build with Rails, how they change the result years later and what they have to operate. Use public Rails reference apps to judge the experience. Learn from published engineering accounts and from users who bring a concrete task, constraint or failure. Recreate the relevant behavior with public examples or invented data.

One credible blocker is enough to investigate. Where it affects a design decision, answer the relevant questions in that decision.

* What work should the developer get for free? Look for a convention, a compile-time check or a simpler way to run the app that removes the recurring problem.
* Can someone working from the app alone find the rule, see its effects and test a change? Keep product rules in ordinary Go. Make the safe path the easiest one to discover.
* What would a team choose if it started today? A lasting need can justify a default or optional adapter. When two systems must coexist, identify the temporary code, the last safe rollback point and how the team can remove it.

### Tie-Breakers

When two valid designs conflict, resolve in this exact priority order:

1. **App-developer ergonomics** over framework-author convenience (absorb complexity inside the framework and code generator so app code stays minimal).
2. **Compile-time safety** over dynamic brevity (catch typos in columns, routes, and templates at build time).
3. **Conventions** over configuration flags (provide one obvious default; expose escape hatches only when real use cases demand them).
4. **Go idioms** over Ruby syntax mimicry (preserve Rails's *concepts*, express them in natural Go).
5. **Fast dev rebuilds** over micro-benchmark throughput. A missed budget on a representative workload is a failed check. Tie-breakers apply only after both designs meet the agreed guarantees.

---

## 10. V1 Acceptance Benchmark ("The 15-Minute App")

Phase 1 is complete only when a fresh user (or agent) can run `tram new blog`, generate `Post` and `Comment` scaffolds, migrate SQLite, render HTML + Turbo Frame inline comments, write passing isolated controller tests, and compile a single standalone binary with zero manual SQL, zero manual route wiring, and zero third-party test setup.

The benchmark submits a comment in a browser and verifies that it appears in the same Turbo Frame without reloading the page. The standalone binary serves the assets needed for this interaction.

The benchmark also loads a named fixture in isolated tests and verifies that a running `tram dev` serves controller and view edits within the Linux budget and recovers from a broken edit.

The benchmark is a script in the repo that runs these steps from an empty directory. It exists, and fails, from the first commit. Phase 1 is done when it passes.

---

## 11. Phase 2 acceptance in the blog

An executable check runs the reference blog on SQLite and PostgreSQL. An author can sign in, reset a password and attach a file to a post. A reply queues a notification that survives a restart before delivery. The same binary runs scheduled work and offers a mail preview in development. Ordinary app tests use first-party fakes for jobs, mail and storage without external services.

---

## 12. Phase 3 acceptance in the blog

An executable check runs the blog on SQLite and PostgreSQL. Two readers of the same post see a new reply exactly once without refreshing. Readers of other posts do not receive it. Repeated reads hit the cache, new replies and attachments appear immediately, and private controls and form tokens stay private. Verify both the in-memory and database caches. A container built from the generated Dockerfile runs the static binary on `scratch`, serves its assets and keeps posts and files across a restart.

---

## 13. The 15-Year-Old App

Section 10 asks how quickly one person can start. This companion asks whether the next person can still ship a change with confidence. It applies equally to applications built in Tram and those moving from Rails. Grow the evidence one claim at a time. Keep the phase checks and release requirements above.

* **Inherit it.** Give a fresh maintainer the app, its own tools and a feature request. Can they find the rule, change it and demonstrate the relevant failure and fix without the original author's explanation? Try this with people and with agents. Turn recurring points of confusion into checks of the app, tooling or documentation.
* **Grow the codebase.** Repeat the same small change as unrelated features accumulate. Track what must be understood, regenerated, rebuilt and retested. Measure edit-to-response time separately from a cold build. Investigate unrelated files or packages that the change forces the maintainer to touch.
* **Run it under pressure.** Exercise web requests and background work together. State the dataset, workload, environment and budgets before claiming capacity. Compare baseline, steady traffic, a burst and recovery from a failure. Check correctness, completed work, tail latency, queue delay and resource use. Examine how one busy customer affects others.
* **Add a copy, then lose one.** Compare one copy with several on the same database. Measure completed work per second and the CPU, memory and database work it costs. Find where adding copies stops helping. Route successive requests to different copies and stop one mid-job. Check what users see and account for lost or repeated work. Claim support only for the operations and configurations proved.
* **Evolve it in place.** Upgrade with existing data and active work. Show which operations can return to the previous version safely and what happens to changes already accepted. Prove recovery.
* **Join it from Rails.** Move a feature while the old app keeps shipping. Prove the handoff in both directions. Then complete the move on disposable data, remove the temporary path and make the next change. Compare that work with the same change in a feature built directly in Tram.
* **Keep MySQL.** Exercise both a native Tram application and a feature moving from Rails on existing MySQL data. Test the next change, an interrupted upgrade and recovery in each. On an actual Aurora MySQL cluster, verify what happens to active writes and pending work when the writer changes.

Each claim needs evidence that would expose a regression. Label the limits of an experiment. A measured baseline gives us the next question. A promise requires a check that can fail.
