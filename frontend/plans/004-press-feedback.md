# 004 — Add press feedback to pressable elements

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: MEDIUM
- **Category**: Physicality & origin
- **Estimated scope**: 1 file (`src/index.css`), 2 rules changed

## Problem

Nothing in the app confirms a press. Ghost buttons and waterfall rows (both real `<button>` elements) go straight from hover to action with no `:active` state, so clicks feel unacknowledged, especially on the waterfall rows that drive the span inspector.

Current rules (no `:active` anywhere in the file):

```css
/* src/index.css:152-159 */
.btn-ghost {
  background: var(--faint); color: var(--paper);
  border: 1px solid var(--hairline); border-radius: 12px;
  padding: 8px 16px; font-weight: 500; font-size: 14px;
  min-height: 44px; cursor: pointer;
}
.btn-ghost:hover { background: var(--violet-mid); }
.btn-ghost:disabled { opacity: 0.45; cursor: not-allowed; }
```

```css
/* src/index.css:202-209 */
.wf-row {
  display: grid; grid-template-columns: auto 150px 1fr 80px; gap: 10px; align-items: center;
  background: transparent; border: 1px solid transparent; border-radius: 8px;
  padding: 8px; cursor: pointer; color: var(--paper); text-align: left; width: 100%;
  font-family: var(--sans); font-size: 14px;
}
.wf-row:hover { background: var(--faint); }
.wf-row.active { border-color: var(--lime); background: var(--faint); }
```

## Target

Subtle press shrink on both buttons, transform only (GPU cheap), 160ms house ease-out per the button press budget (100 to 160ms):

```css
.btn-ghost {
  background: var(--faint); color: var(--paper);
  border: 1px solid var(--hairline); border-radius: 12px;
  padding: 8px 16px; font-weight: 500; font-size: 14px;
  min-height: 44px; cursor: pointer;
  transition: background-color var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out), transform var(--dur-base) var(--ease-out);
}
.btn-ghost:hover { background: var(--violet-mid); }
.btn-ghost:active { transform: scale(0.97); }
.btn-ghost:disabled { opacity: 0.45; cursor: not-allowed; }
```

```css
.wf-row {
  display: grid; grid-template-columns: auto 150px 1fr 80px; gap: 10px; align-items: center;
  background: transparent; border: 1px solid transparent; border-radius: 8px;
  padding: 8px; cursor: pointer; color: var(--paper); text-align: left; width: 100%;
  font-family: var(--sans); font-size: 14px;
  transition: background-color var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out), transform var(--dur-base) var(--ease-out);
}
.wf-row:active { transform: scale(0.99); }
```

Scale stays subtle: `0.97` on the small ghost button, `0.99` on full-width waterfall rows (a full `0.97` on a wide row would visibly shift the timeline). If plan 003 already added a `transition` line to these rules, extend that line with the `transform` segment instead of duplicating it.

## Repo conventions to follow

- Reference shared tokens `var(--dur-base)` and `var(--ease-out)` from plan 002. Nav links (`.navlink`) are links, not buttons, and intentionally get no press shrink.

## Steps

1. Requires plan 002 applied first (tokens must exist). Coordinate with plan 003 if both touch the same `transition` lines: merge into one `transition` declaration per rule.
2. In `src/index.css`, extend `.btn-ghost` with the transform transition segment and add the `.btn-ghost:active` rule.
3. In `src/index.css`, extend `.wf-row` with the transform transition segment and add the `.wf-row:active` rule.

## Boundaries

- Do NOT touch nav links, table rows, or badges. Buttons only.
- Do NOT go below `scale(0.95)` on anything.
- Do NOT add new dependencies.
- If the cited rules differ from the Problem excerpts (drift since commit `2d8532e`), STOP and report instead of improvising.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: press and hold a ghost button and a waterfall row and confirm a slight shrink that releases cleanly. Click rapidly and confirm no stuck shrunken state.
- Toggle `prefers-reduced-motion` (Rendering panel) and confirm the shrink is gone but the button still activates.
- **Done when**: both buttons give tactile press feedback at rest motion settings and none under reduced motion.
