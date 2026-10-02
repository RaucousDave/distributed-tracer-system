# 003 — Ease the instant hover snaps

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: LOW
- **Category**: Easing & duration
- **Estimated scope**: 1 file (`src/index.css`), 6 hover rules changed

## Problem

Every hover state in the app snaps in 0ms. Nav links, trace links, table rows, waterfall rows, and ghost buttons all jump between colors with no transition, which reads as jumpy on elements hit tens of times per day.

Current rules with instant changes:

```css
/* src/index.css:75 */
.navlink:hover { color: var(--paper); background: var(--faint); }
```

```css
/* src/index.css:103 */
.link:hover { color: var(--lime); }
```

```css
/* src/index.css:158 */
.btn-ghost:hover { background: var(--violet-mid); }
```

```css
/* src/index.css:165 */
.table tbody tr:hover { background: var(--faint); }
```

```css
/* src/index.css:208 */
.wf-row:hover { background: var(--faint); }
```

```css
/* src/index.css:209 */
.wf-row.active { border-color: var(--lime); background: var(--faint); }
```

None of these selectors declares a `transition`. These are hover and color changes, so the correct easing is plain `ease` at a short duration; the shared `--ease-out` token from plan 002 is the house equivalent and keeps one curve.

## Target

Each hovered element gets a short `background-color` and `color` transition on its base rule. Exact end state per rule (120ms, house ease-out token):

```css
.navlink {
  color: var(--muted); text-decoration: none;
  padding: 8px 14px; border-radius: 8px; font-weight: 500;
  min-height: 44px; display: inline-flex; align-items: center;
  transition: background-color var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);
}
```

```css
.link { color: var(--paper); transition: color var(--dur-fast) var(--ease-out); }
```

```css
.btn-ghost {
  background: var(--faint); color: var(--paper);
  border: 1px solid var(--hairline); border-radius: 12px;
  padding: 8px 16px; font-weight: 500; font-size: 14px;
  min-height: 44px; cursor: pointer;
  transition: background-color var(--dur-fast) var(--ease-out);
}
```

```css
.table tbody tr { transition: background-color var(--dur-fast) var(--ease-out); }
```

```css
.wf-row {
  display: grid; grid-template-columns: auto 150px 1fr 80px; gap: 10px; align-items: center;
  background: transparent; border: 1px solid transparent; border-radius: 8px;
  padding: 8px; cursor: pointer; color: var(--paper); text-align: left; width: 100%;
  font-family: var(--sans); font-size: 14px;
  transition: background-color var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out);
}
```

Notes: only `background-color`, `color`, and `border-color` are transitioned (never `transition: all`, which would drag unintended properties off GPU). The `.wf-row.active` rule needs no edit; it inherits the row transition. The `.table tbody tr:hover` and `.wf-row:hover` declarations themselves are unchanged.

## Repo conventions to follow

- Reference the shared tokens from plan 002 (`var(--dur-fast)`, `var(--ease-out)`) exactly as the color rules reference `var(--faint)`. Do not hand-type `120ms` or any cubic-bezier.

## Steps

1. Requires plan 002 applied first (tokens must exist).
2. Add the `transition` line to `.navlink` (`src/index.css:70-74`), keeping all existing declarations.
3. Add the `transition` line to `.link` (`src/index.css:102`).
4. Add the `transition` line to `.btn-ghost` (`src/index.css:152-157`).
5. Add a new `.table tbody tr` base rule with the transition (the hover-only rule at line 165 stays as is).
6. Add the `transition` line to `.wf-row` (`src/index.css:202-207`).

## Boundaries

- Do NOT touch durations, colors, padding, or layout. Motion properties only.
- Do NOT use `transition: all` anywhere.
- Do NOT add new dependencies.
- If any cited rule differs from the Problem excerpts (drift since commit `2d8532e`), STOP and report instead of improvising.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: hover each nav link, a table row, a waterfall row, and a ghost button and confirm a quick soft fade of about a blink instead of a snap. Sweep the pointer rapidly across table rows and confirm no lag or trailing.
- **Done when**: all five hover surfaces fade in ~120ms and rapid sweeping stays smooth.
