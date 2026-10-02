# 001 — Delete dead App.css

- **Status**: DONE
- **Commit**: 2d8532e
- **Severity**: LOW
- **Category**: Cohesion & tokens
- **Estimated scope**: 1 file deleted, 0 files changed

## Problem

`src/App.css` is not imported by anything, but it holds the only two `transition` declarations in the app. Any future motion edit will trip over them or copy their weak values (bare `0.3s` with default `ease`).

Current dead code (`src/App.css:1-18`):

```css
.counter {
  font-size: 16px;
  padding: 5px 10px;
  border-radius: 5px;
  color: var(--accent);
  background: var(--accent-bg);
  border: 2px solid transparent;
  transition: border-color 0.3s;
  margin-bottom: 24px;

  &:hover {
    border-color: var(--accent-border);
  }
```

and (`src/App.css:128`):

```css
    transition: box-shadow 0.3s;
```

No file in `src/` references `App.css` or its classes (`counter`, `hero`, `ticks`). Verified: `App.tsx` imports only `./components/Layout` and pages, `main.tsx` imports only `./index.css` and `./App.tsx`.

## Target

The file no longer exists. No import changes needed anywhere. End state:

```text
src/App.css — deleted
```

## Repo conventions to follow

- Live styles live only in `src/index.css` under `:root` tokens (`src/index.css:3-19`). Deleting the dead file leaves one stylesheet, matching how the app already builds.

## Steps

1. Delete `src/App.css` from disk.
2. Confirm no import of `App.css` or its classes remains: search `src/` for `App.css`, `counter`, `ticks`, `next-steps`.

## Boundaries

- Do NOT touch `src/index.css` or any `.tsx` file.
- Do NOT add new dependencies.
- If any `.tsx` file imports `App.css` (drift since commit `2d8532e`), STOP and report instead of deleting.

## Verification

- **Mechanical**: run `npx tsc -b` (expect no output), then run `npm run build` (expect vite build success).
- **Feel check**: open `/`, `/traces`, and a trace detail page and confirm they look identical to before deletion.
- **Done when**: `src/App.css` is gone, search finds zero references, typecheck and build pass.
