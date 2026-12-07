# Icon Fill Grammar

Use this grammar when giving an icon its filled form, the look it takes while a site marks it active.
The set follows 19 hand-drawn fills; each new fill should show the same object as its outline, heavier.
An icon with a fill looks exactly as before until a site turns the fill on.
`GRAMMAR.md` owns the hover animation; this page owns the filled form and how the two share an icon.

## 1. Mechanics

**The fill lives in `svg/<name>.svg`.**
It is a few attributes on existing parts plus, at most, a few appended elements.
There is no second file, and hgmx ships no CSS for it.
Paths in this page are relative to `icons/` unless a command says otherwise.

**Fill plus outline.**
The active icon keeps its outline and adds to it; a fill replaces a line only where section 4 says so.

- The hover animation keeps acting on the same parts, so it plays in both states.
- The outline's outer edge stays the icon's edge, so the icon does not change size when it fills.
- A fill reuses the outline's own geometry, so the two cannot drift apart.

**Three hooks.**
Each hook is a presentation attribute written at the value that changes nothing.
The site contract in section 2 flips it.

| Hook                                   | Put it on                | Active state        |
| -------------------------------------- | ------------------------ | ------------------- |
| `fill="currentColor" fill-opacity="0"` | A shape that fills       | `fill-opacity: 1`   |
| `stroke-opacity="1"`                   | A line the fill replaces | `stroke-opacity: 0` |
| `stroke-width="1.5"`                   | A line that goes bold    | `stroke-width: 2.5` |

This page calls them **fill**, **cut** and **bold**.
One part may carry two hooks: `person-standing`'s head fills and goes bold, and `blocks`' loose block fills and is cut.

**Two kinds of fill.**

- **A part fills itself** when the fill is exactly its own inside.
  - Add the fill hook to the part; it must be closed: a `rect`, `circle`, `ellipse` or a path ending in `z`.
  - An open path would close with a straight chord.
- **A drawn fill** is a new element, for any fill with a hole, a gap or an edge the outline does not have.

```xml
<path fill="currentColor" fill-opacity="0" stroke="none" fill-rule="evenodd" d="…"></path>
```

- `stroke="none"` keeps a drawn fill from being stroked; it also marks the element as a drawn fill for selectors.
- Append it as the last child of the SVG, or of the `<g>` that moves it (section 9).
  - Never prepend or reorder: animation modules select the first match.
- Write `fill="currentColor"` literally; sites recolour `[fill="currentColor"]` while a tab sweeps in.
- Draw every knockout into the path itself.
  - Do not use masks, clip paths, filters, `style` attributes, classes, or strokes painted in the background colour.
- Leave Lucide's own dots alone: a `fill="currentColor"` with no `fill-opacity` is always on (`key-round`, `vault`).

## 2. The Site Contract

A site shows fills with three rules, scoped to the state that should show them:

```css
/* hgmx icons/FILL.md: the filled form of an active icon. */
.tab[aria-current] svg [fill-opacity="0"] {
  fill-opacity: 1;
}
.tab[aria-current] svg [stroke-opacity="1"] {
  stroke-opacity: 0;
}
.tab[aria-current] svg [stroke-width="1.5"] {
  stroke-width: 2.5;
}
```

- Replace `.tab[aria-current]` with the site's own state: a current tab, an open menu trigger, an open search panel.
- Keep `svg` in each selector.
  - The root `<svg>` carries `stroke-width="1.5"` too; a rule that matched it would bold every line.
- Copy the three rules whole; an icon may use any of the hooks.
- The contract sets no colour; the icon stays `currentColor`.
- It assumes the set's 1.5 stroke; a site that restyles the stroke width should not turn fills on.
  - The hook attributes sit on the parts themselves, so they override a `stroke-width` or `stroke-opacity` that a site sets on the icon or a parent.

## 3. Shape Picks the Treatment

Ask these in order and take the first that fits.

1. **Is the object a closed shape?** Fill it **solid**, and knock its details out (section 4).
2. **Is only part of it a closed mass, or would a full fill close an opening?** Fill that part: a **partial** fill.
3. **Is it a control symbol made only of lines?** Put it in a **container** (section 7).
4. **Is it a drawing made only of lines?** Make the lines **bold** (section 6).
5. **Would every treatment above destroy the detail that is the icon?** **Tint** it (section 8).

| Treatment | Use it when                             | Core icons                             |
| --------- | --------------------------------------- | -------------------------------------- |
| Solid     | A closed shape is the object            | house, layout-grid, wrench, book-open  |
| Partial   | Part is mass and part is opening        | inbox, film                            |
| Container | A control symbol has nothing to fill    | menu, x                                |
| Bold      | A drawing has lines and nothing to fill | activity, audio-lines, person-standing |
| Tint      | Detail too dense to knock out           | None of the 19                         |

**A control symbol names an action; a line drawing shows a thing.**
A control symbol is a glyph that names what a control does: close, add, confirm, expand, go, more, undo, reload.
Alone on a button it is the whole label.
A line drawing shows an object, a piece of content or a written notation.
The preview site's sitemap has both kinds:

| Control symbol: container | Says        | Line drawing: bold | Shows           |
| ------------------------- | ----------- | ------------------ | --------------- |
| menu                      | Open a menu | list               | Rows of content |
| chevrons-right            | Go on       | code               | Markup brackets |
| chevrons-up-down          | Expand      | braces             | Code braces     |
| arrow-down-up             | Reorder     | hash               | A character     |
| arrow-right-left          | Swap        | pilcrow            | A character     |
| check-check               | Confirm all | type               | A letterform    |
| undo-2                    | Undo        | terminal           | A prompt        |
| refresh-cw                | Reload      | logs               | Log lines       |
| repeat                    | Repeat      | link               | A chain         |
| power                     | Turn on     | activity           | A pulse trace   |

- `chevrons-right` and `code` are nearly the same strokes; one says "go" and the other shows markup.
- `menu` and `list` are both stacked bars; one opens a menu and the other shows a list.
- A circled drawing turns into another object: `person-standing` in a disc is the accessibility symbol.
- A control symbol that cannot be cut at section 5's widths goes bold; record why in section 10.

**One icon, one weight.**
When an icon fills or goes bold, every line that is not the edge of a fill or of an opening goes bold.
_A 1.5 line beside a solid shape or a 2.5 line reads as a second drawing._

- `search`'s handle, `signpost`'s post and `network`'s links follow their filled parts.
- `drafting-compass`' arc follows its legs.
- **A path that is both an edge and a free line goes bold whole.**
  - A hook covers a whole element, and section 11 keeps the path in one piece.
  - _A shape that grows by 0.5 is still the same shape._
  - Check section 5's gaps on the side that grew.
- **Fill every object, or the icon reads as half selected.** `network` fills all three nodes.

## 4. Solid Fills and Knockouts

**Build the fill from the outline's own `d`.**
Copy each closed contour into one path with `fill-rule="evenodd"`; a contour inside another becomes a hole.
The fill's edge then runs on the centreline of the stroke that bounds it, and the stroke finishes the edge.
`house` is its walls contour plus its door contour, closed with `z`.

**An opening keeps its stroke.**
A door, slot or window is already empty in the outline.
Knock out its inside and leave its stroke as the frame of the hole (`house`'s door, `film`'s sprockets).
The rule holds when the frame animates; section 9 says what the hole does then.

**An object inside a fill is cut.**
A person, glyph or mark is a thing, so its whole footprint becomes the hole.

- Add the cut hook to its strokes.
- Knock out the footprint: the outline moved 0.75 outward, with each radius 0.75 larger.
- `circle-user`'s head is a hole of radius 3.75, and its shoulders are the arch at radius 2.75.

**A line inside a fill inverts.**
Cut the line and leave a gap 1.5 wide where it ran, unless the line is one path that runs on outside the fill.
`book-open`'s spine becomes a gutter; `database`'s band becomes a groove.
A cut would also remove a line outside the fill, so `film`'s centre line stays drawn across the picture fill (section 10).

**Parts that overlap keep a 1.5 gap.**
Where one filled part passes behind another, end the back fill 1.5 from the front part's stroke.
Follow the front part's corner at a concentric radius (`messages-square`: 2 + 0.75 + 1.5 = 4.25).
_The outline leaves 2.5 there so line ends get air; a fill has no line end._

**Free edges need drawing.**
An edge that no stroke covers shows exactly as drawn.

- Where the fill runs on past the end of a kept stroke, continue it along the stroke's outer edge.
- Round a free convex corner by 0.75 to match the set's round joins.
- `messages-square`'s back bubble shows both rules at its two open ends.

**A fill that replaces its whole outline is drawn to the outer edge.**
When every stroke of a part is cut, draw the part 0.75 beyond its centreline so the icon keeps its footprint, unless it must match the size of its neighbours.
`blocks`' loose block fills to its centreline so it matches its 8-wide neighbours (section 10).

**Holes must not overlap or touch.**
`evenodd` fills an overlap back in.
Trace crossing cuts as one outline, as the X in `x` is a single hole.

**A filled form may reshape or turn its object; it never becomes another glyph.**

- Record the reason for a shift in section 10.
  - `database`'s groove sits 1.5 below its band so that both disks stay 5.5 tall once the lid takes its own gap.
- An icon that fills as a different symbol is wrong wherever it marks a current page.
  - `menu` fills as three bars in a disc, never as an X.
- A swap between two glyphs, such as open and close, belongs to the site.
  - The site shows `x`'s filled form while its trigger is open (section 10).

## 5. Weight at 24 px and 14 px

Phone bar icons render near 24 px, where one view-box unit is one pixel.
Drawer rows render near 14 px, where a 1.5 gap is under one CSS pixel; the widths below are the least that hold there on a 3× screen.

| Element            | Width           | Reason                                                      |
| ------------------ | --------------- | ----------------------------------------------------------- |
| Stroke             | 1.5             | The set's line.                                             |
| Bold line          | 2.5             | Lines 4 apart keep a 1.5 gap (`audio-lines`).               |
| Cut line or gap    | 1.5             | The footprint of the stroke it replaces.                    |
| Container glyph    | 2               | It is the only content of the disc.                         |
| Strip between cuts | 1.5 or more     | `menu`'s bars sit 3.5 apart.                                |
| Hole or island     | 2.5 or more     | `film`'s 2.5 × 3 sprocket holes are the smallest that read. |
| Tint               | `opacity="0.3"` | Section 8.                                                  |

- Never cut a gap thinner than 1.5; a dark line on a bright fill reads thinner than it measures.
- A hole that falls under 2.5 is filled in: `person-standing`'s head becomes a dot.
- Bold lines must keep a 1.5 gap; a drawing too dense for that takes a tint and stays at 1.5 (section 8).

## 6. Bold

Bold is the fill of a drawing that has nothing to fill.

- Add the bold hook to every line; the same element draws, so no animation changes.
  - `drafting-compass` bolds its legs and its arc.
- A small closed part of a bold figure takes both the fill and the bold hook.
  - `person-standing`'s head is a dot of radius 2.25 beside limbs 2.5 wide.
  - `drafting-compass`' hinge is a dot of radius 3.25.
- Bold alone lands near section 11's ink floor, so a line left at 1.5 can put the icon under it.

## 7. Containers

A control symbol made only of lines fills as a disc with the symbol cut out of it.
The disc is the control pressed in, which a heavier glyph alone would not show.

- **Disc:** radius 10.75 about (12, 12), the outer edge of Lucide's `circle`.
  - _A filled `circle-*` icon keeps its ring, so both kinds of disc are the same size._
- **Glyph:** cut every stroke of the outline, then knock the same glyph out 2 wide with round ends.
  - Scale it so its footprint reaches no further than 6 from the centre; the rim stays 4.75 wide.
  - Keep 1.5 or more between two cuts.
  - `x` is cut between (8.5, 8.5) and (15.5, 15.5).
  - `menu` is three bars from x 8.5 to 15.5 at y 8.5, 12 and 15.5, on the same four corners.
- **Holes:** cuts that stay apart are separate holes; cuts that cross are one hole (section 4).
- The disc is the only container; propose another shape before drawing one.

## 8. Tint

A tint is a drawn fill with `opacity="0.3"` that covers the object's silhouette.
It is appended last like every drawn fill, so it paints over the outline.
The outline still reads at full strength, because the tint is the same colour.

```xml
<rect width="18" height="18" x="3" y="3" rx="2" fill="currentColor" fill-opacity="0" stroke="none" opacity="0.3"></rect>
```

- **Use it last.** A tint is the weakest active state, so it must be the only treatment that keeps the icon.
  - It fits detail that cannot be knocked out at the widths in section 5: grids, tables, maps, dense charts.
- **Tint the object's silhouette** on the centreline; detail lines stay uncut.
- **None of the 19 uses it.** The fence above is `film` as it would be tinted.
  - `film` ships as a partial fill: its picture area takes a solid, and its sprockets stay open.
- **A tint alone can fall under section 11's ink floor;** it adds only 0.3 of the area it covers.
  - `film` tinted scores ×1.30.
  - Fill one part solid where a part has room for it.
  - Bold the lines as well where they keep section 5's 1.5 gap.
  - An icon tinted because bold lines would close its gaps does not go bold.
  - A tint still under the floor is an exception; record it in section 10.
- **Never animate `opacity` on a tint.**
  - Keyframes must end at 1, which would leave the tint solid.
  - To fade a tint with its part, wrap it in a `<g>` and animate the group.

## 9. Fills and Motion

A site plays the hover animation on the active icon after page load, so every fill is seen in motion.

**A fill shares its part's transform and opacity.**
A fill that stays still while its part moves is a defect.
A fill comes to share them in one of four ways:

- **Self fills and bold lines** are the animated element; change nothing.
- **A drawn fill that belongs to one moving part** joins it in a `<g>`, and the module animates the group.
  - `messages-square`'s reply and `book-open`'s pages are groups.
  - Keep the fill inside the part's centreline box so the group pivots where the part did.
  - A fill that follows section 4's free-edge rule may reach past the box when the part only translates.
  - `messages-square`'s reply fill reaches 0.75 past its box; a part that rotates or scales must stay inside.
- **A drawn fill inside an existing group** goes last in that group (`search`).
- **A drawn fill bounded by parts that move differently** stays in place and takes its subject's opacity.
  - Give it one more `animate()` call with the subject's opacity keyframes and duration.
  - The call counts toward the four that `GRAMMAR.md` section 7 allows; `database` uses all four.
  - `house`, `inbox`, `circle-user`, `database` and `blocks` use `opacity: [0.5, 1]`.
  - Copy opacity only; `circle-user`'s disc does not take its ring's turn.

```js
const fill = el.querySelector('path[stroke="none"]');
animate(fill, { opacity: [0.5, 1] }, { duration: τmax });
```

**Rules that follow.**

- **An object that moves on its own beat inside a solid is cut.** Its hole cannot follow a nod, pop or slide.
  - `circle-user`'s head is cut for this reason as well as section 4's.
- **An opening keeps its stroke, and its hole stays still.** The frame moves over a fixed hole.
  - `house`'s door frame grows from flat at τmid; until it lands, the hole shows without its frame.
  - That reads as the door opening, so the door is not cut.
- **A cut part keeps its animation.** It still plays wherever the fill is off.
- **A container's disc takes its glyph's verb.**
  - `x`'s disc pops with a 180° turn, as its bars do.
  - `menu`'s disc squeezes on one axis, `scaleY: [1, 0.8, 1.05, 1]`, which brings its bars together and back.
- **Select a drawn fill with `[stroke="none"]`.**
  - A module that selects every path must exclude it: `path:not([stroke="none"])` (`x`).
- **Never animate a hook.** `fill-opacity`, `stroke-opacity` and `stroke-width` belong to the site contract.
- **Wrapping changes selectors.** After adding a `<g>`, rerun the lint; every selector must still match.

## 10. Worked Examples

| Icon             | Treatment          | Fill                                                          |
| ---------------- | ------------------ | ------------------------------------------------------------- |
| house            | Solid              | Walls drawn with the door's inside knocked out.               |
| layout-grid      | Solid              | Each tile fills itself.                                       |
| messages-square  | Solid              | Front fills itself; back is drawn 1.5 behind it.              |
| inbox            | Partial            | Tray front below the floor line; the mouth stays open.        |
| audio-lines      | Bold               | All six bars.                                                 |
| circle-user      | Solid              | Disc drawn with head and shoulders cut out.                   |
| activity         | Bold               | The trace.                                                    |
| person-standing  | Bold               | Limbs bold; head fills and goes bold.                         |
| network          | Solid, bold links  | Each node fills itself.                                       |
| signpost         | Solid, bold post   | Sign fills itself.                                            |
| book-open        | Solid              | Pages drawn with a 1.5 gutter; spine cut.                     |
| database         | Solid              | Lid fills itself; two disks drawn; band cut.                  |
| film             | Partial            | Picture column drawn; sprocket cells stay open.               |
| drafting-compass | Bold               | Legs and arc bold; hinge fills and goes bold.                 |
| blocks           | Solid              | Stack cut and drawn as three squares; loose block fills, cut. |
| wrench           | Solid              | The one path fills itself.                                    |
| search           | Solid, bold handle | Lens drawn with a glint knocked out.                          |
| menu             | Container          | Bars cut; disc drawn with three bars knocked out.             |
| x                | Container          | Bars cut; disc drawn with the X knocked out.                  |

**Reasons for the choices that are not obvious.**

- **inbox:** a full fill would close the tray's mouth, and the mouth is what makes it a tray.
- **circle-user:** the disc fills and the person is cut out, as `x` is cut out of its disc.
  - The person's stroke-wide footprint keeps the head 7.5 across; a hole inside the strokes would be 4.5.
- **activity, audio-lines, person-standing:** nothing is closed, and a container would turn each into another object.
- **network, signpost and search:** links, post and handle go bold so nodes, sign and lens do not sit on hairlines.
- **book-open:** without the gutter the silhouette is a blob with a notch.
- **database:** a gap under the lid shows the top face; the band's groove moves down 1.5 to even the disks.
- **film:** the picture column is the mass and the sprocket cells are openings.
  - The centre line is one path across all three columns, so the two frames fill as one.
- **drafting-compass:** every line is bold, the arc included.
  - With the hinge carrying only the fill hook and the arc at 1.5, the icon scored ×1.41 and read as off in grayscale.
  - Bolding the hinge alone gave ×1.49; bolding the hinge and the arc gives ×1.70.
  - A filled sector between the legs reads as a cone.
- **blocks:** the stack's walls are one path that is both edge and divider, so it is cut and redrawn.
  - All four blocks are 8 × 8 on a 1.5 gap grid.
  - The loose block drops its stroke; kept, it would be 9.5 across beside 8.
- **search:** a plain disc reads as a paddle; the glint keeps it a lens.
  - The glint is a 1.5 arc in the upper left, at radius 4.75 about the lens centre.
- **menu:** the bars are redrawn 3.5 apart; at the outline's spacing, scaled into the disc, the strips between them would be 1 wide.
  - The preview site marks its Menus page with this icon, so the filled form must still be a menu.

**Exceptions to the ink floor.**
A fill that ships under section 11's floor has a row here; none of the 19 does.
The fill's review judges each exception from its own renders, so a row names no image.

| Icon | Treatment | Ratio | Reason |
| ---- | --------- | ----- | ------ |

- **Ratio** is the score from section 11.
- **Reason** says in a few words why the fill ships under the floor, usually what a heavier fill would break.

The fences below show structure; `…` stands for path data that the files hold in full.

**A solid with an opening** (`house`): the drawn fill is the walls' `d`, then the door's `d` closed with `z`.

```xml
<path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"></path>
<path d="M3 10a2 2 0 0 1 .709-1.528…a2 2 0 0 1-2-2z"></path>
<path fill="currentColor" fill-opacity="0" stroke="none" fill-rule="evenodd" d="M3 10…zM15 21…v8z"></path>
```

**A solid with an object cut out** (`circle-user`): the ring stays, and the person's strokes are cut.

```xml
<circle cx="12" cy="12" r="10"></circle>
<circle cx="12" cy="10" r="3" stroke-opacity="1"></circle>
<path d="M7 20.662V19a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v1.662" stroke-opacity="1"></path>
<path fill="currentColor" fill-opacity="0" stroke="none" fill-rule="evenodd" d="M12 2…zM12 6.25a3.75 3.75 0 1 0 0 7.5…zM6.25 20.182V19a2.75 2.75 0 0 1 2.75-2.75h6…z"></path>
```

**A fill that moves with its part** (`messages-square`): the front fills itself, and the reply shares a group with its fill.

```xml
<path d="M16 10a2 2 0 0 1-2 2H6.828…z" fill="currentColor" fill-opacity="0"></path>
<g>
	<path d="M20 9a2 2 0 0 1 2 2v10.286…a2 2 0 0 1-2-2v-1"></path>
	<path fill="currentColor" fill-opacity="0" stroke="none" d="M18.25 9a.75.75 0 0 1 .75-.75h1V9…A4.25 4.25 0 0 0 18.25 10z"></path>
</g>
```

**Bold with a filled dot** (`person-standing`):

```xml
<circle cx="12" cy="5" r="1" fill="currentColor" fill-opacity="0" stroke-width="1.5"></circle>
<path d="m9 20 3-6 3 6" stroke-width="1.5"></path>
```

**A container** (`menu`): the three bars are cut, and the disc carries them as three holes.

```xml
<path d="M4 5h16" stroke-opacity="1"></path>
<path d="M4 12h16" stroke-opacity="1"></path>
<path d="M4 19h16" stroke-opacity="1"></path>
<path fill="currentColor" fill-opacity="0" stroke="none" fill-rule="evenodd" d="M12 1.25a10.75 10.75 0 1 0 0 21.5…zM8.5 7.5h7a1 1 0 0 1 0 2h-7a1 1 0 0 1 0-2zM8.5 11…zM8.5 14.5…z"></path>
```

A site that draws its own hamburger copies the drawn fill from `svg/x.svg` into its markup for the open trigger.
The path is drawn for the 24-unit box at the size of the other icons.
The site's own bars should arrive at (8.5, 8.5)–(15.5, 15.5) and (8.5, 15.5)–(15.5, 8.5) before the disc replaces them.

## 11. Check a Fill

**The fill is invisible by default.**

- Remove the hooks, the drawn fills and any `<g>` added for a fill; the file must equal its previous version.
- Render the previous and the new file with no site CSS; they must match pixel for pixel, at rest and through the hover.

**The motion still passes.**
Run these from the repository root on every icon you touched.
The checker needs the gallery running as `GRAMMAR.md` section 10 says, and covers Chromium and Firefox by default.

```bash
node icons/check/lint.mjs --only house,inbox
node icons/check/check.mjs --modules "$NODE_MODULES" --only house,inbox
go test ./icons/...
```

The checker hovers the outline state only.

**The filled form reads.**
Apply the contract and look; no tool judges these.

- Put the outline beside the fill at 14 px, 24 px and 48 px, on a dark base, inactive colour beside accent.
  - Render at 3×, as section 5's widths assume.
- The fill must be the same object, plainly heavier, with every gap open at 14 px.
- Film the hover in the filled state and check each frame against section 9.
  - `check/film.mjs` films the default state, so add section 2's three rules to the page before filming.

**The filled form is "on" without its colour.**
An accent can be darker than the inactive colour, so the shape alone must carry the state.

- Render a bar or a row with one icon filled among its neighbours in outline, and remove the hue.
  - The filled icon must be the first one you notice.
- Measure the **ink ratio**: the area the filled form covers, divided by the area the outline covers.
- **The ink floor is ×1.5:** a fill scores that or more, or it is an exception.
  - The 19 score from ×1.61 (`network`) to ×6.15 (`x`).
  - `drafting-compass` with its hinge and arc left at 1.5 scored ×1.41 and failed the look as well.
- **Bold alone lands near the floor.** A line widened from 1.5 to 2.5 gains ×1.67.
  - With every stroke bold, the 317 icons in the preview site's sitemap have a median of ×1.67.
  - One in five scores under ×1.65: `hash` ×1.64, `command` and `waypoints` ×1.60.
  - `orbit` is lowest at ×1.49, and `square-dashed` is highest at ×2.11.
  - Solid dots and crossings gain less than a plain line, and short lines gain more.
- **A fill that reads right but scores under the floor is an exception,** whatever its treatment.
  - Never bold or fill a part only to raise the number.
  - Record its ratio and reason in section 10.
  - Leave the decision to ship it to the fill's review.

**Measure the ink ratio with these settings.**
Render the icon twice, in outline and filled, and compare the two coverages.

| Setting  | Value                                                             |
| -------- | ----------------------------------------------------------------- |
| Icon     | 24 CSS px, centred in a 36 CSS px cell and not clipped to its box |
| Scale    | 8 device pixels per CSS pixel; the cell is 288 × 288 pixels       |
| Colour   | White `currentColor` on a black page                              |
| Outline  | The file as it ships, with no contract                            |
| Filled   | The same file under section 2's three rules                       |
| Coverage | Mean of the cell's red channel ÷ 255                              |
| Ratio    | Filled coverage ÷ outline coverage, to two decimals               |

- The cell is wider than the icon so that bold caps and discs past the 24 box are counted.
- A pixel counts by its brightness, so antialiased edges and opacity count in part.
- Coverage × 2.25 is the share of the 24 box; `drafting-compass` covers 14.0% in outline and 23.8% filled.
- The scores on this page come from Chromium; `rsvg-convert` at these settings agrees within ×0.02.
