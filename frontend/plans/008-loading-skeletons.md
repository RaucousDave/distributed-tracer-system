# 008 — Skeleton placeholders for loading states

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: LOW
- **Category**: Missed opportunities (additive)
- **Estimated scope**: 2 files changed, 1 file added (`src/components/Skeleton.tsx`, `src/pages/Stats.tsx`, `src/pages/TraceList.tsx`, `src/pages/TraceDetail.tsx`), ~60 lines

## Problem

Loading states are bare text that gets replaced, so content jumps when TanStack Query resolves:

```tsx
/* src/pages/Stats.tsx */
{loading ? <p className="muted" role="status">Loading stats...</p> : null}
```

```tsx
/* src/pages/TraceList.tsx */
{traces.isPending ? <p className="muted" role="status">Loading traces...</p> : null}
```

```tsx
/* src/pages/TraceDetail.tsx */
{detail.isPending ? <p className="muted" role="status">Loading trace...</p> : null}
```

Each page already reads `isPending` from its TanStack Query hook (`useSummary`/`useServices`/`useErrors`, `useTraces`, `useTraceDetail`). The fix keeps that data flow and swaps only the placeholder markup. Skeletons are static blocks (no shimmer animation), so there is nothing to gate under reduced motion and no infinite motion to budget.

## Target

New file `src/components/Skeleton.tsx`:

```tsx
// Static skeleton blocks matching the shape of what loads.
// No animation by design: they hold layout, then swap for content.
export function SkeletonCard() {
  return (
    <div className="skel-card" aria-hidden="true">
      <span className="skel-line short" />
      <span className="skel-line" />
    </div>
  );
}

export function SkeletonRow() {
  return <div className="skel-row" aria-hidden="true" />;
}
```

CSS to append at the end of the component section in `src/index.css` (after `.spandetail dd`, before `.error`):

```css
.skel-card {
  background: var(--night); border: 1px solid var(--hairline);
  border-radius: 12px; padding: 24px;
  display: flex; flex-direction: column; gap: 10px;
}
.skel-row {
  height: 52px; border-radius: 8px;
  background: var(--faint); border: 1px solid var(--hairline);
}
.skel-line { height: 14px; border-radius: 6px; background: var(--faint); }
.skel-line.short { width: 40%; }
.skel-stack { display: flex; flex-direction: column; gap: 6px; }
```

Page swaps (loading text replaced, error and content paths untouched):

```tsx
/* Stats.tsx — replaces the loading paragraph */
{loading ? (
  <div className="statgrid" role="status" aria-label="Loading stats">
    <SkeletonCard /><SkeletonCard /><SkeletonCard /><SkeletonCard />
  </div>
) : null}
```

```tsx
/* TraceList.tsx — replaces the loading paragraph */
{traces.isPending ? (
  <div className="skel-stack" role="status" aria-label="Loading traces">
    <SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow />
  </div>
) : null}
```

```tsx
/* TraceDetail.tsx — replaces the loading paragraph */
{detail.isPending ? (
  <div className="skel-stack" role="status" aria-label="Loading trace">
    <SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow />
  </div>
) : null}
```

Each page must import the new component: `import { SkeletonCard } from '../components/Skeleton';` (Stats) or `import { SkeletonRow } from '../components/Skeleton';` (lists). Keep the existing `role="status"` on the wrapper so screen readers announce loading exactly as before.

## Repo conventions to follow

- Components live in `src/components/` as default or named TSX exports (exemplar: `src/components/StatCard.tsx`). Data flow stays in TanStack Query hooks; the skeleton renders purely from the existing `isPending` flags.

## Steps

1. Create `src/components/Skeleton.tsx` exactly as in Target.
2. Append the five skeleton CSS rules to `src/index.css` between `.spandetail dd` and `.error`.
3. In `src/pages/Stats.tsx`, replace the loading paragraph with the 4 card skeleton grid and add the import.
4. In `src/pages/TraceList.tsx`, replace the loading paragraph with 5 skeleton rows and add the import.
5. In `src/pages/TraceDetail.tsx`, replace the loading paragraph with 6 skeleton rows and add the import.

## Boundaries

- Do NOT touch error states, empty states, filters, pagination, or fetching logic.
- Do NOT add shimmer or pulse animation. Static blocks only.
- Do NOT add new dependencies.
- If any cited markup differs (drift since commit `2d8532e`), STOP and report instead of improvising.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: throttle the network (DevTools Network panel, Slow 3G), load each page, and confirm placeholders hold the layout shape with no jump when content swaps in. Confirm screen reader announces the loading status.
- Toggle `prefers-reduced-motion` and confirm skeletons look identical (nothing to gate by design).
- **Done when**: all three pages show shape holding skeletons while pending and content swaps without layout jump.
