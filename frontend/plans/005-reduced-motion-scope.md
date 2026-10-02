# 005 — Scope reduced motion to movement only

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: LOW
- **Category**: Accessibility
- **Estimated scope**: 1 file (`src/index.css`), 1 media query changed

## Problem

The reduced motion block removes every transition and animation outright:

```css
/* src/index.css:261-263 */
@media (prefers-reduced-motion: reduce) {
  * { transition: none !important; animation: none !important; }
}
```

Reduced motion means fewer and gentler animations, not zero. Comprehension aids such as color and opacity fades should survive; only position and scale movement should go. As written, a user who needs reduced motion also loses the hover and selection fades added by plans 003, 004, 006, and 007.

## Target

Exact replacement block. Transform and entrance animations are disabled; color, background, border, and opacity transitions survive:

```css
@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
  }
  .wf-row,
  .wf-bar,
  .statcard,
  .wf-tick-label {
    transform: none !important;
  }
}
```

Why this shape: collapsing durations to near zero keeps state changes instant (no movement to perceive) while preserving the end state that opacity and color transitions communicate. The explicit `transform: none` guard covers entrance keyframes from plans 006 and 007, whose `both` fill mode would otherwise leave rows offset if an animation is cut mid flight.

## Repo conventions to follow

- This block stays at the end of `src/index.css`, after the responsive queries, as the final override. No new files.

## Steps

1. In `src/index.css`, replace the three line reduced motion block with the Target block verbatim.
2. Confirm no other media query in the file is modified.

## Boundaries

- Do NOT touch any other selector or breakpoint.
- Do NOT add new dependencies.
- If the block differs from the Problem excerpt (drift since commit `2d8532e`), STOP and report instead of improvising.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: with `prefers-reduced-motion` emulated (Rendering panel), hover nav links and table rows and confirm the color fade still applies but nothing moves. Open a trace detail and confirm rows appear instantly with no rise or stagger.
- With reduced motion off, confirm hovers fade and entrances play normally.
- **Done when**: reduced motion removes movement only; color and opacity feedback remain in both modes.
