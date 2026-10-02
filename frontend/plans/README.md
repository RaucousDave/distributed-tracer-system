# Animation plans — execution order

Audit commit: `2d8532e`. All plans target `distributed-tracer/frontend`.

| Plan | Title | Severity | Status | Depends on |
|---|---|---|---|---|
| 001 | Delete dead App.css | LOW | TODO | none |
| 002 | Add shared motion tokens | LOW | TODO | 001 (clean slate, same file area) |
| 003 | Ease the instant hover snaps | LOW | TODO | 002 |
| 004 | Add press feedback to pressable elements | MEDIUM | TODO | 002 |
| 005 | Scope reduced motion to movement only | LOW | TODO | none (apply any time, verify after 006 and 007) |
| 006 | Waterfall rows enter with stagger | LOW | TODO | 002 |
| 007 | Stat cards stagger in | LOW | TODO | 002 |
| 008 | Skeleton placeholders for loading states | LOW | TODO | none |

Recommended order: 001, 002, 003, 004, 006, 007, 008, 005 last so the reduced motion guard is verified against every entrance it covers.

Notes:

- 003 and 004 both extend the same `transition` lines on `.btn-ghost` and `.wf-row`. If executed by different agents, run 003 first, then 004 merges into its lines.
- 005 should be re verified after 006 and 007 land: rows and cards must appear instantly under emulated reduced motion.
- No plan adds dependencies or touches data fetching. TanStack Query flow is unchanged throughout.
