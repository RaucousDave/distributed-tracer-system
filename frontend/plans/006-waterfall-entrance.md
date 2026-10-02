# 006 — Waterfall rows enter with stagger

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: LOW
- **Category**: Missed opportunities (additive)
- **Estimated scope**: 2 files (`src/index.css`, `src/components/WaterfallChart.tsx`), ~30 lines

## Problem

Trace detail content teleports in. When TanStack Query resolves, all waterfall rows appear in the same frame with no transition, so a 6 span healthy trace pops as one block and the eye gets no path from parent to child.

Current row rendering (`src/components/WaterfallChart.tsx:64-98`) maps rows to plain `.wf-row` buttons with no entrance, and the stylesheet defines no keyframes:

```css
/* src/index.css:202-207 */
.wf-row {
  display: grid; grid-template-columns: auto 150px 1fr 80px; gap: 10px; align-items: center;
  background: transparent; border: 1px solid transparent; border-radius: 8px;
  padding: 8px; cursor: pointer; color: var(--paper); text-align: left; width: 100%;
  font-family: var(--sans); font-size: 14px;
}
```

Trace detail is an occasional view, so it owns delight budget. Stagger is decorative and must never block interaction.

## Target

Rows fade and rise 4px in 200ms with the house ease-out, staggered 40ms apart and capped so long traces do not cascade forever. Transform and opacity only (GPU cheap; width and layout are never animated).

CSS to append after the `.wf-dur` rule (`src/index.css:230`):

```css
@keyframes wf-row-in {
  from { opacity: 0; transform: translateY(4px); }
  to { opacity: 1; transform: none; }
}
.wf-row.enter {
  animation: wf-row-in 200ms var(--ease-out) both;
}
```

TSX change in `src/components/WaterfallChart.tsx`: the row `map` callback currently destructures `({ node, depth, guides, isLast })`. Change it to also take the index and set a capped per row delay:

```tsx
{rows.map(({ node, depth, guides, isLast }, i) => {
```

and on the row button add the class and delay:

```tsx
className={`wf-row enter${active ? ' active' : ''}${node.status === 'ERROR' ? ' is-error' : ''}`}
style={{ animationDelay: `${Math.min(i, 10) * 40}ms` }}
```

Note: the button previously had no `style` prop, so this adds one. Delay cap: index 10 and above share 400ms, so a 20 span trace finishes entering at ~600ms total. Pointer events are never disabled during entrance, so selection works mid cascade.

## Repo conventions to follow

- Tokens `var(--ease-out)` from plan 002. Keyframes live in `src/index.css` beside the component rules (there is no separate tokens stylesheet). Data still flows only through the existing `useTraceDetail` query; no fetching changes.

## Steps

1. Requires plan 002 applied first (the `--ease-out` token must exist).
2. In `src/index.css`, append the `@keyframes wf-row-in` block and `.wf-row.enter` rule after `.wf-dur`.
3. In `src/components/WaterfallChart.tsx`, add the index param, the `enter` class, and the capped `animationDelay` style. No other markup changes.

## Boundaries

- Do NOT animate `width`, `left`, or any layout property. Transform and opacity only.
- Do NOT touch bar geometry math (`left`/`width` percentages) or the ruler.
- Do NOT add new dependencies.
- If the cited code differs (drift since commit `2d8532e`), STOP and report instead of improvising.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: open a 6 span trace and confirm rows cascade parent first with a soft rise, total entrance under ~650ms. Spam click rows mid entrance and confirm selection never restarts or blocks.
- In DevTools set playback to 10 percent (Animations panel) and confirm each row fades plus rises 4px with no horizontal motion.
- Toggle `prefers-reduced-motion` and confirm rows appear instantly (plan 005 collapses the entrance) with selection intact.
- **Done when**: entrance is staggered, capped, transform only, and instant under reduced motion.
