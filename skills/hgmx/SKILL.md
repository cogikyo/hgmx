---
name: hgmx
description: Build, change, or review a Go site that uses github.com/cogikyo/hgmx, including site conventions, shared packages, native app routing, generation, checks, updates, and managed agent skills.
---

# Build a site on hgmx

hgmx is a Go hypermedia framework: sites render full HTML pages on the server with templ and enhance them with htmx.
Shared UI needs no Tailwind, though the starter site uses it.
Each site imports the infrastructure and shared UI it needs, such as sign-in, and owns its pages and app-specific views.
Use **hgmx-connect** for native API contracts and service wiring, **hgmx-ios** for SwiftUI, and **hgmx-android** for Compose.
Browser pages remain server-rendered HTML and do not consume the native API.

## Read the source of truth

Find the conventions of the hgmx version the site pins, from the site's module root:

```bash
GOWORK=off go list -m -f '{{.Dir}}' github.com/cogikyo/hgmx
```

That directory holds `CONVENTIONS.md`.
If the command prints nothing, run `GOWORK=off go mod download github.com/cogikyo/hgmx`, which fetches the pinned version without changing the pin.
`GOWORK=off` matters: a `go.work` that includes a local hgmx checkout would select that checkout's rules instead of the pinned ones.
Read the sections your task touches rather than the whole file:

- **Any site work:** Hypermedia Model, Navigation and Layout, plus the section each `check` finding links to.
- **Pages, components and styling:** Ownership, Scripting, templ, Tailwind v4 and Icons.
- **Server wiring, auth and private sites:** Routing and Server.
- **Database work:** Data and Migrations, including the Deploy Contract.
- **Versions, generation and checks:** Commands.
- **Native apps:** Native Apps, through the **hgmx-connect**, **hgmx-ios** and **hgmx-android** skills.

Use `go doc` for each hgmx package and symbol you touch, with its full import path, such as `github.com/cogikyo/hgmx/server`.
Inspect the site's code and configuration for its current behavior; do not copy conventions from an older site.
Re-read the sections you rely on after an update.

## Daily loop

Run commands from the site's module root through `go tool hgmx`.
Declare `tool github.com/cogikyo/hgmx/cmd/hgmx` in `go.mod` so the CLI and library share one version.
Keep the module root free of `.go` and `.templ` files, process wiring beside `cmd/server/main.go`, other commands in `cmd/<name>/` and library code outside `cmd/`.

Use `GOWORK=off` for every command that must use the pinned version: the conventions lookup, `gen` and `fmt` before a final check, `check` and `update`.
Under a `go.work` that includes a local hgmx, plain `go tool hgmx` runs that checkout, so its results do not prove the pin.

1. Run **`GOWORK=off go tool hgmx check`** to find the current failures.
   It checks contracts, generation, runtime pins, site rules, credentials, format, vet, build and tests without writing fixes; contracts and pins run only when present.
2. Keep the site on **its ring's hgmx target**: master, the newest tag when `go.mod` declares `//hgmx:ring public`, or its dedicated hgmx branch (`alrodriguez-studio` for `github.com/cogikyo/alrodriguez.studio` with no ring line).
   When `hgmx-latest` reports the site behind, report it; run `GOWORK=off go tool hgmx update` only when the bump is part of the approved work.
   Update moves the library and tool to that target, tidies modules and re-syncs skills.
   A failed remote lookup makes the latest-version check warn and skip, so an offline pass does not prove currency.
3. Use **`go tool hgmx dev`** while editing.
   Run `GOWORK=off go tool hgmx gen` and `GOWORK=off go tool hgmx fmt` to write generated and formatted files.
   Run `go tool hgmx shot <path>` to save phone and desktop screenshots of a page, signed in as an owner with an empty database.
   It prints the two file paths, or the reason it took none.
4. Run **`GOWORK=off go tool hgmx check`** again before handing off.
   Report any failed or skipped check, including database tests skipped for missing local prerequisites.
   Native `--skip` makes check exit nonzero; it is not a substitute for platform generation or builds.

## Managed skills

`go tool hgmx skills` installs the module's skills in `.agents/skills/` and links them into `.claude/skills/` when `.claude/` exists.
`check` reports stale or edited managed copies; sync refuses to overwrite a file the site edited.
Do not edit managed files to tailor a site: put local rules in `SITE.md` beside the relevant `SKILL.md`.
hgmx leaves `SITE.md` untouched.

If `SITE.md` sits beside this file, read it; its rules override this skill.
