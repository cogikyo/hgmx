# Site Conventions

These are the default ways my Go sites on hgmx do each common job.
A rule holds unless its own text names an exception.
Read this file from the hgmx version the site pins; the [hgmx skill](skills/hgmx/SKILL.md) shows how to find it.

This file holds decisions and the hazards behind them.
Package APIs live in godoc: run `go doc -all github.com/cogikyo/hgmx/<package>`, and see the [package list](README.md#packages).
The scaffold that `go tool hgmx init` writes, kept in hgmx's `library/`, shows the exact wiring.
Each `go tool hgmx check` finding links to the section named after its rule.

## Ownership

**hgmx owns general UI from the outset; each app owns what only it does.**
This section sets policy for new work, and [Available Today](#available-today) lists what ships now.

- **General UI belongs in hgmx**, and apps import it instead of copying it.
  - This covers colour roles, controls, forms, feedback, overlays, collections, navigation parts, charts and motion.
- **A shared part carries the reusable behaviour**, not every site's particular choices.
- **App-specific views stay in their app**, such as a floor plan or a graph built for one domain.
  - One moves into hgmx when a second real need for it appears.
- **Back a claim that a part is portable with distinct caller tasks**, such as using it in a fresh starter site.
  - One specimen page does not show that a part fits elsewhere.
  - A primitive does not wait for several sites to need it before it is written.

Two kinds of code are copied on purpose and then owned by the site:

- **Icon sets** in `views/icons/`, copied from the catalog with a lock; see [Icons](#icons).
- **Native starters**, copied once into `apps/`; see [App Generation and Checks](#app-generation-and-checks).

### Shared Parts

**The target is that hgmx ships each app-shell part whole, and each app arranges the parts in its own layout.**
The parts are the navigation bar, phone tab bar, drawer, command dialog and app switcher, each with its markup, styles and behaviour.
The app supplies destinations, permissions, badge data and search, and keeps its own views and policy.
Only the switcher ships today: hgmx renders `ui.Switcher`, `scripts.Switcher` drives it, and the site passes its list of apps.

**A shared part does not import the full `icons` catalog.**
The catalog embeds every icon, and one glyph handler serves one icon set, so the import would bring the whole set into every app.
A shared part draws the few icons it needs itself or takes an icon from the app.

### Theming

**The target is one semantic vocabulary that shared parts and app pages both read** for colour and other roles, such as surface, text, line and accent.
It should work in the profile and in plain CSS without Tailwind, with Tailwind mapping onto it.
The role names are not settled; [hgmx: Shared UI](#hgmx-shared-ui) describes today's wiring.

- **An app chooses within bounds:** values such as scheme, accent, radius and density, and typed variants of shared parts.
  - Today's profile covers only colour, radius, motion and ground.
- **An app does not restyle a shared part's internals** with its own CSS; a missing look becomes a variant in hgmx.
- **Each colour has one source**, and other values derive from it; today's two seeds are not the target.
- **Density never shrinks text or hit areas below a readable, tappable size.**
- **Check actual contrast** for every choice, including text paired with the fill behind it.

### Preferences

**The bounds of per-user preferences are decided; their storage and transport are not.**

- The house and each app set defaults and bounds, and a user may choose within them for all apps or for one app.
- A choice applies to the whole document, so it survives `#main` swaps.
- Shared assets never carry one user's values.
- The operating system's forced colours, text scaling and reduced motion take precedence over any choice.

Nothing stores or applies a user's choice today, and each site's profile is fixed when the site starts.

### Available Today

- **`ui`** styles auth's pages and `data-ui` button, field and note elements, and renders the site's profile.
  - `data-ui="row"` is styled only inside auth's default account page.
- **`scripts.Tabs`** animates a phone tab bar whose markup the app owns.
- **The other app-shell parts, controls and charts** are not shipped; apps hold their own.

A phone tab bar driven by `scripts.Tabs` keeps the `#mobile-bookmarks`, `#mobile-menu-trigger` and `#mobile-menu-expanded` IDs it reads.
`scripts.Navigation` and `ui.css` also look for `#mobile-bookmarks`; an app without a tab bar needs none of these IDs.

### hgmx: Shared UI

**Link the ui sheets before the site's stylesheet.**
Build a `ui.Handler` with `ui.New`, mount it at `ui.Path`, and put its `Head()` before the site's CSS, as the scaffold does.
`ui.css` declares the cascade layer order and puts every rule in `@layer ui`, so it must load first.
Shared UI needs no Tailwind; the starter site uses Tailwind for its own pages.

**A site's profile is a layer over the house profile.**
The scaffold's `views/views.go` applies `views/profile.json` with `ui.House().Layer(profile)`, and a bad profile stops the site at startup.
A site that reads a complete profile with `ui.Read` stops receiving house changes.
`go doc -all github.com/cogikyo/hgmx/ui` and `ui/house.json` give the keys, units and ranges.

- **Every layer carries `"schema": 1`.**
- **A key the layer leaves out inherits, and a key set to zero counts:** `"control": 0` gives square corners.
- **A layer naming a different `ground.recipe` replaces the whole ground.** It sets each key that recipe takes, and any other only as 0.
- **The house sets the ground's colours in `color.exact`, which outranks `color.names`.**
  - A site changes `ground-wash`, `ground-ember` or `ground-grain` only under `color.exact`.

**Colour comes from two sources in the starter.**
The profile's `color` section renders the `--ui-*` properties that shared UI and the ground read.
The starter's own pages take colours from the palette output `colors.css`, which its `main.css` imports.
It sets the profile's `color.seed` to the seed behind `colors.css`; nothing keeps them in step, so a site that keeps both changes them together.

**Tailwind reads the radius and motion roles through `roles.css`.**
In a site with `main.css`, `go tool hgmx gen` writes `views/static/css/roles.css`; commit it and import it with `@import "./roles.css";`.
It names roles that `profile.css` sets, such as `--radius-control` and `--beat-nav`, as utilities such as `rounded-control`.
Those utilities work only on pages that link the ui `Head()`, which supplies the values.
`check` fails without the import and reports a stale copy, so run `go tool hgmx gen` after an hgmx update.

**ui.css hides scrollbars everywhere on purpose; scrolling still works.**
Add a scroll indicator only where a container needs one; do not add fades to every scroll area.

**A custom sign-in plate uses auth's hooks.**
The plate is an app-specific view; reskinning the shared controls inside other pages is not.
Replace the page with `Host.Views.Signin`, and style the `data-auth*` and `data-ui` hooks the [auth package docs](https://pkg.go.dev/github.com/cogikyo/hgmx/auth#hdr-Styling_and_browser_support) list.
Those docs also list what a replacement must keep; new CSS should not target the old `.auth` classes.
Site rules on a hook outrank `@layer ui`, so drop rules that only restate a profile's corner or transition.

**The ground stays outside a boosted `#main`; the signed-out layout is the house default.**
Unless `ground.recipe` is `none`, `profile.css` paints each `data-ui="ground"` element as a fixed layer behind the page.
Put one empty element directly under `<body>`; the scaffold places none.
Inside `#main`, a swap replaces it and the old snapshot can flash during the view transition.

## Hypermedia Model

- **The server owns committed domain truth and policy**, and renders the page and the actions it allows.
  - Clients may keep local interaction, drafts, in-flight operation identity, transient media and presentation.
  - No client keeps a second store of business truth.
- **Every address-bar URL returns a complete page** when requested directly.
  - htmx 4 refetches pages on Back and Forward instead of keeping snapshots, so this is required.
- **A route is a resource, and its state lives in the URL.**
  - Filtering a collection uses the collection's page route, not a fragment route.
- **The server renders UI state it knows**, such as the active nav link, selection and counts, with `aria-current="page"` and the like.
- **No JSON API feeds page rendering**, and a page URL does not negotiate between HTML and JSON.

**Writes go through one app operation that owns its policy.**
Browser handlers and native adapters both call it; they do not share HTTP handlers, model binding or credentials.

- **Allowlist the fields a request may submit**; never bind a request straight onto a model.
- **For an edit that can race, check mutable permissions and reject a stale write in the same transaction** as the change.
- **Invalid browser input re-renders the full page with status 422**, safe attempted values and errors linked to their fields.
- **A committed browser form edit answers 303 to a GET of the result**; a native call returns the authoritative result.

**HTML pages are the authority for what a browser shows.**
Narrow control or data paths can sit beside them, such as auth's WebAuthn calls, an upload handshake, an event stream or htmx response headers.
This file sets no wire protocol for live updates; [Streams and Long-Lived Work](#streams-and-long-lived-work) lists today's limits.
Their client behaviour still follows [Interaction and Loading](#interaction-and-loading).
A machine API for a CLI is a separate surface, and native apps use [the Connect API](#serving-an-app-api).

**Search-as-you-type** filters the page in place: `GET /items?q=` renders the filtered full page.
The search input sits in a `<form action="/items" data-ui-search>` and carries `hx-get="/items"` with `hx-trigger="ui-search"`.
`hgmx.js` waits 200 ms after an edit, then fires `ui-search`. The newest edit or submit wins.
This was verified with htmx 4.0.0 in Chromium and Firefox, under the boost from [Navigation](#navigation):

- **`scripts.Navigation` sends every search form's requests.**
  - Put `hx-get` and `hx-trigger="ui-search"` on the input and never on the form.
  - Write no input, delay or submit trigger.
- **`hx-target="#results"` with `hx-swap="innerHTML"` and `hx-select="#items"`** target a stable wrapper around the list.
  - htmx resolves a queued request's target when it fires, so a swapped-out target strands the next response.
- **`hx-sync="queue last"`** on the input keeps the newest search while one is in flight.
  - Leave `hx-sync` off the form: `drop` there would leave the status at "Searching…".
- **`hx-include="closest form"`** sends the filters beside the input. Filters sit inside the form, never linked with `form=`.
- **`hx-select-oob=""`** stops the inherited body value from re-morphing the nav on every search.
- **`hx-replace-url="true"`** updates the URL; `hx-push-url` would add a history entry per search.
  - Only one search per page sets the URL. A second one leaves it out, or its late reply erases the first one's query.
- **The form contains an empty `role="status"` element.** The script writes "Searching…" and failures there.
  - It also sets `data-state` on the form to `busy`, `failed` or `interrupted` until the search settles.
- **The form has a Search button**, because the failure message says to press it.
- **No reset button.** "Clear filters" is a link to the unfiltered page.
- **For a typed search, results and URL change together**, only on a 200 that contains the results.
  - A 5xx or lost reply keeps both, the status says so, and the same text can be sent again.
  - Pressing Search is a page navigation, so its 200 replaces the page and URL even without the results.
  - Pressing Search while a typed search for the same text is in flight sends a second request.
- **The `hx-select` target is in every 200 reply, even with no results.**
  - A reply without it counts as failed and keeps the old results. 401, 403 and 404 clear them.
- **The form is the fallback:** Enter submits it through the boost, a 422 swaps the page, and with JS off the plain GET filters.
- **A widget that swaps in part of another route's page** adds `ignoreTitle:true` to `hx-swap`.

A form with `data-ui-search` and no typed `hx-get` only stops an older page load from replacing a newer search.

## Navigation

Every page route returns the full page, and htmx picks what to swap.
This was verified with htmx 4.0.0 in Chromium and Firefox; WebKit is untested.
The scaffold's `library/views/layout.templ` shows the `<body>` attributes and the `<main id="main" hx-history-elt>` element.

- **Links are plain `<a href>`**, so they work without JS and the boost picks them up.
  - Use explicit `hx-get` only where a link behaves differently from navigation.
  - Don't put `hx-get` with `hx-push-url` on nav links.
- **Page handlers render the same full page for every request**, with no partial template and no `Vary`.
  - htmx headers may select a control response, never a different rendering.
  - The [fragment fallback](#navigation) below is the only exception, and it never infers a fragment from `HX-Request` alone.
- **`<body>` carries `hx-select-oob:inherited`** for regions outside `#main`, such as the nav links.
  - Back and Forward re-request from `[hx-history-elt]`, which inherits from `<body>`.
  - Placed on the nav or inside the boost value, it leaves the nav stale after Back.
- **`<body>` takes no `hx-sync` and no `hx-push-url:inherited`;** the latter makes restores push entries and destroy Forward.
- **Morph only regions whose attributes only the server writes**; morph strips classes and styles that JS set.
- **Elements outside `#main`**, such as a nav controller or a background canvas, keep their DOM node and JS state.
- **Validation and 404 pages use the full layout**; htmx 4 swaps their `#main` as on success.
  - A boosted 500 shows recovery's fixed page and leaves the previous page marked in the nav.
- **Links to non-page responses** get `hx-boost="false"` or `download`; otherwise `#main` ends up empty.
- **Sign-in loads as a full page:** auth answers a signed-out htmx request or history restore with 204 and `HX-Redirect`.
- **Inheritance is explicit in htmx 4:** add `:inherited` on purpose and expect nothing implicit.

**Version reloads pair `server.VersionConfig` on `<body>` with `server.PageVersion` on browser pages.**
A GET or HEAD whose `HGMX-Version` header differs gets 204 and `HX-Redirect`; requests without the header pass through.
A boosted request or a history restore reloads its own address, and any other htmx request reloads the page the tab is on.

- **With `Site.Gate` set**, `Site.Handler` wraps the gate in `PageVersion`, which covers every gated route, `/auth/*` included.
- **An ungated browser-only site** wraps the root handler from `Site.Handler` in `PageVersion`, which also covers `a.Mount`'s pages.
- **A site that also serves an API** keeps `PageVersion` on its browser handlers only, so `a.Mount`'s pages go without it.

**`scripts.Navigation`** loads htmx and hx-preload with [scripts/hgmx.js](scripts/hgmx.js).
In htmx 4.0.0 it drops a response whose source left the page or whose request was aborted, and a navigation response a newer navigation replaced.
On a boosted GET form with no `hx-sync` of its own, the newest submit wins.
An htmx GET that is neither boosted nor a history restore swaps nothing on a 5xx, so the content and the URL stay and polling continues.
Showing that the content is stale is the app's job: `htmx:after:request` reports a failed response, and `htmx:error` a dropped connection.
After a navigation swap, if focus is outside `main`, it focuses the first `h1` in `main`, or `main` itself.
That includes a boosted 422 whose swap replaced the focused control, so a page with scoped errors moves focus to them itself.
`hx-sync` on the body cannot do this job: `body:replace` loses track from the third request, and widgets sharing the body queue abort each other.

**Costs:** each navigation fetches the whole page, and text typed in `#main` during a navigation is lost.

History restores send no `HX-Request` or `HX-Target`, so a handler that branches on them treats a restore as a direct load.

**Fragments are a fallback** for a site that truly needs them: explicit `hx-get` with `hx-preload`, branching on `HX-Target: main#main` with `Vary: HX-Target`.
Never branch on `HX-Request-Type`; preload requests lack it, so the full page would land inside `#main`.

### htmx: Boost

**Use `hx-boost:inherited={ scripts.Boost }` with `scripts.Navigation`.**
The shared value keeps the measured settings in step with hgmx: `innerHTML strip` avoids nesting `<main>` in `<main>`, and `show:top showTarget:body` keeps `#main` out from under a sticky nav.
The check rejects literal boost values, including string expressions, except `"false"` to opt out.

### Prefetch and Transitions

- **`scripts.Navigation` preloads boosted anchors** on mousedown and touchstart and reuses the response for 5 s.
  - Don't add Speculation Rules to those links: they fetch twice.
  - Links inside a form don't preload, since hx-preload would send the form's values in the address.
- **A site without htmx** adds no prefetch while it has only a page or two.
  - A larger one sends a `Speculation-Rules` response header, since inline rules would need a CSP change.
  - It also uses `@view-transition { navigation: auto; }`, turned off under reduced motion.
- **`#main` is the page transition:** it carries `view-transition-name: main`, and the root's name is `none`.
  - With the root crossfade on, the nav ghosts mid-transition.
  - Leave the name off `#main` when fixed or positioned layers must interleave with its content.
  - The name creates a stacking context even outside transitions, so such overlays can block links.
- **Page transitions last `--beat-nav`**, the profile's navigation beat, 120 ms in the house profile.
  - The scaffold's `base.css` writes the literal `120ms`; `var(--beat-nav)` follows a profile that changes the beat.
  - Under reduced motion, `scripts.Navigation` turns off view transitions on navigation swaps, and the scaffold's CSS removes them.
- **Function never depends on animation.**
- **Motion handles component choreography**, such as a logo, menu or icons; view transitions handle pages.

### Interaction and Loading

New interactive work must behave this way.
`scripts.Navigation` only keeps the content and URL when an htmx GET, neither boosted nor a history restore, gets a 5xx; the rest is the app's work.
A full page may still update one scoped region.

- **Block duplicate submission and show local busy state promptly.**
- **Show ready content at once**; don't invent progress or delay content for an animation.
- **Keep content the user may still see when a refresh fails**, and hide content whose access was revoked.
- **Animate an entrance once**, and give every motion a still, accessible equivalent.
- **Protect newer and sibling drafts** from a response that arrives for an older request, and ignore late results.
- **Reveal and focus errors once, in the active scope**; a background refresh never steals focus.
- **Never carry a draft across a sign-out or a change of user.**
- **Cancelling a wait is not a rollback**; the server may still commit the operation.
- **A lost reply means an unknown result.** Reconcile with the server before retrying, and never replay blindly.
- **A confirmed save stays saved** even when the refresh after it fails.
- **Reconnecting does not make data fresh.** Reconcile after a gap or rejoin, without overwriting a dirty edit.

## Scripting

- **Use native HTML first:** links, forms, `<details>` and `popover` with its invoking button need no script.
  - A `<dialog>` opens modally only from script or an invoker the target browsers support.
- **JS modules** cover widgets with real logic, such as a scroll controller or Motion choreography.
  - They live in `.js` files served through `static`, whose set-hash URLs keep relative imports working.
- **hyperscript is optional.** Write `_=` only on pages that load `scripts.Hyperscript`; elsewhere it does nothing.
  - It suits small behaviour next to its markup; repeated logic becomes a `behavior` in a `._hs` file.
  - `glyph.Hover` is written in hyperscript, so pages that use it load `scripts.Hyperscript`.

### templ: No Inline JS

- **No inline scripts:** no inline modules, classic scripts, importmaps or `templ.Raw("<script>…")`.
  - Inline scripts rerun on every swap, and hgmx's base CSP blocks them.
  - Data scripts (`application/json`, `application/ld+json`) and `text/hyperscript` are allowed.
- **No handler attributes:** no `on*=`, `hx-on`, `hx-on:` or `hx-on-`, including `data-hx-on` forms.
  - They evaluate code, which strict CSP blocks; hyperscript `_=` is allowed.
- **Module JS is idempotent across swaps.**
  - Delegate events on `document`, or initialise from `htmx:after:process`.
  - Don't mark elements ready with `data-*`; morph removes attributes the server didn't send.
  - A script that may load twice guards setup with a `Symbol.for` key on `document`, as `scripts/tabs.js` does.
- **One runtime per responsibility:** no `hx-live` or Alpine next to hyperscript, and no templ `script` templates.

## templ

- **Components take ordinary parameters**; a page takes one view-model struct built by its handler.
- **Wrappers use `{ children... }`**; named slots are `templ.Component` parameters.
- **Pass-through attributes** (`aria-*`, `data-*`, `hx-*`) arrive as a `templ.Attributes` spread.
- **Dynamic URLs in `hx-*` attributes** go through `templ.URL`; data for JS goes in `data-*` or `templ.JSONScript`.
- **Context carries only request-scoped values**, such as the current user, read through typed getters.
  - Pass process values such as the build version explicitly, as the scaffold's `*views.Site` does.
- **No templ `css` components**; site CSS and the [ui sheet](#hgmx-shared-ui) own styling.
- **Render pages with `render.HTML`**, which buffers the whole page; follow its godoc for render errors.
- **Generated templ and CSS are committed.** Run `go tool hgmx gen`; `check` compares without writing.

### templ: Version

**The site's templ version equals hgmx's compiled-in version;** `go tool hgmx init` sets it, and `check` names the fix.
hgmx runs templ generation and formatting in-process through `gen`, `dev` and `fmt`, so sites add no templ `tool` line.

## Tailwind v4

Tailwind is optional: a site without `views/static/css/main.css` skips it, and shared UI does not need it.
The starter uses it, and a site that does follows these rules.

- **Use the standalone CLI 4.3.4** with `main.css` as the one input.
  - hgmx does not check the CLI version, so another version shows up as a stale `main.min.css`.
- **`main.css` starts with `@import "tailwindcss" source(none);`** and explicit `@source` lines for templ and Go files in `views/` and `domains/`.
- **Mind the layer order:** `ui.css` declares `properties, theme, base, ui, components, utilities`.
  - Site rules in `@layer components` override shared UI, and utilities override both.
- **Classes built in Go are complete literals** chosen by map or branch, so Tailwind's scan finds them.
  - Class lists use templ's list form, never `+` concatenation.
- **No tailwind-merge.** Components expose typed variants instead of accepting override classes.
- **Use `@apply` rarely**, and load the typography plugin only where `prose` is used.

**Render data-driven values without weakening the CSP where possible.** Try these in order:

1. Render the value as an SVG presentation attribute, such as `fill`.
2. For a finite set of values, list their classes in a bounded `@source inline("…")`.
3. Only for unbounded values, set a `style` attribute with the `Site.CSP` override `"style-src-attr": {"'unsafe-inline'"}`.

## Icons

### hgmx: Icons Source

**A site uses either the full `github.com/cogikyo/hgmx/icons` catalog or a local set in `views/icons/`.**
One glyph handler serves one icon set.
A set made by `icons add`, or any Go or templ file in `views/icons/`, counts; an empty directory does not.
The Preview site deletes `views/icons/` and uses catalog names; other sites drop the catalog import.

### hgmx: Icons

`go tool hgmx icons add <names>` copies catalog icons into `views/icons/`, and `go tool hgmx icons --help` lists the rest.
`icons.json` lists the site's icons, `svg/` and `anim/` hold editable copies, and `icons.go`, `tags.json` and `icons.sum` are generated.
Import the site's `views/icons` package and pass its `Set` to `glyph.New`; put the glyph `Head()` after the `scripts.Motion` tag.
Icons are decorative by default; in an icon-only control, name the icon with `Titled`, which sets `role="img"` and `aria-label`.
Icon commands read the catalog from the site's own module file, never `go.work`, and never write `go.mod` or `go.sum`.
See the [motion grammar](icons/GRAMMAR.md) when editing animations.

### hgmx: Icons Drift

**`check` runs the `icons --check` comparison as `hgmx/icons-drift`**, catching missing copies and stale generated files.
Run `go tool hgmx icons update` and follow each finding's fix.
If `icons.json` is missing, restore it from version control or recreate it with `icons add`.

## Routing and Server

- **`net/http.ServeMux` with method patterns** routes the site; add no router dependency.
- **Mount hgmx handlers at their full prefix**, without `http.StripPrefix`.
- **`server.Site{…}.Handler(mux)` owns composition**, with telemetry, recovery and cross-origin protection.
  - `/healthz` and the `/_v/` telemetry beacon bypass that chain but get the security headers.
  - Supply non-nil `Telemetry`; use `telemetry.Disabled` to opt out.
- **`InternalError` is fixed panic-page HTML, not the 404 page**, and recovery never renders a template.
  - It serves only before a response is committed; a later panic aborts the response.
- **Safe methods never mutate.**
- **Security headers cover every route**: the base CSP with site overrides and the other browser policies.
  - `Site.Allow` changes named Permissions-Policy entries from `()` to `(self)`; unknown names panic.
- **Use `server.New` and `server.Run(ctx, srv, hooks...)`** for the server lifecycle.
  - Hooks run in order: close a mail queue first, then `p.Shutdown`, then `pg.Close`.
  - After a drain timeout, handlers may outlive `Run`, so closing their resources can race them.

### Streams and Long-Lived Work

hgmx ships no end-to-end streaming feature: server-sent events, WebSockets and native duplex calls are each a site's own work.
Ordinary reads and writes need no socket.

- **hgmx's native RPCs are unary**, and the iOS starter's transport refuses streams.
- **A Go Connect bidirectional stream needs HTTP/2** from the client through every proxy to the handler.
- **Authorization checked when a stream connects does not stay valid.**
  - A protected stream must handle revocation and session expiry before anything relies on it.
- **Bound and cancel long-lived work, and stop it before shutdown hooks close what it uses.**
  - `http.Server.Shutdown` neither closes nor waits for hijacked connections, such as WebSockets.

### Site Main

Follow the scaffold's `cmd/server/main.go`: register flags, dispatch subcommands through `cli.Dispatch`, then parse flags and call `telemetry.Setup`.

- **`cli.Dispatch` runs before `flag.Parse`** and before opening databases, queues or telemetry.
  - Subcommands such as `migrate` and `credentials` open what they need.
- **One exit contract covers every subcommand:** `0` on success, `2` on usage errors and `1` otherwise.
- **Use `cli.NotifyContext()` in `run`**, so a first signal cancels the server and a second ends the process.

### Private Sites

A private site serves its owners and any guests it invites; Operator mode has no sign-up.
Its `auth.Host` uses `Mode: auth.Operator` with `Owners` from `auth.ParseOwners`, and leaves `Host.Google`, `Config.Google` and every `App.Google` unset.
Set `server.Site.Gate` to the `Wrap` of the gate `a.Private()` returns, and do not call `a.Mount`; the gate serves auth's routes.
The gate checks browser sessions in front of the whole mux; it is not a bearer RPC mount.
The [auth package docs](https://pkg.go.dev/github.com/cogikyo/hgmx/auth#hdr-Enrollment_and_pairing) cover enrollment, pairing and the operator commands.

- **`g.Exempt` is the only way a route answers without the gate's check**; a request it matches never reaches `mux`.
- **Without `Host.Guests`, the gate admits any user the host admits; with it, only owners.**
  - A route shared with guests is exempt and wrapped in its own `a.Require(auth.Anyone, …)`.
- **`/healthz` and the telemetry beacon stay public** outside the gate.
- **A wrapper around `Site.Handler` is outside the gate:** a path it serves itself is public, and `private.Test` does not cover it.
- **Gated responses never enter shared caches;** `auth.Require` documents the headers it rewrites.

**Sites with the same WebAuthn RP ID can share an owner's browser passkey.**
Use the site's [operator CLI](auth/cli.go) to bind a trusted registration to the local owner by email.
Every configured host must use `auth.Operator` with `Owners`, and the owner must be listed on the target origin.
Guests and native apps cannot use the shared registration.
Each database keeps its own accounts, local keys and sessions, so resetting the source does not revoke copies elsewhere.

**Pairing is standing trust.** Whoever holds the enroll requester's key or process can sign in to every site with `Config.Pair` on.
`ApprovePair` gives the browser up to 30 days from sign-in.
`ApprovePairFor` takes 1 minute to 30 days, rounded down to whole seconds.
A paired session never renews and can sign out only itself.
It cannot edit the account or its passkeys, invite guests or approve other pairings.
Turning `Pair` off refuses paired sessions while it stays off, and a later sweep deletes them; turning it back on restores any that remain.

End a pairing from another device under **Sessions** on the account page or with `Auth.RevokeSession`.
Use `Auth.SessionContext` for live streams and defer its stop call.
It stops the stream at the paired session's deadline or when this `Auth` deletes the session.
Deletes in other processes and later refusals by `Host.Allow` or `GuestAccess.Allow` do not cancel it.

**Revoke paired sessions before rolling back to a version without timed pairing.**
With `Rolling` on, the old version can revive a short pairing up to 30 days after sign-in.

**Test the gate with [`private.Test`](private/private.go)**, building auth with `auth.New(nil, nil, cfg)`.
Pass the handler `Site.Handler` returns, the gate, the host's origin and every exempt pattern, which must match `g.Patterns()`.
Each signed-out probe must reach this gate's sign-in check and get a 303 to sign-in, a 401 or a 403.

### CSP Literal

**Set site overrides in `server.Site.CSP`, a `map[string][]string`.**
Each entry replaces one base directive's sources or adds a directive; a nil map keeps the base, and CSP cannot be disabled.
For a form POST that redirects off-origin, include the destination in `form-action`; Chromium checks redirects too.
Unknown directives and unsafe source tokens panic when `Handler` is built.

```http
Content-Security-Policy: default-src 'none'; script-src 'self' https://static.cloudflareinsights.com; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; manifest-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'
```

That base covers `webapp` and hgmx's telemetry beacon.
Cloudflare's injected beacon reports to the site's own `/cdn-cgi/rum`, per [Cloudflare's FAQ](https://developers.cloudflare.com/web-analytics/faq/#what-do-i-need-to-add-to-my-content-security-policy-csp); this is not browser-verified here.

**For one response, set `Content-Security-Policy` only with `server.CSP{…}.Header()`**, which validates the same way.

## Layout

```text
site/
├── cmd/server/             # main.go, flags, credentials and command tests
├── routes/                 # URL table and HTTP handlers
├── store/                  # Store, models, queries, schema.go and init/ SQL
├── views/                  # embedded static files and page shell
│   ├── pages/<name>/       # templ and view-model types
│   └── components/<name>/  # app-specific components
├── domains/<name>/         # optional features, each shaped like the app
├── api/                    # optional Connect adapters
├── proto/                  # optional contracts
└── apps/                   # optional native apps
```

Handlers parse input, call the store and render a full page; serving never migrates.
Add `middleware/` or helper packages such as `brand/` when needed; no empty packages or DI framework.
The checks enforce placement and import direction, not the scaffold's `routes.New` signature.

### Imports: Direction

Site-internal imports point in these directions, and `main` wires them together.
Each package may also import its own layer, subject to the page restriction.

| Package                | May import                                                  |
| ---------------------- | ----------------------------------------------------------- |
| `routes`               | `middleware`, `store`, helper packages, `views`, page views |
| `api`                  | `store`, helper packages, generated `proto/...`             |
| `proto`                | `proto/...` only                                            |
| `middleware`           | `store`, helper packages                                    |
| A helper package       | Its own folder and `store`                                  |
| `store`                | `store/...`, excluding `store/migrations/...`               |
| `store/migrations`     | `store/migrations/...` only                                 |
| `views` and components | `views/...`, excluding `views/pages/...`                    |
| `views/pages/...`      | `views/...`, including other page views                     |

**Views only render:** they do not import `net/http`, routes, middleware, store or helper packages.
Standard-library and external imports remain available, except for the `net/http` and gorm restrictions.

### Imports: Domains

**A domain is a feature you can remove or move out, and everything outside `domains/` is shared.**
`domains/<name>/` repeats the app's folders, such as `routes/`, `store/` and `views/`.
A feature that needs a parent goes in that parent's own `domains/`; a `domains/` folder anywhere else is an ordinary folder.
Each package belongs to its nearest domain.

The directions above apply inside each domain, and these limits also cover tests and generated files:

- **A domain imports only itself, its parents and shared code**, and never the `routes/` or `api/` of the app or a parent.
  - Its helper packages may import any helper package within those limits.
- **Shared code never imports a domain**, except that `cmd/` and the app's `routes/` and `api/` may import any.
  - Outside tests, other shared code never imports that `routes/` or `api/`.

**`check` reads only imports.** Review by hand that a domain's SQL keeps to its [tables](#domain-tables), and that its CSS, JS and contracts sit in the app's `views/static/` and `proto/`.

### Layout: No Internal

**No `internal/` directories.** A site is a main module nobody imports, so `internal/` adds no boundary.

### Layout: No Vendor

**No `vendor/` at the site root.** Builds fetch modules from `go.mod` and `go.sum`; run `git rm -r vendor/`, then `go mod tidy`.

### Layout: No Root Go

**No `.go` or `.templ` files in the module root;** it holds repo files such as `go.mod`, `credentials.json`, `proto/` and `apps/`.
Move `package main` files to `cmd/server/` and other code to its owning package.

### Layout: Cmd

**The site program is `cmd/server/`; other commands live in `cmd/<name>/`.** Dev, migrate, credentials and deploys build `./cmd/server`.
Keep process wiring, flags and command tests beside `main.go`, and move library code out of `cmd/`.
To move an older site, `git mv` its root `package main` files there, change the ignored binary to `/server`, and point deploy builds at `./cmd/server`.

### Layout: Go Version

**Use at least hgmx's Go release**, currently `go 1.27.0`, and raise the site's `go` directive when an hgmx upgrade needs it.

## Data

### Gorm: Store Only

**Models and gorm imports stay in the app's `store/` and each domain's `store/`**, including their migrations.
`main` passes `pg.Open`'s result to `store.New` and `pg.Close` without naming a gorm type.
Test outcomes with `errors.Is` against `pg.ErrNotFound`, `pg.ErrDuplicate` or `pg.ErrForeignKey`.

The scaffold's defaults go further, though no check enforces them:

- **`store.Store` methods take `ctx` first** and query through `s.db.WithContext(ctx)`.
- **A Store method owns its transactions**; add no generic repository or transaction-passing machinery beyond [Domain Tables](#domain-tables).
  - Auth's `Config.Erase` and `GuestAccess` callbacks use the database handle auth supplies instead.
- **Raw SQL carries a one-line reason**, and timestamps use `timestamptz`.

**Only the outermost transaction commits.** A nested gorm `Transaction` is a savepoint, and the outer rollback undoes it.
Start no external effect of the write, such as its mail or a call to another service, before the outer commit, and none after a rollback.
Logging or reporting the failure itself is not such an effect.
After commit, a notification prompts readers to reread through their own authorization; it carries no data they could not read.
`mail.Queue` and in-process hints are not durable, since a full queue drops messages and delivery has no retry.
Postgres `NOTIFY` sent inside the transaction is delivered only on commit.

### Gorm: No Global

**Keep `*gorm.DB` in `store.Store`, not a package variable**, so ownership and test isolation stay visible; test files are exempt.

### Domain Tables

- **Name a domain's tables after it** with `TableName`, such as `shop_orders`.
- **Foreign keys and joins reach only its own tables, its parents' and shared ones**, meaning the app store's, auth's and [`files`](#files).
  - A shared table never references a domain's.
- **Keep work that must commit together in one domain.**
  - For a shared record, the shared store exports a function that takes the domain's transaction.

### Column Types and Queries

`go doc -all github.com/cogikyo/hgmx/pg` documents the IDs, JSON, enums, paging, search and sorting helpers.
These behaviours most often surprise:

- **`pg.JSON[T]` does not preserve SQL NULL**; use it on `NOT NULL DEFAULT` columns.
- **Register current `pg.Enum` values in `Schema.Enums`**, which `migrate.Run` commits before models.
- **`db.Where("x IN ?", vs)` with an empty slice** produces `IN (NULL)` and matches no rows.

### Files

**Store every upload with hgmx's `files` package**, which keeps bytes in S3 or a development folder and facts in Postgres.
`go doc -all github.com/cogikyo/hgmx/files` covers settings, `Save` for forms with several files, and wiring `Schema`, `KeyIDCredential`, `SecretCredential`, `Open`, `Mount` and `Close`.

```go
type Photo struct { // In store/.
	ID     pg.ID
	FileID pg.ID `gorm:"not null;index"`
	File   files.File
}

f, err := photos.Upload(w, r, "photo")
err = tx.Create(&Photo{ID: pg.NewID(), File: f}).Error // Records the file and its link together.
photo, err := st.Photo(ctx, id, user.ID)               // Finds only a photo that this user may see.
photos.Serve(w, r, photo.File)
```

- **Use a `Private` store unless anyone may see every file.**
- **Delete the link, then its `files.File`, in one transaction**; Postgres refuses while anything still links to it.
- **Give public files their own origin**, where the CDN adds `X-Content-Type-Options: nosniff`.
- **In the [CSP](#csp-literal), list that origin only under `img-src` and `media-src`**, never `script-src`.
  - Private audio and video need `media-src 'self'`.
- **Cloudflare refuses request bodies over 100 MB** on its Free and Pro plans, whatever limit the store sets.

## Migrations

### Gorm: No AutoMigrate

**Sites call `migrate.Run`, never `AutoMigrate` directly or migrations at server startup.**
GORM models and tags define the target schema.

**A site on the deprecated step path switches when all of these hold:**

- Its deployment runs `migrate up` before switching releases, as the [Deploy Contract](#deploy-contract) describes.
- Its live tables match its models, or `init/pre` SQL makes them match.
- A site with its own models pins hgmx v0.10.0-beta.3 or later, where `up` refuses tables that drift from models.

### Register a Schema

Export `Schema` from `store/schema.go` as a `migrate.Schema` with a unique `Name`, current `Enums` and all `Models`.
Register `migrate.Run(auth.Schema, store.Schema)` under `"migrate"` in `cli.Dispatch`, putting library schemas first.
Each domain's store exports its own `Schema`; register them after the shared ones, parents before children.
`Up` refuses a table that two schemas both register, or that GORM would migrate from a different Go type in each.
GORM can also migrate the models that belongs-to and many-to-many fields reach, but not those of has-one or has-many fields.
`Run` opens a pool from `PG*` env and accepts only `up`; a caller that holds a pool calls `migrate.Up`.
Both refuse to run without `PGDATABASE`.
Put SQL in `store/init/pre/*.sql` or `store/init/post/*.sql`, embed `init` and set `Init`; omit both when there are no files.

### Run Order and Init SQL

One connection holds an advisory lock across two transactions, each with a 5-second `lock_timeout`.
The first commits every schema's enums, and those labels survive a later failure.
The second runs each schema's pre files, AutoMigrate and post files in order, then the model comparison; a refusal rolls it back.

- **Every init file runs on every `up`**, in filename order within its phase, so its SQL must be idempotent.
- **Init SQL runs inside the transaction:** no `CONCURRENTLY`, `COMMIT` or `ROLLBACK`, and leave `search_path` alone.
  - A file that commits can persist changes before `Up` reports it.
- **Model table names carry no schema.** `Up` refuses a schema-qualified name before any DDL.
- **The database role needs `CREATE`**, because `Up` builds and rolls back a scratch schema named `hgmx_models`.

### Model Changes

**`Up` guards model changes twice, and neither guard covers destructive init SQL.**

1. Around each AutoMigrate, an existing table may gain only nullable columns and non-unique indexes; anything else refuses.
2. After the last post file, the models built in the scratch schema must match the live tables.
   Each modelled column, constraint and index must exist with the same definition, and each live column needs a field.

The second guard passes unmodelled tables, constraints and indexes, and columns tagged `-:migration`.
It catches changes GORM silently skips, such as `not null` added to an existing column.

**Make every other change in an `init/pre` file and give the model the matching tag**, so fresh databases get the same shape.

- Use `ALTER TABLE IF EXISTS`, so the file does nothing before the table exists.
- For a changed CHECK, index or foreign key, drop the old object `IF EXISTS` and add the new one under the tag's name.
- Preserve any data a rename needs before dropping the old shape.
- When a pre file renames a table, it also renames the primary key, owned sequence and every name derived from the table.
- Delete the fix-up file once every database has crossed the change.

Generated names follow Postgres defaults up to 63 bytes; a longer name is clipped with a hash suffix, unlike Postgres.
Use post files for work that needs the migrated tables, such as cross-package foreign keys or seeds.

### Migrate: No Live Models

**A deprecated step migration never imports live models.**
A step replays against the schema of its own time, and models change later, so a step that reads them breaks fresh databases.
Declare the columns the step needs inside it, or write SQL.
`migrate.Step`, `Track`, `Command` and `auth.Track` still work for sites that have not switched; keep applied steps unchanged, and remove `store/migrations` after the switch.

### Deploy Contract

**Only the deployment's migrate phase migrates production; a site runs no migration when it starts.**
For a release that changes a site with `runtime.migrate = true`, kiln stops its running units and runs the new release's `<site> migrate up` before switching.
It dumps an existing database with `pg_dump -Fc` first; a database that did not exist is created without a dump.
If the phase fails, kiln tries to restart the stopped units and keeps the old release, but the database may already have changed; kiln restores no database.
A hand deploy that moves a migrate site's release must repeat the stop, dump and migrate steps.

**A kiln park is a hold, not a schema review.**
With parking on, the default for migrate sites, kiln parks a release whose migrations, SQL files or hgmx requirement changed until someone acks it.
A site with `runtime.park = false` ships those changes unparked, and previews never park.

**Production never runs `down`; rollback reverts binaries only.**
**Expand, then contract:** add schema the old binary tolerates, deploy code that uses it, and remove old schema only after no binary needs it.
Committed enum labels, a successful `up` or applied legacy steps survive a later failure, so each resulting schema must serve the rollback binary.

**Rolling back past these releases weakens auth; recover by deploying forward:**

- With auth schema v5 live, v0.3.0 or older accepts a copied native token as a browser cookie.
- A binary before multi-host sessions skips host binding and `Host.Allow`, and its sign-out-others reaches sibling hosts.
- Auth v4 refuses sessions without an origin, so crossing it signs everyone out.
  - Under a running older binary, each cached `SELECT *` or `RETURNING *` fails once per pooled connection.
- After Google identities exist, recover accounts with the current binary's `auth reset`; an older one leaves linked Google accounts in place.

`auth reset <who>` is recovery, not sign-out: it unlinks Google and revokes that user's passkeys, sessions, codes, links and approved pairings on every host.

### Removing a Domain

1. Delete its folder, its `Schema` registration and every other use of it, then deploy; `up` leaves its tables alone.
2. A release later, once no binary needs them and kiln can't undo step 1, drop its tables and enums with `DROP … IF EXISTS` in the app store's `init/pre`, which its `Schema.Init` must embed.
   - Kiln can't undo step 1 once `cogictl fleet wait` has succeeded and `cogictl kiln status <site>` says `tip is live`.

## Commands

### Layout: No Justfile

**No justfile anywhere.** Run hgmx commands from the site's module root; `go tool hgmx help` lists them.
`check` runs contract, generation, pin, rule, credentials, format, vet, build and test stages, and stops at the first failure.
It never writes fixes into the site, though Go and its generators may fill their caches.

**A skipped check is not a pass.** Report each one with what it left unproven:

- `hgmx-latest` warns and skips when its remote lookup fails, including offline.
- Database tests skip when `initdb` or `pg_ctl` is missing or the Unix socket cannot bind, unless `HGMX_PGTEST=require`.
- `--skip android,ios` omits those platforms' generation and pins, and `check` then exits nonzero.
- `check` never runs live credential checks or compiles native apps.

### hgmx: Latest

**A site follows hgmx master unless `go.mod` declares `//hgmx:ring public` (newest tag) or the site has a dedicated branch.**
The newest tag is the highest canonical semver tag, prereleases included; tags with build metadata are ignored.
An internal site fails unless `go.mod` pins master's commit; a public site fails on a pseudo-version or anything below the newest tag.
A dedicated-branch site fails unless `go.mod` pins a pseudo-version whose revision matches the branch tip (never tags, older commits, or master), or if a successful lookup does not find the branch.
An hgmx `replace` in `go.mod` fails this rule; develop against a local checkout with `go.work` instead.
If `go.mod` requires hgmx more than once, delete the extra requirement by hand; `go mod tidy` keeps the highest.

`go tool hgmx update` runs `go get -tool github.com/cogikyo/hgmx/cmd/hgmx@<target>`, `go mod tidy` and `go tool hgmx skills`, and refuses an hgmx `replace`.
It moves the site's pin, so run it as an approved change rather than a side effect of other work.

**A successful update does not prove the site is current.**
On master and the public ring, it logs the resulting version without comparing it with the target; on a dedicated branch, it restores `go.mod` and `go.sum` and fails if the resolved pin is not a pseudo-version for the branch tip's revision.
A public site already at or above the newest tag keeps `go.mod`, so a pseudo-version there still fails this rule.
A failed skill sync leaves the module bump in place; rerun update or `go tool hgmx skills`.
Read the version in `go.mod`, run `go tool hgmx gen` if templ changed, then run `go tool hgmx check`.

### hgmx: Ring

**A site declares its ring with one comment line above the `module` line in `go.mod`.**
The line is exactly `//hgmx:ring public` or `//hgmx:ring internal`, apart from surrounding spaces.
It may sit among other comment lines above `module`, but no blank line may separate it from `module`.
Without `hgmx:ring` text, a site follows master, except `github.com/cogikyo/alrodriguez.studio`, which follows `refs/heads/alrodriguez-studio` unless it sets an explicit `public` or `internal` ring line.
A public site pins only tags.
Any other `hgmx:ring` text is a finding `//hgmx:ignore` cannot silence, and `update` refuses to run.
The line sits above `module` because `go get` and `go mod tidy` keep comments there; a public site that lost it would fall back to its module's default target.
A site whose pin predates ring support makes its first move with `go run github.com/cogikyo/hgmx/cmd/hgmx@<tag> update`, since its own `update` would move it to master.
`github.com/cogikyo/alrodriguez.studio` moves onto its branch with `GOWORK=off go run github.com/cogikyo/hgmx/cmd/hgmx@alrodriguez-studio update`; never rewrite `alrodriguez-studio` once published (land shop work linearly and cherry-pick master fixes onto it).
Holding a site back is fleet policy, not a ring, and a held site's own `check` still reports it behind.

### hgmx: Tool

**Declare `tool github.com/cogikyo/hgmx/cmd/hgmx` in `go.mod` and use `go tool hgmx`**, so the library and CLI share one version.
For a first install, run `go get -tool github.com/cogikyo/hgmx/cmd/hgmx@master`, or `@<newest tag>` on the public ring.

### Module Selection

**The caller's `go.work` selects which hgmx `go tool hgmx` runs; only some child Go commands turn the workspace off.**
`check` runs its package loading, vet, build and test with `GOWORK=off` and `-mod=readonly`; other `GOFLAGS` still apply.
`update` runs `go get` and `go mod tidy` with `GOWORK=off` and `GOFLAGS=-mod=mod`; `dev` and `migrate` keep the caller's workspace.

**A `go.work` that includes a local hgmx checkout is for developing hgmx.**
Under it, `go list -m` and `go tool hgmx` resolve to the checkout, including the templ version that `gen` and `fmt` compile in.
Invoke the pinned tool as `GOWORK=off go tool hgmx …`, read conventions with `GOWORK=off`, and run a final `GOWORK=off go tool hgmx check` before handing off.

### hgmx: Skills

**Each site commits the agent skills of its pinned hgmx, unedited.**
`go tool hgmx skills` writes them to `.agents/skills/<name>/` with SHA-256 fingerprints in `hgmx.sum`, and links `.claude/skills/<name>` when `.claude/` exists.
`update` runs it after the module bump, and the `hgmx-skills` rule reports missing, stale, edited or dropped copies and broken links.
Put site-specific guidance in `SITE.md` beside a skill; hgmx never writes or removes it, and its rules override the skill.
Sync stops on an edited managed file or a conflicting unowned file; move the change into `SITE.md`, delete the file and rerun.

### hgmx: Credentials

**Declare credentials unconditionally in a site-owned `credential.Registry`**, with conditions that match the site's runtime branches.
Dispatch the `credentials` subcommand to `credential.Run` with the server's FlagSet; the manifest accepts only string and bool flags.
Run `go tool hgmx credentials` after changing declarations or flags, and commit `credentials.json`, even for a site with no secrets.
It holds metadata, never secret values; `check` compares it byte for byte, and cogictl uses it to select deployment secrets.

`go tool hgmx credentials check` runs live SMTP and Google client checks without printing secrets.
SMTP sends no mail, and Google success proves token-endpoint client authentication, not browser sign-in.

## Native Apps

**Go owns permissions and business state; native code owns presentation.**
The website keeps using HTML; only native apps call the Connect API.
The [Connect skill](skills/hgmx-connect/SKILL.md) covers contracts and generation, and the [iOS](skills/hgmx-ios/SKILL.md) and [Android](skills/hgmx-android/SKILL.md) skills cover the clients.

### Serving an App API

The Connect skill covers contract layout and service wiring; these rules guard the server side.

- **Register native clients in `Host.Apps`** under their HTTPS API origin; never move an app ID to another host or platform.
- **Mount through `api.Mount(mux)`**, which rejects procedures without an access policy; direct Connect mounting bypasses auth's checks.
  - Set `server.Site.RPC` to `api.Server()` for RPC-aware recovery.
- **RPC accepts native bearers, never browser cookies**, and requires `HGMX-App-ID` and `HGMX-App-Build` on every call.
- **Keep `PageVersion` and other HTML-only middleware on browser handlers.**
- **Within a supported API major, keep changes additive**; schema checks cannot catch stricter validation.
- **Set `Config.Erase` when account deletion must clean site data**; it runs in auth's transaction, so an error rolls back both.

### App Generation and Checks

**Adopt each native starter once with `go tool hgmx init apps android` or `ios`;** the copy is then site code.
Adoption refuses an existing destination and configures no signing, server registrations or provider consoles; the platform skills list its flags.
A `proto/` or native platform directory turns on contract generation alongside templ and CSS.

- **`gen` deletes any file in the mobile output directories without a generated counterpart**, so keep handwritten files out.
- **Generation runs hgmx's pinned chain**, with no site Buf tool or remote plugins.
  - Android needs JDK 21 on PATH.
  - iOS needs a Mac with Swift 6.2+, locally or over batch-mode SSH to `HGMX_MAC`, which defaults to `neumann`.
  - Missing tools or an unreachable Mac fail `gen` and `check`.
- **`check` compares contracts and pins but compiles no native app**; run platform builds separately.

### App Release Baselines

**`apps/compatibility.json` records installed-client baselines, not the hgmx version.**
Adoption creates it with `base` set to `origin/master` and an empty `releases` list, which skips breaking checks.
Each released build records `platform`, `build`, the full schema `commit` and supported API `majors`.
With releases recorded, `check` runs Buf breaking checks against each release commit and the merge-base with `base`.
Missing history fails; fetch it rather than removing a release record.

**Retained-client checks are not built, so recording any release makes `check` fail.**
Build those checks before the first store release is recorded; never leave a shipped app marked unreleased to get a green check.

### App Launch Requirements

**Each business that owns an iPhone app's content enrolls in the Apple Developer Program and submits under its own account.**
[App Review guideline 4.2.6](https://developer.apple.com/app-store/review/guidelines/#minimum-functionality) rejects template-built apps unless the content provider submits them.
The business invites a developer such as cogikyo as Admin or App Manager; see Apple's [contract-developer guidance](https://developer.apple.com/support/enrollment/#contract-developers).

**Neither starter is ready for buyer launch.**
Launch needs Apple sign-in or linking, Apple token revocation on deletion, declared server credentials, in-app account deletion with site-data cleanup, and store review.
Prove cleanup and any required retention against the site's real data; a website link or local sign-out is not enough.
Passkeys need the platform association served from the RP host and proof on physical devices; the platform skills list the steps.
Report generation, native builds, live calls, device checks and store readiness separately.

## Env

Each package's godoc lists its exact variables and fallbacks.

- **`PGHOST`, `PGDATABASE`, `PGUSER`** and other libpq `PG*` settings configure Postgres; there is no URL variable.
  - `pg.Open` opens a lazy pool of up to 5 connections; call `pg.Ping` to require connectivity at startup.
- **`OTEL_*`** configures OTLP HTTP/protobuf export; an unset endpoint disables export but keeps local logs.
- **`HGMX_TRUSTED_PROXY`** is the IP or CIDR allowed to supply `CF-Connecting-IP`; invalid values stop startup.
- **Credentials** read `$CREDENTIALS_DIRECTORY/<name>` first, then an `HGMX_*` fallback.
  - Give each site its own `auth-key` of at least 32 bytes.
- **`HGMX_ENROLL_ORIGIN` and `HGMX_ENROLL_PUBLIC_KEY`** turn on a private site's enrollment; set both or neither.
  - The requester lists its target sites in `HGMX_ENROLL_SITES`, read by `auth.EnrollerFromEnv`.
- **`HGMX_SMTP_HOST`, `HGMX_SMTP_USER`, `HGMX_SMTP_FROM`** configure `mail.FromEnv`, over implicit TLS on port 465.
  - Cloudflare Email Sending uses host `smtp.mx.cloudflare.net`, user `api_token` and a sender on `mail.<domain>`.

## Tests

**The scaffold's `routes.TestNew` builds the mux**, so a missing static file or a pattern conflict fails `check`.

**Use `pgtest.Open(t)` for database tests.** Each call gets a fresh database and role, cleaned up with the test.
Put `initdb` and `pg_ctl` on PATH; set `HGMX_PGTEST=require` to fail instead of skip, as CI does.
The shared cluster's socket path must fit within 107 bytes; set a shorter `TMPDIR` if needed.

## Logging and Exit

### slog: Context

**Use slog's `*Context` methods when a context or request is in scope**, passing `ctx` or `r.Context()`.
The record then carries the trace and span IDs of a recording span.

### Exit: Main Only

**Only `main` may call `os.Exit` or `log.Fatal*`; `TestMain` is also allowed.** Return errors elsewhere so cleanup and graceful shutdown run.

### hgmx: Ignore

**An exception names its rule and reason:** put `//hgmx:ignore <rule> <reason>` on the finding's line or the line above.
For findings in generated templ code, put the ignore on the `.templ` source line, not in `_templ.go`.
A missing reason, unknown rule or unused ignore is a finding; remove the directive when its finding goes away.
