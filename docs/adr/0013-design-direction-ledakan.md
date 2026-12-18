# ADR 0013 — Design direction "Ledakan" (supersedes 0007)

Status: accepted by the owner ("Pilih Ledakan") · Date: 2026-12-18

## Context
The owner rejected the "Ruang Tamu" UI as very poor, then rejected two further
directions (dark "Panggung", serif "Ruang Tamu v2"), and supplied the final logo.
The logo is a burst of round bars in blue, orange, pink, yellow and ink.
Options and references: `docs/design/directions-v3.html`.

## Decision
Use the logo as the visual language.

- Palette (brand): Biru `#1538D6`, Oranye `#FF5A1F`, Merah Muda `#FF2E7E`, Kuning `#F5B700`, Tinta `#0E1330`; calm paper `#F7F8FC`.
- Type: Syne 800 for titles, names and numbers; Plus Jakarta Sans for text. Both self-hosted via Fontsource (CSP `font-src 'self' data:`).
- Shape: pill buttons and pill ticket tiers; hero cards radius 28.
- Text on Merah Muda, Oranye and Kuning is always Tinta; white only on Biru and Tinta (white fails AA on the first three).
- Light by default. Dark is opt-in (`data-theme="dark"`), never from the OS setting.
- Signature element `Burst`: a ring of 12 bars. Waiting room: bars light as the line moves. Ticket and QRIS: bars drain over the 30 s QR / payment window.
- Shared in `packages/ui`: tokens, `Logo`, `Burst`, `EventCard`, `TicketQR`, and base classes (`.btn`, `.pill`, `.chip`, `.badge`, `.hero-block`).

## Consequences
- `contrast.test.js` checks the new pairs in light and dark; yellow/orange text on white is not used.
- The logo SVG is traced from the PDF raster; replace `Logo.svelte` with the vector master when available.
- ADR 0007 is superseded.
