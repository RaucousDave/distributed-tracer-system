# 002 — Add shared motion tokens

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: LOW
- **Category**: Cohesion & tokens
- **Estimated scope**: 1 file (`src/index.css`), ~10 lines added

## Problem

Motion values have nowhere to live. Hover states snap instantly (see plan 003) and pressable elements have no press curve (see plan 004), and each future edit would hand-type its own easing. Five hand-typed cubic-beziers that almost match is exactly the consolidation failure to avoid.

Current tokens (`src/index.css:3-19`):

```css
:root {
  --night: #150f23;
  --ink: #1f1633;
  --paper: #ffffff;
  --lime: #c2ef4e;
  --pink: #fa7faa;
  --violet: #6a5fc1;
  --violet-deep: #422082;
  --violet-mid: #79628c;
  --hairline: #362d59;
  --muted: #bdb8c0;
  --faint: #3f3849;
  --focus: #9dc1f5;
  --sans: 'Rubik', system-ui, -apple-system, 'Segoe UI', sans-serif;
  --mono: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  color-scheme: dark;
}
```

No `--ease-*` or `--dur-*` tokens exist.

## Target

Exact tokens appended inside `:root`, after `--mono`, values copied from the audit playbook:

```css
:root {
  /* ... existing tokens unchanged ... */
  --mono: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  --ease-out: cubic-bezier(0.23, 1, 0.32, 1);
  --ease-in-out: cubic-bezier(0.77, 0, 0.175, 1);
  --dur-fast: 120ms;
  --dur-base: 160ms;
  --dur-slow: 240ms;
  color-scheme: dark;
}
```

Curve roles: `--ease-out` for entering, exiting, and interactive feedback; `--ease-in-out` reserved for on-screen movement. Durations respect the UI budget (button press 100 to 160ms, hovers near 120ms, dropdown scale motion 150 to 250ms). Nothing in this plan consumes the tokens; plans 003 and 004 do.

## Repo conventions to follow

- Tokens live in `src/index.css` `:root` alongside color tokens (exemplar: `--lime: #c2ef4e;` at `src/index.css:7`). Motion tokens follow the same pattern, referenced as `var(--ease-out)` at use sites.

## Steps

1. In `src/index.css`, add the six token lines inside `:root` between the `--mono` line and the `color-scheme` line, exactly as in Target.
2. Confirm no other rule in the file is modified.

## Boundaries

- Do NOT touch any selector outside `:root`.
- Do NOT add new dependencies.
- Do NOT apply the tokens anywhere yet (plans 003 and 004 do that).
- If the `:root` block differs from the Problem excerpt (drift since commit `2d8532e`), STOP and report instead of improvising.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: open `/` and confirm nothing looks or moves differently. This plan must be visually silent.
- **Done when**: the six token lines exist verbatim in `:root` and the build passes with zero visual change.
