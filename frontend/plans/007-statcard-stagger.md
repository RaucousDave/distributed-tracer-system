# 007 — Stat cards stagger in

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: LOW
- **Category**: Missed opportunities (additive)
- **Estimated scope**: 2 files (`src/index.css`, `src/pages/Stats.tsx`), ~20 lines

## Problem

The four summary cards on `/` teleport in alongside the charts. Same all at once block entrance as the waterfall, smaller scale: total traces, avg duration, error rate, and total spans appear in one frame with no path for the eye.

Current card grid (`src/pages/Stats.tsx`):

```tsx
{summary.data ? (
  <div className="statgrid">
    <StatCard label="Total traces" value={summary.data.total_traces.toLocaleString()} hint="Distinct trace ids" />
    <StatCard label="Avg duration" value={`${summary.data.avg_duration_ms} ms`} hint="Mean span duration" />
    <StatCard label="Error rate" value={formatRate(summary.data.error_rate)} hint="Error spans share" />
    <StatCard label="Total spans" value={summary.data.total_spans.toLocaleString()} hint="Rows in spans table" />
  </div>
) : null}
```

and the card style (`src/index.css:106-109`):

```css
.statcard {
  background: var(--night); border: 1px solid var(--hairline);
  border-radius: 12px; padding: 24px;
}
```

## Target

Same entrance language as plan 006 so the app moves as one system: 200ms house ease-out, 60ms stagger across the four cards, transform and opacity only.

CSS to append after the `.stat-hint` rule (`src/index.css:112`):

```css
@keyframes card-in {
  from { opacity: 0; transform: translateY(6px); }
  to { opacity: 1; transform: none; }
}
.statcard.enter {
  animation: card-in 200ms var(--ease-out) both;
}
```

TSX change: extend the existing `StatCard` component (`src/components/StatCard.tsx`) with an optional `delay` prop:

```tsx
export default function StatCard({
  label,
  value,
  hint,
  delay = 0,
}: {
  label: string;
  value: string;
  hint?: string;
  delay?: number;
}) {
  return (
    <div className="statcard enter" style={{ animationDelay: `${delay}ms` }}>
      <p className="stat-label">{label}</p>
      <p className="stat-value">{value}</p>
      {hint ? <p className="stat-hint">{hint}</p> : null}
    </div>
  );
}
```

Current `StatCard` source for reference (`src/components/StatCard.tsx`):

```tsx
export default function StatCard({
  label,
  value,
  hint,
}: {
  label: string;
  value: string;
  hint?: string;
}) {
  return (
    <div className="statcard">
      <p className="stat-label">{label}</p>
      <p className="stat-value">{value}</p>
      {hint ? <p className="stat-hint">{hint}</p> : null}
    </div>
  );
}
```

and the four usages gain delays `0`, `60`, `120`, `180`:

```tsx
<StatCard label="Total traces" value={summary.data.total_traces.toLocaleString()} hint="Distinct trace ids" delay={0} />
<StatCard label="Avg duration" value={`${summary.data.avg_duration_ms} ms`} hint="Mean span duration" delay={60} />
<StatCard label="Error rate" value={formatRate(summary.data.error_rate)} hint="Error spans share" delay={120} />
<StatCard label="Total spans" value={summary.data.total_spans.toLocaleString()} hint="Rows in spans table" delay={180} />
```

## Repo conventions to follow

- Tokens `var(--ease-out)` from plan 002. The executor already owns `StatCard` (it was built in this repo), so extending its props matches existing patterns.

## Steps

1. Requires plan 002 applied first.
2. In `src/index.css`, append the `@keyframes card-in` block and `.statcard.enter` rule after `.stat-hint`.
3. In `src/components/StatCard.tsx`, add the optional `delay` prop and apply the `enter` class plus delay style exactly as in Target.
4. In `src/pages/Stats.tsx`, add delays 0, 60, 120, 180 to the four `StatCard` usages in order.

## Boundaries

- Do NOT touch `ServiceBars`, `ErrorsChart`, or fetching logic. Cards only.
- Do NOT animate layout properties. Transform and opacity only.
- Do NOT add new dependencies.
- If the cited code differs (drift since commit `2d8532e`), STOP and report instead of improvising.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: load `/` and confirm the four cards rise in left to right order within ~400ms total, matching the waterfall entrance language from plan 006.
- Toggle `prefers-reduced-motion` and confirm cards appear instantly (plan 005 collapses the entrance).
- **Done when**: staggered entrance plays once per data load and is instant under reduced motion.
