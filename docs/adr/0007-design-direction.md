# ADR 0007 — Design direction "Ruang Tamu"

Status: tokens accepted (Phase 0); components wait for explicit approval · Date: 2026-12-17

## Context
A first dark "backstage" direction was rejected by the owner as not friendly
enough. War-ticket moments are stressful; the UI should calm people down.

## Decision
Light, calm palette with one action color and sparing status colors:

| Token | Hex | Use |
|---|---|---|
| Laguna | #1F7A8C | primary actions, white text |
| Laguna muda | #E2F1F3 | soft status backgrounds |
| Mentari | #FFC857 | good news only (chip #FFF1CC / #6B4A00) |
| Koral | #EE6A50 | urgent only (chip #FDE8E3 / #B43A24) |
| Kabut | #F6F7FB | page background |
| Putih | #FFFFFF | cards |
| Abu | #5B6478 | secondary text |
| Tinta | #1E2433 | main text |

Plus Jakarta Sans only (400/500/700/800). Radius 14. Type scale
13/16/20/28/40/64. Spacing in multiples of 4. Tap targets ≥ 44 px. Motion off
under `prefers-reduced-motion`.

Tokens live in `packages/ui/src/tokens.css`; `npm test` there checks every
text/background pair is ≥ 4.5:1 (WCAG AA) in light and dark.
