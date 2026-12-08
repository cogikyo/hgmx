# Site Conventions

These are the default ways my Go sites do each common job.
Read this page instead of copying an older site.
A rule holds unless its own text names an exception.

## Hypermedia Model

- **The server owns all state that matters.** HTML carries that state and the available actions.
  - Client JS holds only client-only state, such as open or closed and animation phase.
- **Every address-bar URL returns a complete page** when requested directly.
  - htmx 4 refetches pages on Back and Forward instead of keeping snapshots, so this is required.
- **A route is a resource, and its state lives in the URL.**
  - Search uses the page route itself, as shown below, not a separate fragment route.
- **Invalid input** re-renders the full page with the error and status 422, never bare text.
- **The server renders UI state it knows**, such as the active nav link, selection and counts.
  - JS never reconciles it; the server writes `aria-current="page"` and the like.
- **No JSON API** feeds browser rendering, and no route negotiates between JSON and HTML.

**Search-as-you-type** filters the page in place.
`GET /items?q=` renders the filtered full page, so reload and share keep the query.
This spelling was measured with htmx 4.0.0 in Chromium and Firefox, under the boost from [Navigation](#navigation).
It relies on `scripts.Navigation`, described there.

```html
<form action="/items" role="search">
  <input
    type="search"
    name="q"
    value="…"
    hx-get="/items"
    hx-trigger="input changed delay:200ms"
    hx-select="#items"
    hx-target="#results"
    hx-swap="innerHTML"
    hx-sync="queue last"
    hx-select-oob=""
    hx-replace-url="true"
  />
</form>
<section id="results"><div id="items">…</div></section>
```

- **Target a stable wrapper** (`#results`, `innerHTML`) and select the inner list (`#items`).
  - htmx 4.0.0 resolves a queued request's target when it fires.
  - A swapped-out target leaves the next response in a detached node, a stale list under the new URL.
- **`hx-sync="queue last"`** keeps the newest keystroke while a search is in flight.
- **`hx-select-oob=""`:** without it, the inherited body value re-morphs the nav on every keystroke.
  - Any value on the element overrides the inherited one.
- **`hx-replace-url`:** without it, the URL doesn't update.
  - `hx-push-url` would add a history entry per keystroke.
- **The form is the fallback:** Enter submits it through the boost.
  - With JS off, the plain form GET filters the page.

## Navigation

Every page route returns the full page, and htmx picks what to swap.
This spelling was verified with htmx 4.0.0 in Chromium and Firefox; WebKit is untested.

```templ
<body
  hx-boost:inherited={ scripts.Boost }
  hx-select-oob:inherited="#nav-links:outerMorph"
  hx-config:inherited={ server.VersionConfig(version) }
>
  <nav id="nav">
    …
    <ul id="nav-links">
      <!-- server-rendered aria-current -->
    </ul>
  </nav>
  <main id="main" hx-history-elt>…</main>
</body>
```

```css
#main {
  view-transition-name: main;
}
:root {
  view-transition-name: none;
}
::view-transition {
  pointer-events: none;
}
::view-transition-group(main),
::view-transition-old(main),
::view-transition-new(main) {
  animation-duration: 120ms;
}
```

**Use it this way:**

- **Links are plain `<a href>`**, so they work without JS and get boosted.
  - Use explicit `hx-get` and `hx-target` only where a link behaves differently from navigation.
  - Don't put `hx-get` with `hx-push-url` on nav links.
- **Handlers always return the full page:** no `HX-Request` branch, no `Vary`, no partial template.
- **The body takes no `hx-sync`** when loading `scripts.Navigation`.
- **Leave `view-transition-name` off `#main`** if fixed or positioned layers must interleave with its content.
  The name creates a stacking context even outside transitions, so overlays can block links.
  With the root name also off, boost crossfades nothing visible.
- **Version reloads pair `server.VersionConfig` with `server.PageVersion`.**
  - Emit `server.VersionConfig(version)` on `<body>` and wrap page handlers with `PageVersion`.
  - A GET or HEAD carrying a different build version gets a full reload; requests without the header pass through.
  - `scripts.Navigation` re-sends the config headers on history restores.
  - With `Site.Gate` set, `Site.Handler` wraps the gate in `PageVersion` with `Site.Version`, which covers every page, `/auth/*` included.
  - Without a gate, `a.Mount` adds `/auth/*` without `PageVersion`, so per-route wrappers miss those pages.
    On browser-only sites, wrap the root handler returned by `Site.Handler` with `PageVersion` to cover them too.
- **Per-page regions outside `#main`**, such as a breadcrumb, are listed in `hx-select-oob` and morphed.
  - Morph only regions whose attributes only the server writes.
  - Morph strips classes and inline styles that JS set.
- **Persistent elements outside `#main`** keep their DOM node and JS state across clicks, Back and Forward.
  - Examples are a nav controller, Motion state, or a background canvas.
  - The page ground stays out of the boosted layout; see [Shared UI](#hgmx-shared-ui).
- **Validation and 404 pages use the full layout.** htmx 4 selects their `#main` as on success.
  - Recovery serves fixed `InternalError` HTML for a 500; hgmx's default has no nav.
  - A boosted 500 leaves the previous page marked in the nav; this is accepted.
- **Links to non-page responses** get `hx-boost="false"` or `download`; otherwise `#main` ends up empty.
  - These include feeds, PDFs, `/healthz`, downloads and pages without `#main`.
- **Sign-in loads as a full page.** Auth answers a signed-out htmx request or history restore with 204 and `HX-Redirect`.
  - `next` is the request URL for a boosted GET or a restore, and the current page for other htmx requests.
  - htmx requests and restores of the sign-in page itself also load it fully.
  - Sites need no reload middleware of their own.
- **Inheritance is explicit in htmx 4:** add `:inherited` on purpose and expect nothing implicit.

**Load `scripts.Navigation` for the boost.**
Its implementation is [scripts/hgmx.js](scripts/hgmx.js).
In htmx 4.0.0, it drops a response once its body arrives if its source left the page or its request was aborted.
It also drops an older navigation response when a newer navigation has started, ordered by trigger time.
This happens before redirects, history, title or swap; a newer navigation alone does not cancel widget responses.
After a navigation swap, focus moves to the main heading or `main`, unless already inside `main`.

**`hx-sync` cannot replace this:**

- **`body:replace` loses track from the third request:** an aborted request's cleanup frees the queue slot.
- **Widgets without their own `hx-sync`** share the body queue and abort each other.
- **Each abort logs `htmx:error`.**
- **The preload promise ignores the abort signal.**

**Each part of the spelling prevents a measured failure:**

- **`innerHTML strip`:** plain `innerHTML` nests `<main>` in `<main>`.
  - `innerMorph` throws `HierarchyRequestError`.
  - Morphing `#main` strips JS-set attributes and carries listeners across pages.
- **`show:top showTarget:body`:** the boost default scrolls `#main` under a sticky nav.
  - `show:window:top` isn't parsed; `scroll-margin-top` on `#main` also works.
- **`hx-select-oob` on `<body>`:** Back and Forward re-request from `[hx-history-elt]`, which inherits from `<body>`.
  - Placed on the nav or inside the boost value, it leaves the nav stale after Back.
- **Root crossfade off:** otherwise the nav ghosts mid-transition.
- **No `hx-push-url:inherited` on `<body>`:** restores then push new entries and destroy Forward.

**Costs:** each navigation fetches the whole page.
Inline scripts in `#main` run on every swap, restores included, which is why [Scripting](#scripting) bans them.
Text typed into an input in `#main` during a navigation is lost.

The htmx 4.0.0 source differs from its docs.
Boosted swaps default to `config.defaultSwap` (`innerHTML`), not `outerSync`.
Restores always use `outerSync` and send no `HX-Request` or `HX-Target`.
Preload requests never carry `HX-Request-Type`.

**Fragments are a fallback** for a site that truly needs them: use explicit `hx-get` with `hx-preload`, branch on `HX-Target: main#main` with `Vary: HX-Target`.
Never branch on `HX-Request-Type`; preload requests lack it, so the full page would land inside `#main`.

### htmx: Boost

**Use `hx-boost:inherited={ scripts.Boost }` with `scripts.Navigation`.**
The shared value keeps navigation settings in step with hgmx.
The `htmx/boost` check rejects literal boost values, including string expressions, except `"false"` to opt out.

## Prefetch and Transitions

- **htmx sites load `scripts.Navigation`**, which includes htmx and hx-preload.
  - It preloads boosted anchors on mousedown and touchstart and reuses the response for 5 s.
  - Plain links need no preload attributes.
- **Don't add Speculation Rules** to links hx-preload covers: they fetch twice, with no documented shared cache.
- **Sites without htmx add no prefetch** while they have only a page or two.
  - When such a site grows pages, it sends a `Speculation-Rules` response header.
  - Inline rules would need `'inline-speculation-rules'` in the CSP.
  - It also adds `@view-transition { navigation: auto; }`.
- **Only `#main` animates**, and the root animation is off.
  - `#main` carries `view-transition-name` unless the stacking exception in [Navigation](#navigation) applies.
- **Page transitions take 120 ms**, and reduced motion turns them off through `scripts.Navigation`, which checks each swap.
- **Function never depends on animation.**
- **Motion handles choreographed component animation**, such as a logo, menu or icons.
  - View transitions handle page-to-page changes; the two don't overlap.

## Scripting

- **hyperscript** covers small, local behaviour next to its markup.
  - Examples are toggles, dismissal, event relays (`send hovered to …`), timed classes and event waits.
  - Repeated logic becomes a `behavior` in a `._hs` file, attached with `install`.
- **JS modules** cover widgets with real logic, such as a scroll controller or Motion choreography.
  - They live in `.js` files served through `static`, whose set-hash URLs keep relative imports working.

### templ: No Inline JS

- **No inline scripts:** no inline modules, classic scripts, importmaps or `templ.Raw("<script>…")`.
  - Inline scripts rerun on every swap; external modules evaluate once and cache.
  - hgmx's base CSP blocks inline JS.
  - Data scripts (`application/json`, `application/ld+json`) and `text/hyperscript` are allowed.
- **Module JS is idempotent across swaps.**
  - Delegate events on `document`, or initialise from `htmx:after:process`.
  - Don't guard with `data-*` "ready" markers; morph removes attributes the server didn't send.
- **One runtime per responsibility:** no `hx-live` or Alpine next to hyperscript.
- **No handler attributes:** no `on*=`, `hx-on`, `hx-on:` or `hx-on-`, including `data-hx-on` forms.
  - They evaluate code, which strict CSP blocks; hyperscript `_=` is allowed.
- **No templ `script` templates**; they are legacy.

## templ

- **Components take ordinary parameters**; a page takes one view-model struct built by its handler.
  - No mandatory Props struct and no style or customisation interfaces.
- **Wrappers use `{ children... }`**; named slots are `templ.Component` parameters.
- **Pass-through attributes** (`aria-*`, `data-*`, `hx-*`) arrive as a `templ.Attributes` spread.
- **Dynamic URLs in `hx-*` attributes** go through `templ.URL`.
- **Data for JS** goes in `data-*` attributes or `templ.JSONScript`.
- **Context carries only request-scoped values**, such as the current path or user, read through typed getters.
  - Process constants such as the build version are package variables set once at startup.
- **No templ `css` components**; Tailwind owns site styling, and [the ui sheet](#hgmx-shared-ui) styles shared UI.
- **Render pages with `render.HTML`**, buffered with an ETag and conditional handling for 200 GET and HEAD responses.
  - On a render error, return if the request was cancelled; otherwise panic into recovery.
  - Stream only for a measured need.
- **Generated templ and CSS are committed**, and regenerated and checked before each commit.
  - Run `go tool hgmx gen`; `go tool hgmx check` checks generation and formatting without writing.

### templ: Version

- **The site's required templ version equals hgmx's compiled-in version.** `go tool hgmx init` sets it in `go.mod`.
  - `go tool hgmx check` reports a mismatch and the command that fixes it.
- **hgmx runs templ generation and formatting in-process.** Use `go tool hgmx gen`, `go tool hgmx dev` and `go tool hgmx fmt`.
  - Sites add no templ `tool` line and do not run `go run templ@version`.

## Tailwind v4

- **Standalone CLI 4.3.4** with one input, `main.css`.
  - It starts with `@import "tailwindcss" source(none);` plus explicit `@source` for `**/*.templ` and `**/*.go`.
- **Palette sites** import `palette` CSS output, which defines `:root` shades and `@theme` tokens.
  - Generate from one hex seed.
  - Copied components use semantic utilities only.
- **Single-brand sites** without generated palettes use brand-named `@theme` tokens.
  - Semantic names would only add indirection there.
- **Each colour has one definition.** JS reads tokens with `getComputedStyle` instead of repeating hex values.
  - The [ui sheet](#hgmx-shared-ui) is the exception: its profile renders its own colours.
- **Classes built in Go are complete literals** chosen by map or branch, so Tailwind's scan finds them.
  - Class lists use templ's list form, never `+` concatenation.

```templ
var sizes = map[Size]string{
	Small: "px-2 py-1 text-sm",
	Large: "px-4 py-2 text-base",
}

templ Button(size Size, active bool, attrs templ.Attributes) {
	<button class={ "rounded-md", sizes[size], templ.KV("ring-2", active) } { attrs... }>
		{ children... }
	</button>
}
```

- **No safelist:** data-driven colours render from the value itself, as an SVG `fill` or a `style`.
  - A `style` attribute needs a `Site.CSP` override: `"style-src-attr": {"'unsafe-inline'"}`.
- **No tailwind-merge.** Components expose typed variants instead of accepting override classes.
  - A caller's extra classes must not conflict with the component's own.
- **`@layer components`** is only for single-element patterns or HTML you don't author.
  - Rendered markdown is one example of HTML you don't author.
- **Use `@apply` rarely.**
- **Load the typography plugin** only where `prose` is used.

## Routing and Server

- **`net/http.ServeMux` with method patterns** routes a 5–20 page site; no router dependency.
- **Mount hgmx handlers at their full prefix**, without `http.StripPrefix`.

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /{$}", home)
mux.HandleFunc("GET /docs", docs)
mux.HandleFunc("GET /docs/{path...}", doc)
mux.HandleFunc("GET /items", items) // ?q= search uses the page route
mux.HandleFunc("GET /items/{name}", item)
mux.Handle("/static/", assets)
mux.Handle("GET /favicon.ico", assets.File("favicon/favicon.ico"))
mux.Handle(scripts.Path, js)
mux.Handle(webapp.Path, app)
```

- **`server.Site{Version, CSP, Allow, InternalError, Telemetry, RPC, Gate}.Handler(mux)` owns composition.**
  - Application routes run telemetry, recovery and `http.CrossOriginProtection` before the mux.
  - `/healthz` and the `/_v/` beacon bypass that application chain; the beacon mounts only when telemetry is enabled.
  - Supply non-nil `Telemetry`; use `telemetry.Disabled` to opt out of telemetry.
- **`InternalError` is fixed panic-page HTML, not the 404 page.**
  Empty uses hgmx's default; recovery never renders a template.
  - It sends 500 with `no-store` and an accurate `Content-Length`, with no body for HEAD.
  - The application's mux owns its 404 page.
- **Safe methods never mutate.** Cross-origin protection guards the application routes.
- **Security headers cover every route**, including `/healthz` and the mounted `/_v/` beacon.
  - `server.Site` sets hgmx's base CSP with site overrides, `nosniff`, referrer and permissions policies, and opener isolation.
- **`Site.Allow []string`** changes named default Permissions-Policy entries from `()` to `(self)`.
  - Unknown names panic when `Handler` is built.
  - Supported names are `accelerometer`, `browsing-topics`, `camera`, `geolocation`, `gyroscope`, `magnetometer`, `microphone`, `payment` and `usb`.
- **Use `server.New` and `server.Run(ctx, srv, hooks...)`** for the server lifecycle.
  - `New` sets header and idle timeouts; read and write timeouts stay unset for uploads and streams.
  - `Run` drains for up to 5 seconds, then closes on drain failure and runs shutdown hooks.
  - All hooks share a context ending 8 seconds after shutdown starts; after bind failure they get the full 8 seconds.
  - After a drain timeout, handlers may outlive `Run`; closing their resources can race them.
- **`telemetry.Setup(local)`** calls `telemetry.FromEnv(local)`, sets `slog`'s default logger, and logs invalid configuration while leaving export disabled.
  - `FromEnv` never returns nil; local logs and access lines still work without export.
  - Export is OTLP HTTP/protobuf, configured by supported `OTEL_*` environment variables.
  - Pass `p.Shutdown`, then `func(ctx context.Context) error { return pg.Close(ctx, db) }` to `server.Run`.
  - `Shutdown` logs dropped telemetry and returns nil if the final export fails or times out.
- **`server.Site` serves `/healthz` as `ok <version>`** with `no-store`; set the build version via `-X main.version`.

### Site Main

Register server flags, dispatch subcommands through `cli.Dispatch`, then parse flags and set up telemetry:

```go
func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	dir := flag.String("static", "", "serve /static/ from this directory instead of the embedded files")
	if code, ok := cli.Dispatch(cli.Commands{
		"credentials": credential.Run(&secrets, flag.CommandLine, nil),
		"migrate":     migrate.Run(store.Schema),
	}); ok {
		os.Exit(code)
	}
	flag.Parse()

	p := telemetry.Setup(slog.NewTextHandler(os.Stderr, nil))
	if err := run(p, *addr, *dir); err != nil {
		p.Logger().Error("exit", "err", err)
		os.Exit(1)
	}
}
```

- **One exit contract covers every subcommand:** `0` on success, `2` on usage errors (`cli.ErrUsage` or `cli.Usage`), and `1` on other errors.
- **`cli.Dispatch` runs before `flag.Parse`** and before opening serving databases, queues or telemetry; subcommands such as `migrate` open what they need.
  - When `os.Args[1]` is absent or starts with `-`, it returns `ok == false` and serving proceeds.
  - An unknown first word prints a usage error to stderr and exits `2` instead of starting the server.
  - Commands receive `cli.NotifyContext()` and a text `slog` default on stderr.
  - Errors returned to `Dispatch` print plainly for usage errors and log otherwise; invalid flags after `credentials check --` exit directly under `flag.CommandLine`'s `ExitOnError`.
- **Use `cli.NotifyContext()` in `run`** so the first `SIGINT` or `SIGTERM` cancels the server context and a second signal ends the process.

### Private Sites

A private site serves only its owners: every route needs a signed-in owner unless the site exempts it.
Its `auth.Host` uses `Mode: auth.Operator` with `Owners` from `auth.ParseOwners`, which admits only the listed emails.
Leave `Config.Google` and every `App.Google` unset so Google cannot sign anyone in; Operator mode has no sign-up.
Owners sign in with passkeys, CLI sign-in links or, with `Config.Pair`, an approved pairing.
`a.Private()` panics on another mode, a host with neither `Owners` nor `Allow`, or any Google config.

```go
owners, err := auth.ParseOwners(s.owners)
if err != nil {
	return auth.Config{}, fmt.Errorf("-owners: %w", err)
}
enroll, err := auth.EnrollFromEnv()
if err != nil {
	return auth.Config{}, err
}
return auth.Config{
	Name: "Voice", Key: []byte(key), Enroll: enroll, Pair: enroll != nil,
	Hosts: []auth.Host{{Origin: origin, Mode: auth.Operator, Owners: owners, Layout: layout}},
}, nil
```

```go
g := a.Private()
g.Exempt("GET /assets/", assets)
mux := http.NewServeMux()
mux.HandleFunc("GET /{$}", home)
handler := server.Site{Version: version, Telemetry: p, Gate: g.Wrap}.Handler(mux)
```

- **`g.Exempt` is the only way a route answers signed out.**
  - The gate serves exempt routes and `a.Mount`'s routes from its own mux; do not call `a.Mount`.
  - A request an exempt pattern matches never reaches `mux`.
- **Every other request reaches `mux` through `a.Require(auth.Anyone, …)`.**
- `/healthz` and the telemetry beacon stay public outside the gate.
- **A wrapper around `server.Site.Handler` is outside the gate.**
  - A path it serves itself is public, and `private.Test` does not cover it.
- **Gated responses never enter shared caches.**
  - `Require` sends `no-store` on refusals, session renewals and responses without `Cache-Control`.
  - It drops `public`, `s-maxage` and `private="…"` from a handler's `Cache-Control`.
  - It then adds `private` unless `no-store` remains.
  - It drops `CDN-Cache-Control`, `Cloudflare-CDN-Cache-Control` and `Surrogate-Control`.

**Lab acts for the owners:** with `Config.Enroll` set, the site answers only Lab's signed calls over the LAN, never through the trusted proxy.
While an owner has no passkey for any RP ID, Lab can ask the site for a sign-in link that expires in 2 minutes.

**Sign in on a browser without a passkey:** with `Config.Pair` also set, the sign-in page draws a pair spot.
Tapping it shows a QR code and a 4-digit code; scan the QR code with a phone signed in to Lab and choose the same code there.
The browser gets a session labelled `Paired · <device>` in the site's session list, where it can be signed out.
A paired session cannot add or remove passkeys, change the email, delete the account or approve other pairings.
`Pair` needs Operator hosts with `Owners`; Lab sets `Pair` without `Enroll` and approves its own sign-ins in process.
Whoever holds Lab's enroll key or process can sign in to every site with `Pair` on; turning `Pair` off withdraws that from one site and ends its paired sessions.

**First sign-in by QR:** run `cogictl auth link <site> <owner>` and scan the QR code it prints.
Either link opens an **Add a passkey** page; add the passkey within 10 minutes of signing in.
After that, the page asks a link-only account to run the link command again.
Without cogictl, the site's own `auth link` command prints the link; see the [auth package docs](https://pkg.go.dev/github.com/cogikyo/hgmx/auth#hdr-Modes_and_operator_commands).

**Recovery:** `cogictl auth reset <site> <who>` revokes that user's passkeys, sessions, codes and links on every host, then prints a new link.
Then add a passkey as on first sign-in.

**Test the gate with [`private.Test`](private/private.go):**

- Pass the handler `server.Site.Handler` returns, the gate, the host's origin and every exempt pattern.
  - The test fails unless that list matches `g.Patterns()` exactly.
- In a test, build auth with `auth.New(nil, nil, cfg)`; the probes need no database.
- **Each signed-out probe must reach this gate's sign-in check**, not an exemption or another gate.
  - It must then answer a 303 to sign-in, a 401 or a 403.
- Probes cover an unexempt path and near misses of each exemption.

### Serving an App API

Register native clients in `Host.Apps` under their HTTPS API origin; never move an app ID to another host or platform.
Build `api := accounts.API()`, register site services on `api.Server()`, and classify each procedure with `api.Allow` using generated procedure constants.
Use `api.Mount(mux)`, which rejects missing or unmatched access policies; direct Connect mounting bypasses auth's checks.
Mount browser auth with `accounts.Mount(mux)` and set `server.Site.RPC` to `api.Server()` before building `Site.Handler(mux)` for RPC-aware recovery and unknown-service faults.

Authenticated site handlers read the user with `auth.Caller(ctx)`; `Public` and `Anonymous` calls do not resolve a user.
RPC accepts native bearers, never browser cookies, and requires `HGMX-App-ID` and `HGMX-App-Build` even for bootstrap.
Keep `PageVersion` and other HTML-only middleware on browser handlers.

Set `Config.Erase` from `store/` when account deletion needs site-data cleanup, using the supplied transaction while auth holds its locks.
An error rolls back cleanup and account deletion.
This is the transaction-passing exception: both changes must commit together.

### Native App Ownership

**Go owns permissions and business state; native code owns presentation.**
Keep site contracts in `proto/<site>/api/v1/` and Connect adapters in `api/`, calling domain and store code shared with browser handlers.
Give the site its own protobuf namespace; do not add site services under `proto/hgmx/`.
Within a supported API major, keep changes additive and preserve input meanings and accepted values.
Schema checks alone cannot detect stricter server validation.

**Use the generated client through the starter's session owner.**
Construct feature clients from `session.api.client` and make their calls through `Session.call` so metadata, auth changes and typed faults follow one path.
Use `Session.signIn` for grants and `Session.update` for auth account snapshots.
View models expose loading, data and problems; views render server capabilities and own drafts and navigation.
Do not copy generated messages into parallel handwritten DTOs or put permission decisions in a view.

Keep tokens inside the session and its platform `TokenStore`, never in view state, logs or URLs.
The configured transport refuses redirects; do not add cookie authentication or a second bearer client.
After mutations, apply the returned snapshot or reload it, and cancel screen work when its lifetime ends.
Preserve the session generation guard so a late response cannot restore an old sign-in.
Sign-out clears the local token, then attempts server revocation.
If revocation is unconfirmed and the session has not changed, both starters show a notice directing the user to sign in at `<origin>/auth/account` and end that device's session under **Sessions**.

### App Launch Requirements

**Each business that owns an iPhone app's content enrolls in the Apple Developer Program and submits under its own account.**
[App Review guideline 4.2.6](https://developer.apple.com/app-store/review/guidelines/#minimum-functionality) rejects apps made from commercial templates or app-generation services unless the content provider submits them directly.
The business invites a developer such as cogikyo into its team as Admin or App Manager to help; the developer does not publish client apps under a shared account.
See Apple's [contract-developer enrollment guidance](https://developer.apple.com/support/enrollment/#contract-developers).
Account ownership does not replace Apple's requirements for a customized, useful app or guarantee approval.

**Apple sign-in is not built yet.**
Buyer launch still requires Apple sign-in/linking, durable Apple token revocation during deletion, declared server credentials, working in-app account deletion with site-data cleanup, and App Store review.
Prove cleanup and any legally required retention against the site's real data; a website link or local identity removal is insufficient.

Passkeys on iOS need a real Apple team, provisioning with Associated Domains, and `webcredentials` for the site's RP domain.
Register the actual provisioning app ID prefix and bundle in `auth.IOS`; that prefix need not equal the Team ID.
For Android, register the package and SHA-256 certificates of supported installed builds, not an upload key or shared debug certificate by habit.
Serve AASA and assetlinks publicly from the RP host without redirects or challenges, then prove passkeys on physical devices.

Report generation, native compilation, live calls, physical-device checks and store readiness separately.
Both starters check configuration at launch, handle update faults on calls, and call `Session.recheck` on return to foreground.
Foreground recheck updates the minimum-build gate (keeping the current gate if offline) but does not refresh the cached method list.
Verify the foreground update gate on each target platform before marking it complete.

### CSP Literal

**Set site overrides in `server.Site.CSP`, a `map[string][]string`.**
Each entry replaces one base directive's sources or adds a directive outside the base.
For a form POST that redirects off-origin, include the destination in the `form-action` override; Chromium checks redirects too.
A nil map keeps the base; CSP cannot be disabled.
Unknown directives and unsafe source tokens panic when `Handler` is built.
Each source token must be non-empty visible ASCII without spaces, semicolons or commas.

The base policy is:

```http
Content-Security-Policy: default-src 'none'; script-src 'self' https://static.cloudflareinsights.com; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; manifest-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'
```

This includes the sources needed by `webapp` and hgmx's telemetry beacon.
Cloudflare's automatically injected beacon reports to the site's own `/cdn-cgi/rum`, so `connect-src 'self'` covers it.
This follows [Cloudflare's FAQ](https://developers.cloudflare.com/web-analytics/faq/#what-do-i-need-to-add-to-my-content-security-policy-csp); it has not been browser-verified here.

**For one response, set `Content-Security-Policy` only with `server.CSP{…}.Header()`.**
`Header()` serializes the base with those overrides and performs the same validation.
The `csp-literal` check rejects direct header values that are not calls to `server.CSP.Header()`.

## Layout

```text
site/
├── cmd/
│   └── server/             # main.go, flags, credentials and command tests
├── routes/                 # URL table and HTTP handlers
├── store/                  # Store, models and queries
│   ├── schema.go           # Schema registration
│   └── init/               # optional pre/ and post/ SQL
└── views/                  # embedded static files and page shell
    ├── pages/<name>/       # templ and view-model types
    └── components/<name>/  # site-owned components
```

`cmd/server` wires the store and `views.New` through `routes.New(*store.Store, *views.Site) *http.ServeMux` in `routes/routes.go`.
Handlers parse input, call the store and render a full page; serving never migrates.
Add top-level middleware or domain packages when needed; no empty packages or DI framework.

### Imports: Direction

Site-internal imports point in these directions; `main` wires them together.
Each package may also import its own layer, subject to the page restriction below.

| Package                | May import                                                  |
| ---------------------- | ----------------------------------------------------------- |
| `routes`               | `middleware`, `store`, domain packages, `views`, page views |
| `api`                  | `store`, domain packages, generated `proto/...`             |
| `proto`                | `proto/...` only                                            |
| `middleware`           | `store`, domain packages                                    |
| A domain package       | Its own domain and `store`                                  |
| `store`                | `store/...`, excluding `store/migrations/...`               |
| `store/migrations`     | `store/migrations/...` only                                 |
| `views` and components | `views/...`, excluding `views/pages/...`                    |
| `views/pages/...`      | `views/...`, including other page views                     |

The `store/migrations` boundary applies only to the deprecated step-based path.

**Views only render:** they do not import `net/http`, routes, middleware, store or domain packages.
The table governs site-internal edges; standard-library and external imports remain available, except for the `net/http` and gorm restrictions.

### Layout: No Internal

**No `internal/` directories.** A site is a main module nobody imports; `internal/` adds no useful boundary.
Put packages in top-level directories under the names above.

### Layout: No Vendor

**No `vendor/` at the site root.** Builds and deploys fetch modules from `go.mod` and `go.sum`.
Run `git rm -r vendor/`, then `go mod tidy`.

### Layout: No Root Go

**No `.go` or `.templ` files in the module root.** It holds repo files such as `go.mod`, `go.sum`, `credentials.json`, `buf.yaml`, `proto/` and `apps/`; it is not a Go package.
Move `package main` files to `cmd/server/` and other code to its owning package.

### Layout: Cmd

**The site program is `cmd/server/`; other commands live directly in `cmd/<name>/`.** Dev, migrate, credentials and deploys build `./cmd/server`.
Keep process wiring, flags, credentials and command tests beside `main.go`; move library code out of `cmd/`.
Build tags do not affect placement checks; `cmd/server/` needs a non-test file declaring `package main`.

### Layout: Go Version

**Use at least hgmx's Go release**, currently `go 1.27.0` in `go.mod`.
Raise the site's `go` directive when upgrading hgmx requires it.

## Data

### Gorm: Store Only

- **Models and gorm imports stay in `store/`**, including its migrations.
  - `main` passes `pg.Open`'s result to `store.New` and `pg.Close` without naming a gorm type.
- **`store.Store` methods take `ctx` first** and query through `s.db.WithContext(ctx)`.
  - Routes hold `*store.Store` and call its methods.
- **Test outcomes with `errors.Is`**, using `pg.ErrNotFound`, `pg.ErrDuplicate` or `pg.ErrForeignKey`.
- **A Store method owns its transactions**, using `s.db.WithContext(ctx).Transaction`.
  - No generic repository interface, gorm-forwarding methods or transaction-passing machinery.
- **Use gorm's `clause.OnConflict` for upserts.** Keep the conflict target and updates in the Store method.
- **Raw SQL carries a one-line reason** for what the query builder cannot express clearly.
- **Timestamps use `timestamptz` only.** hgmx supplies UTC timestamps.

### Gorm: No Global

**Keep `*gorm.DB` in `store.Store`, not a package variable.** Pass the Store to its callers so ownership and test isolation stay visible.
The check exempts test files.

### Column Types and Queries

- **`pg.ID` is a UUIDv7** when made with `pg.NewID`; parse external IDs with `pg.ParseID`.
  - A zero ID saves as SQL NULL; scanning NULL gives the zero ID.
- **`pg.JSON[T]` stores `V` as `jsonb`** and marshals as `V`, without a wrapper object.
  - SQL NULL scans to the zero value of `T`; saving writes non-NULL JSON, even for a nil value.
  - Use it on `NOT NULL DEFAULT` columns; it does not preserve SQL NULL.
- **`pg.Enum[T]`** validates string values and creates or extends a Postgres enum.
  - Register current values in `Schema.Enums`; `migrate.Run` commits them before models and init SQL.
- **`pg.Page.Scope`** clamps a negative offset to zero, defaults a non-positive limit to 20 and caps it at 100.
  - `pg.List[T]` counts the supplied query, then fetches the requested page.
- **`pg.Like`** trims the query and matches a case-insensitive substring, escaping `%`, `_` and `\`.
  - Empty or whitespace-only input leaves the query unchanged.
  - Use **`pg.Contains`** for custom `ILIKE` filters; it escapes wildcards and wraps the pattern without trimming.
- **Use `db.Where("x IN ?", vs)` for membership.** An empty or nil slice produces `IN (NULL)` and matches no rows.
- **`pg.Sort`** uses an allowlist of keys to columns; an unknown key adds no order.

## Migrations

### Gorm: No AutoMigrate

**Sites call `migrate.Run`, never `AutoMigrate` directly or migrations at server startup.**
GORM models and tags define the target schema; `Run` supplies the lock, enum phase and init files.

**A production site whose schemas all come from hgmx, such as `auth.Schema`, may switch to `Run` once KILN says its migrate phase is live; hgmx.dev moves first.**
A site with its own models switches only on this hgmx version or later, where `up` refuses a database whose tables differ from the models, including differences older than the switch.
Until then, existing sites stay on the old path.
Auth's schema stays frozen until the legacy path is removed.

### Register a Schema

Export `Schema` from `store/schema.go` as a `migrate.Schema` with a unique, non-empty `Name`, current `Enums` and all `Models`.
Register `migrate.Run(auth.Schema, store.Schema)` under `"migrate"` in `cli.Dispatch`; omit `auth.Schema` if unused.
`Run` opens a pool from `PG*` env, closes it before returning, and accepts only `up`; it refuses `down` and `status`.
Call `migrate.Up(ctx, db, schemas, out)` directly when a caller already holds a `*gorm.DB` pool.
Put library schemas before site schemas that depend on them.
Both `Run` and `Up` require `PGDATABASE`.
`Up` refuses generated changes to existing tables beyond additions; kiln decides when to migrate and approves releases.

When SQL is needed, put files in `store/init/pre/*.sql` or `store/init/post/*.sql`.
Import `embed`, declare `//go:embed init` above `var initFS embed.FS`, and set `Init: initFS` in `Schema`.
Omit `Init` and the embed directive when there are no files; Go cannot embed an empty directory.
Remove `store/migrations` when moving a site to this path.

### Run Order and Init SQL

One connection holds an advisory lock across both transactions:

1. **Commit enums** for every schema in one transaction.
2. **Apply schemas** in slice order in a second transaction.
   - Run each schema's pre files, AutoMigrate its models, then run its post files.
   - Refuse the transaction if AutoMigrate changed an existing table beyond the additions in [Model Changes](#model-changes).
   - After the last post file, refuse the transaction if any table differs from its model.

Each transaction sets a 5-second `lock_timeout`.
With transactional init SQL, a refused or failed second transaction rolls back its schema and SQL changes, but the enum labels remain committed.
Init files are not migration history: **every file runs on every `up`**, in filename order within its phase, so SQL must be idempotent.
Init SQL runs inside the second transaction: no `CONCURRENTLY`, `COMMIT` or `ROLLBACK`.
A file that commits can persist changes before `Run` reports the violation.
Init files must leave `search_path` alone.
Model table names carry no schema; `Up` refuses a schema-qualified name before any DDL.
The site's database role needs `CREATE` on its database, because `Up` creates and rolls back a scratch schema named `hgmx_models`; that name is reserved.

### Model Changes

**New tables, nullable columns with any default, and non-unique indexes need no SQL file.**
On a table that existed before AutoMigrate ran, `Up` refuses every other change AutoMigrate makes, with no opt-out.
That covers changed types, nullability, defaults, constraints and indexes, and new NOT NULL columns, CHECKs, unique constraints, unique indexes and foreign keys.
The refusal names the schema, table and object; make that change in an `init/pre` file and give the model the matching tag, so fresh databases get the same shape.

For a changed CHECK, index or foreign key, the pre file makes the whole change: drop the old object with `IF EXISTS` and add the new one under the tag's name.
AutoMigrate cannot add it back, since `Up` refuses new constraints and unique indexes on an existing table.
Use `ALTER TABLE IF EXISTS` so the file does nothing before the table exists.
A drop or rename also needs a pre file to remove the old shape; preserve any data needed for a rename before dropping it.
A pre file that renames a table must also rename its primary key, owned sequence and every other name the naming strategy derives from the table; otherwise the model comparison refuses.
Delete the fix-up file once every database has crossed the change.

GORM silently skips some model changes, such as `not null` added to an existing column or a CHECK changed under the same name.
So `Up` also builds the models in a scratch schema and refuses unless each column, constraint and index they define exists live with the same definition, and each live column has a model field.
Constraints and indexes that only init SQL defines pass, and so does a column whose field is tagged `-:migration`.
The refusal names the schema, table, object and both definitions; change the table in an `init/pre` file or change the model's tags.

GORM's generated names follow Postgres defaults: `<table>_<cols>_key`, `_check`, `_fkey` and `_idx`.
Explicit tag names still take precedence.
Use post files for work that needs the migrated tables, such as cross-package foreign keys or seeds.

**Deprecated in v0.8.0:** `Step`, `Track`, `Command` and `auth.Track` still work; removal is planned for v0.10.0, after all six sites switch to `migrate.Run`.
Until cutover, keep applied steps unchanged and independent of live models; their import and `migrate/no-live-models` checks still apply.

### Models Over an Existing Schema

A model can adopt a table that a pre file created with `CREATE TABLE IF NOT EXISTS`, when its columns, constraints and indexes match the model's definitions; the first `up` and every rerun pass.
Init files fall outside the AutoMigrate comparison, so an earlier schema's post file may add a constraint or index, and the next schema's comparison starts from the result.

### Deploy Contract

**Kiln's migrate phase is the only automatic migration; a site unit runs no migration when it starts.**
When kiln migrates a release of a site with `runtime.migrate = true`, the host stops the site, dumps its database with `pg_dump -Fc`, and runs the new release's `<site> migrate up` before switching to it.
If that phase fails, the host tries to restart the stopped units and keeps the old release.
A hand deploy that moves a migrate site's release must repeat the stop, dump and migrate steps.
Production never runs `down`; rollback reverts binaries only.

**While auth schema v5 is live, rollback to v0.3.0 or older weakens credential isolation.**
Those binaries accept a copied native app token as a browser cookie on the same origin because they do not check `client_id`.
Recover by deploying forward.

**Expand, then contract:** add schema compatible with the old binary, deploy code that uses it, and remove obsolete schema in a later deploy after old binaries no longer need it.
Committed enum additions, a successful `up`, or applied legacy steps can survive a later failure, so each resulting schema must support the rollback binary.

**After Google identities exist, use the current CLI for account recovery.**
An older binary's `auth reset` leaves linked Google accounts in place; deploy forward first if the current CLI is not available.

**Auth v4 cutover requires a fresh sign-in.**
Sessions without an origin are refused, so everyone signs in once more.
Pending codes, links, Google flows and passkey ceremonies from the previous binary must restart.

**Applying auth v4 under a running previous binary** changes cached `SELECT *` and `RETURNING *` result types.
Each affected cached statement fails once per pooled connection with `cached plan must not change result type`; retrying that statement on the same connection succeeds.
A retry can hit another connection's stale plan first.

**Rollback past the multi-host release weakens isolation.**
The previous binary accepts new sessions without host binding or `Host.Allow`, and its sign-out-others reaches sibling hosts.
Recover by deploying forward, not by staying rolled back; sessions created during rollback have no origin and are refused again on roll-forward.

## Commands

### hgmx: Latest

**A site follows hgmx master unless its `go.mod` declares the public ring, which follows hgmx's newest tag.**
[hgmx: Ring](#hgmx-ring) defines the declaration.

`go tool hgmx check` reads master and tags from one `git ls-remote` lookup, using peeled commits for annotated tags.
An internal site fails this rule unless the commit in `go.mod` is master's.
The newest tag is the highest canonical semver tag, pre-releases included; tags with build metadata are ignored.
A public site fails when its requirement is a pseudo-version or below that tag.
If `go.mod` requires `github.com/cogikyo/hgmx` more than once, `go tool` stops before hgmx runs; delete the extra requirement by hand, since `go mod tidy` keeps the highest version.
When hgmx runs through `go run …@<rev>`, this rule reports each extra requirement and skips the comparison, and `update` refuses to run.
If resolution fails, including offline, missing git or after a 10-second timeout, it warns with the cause and skips this rule.

`go tool hgmx update` runs `go get -tool github.com/cogikyo/hgmx/cmd/hgmx@<target>`, then `go mod tidy`, then `go tool hgmx skills`.
The target is master's 12-character commit on the internal ring and the newest tag on the public ring.
Update fails if the target cannot be resolved, or if master's module version is older than an internal site's current requirement.
It prints the old → new hgmx version and suggests `go tool hgmx gen` before `go tool hgmx check` if templ changed.
A public site already at or above the newest tag keeps `go.mod` and `go.sum` byte-identical, but update still runs the skill sync and suggests `go tool hgmx check` if that changed a skill file.
Rerunning update finishes a skill sync that failed after an earlier move.

**Moving an existing site:** create `cmd/server/` and `git mv` root `package main` files there, including wiring and command tests.
Move other root code to its owner, other commands to `cmd/<name>/` and library packages out of `cmd/`.
Replace the old root binary entry in `.gitignore` with `/server`.
Run `go tool hgmx update`, `go tool hgmx credentials` and `go tool hgmx check`, in order; point deploy builds at `./cmd/server`.

### hgmx: Ring

**A site declares its ring with one whole comment line directly above the `module` line in `go.mod`.**
The line is exactly `//hgmx:ring public` or `//hgmx:ring internal`, apart from surrounding spaces.
It may sit among other comment lines above `module`, but no blank line may separate it from `module`:

```go
//hgmx:ring public
module example.com/site
```

A `go.mod` with no `hgmx:ring` text is on the internal ring.
A public site pins only hgmx tags.
Any other `hgmx:ring` text in `go.mod` is an `hgmx-ring` finding that `//hgmx:ignore` cannot silence: `check` reports it, and `update` refuses to run.
That includes a second ring line, another value, or extra text after the value.
It also includes `hgmx:ring` anywhere else, such as after `module` or a requirement, inside or above a `require` block, or separated from `module` by a blank line.
A `go.mod` that writes `module` as a `module ( … )` block cannot declare a ring: any `hgmx:ring` text in it is a finding, even directly above the block.
The line belongs above `module` because `go get` and `go mod tidy` keep comments there but delete a comment attached to a requirement they drop; a public site that lost its ring line would move to master.

**Adding the ring line:** a site pinned before ring support adds the line only once a ring-aware tag is above its pin.
Its pinned hgmx reports `//hgmx:ring` as an unknown directive, and its `update` moves the site to master.
Make the first move with the newest tag's hgmx, from the site's module root:

```bash
go run github.com/cogikyo/hgmx/cmd/hgmx@<tag> update
```

Name the tag instead of `master`, so a public site's move runs the release it will pin.
Later updates use `go tool hgmx update`.

**Parked sites:** the `cogictl fleet` runner holds a site only when its own pin list names it, as it does for the site on v0.8.0; `go.mod` has no ring value for parking.
A site with no ring line that the list does not name is internal and moves to master, however old its pin.
A parked site's own pinned `go tool hgmx check` still reports it behind master, and no newer hgmx changes that.

### hgmx: Tool

**Declare `tool github.com/cogikyo/hgmx/cmd/hgmx` in the site's `go.mod` and use `go tool hgmx`.**
The library and CLI then use the same module version and cannot drift.
For a first install, run `go get -tool github.com/cogikyo/hgmx/cmd/hgmx@master`.
A public site installs at the newest tag instead.

### hgmx: Skills

**Each site commits the agent skills of its pinned hgmx version, unedited.**
`go tool hgmx skills` writes them to `.agents/skills/<name>/` and records a SHA-256 of each written file in `.agents/skills/hgmx.sum`, in `sha256sum` format.
When `.claude/` exists, it also links `.claude/skills/<name>` to the skill folder, relative to the physical `.claude/skills/` folder.
`go tool hgmx update` runs it after the module bump, or alone when a public site needs no bump.
When a bump changes a skill, `hgmx-skills` reports the site's copies stale until that sync runs.

Put site-specific guidance in `SITE.md` beside a skill; hgmx never writes or removes it.
Edited managed files or conflicting unowned files stop the sync before skill files are changed.
The message tells you to move changes into `SITE.md`, delete the file, then rerun `go tool hgmx skills`.
Sync re-hashes skill files before replacing or removing them; a change found then stops the sync, but earlier writes remain.
Writes use sibling `.<name>.hgmx-<random>` temp files before renaming.
A skill hgmx no longer ships loses its unedited files and its managed link; its folder stays while `SITE.md` remains.
The `hgmx-skills` rule in `go tool hgmx check` fails on missing, stale, edited or dropped managed files, incorrect links, or stale fingerprints.

### Layout: No Justfile

**No justfile anywhere.** Run the shared hgmx commands from the site's module root.

| Command                             | Task                                                                             |
| ----------------------------------- | -------------------------------------------------------------------------------- |
| `go tool hgmx init`                 | Write `.gitignore`, `cmd/server/main.go`, credentials, routes, store and views   |
| `go tool hgmx init apps <platform>` | Copy the `android` or `ios` starter into `apps/` with site identity              |
| `go tool hgmx gen`                  | Generate templ, minified CSS, [`roles.css`](#hgmx-shared-ui) and app contracts   |
| `go tool hgmx dev [-- site flags…]` | Watch Go, templ, CSS, profile; rerun `go run ./cmd/server -static views/static`  |
| `go tool hgmx fmt`                  | Format Go and templ files                                                        |
| `go tool hgmx migrate …`            | Run `go run ./cmd/server migrate …` for development                              |
| `go tool hgmx credentials`          | Build the site and write `credentials.json`                                      |
| `go tool hgmx credentials check …`  | Test SMTP and Google client authentication                                       |
| `go tool hgmx icons …`              | Add, sync, update or check site-owned copies in `views/icons/`                   |
| `go tool hgmx skills`               | Sync skills into `.agents/skills/` (link `.claude/skills/` if `.claude/` exists) |
| `go tool hgmx update`               | Move hgmx to its ring's target, then sync skills                                 |
| `go tool hgmx palette --lua <hex>`  | Write an OKLCH Lua palette from a hex seed to stdout                             |
| `go tool hgmx info`                 | Print hgmx and Go versions                                                       |
| `go tool hgmx check`                | Check generated files, rules, credentials, format, vet, build, test              |

`init` requires `go.mod`, pins templ to hgmx's version and refuses existing scaffold targets except `.gitignore`.
It keeps existing `.gitignore` content and appends `/server` if missing.
It rewrites site imports and regenerates templ Go files for the site's module path.
Tailwind generation uses `tailwindcss` from PATH when `views/static/css/main.css` exists.
`check` compares generated output to the tree in its gen stage without writing.
It stops at the first failed stage and never writes formatted files.
Package loading in `check`, its vet/build/test commands and credentials builds use `GOWORK=off` and `-mod=readonly`, overriding `GOFLAGS`.
`update` runs `go get` and `go mod tidy` with `GOWORK=off` and `GOFLAGS=-mod=mod`.
`dev` and `migrate` keep the caller's workspace settings.

### App Generation and Checks

**Adopt each native starter once with `go tool hgmx init apps android` or `ios`.**
Both require `--name`, `--origin` and `--app-id`; Android also needs `--package`, and iOS needs `--bundle-id`.
`--app-id` matches the site's `auth.App.ID`.
`--origin` requires HTTPS on a domain name, without user information, a non-root path, query or fragment; both platforms refuse IP origins.
The server and adoption share canonicalization through `internal/webhost`: hosts become lowercase ASCII, IDNs use punycode, and a root slash and default HTTPS port are removed.
The RP ID comes from that canonical host's registrable domain; iOS also refuses `localhost` RP IDs.
`--name` must be nonempty, without surrounding whitespace, double quotes, backslashes, control characters or Unicode line/paragraph separators, and must not start with `@` or `?`.
iOS also refuses `$`, `//` and a trailing `;` in the name.
Android's optional `--google-client-id` is the public Google web/server client ID, never a secret; iOS rejects it.
Adoption copies the whole platform project, substitutes identity and refuses an existing destination before writing.
It does not configure Apple signing, server registrations or provider consoles.

The presence of `proto/` or a native platform directory enables contract generation alongside templ/CSS.
`gen` materializes hgmx's `buf.yaml` and `proto/hgmx/` contracts and records them in `proto/hgmx/hgmx.sum`, which sites commit.
Unedited copies recorded in the ledger upgrade when hgmx changes; without a ledger, matching copies are adopted and differing ones are refused.
Existing sites should run `go tool hgmx gen` and commit `proto/hgmx/hgmx.sum` before the next kit change.
Sites import hgmx's generated Go types instead of generating duplicate hgmx descriptors.

| Target  | Generated output                                                                  |
| ------- | --------------------------------------------------------------------------------- |
| Go      | `.pb.go` and `.connect.go` beside site protos in `proto/<site>/`                  |
| Android | Java lite messages and Kotlin Connect in `apps/android/app/src/main/generated/`   |
| iOS     | Swift messages and async Connect clients in `apps/ios/API/Sources/API/Generated/` |

Mobile output includes both hgmx and site contracts for each platform present.
Keep handwritten files out of the mobile output directories: `gen` removes files without generated counterparts.
Commit generated sources and platform lockfiles; Xcode and Gradle compile them without regenerating.
Contract generators run into temporary trees before replacing generated outputs; a plugin failure leaves those outputs intact, though managed inputs may already have been written.

**Use hgmx's pinned generator chain.**
Buf and Go plugins run through hgmx, outside the site's tool dependencies; add no site Buf tool or remote plugins.
Android generation needs JDK 21 on PATH; hgmx downloads its pinned protoc and Kotlin plugin.
On a Mac, Swift generation runs locally; elsewhere it uses batch-mode SSH to `HGMX_MAC`, defaulting to `neumann`.
Set `HGMX_MAC` to your SSH host or alias for a Mac with Swift 6.2+ and command-line build tools available.
hgmx builds and caches its pinned Swift plugins there; this does not run an Xcode app build remotely.
Missing tools or an unavailable Mac fail generation and check.

`check` compares managed inputs and fully regenerated file sets without writing the site.
Its `contracts` stage runs Buf format-diff and STANDARD lint, plus the release checks below.
Its `pins` stage checks Go runtime floors, Android's protobuf/Connect dependency lock, and **iOS pins** in the Xcode workspace's `Package.resolved`.
The iOS check requires both version and commit to match hgmx's SwiftProtobuf and Connect pins.
Generation and pin checks do not compile either native app; run platform builds separately.

**`--skip android,ios` is partial work, never a passing check.**
Use either platform or a comma-separated list on `gen` and `check`.
`gen` leaves the skipped platform's generated output alone while generating the rest.
For platforms present in the site, `check` omits their generation and pins, runs remaining stages until a failure, then exits nonzero naming the skipped stages.
Sites without app or proto directories keep the ordinary web-only generation path.

### App Release Baselines

**`apps/compatibility.json` records installed-client baselines, not the hgmx module version.**
Adoption creates it only if missing, with `base` set to `origin/master` and `releases` set to an empty list.
Keep the list empty only while no store build has shipped; an empty list explicitly skips release and merge-base breaking checks.
Each released build records `platform` (`android` or `ios`), positive integer `build`, immutable full 40-character schema `commit`, and supported API `majors`.
`base` selects the ref used for the merge-base comparison.

With recorded releases, `check` uses Buf FILE breaking checks against each release commit and the merge-base with `base`.
Missing commits or the base ref fail; fetch the required history rather than removing a release record.
**Retained-client behavior checks are not implemented yet:** recording any release currently makes `check` fail even if schema checks pass.
Implement those checks before the first release is recorded; do not leave a shipped app marked unreleased to get a green check.

### hgmx: Credentials

**Declare credentials unconditionally in a site-owned `credential.Registry`.**
Use `Feature(name, condition)` for requirements that follow runtime flags or env, or `credential.Always` for unconditional requirements.
Keep those conditions consistent with the site's runtime branches.
The manifest serializes them for Nix; unnamed live checks evaluate them against flags and env.
`Declare(definition, requirement, shared)` copies the metadata and returns a handle; read values through `handle.Read()`.
Use `"site"` for site-local secrets or a shared label such as `"smtp"`.

Register server flags before dispatching the site's `credentials` subcommand to `credential.Run` in `cli.Dispatch`, before opening databases, queues or telemetry.
Pass that same FlagSet and a `credential.Checks` map keyed by each SMTP/Google handle's `Name()`, with callbacks using the site's provider settings.
The scaffold includes the dispatch and an empty registry for sites with no secrets; `credential.Command` is deprecated, and `credential.Read` is removed.

Run **`go tool hgmx credentials`** after changing declarations or registered flags, then commit the site-root `credentials.json` with the code, even for zero-secret sites.
It builds the site and exports metadata without secret values; cogictl uses the file to select deployment secrets.
The `credentials` stage of `go tool hgmx check` compares that output byte-for-byte without writing; a missing file or any difference, including formatting, fails.
Invalid declarations, unknown referenced flags and site build failures also fail the stage.

Use `go tool hgmx credentials check [name...] [-- site flags...]` for live SMTP/Google client checks with a current manifest.
With no names, it checks targets whose features are on for the given flags and env; the rest print `skipped; feature X is off`.
Named checks run regardless of feature state; missing values or settings fail for checked targets.
It never prints secrets; SMTP sends no mail, and Google success verifies token-endpoint client authentication, not browser sign-in.
Ordinary `go tool hgmx check` does not run live provider checks.

## Env

- **`PGHOST`, `PGDATABASE`, `PGUSER`** configure Postgres through libpq-compatible `PG*` settings.
  - hgmx defines no database URL variable.
- **`pg.Open` opens a lazy pool**, so serving can start without a reachable database.
  - The first query establishes connectivity.
  - Opt into `pg.Ping(ctx, db)` to require connectivity at startup; it waits at most 5 seconds.
  - Close it on shutdown with `pg.Close`.
  - SQL logs retain placeholders and never include bound parameter values.
- **`OTEL_*`** configures telemetry; export uses HTTP/protobuf.
  - Set `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME` and `OTEL_RESOURCE_ATTRIBUTES` as needed.
  - An unset endpoint or `OTEL_SDK_DISABLED=true` disables export; local logging still works.
- **`HGMX_TRUSTED_PROXY`** is the proxy allowed to supply `CF-Connecting-IP`: an IP or CIDR; invalid values stop startup.
  - `clientip.From` reads it once at startup; auth's per-IP limits use that address.
  - When unset, the connection's peer address is used instead.
- **`HGMX_AUTH_KEY`** is the fallback for a handle declared from `auth.KeyCredential`.
  - `$CREDENTIALS_DIRECTORY/auth-key` takes priority; use a per-site key of at least 32 bytes.
- **`HGMX_ENROLL_ORIGIN` and `HGMX_ENROLL_PUBLIC_KEY`** turn on a private site's `/auth/enroll`, and `/auth/pair/signed` with `Config.Pair`; see [Private Sites](#private-sites).
  - They name the one requester and its Ed25519 public key, unpadded base64url; set both or neither.
  - `auth.EnrollFromEnv` reads them; a site never holds the requester's private key.
- **`HGMX_ENROLL_SITES`** lists the requester's targets as `<site origin>=<LAN base URL>`, comma-separated.
  - `auth.EnrollerFromEnv` reads it with the `enroll-key` credential, declared from `auth.EnrollCredential`.
  - `$CREDENTIALS_DIRECTORY/enroll-key` takes priority over the `HGMX_ENROLL_KEY` fallback.
- **`smtp-password`** is read through a handle declared from `mail.PasswordCredential`.
  - `$CREDENTIALS_DIRECTORY/smtp-password` takes priority; if missing, `HGMX_SMTP_PASSWORD` is read instead.
- **`google-client-secret`** is read through a handle declared from `auth.GoogleCredential` and passed to `auth.Google.ClientSecret`.
  - `auth.New` requires both `ClientID` and `ClientSecret` when `Config.Google` is set; it does not read credentials.
  - `$CREDENTIALS_DIRECTORY/google-client-secret` takes priority; if missing, `HGMX_GOOGLE_CLIENT_SECRET` is read instead.
- **`HGMX_SMTP_HOST`, `HGMX_SMTP_USER`, `HGMX_SMTP_FROM`** configure the site's `mail.SMTP` sender.
  - `mail.FromEnv(password)` reads these vars and validates the sender address; pass the credential value as `password`.
  - All four values empty returns `mail.ErrNoSMTP`; a partial set returns an error naming the missing settings.
  - Use port 465, the default; `mail.SMTP` uses implicit TLS, not STARTTLS.
  - Cloudflare Email Sending uses host `smtp.mx.cloudflare.net` and user `api_token`.
  - One account-scoped token sends for every onboarded domain.
  - Set `HGMX_SMTP_FROM` to an address on the site's `mail.<domain>`.

## Tests

**The scaffold's `routes.TestNew` builds the mux.**
A missing file passed to `static.Server.File` or a pattern conflict fails `go tool hgmx check`.

**Use `pgtest.Open(t)` for database tests.** It supplies a fresh database and non-superuser role per call, then cleans both up with the test.
Production and test connections share hgmx's gorm configuration.

- **Put `initdb` and `pg_ctl` on PATH.** Missing executables or a socket bind failure skip the test.
  - Set `HGMX_PGTEST=require` to fail instead; CI requires it.
  - All other startup failures fail the test.
- **The cluster is shared per user**, under `$TMPDIR/hgmx-pgtest-<uid>` (`/tmp` if `TMPDIR` is unset).
  - Startup is file-locked; tests reuse it across binaries and leave it running.
  - It listens only on a Unix socket, whose path must fit within 107 bytes.
  - Set `TMPDIR` to a shorter path if needed.
- **Each test binary holds a `flock` lease for its lifetime**, named by a random owner ID.
  - Its databases and roles carry that ID; ownership works across process namespaces.
  - Another binary reclaims them and the lease file only after taking the lease without blocking.
  - Resources without a matching owner lease are left untouched.

## Logging and Exit

### slog: Context

**Use slog's `DebugContext`, `InfoContext`, `WarnContext` and `ErrorContext` when a context or request is in scope.** Pass `ctx` or `r.Context()` so the record carries the request's trace and span IDs.

### Exit: Main Only

**Only `main` may call `os.Exit` or `log.Fatal*`; `TestMain` is also allowed.** Return errors elsewhere so deferred cleanup and graceful shutdown can run.

### hgmx: Ignore

**An exception names its rule and reason:** put `//hgmx:ignore <rule> <reason>` on the finding's line or the line above.
Go-rule findings from generated templ code map to the `.templ` source line; put the ignore there, not in `_templ.go`.
A missing reason, unknown rule or unused ignore is a finding; remove the directive when its finding goes away.

## Components

Import shared UI and infrastructure from hgmx; copy only what the site owns.

- **Imported as Go modules:** infrastructure, shared UI such as sign-in, and any small helper a copied component calls.
  - Copied helpers drift out of step with the module, so helpers stay imported.
- **Copied and owned by the site:** its own components' templ markup, variant-to-class maps and behaviour JS, and its icons.
  - Copies use semantic tokens, so restyling rarely needs edits.
- **A component moves into hgmx** only when a second site needs it.

The packages are:

- **`cli`** owns site subcommand dispatch, exit codes and signal contexts.
- **`server`** owns HTTP composition, recovery, version reloads and shutdown.
- **`render`** buffers templ HTML with cache validation.
- **`telemetry`** owns local logging, OTLP export and browser beacons.
- **`pg`** owns Postgres connections, column types and query scopes; `pg/pgtest` supplies test databases.
- **`migrate`** applies GORM models and idempotent init SQL under a session lock and refuses model changes to existing tables beyond additions; it also keeps the deprecated step-based path (removal planned for v0.10.0).
- **`auth`** provides passwordless accounts, origin-bound sessions and the native Connect API.
- **`mail`** queues messages for background delivery and builds the SMTP sender from env.
- **`credential`** declares site secrets, exports `credentials.json` and runs live provider checks.
- **`clientip`** resolves client addresses behind `HGMX_TRUSTED_PROXY`.
- **`static`** serves the site's files at set-hash URLs or fixed root URLs.
- **`scripts`** serves selected scripts and navigation support with ordered head tags.
- **`ui`** serves the shared stylesheet for hgmx's UI, such as sign-in, and the site's profile of colours, corners, motion and page ground.
- **`webapp`** serves the install manifest and icons.
- **`palette`** generates OKLCH shades and semantic colour tokens from one seed.
- **`icons/glyph`** renders icon sets and serves hover-animation assets.

Import `icons/glyph` for the runtime and copy selected icons with `go tool hgmx icons add <names>`.

Put the selected handlers' `Head()` output in the document head.
It returns `template.HTML`, which html/template renders as-is and templ takes as `@templ.Raw(...)`.
The glyph handler's `Head()` belongs after the `scripts.Motion` tag; `glyph.Hover` also needs hyperscript.

### hgmx: Shared UI

**Link the ui sheets before the site's stylesheet.**
Build a `ui.Handler` with `ui.New`, mount it at `ui.Path`, and put its `Head()` before the link to `main.min.css`; the scaffold from `go tool hgmx init` already does this.
`Head()` links `ui.css` and `profile.css`; `ui.css` declares the cascade layer order and puts every rule in `@layer ui`, so it must load first.
The sheet's headings use `--font-display` from the site's theme.

**A site's profile lists only what it changes from the house profile.**
The house profile is hgmx's `ui/house.json`; `views/views.go` embeds `views/profile.json`, applies it with `ui.House().Layer(profile)` and passes the result to `ui.New`.
A site with a complete profile of its own reads it with `ui.Read` instead, and later house changes never reach it.
A bad profile file stops the site at startup.
`go doc -all github.com/cogikyo/hgmx/ui` and `ui/house.json` give the keys and units, and an out-of-range value fails naming its range.
A layer follows these rules:

- Every profile file carries `"schema": 1`.
- A key the layer leaves out inherits, and a key set to zero counts: `"control": 0` gives square corners.
- A layer naming a different `ground.recipe` replaces the whole ground: it sets each key that recipe takes, and any other only as 0.

**Colour stays on the `--ui-*` names for now.**
The profile's `color` section sets the `--ui-*` properties the shared UI reads and the ground's colours; site colours still come from `colors.css`.
The house sets the ground's colours as exact values, which outrank `color.names`, so a site changes `ground-wash`, `ground-ember` or `ground-grain` only under `color.exact`.
The scaffold's `views/profile.json` sets `color.seed` because `colors.css` is generated from the same seed, so change the two together.

**The ground belongs only to the signed-out layout.**
Unless `ground.recipe` is `none`, `profile.css` paints each `data-ui="ground"` element as a fixed layer behind the page; the scaffold places none.
Give the site an unboosted layout for signed-out pages, and have `Host.Layout` choose it when no one is signed in.
Put one empty element with that attribute directly under its `<body>`, outside `#main`; the boosted signed-in layout has none.
Auth loads sign-in as a full page from any htmx request, so no boosted swap carries the ground onto or off a page.
Don't put it inside a boosted `#main`: a swap between sign-in pages replaces it, and the old snapshot can flash during the view transition.
The `lab` recipe has no animation, so the full load between sign-in pages doesn't visibly restart it; an animated layer the site adds, such as a canvas, restarts on each load.

**Tailwind reads the roles through `roles.css`.**
`go tool hgmx gen` writes `views/static/css/roles.css`, which the site commits and `main.css` must import with `@import "./roles.css";`.
It names the roles `profile.css` sets, such as `--radius-control` and `--beat-min`, as Tailwind utilities such as `rounded-control`, without values.
Those utilities work only on pages that link the ui `Head()`, which supplies the values.
`go tool hgmx check` fails without that import and reports a missing or stale copy, so run `go tool hgmx gen` after `go tool hgmx update`.

**Style sign-in through its hooks.**
`auth` marks its pages with `data-auth`, `data-ui`, `data-auth-list` and `data-auth-pair` attributes, listed in its package docs.
The profile sets the shared UI's colours, corners, motion and ground; any other change to the look is site CSS on these hooks.
Site rules on a hook that outrank `@layer ui` override the profile, so drop rules that only restate a corner or a transition.
The old `auth` and `auth-*` classes stay on the same elements for one more cycle, then go away; new CSS should not target them.

### hgmx: Icons Source

**Use either the full `github.com/cogikyo/hgmx/icons` catalog or a local set in `views/icons/`, never both.**
One glyph handler serves one icon set; `hgmx/icons-source` enforces this.
A set made by `icons add`, or any Go or templ files in `views/icons/`, counts; an empty directory does not.
Preview sites delete `views/icons/` and use catalog names; other sites drop the catalog import.

### hgmx: Icons

Run icon commands from the site's module root.
Icon commands and `check`'s icon rules read the catalog from hgmx's module source selected by the site's effective module file (`go.mod` or the `GOFLAGS` `-modfile` alternate), including `replace`.
They use [check's module policy](#layout-no-justfile), so `go.work` does not select the catalog.
If the source is not cached, hgmx downloads it using temporary copies of that module file and its paired `.sum` file for checksum verification.
These commands never write the original module or sum files.
If the download fails offline, run `go mod download github.com/cogikyo/hgmx` with network access.

`go tool hgmx icons add <names>` lists and copies catalog icons into `views/icons/`.
`views/icons/icons.json` is the site's list of icon names; `svg/` and `anim/` hold editable copies.
`icons.go`, `tags.json` and the per-file SHA-256 lock `icons.sum` are generated.
Import the site's `views/icons` package for templ components and pass its `Set` to `glyph.New`.

**Icons are decorative by default.**
`@icons.Menu` renders with `aria-hidden="true"`, so screen readers use the visible label next to it.
In an icon-only link or button, name the icon with `@icons.Set.Titled(string(icons.X), "Close")`, or `@icons.X.Titled("Close")` with the full catalog.
It replaces `aria-hidden` with `role="img"` and `aria-label`; an empty title stays decorative.
The label sits on the root because a `<title>` child would reach animations that select `:scope > *`.

Run `go tool hgmx icons sync` after editing the list; it preserves local edits and keeps existing copies at their locked catalog version.
Run `go tool hgmx icons update` after bumping hgmx to refresh unedited copies and report conflicts.
Use `update --rename` to follow catalog renames in the list and filenames, then change Go references to the new constants.
Use `update --keep <name>` to keep an icon's local edits after a conflict and record the new catalog version in the lock.
Use `go tool hgmx icons --check` to run only the icon comparison without writing.
It passes when `views/icons/` has no set made by `icons add`.

See the [motion grammar](icons/GRAMMAR.md) when editing animations.

### hgmx: Icons Drift

**`go tool hgmx check` runs the `icons --check` comparison as `hgmx/icons-drift`.**
This catches missing copies and stale generated files without writing.
It recognizes generated sets by `icons.json` or an `icons.go` with the generator header in `views/icons/`.
Run `go tool hgmx icons update` and follow each finding's fix.
If `icons.json` is missing, restore it from version control or recreate the list with `go tool hgmx icons add <names>`.
