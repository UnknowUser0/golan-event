# 0012 — Mobile app: Tauri v2, community push plugin, offline gate

Status: accepted (Phase 7)

## Context

Spec §11 asks for an iOS/Android app with two modes: participants see
their tickets (rotating QR that works offline) and get war-ticket
reminders; staff scan tickets at the gate, offline when the venue has no
signal. Push goes through Novu. The app must have real native features so
App Store review does not reject it as a wrapped website (guideline 4.2).

## Decision

1. **Tauri v2 + SvelteKit (adapter-static).** One page, routed on the
   client. Screens follow spec §10: tabs Jelajah / Cari / Tiket / Profil,
   44 px touch targets. Types, formatting, the QR algorithm, the design
   tokens, `EventCard` and `TicketQR` moved to `packages/ui` and are shared
   with the web app, so both draw the same QR from the same code.
2. **Sign-in in the system browser.** Logto's native app (created by
   `logto-bootstrap`, `LOGTO_MOBILE_APP_ID`) with PKCE; the callback comes
   back through the `id.golan.app://callback` deep link. Google refuses
   embedded webviews, so this is the only way that works.
3. **Buying stays on the web.** "Beli tiket" opens the event page in the
   browser: QRIS, the waiting room and Turnstile stay in one place that we
   load-test. The app shows the tickets once issued.
4. **Tickets offline.** The ticket list and each valid ticket's QR key are
   cached on the phone with the server clock offset; the QR rotates every
   30 s without a network (ADR 0009). Returning to the app refreshes, so a
   used or transferred ticket stops showing a code.
5. **Gate offline.** Staff download the event manifest before doors open.
   Each scan goes to checkin-svc when reachable (atomic across gates); when
   not, the phone decides from the manifest and queues the scan for
   `SyncScans`, which runs again as soon as the network returns. Sign-out
   is refused while scans are queued. Feedback is full-screen green or red
   plus haptics.
6. **War-ticket reminders are local.** "Ingatkan saya" schedules a local
   notification 10 minutes before the next tier opens, corrected by the
   server clock offset. No server job, works without push permission
   tokens, and fires even if our backend is busy that minute.
7. **Push: `tauri-plugin-notifications` (community).** There is no
   official Tauri push plugin. We use Choochmeque's
   `tauri-plugin-notifications` 0.5.0-rc.18 (`push-notifications` feature),
   pinned exactly. It returns an FCM token on Android and a raw APNs token
   on iOS, so notification-svc gets `RegisterPushDevice{platform, token}`
   and stores it on the Novu subscriber under the `fcm` or `apns`
   provider. Novu keeps at most 10 tokens per provider per user (newest
   win); sign-out unregisters the phone. This supersedes ADR 0010's "FCM
   only": iOS now needs Novu's APNs integration (`APNS_*`).

## Risks

- **Push plugin.** A release candidate maintained by one person. Mitigation:
  exact pin, a thin wrapper (`apps/mobile/src/lib/push.ts`) so a swap
  touches one file, and push is never on a critical path (reminders are
  local, tickets are in the app). Alternative looked at:
  `tauri-plugin-remote-push` (no release since mid-2025).
- **APNs field names.** The Novu APNs credential fields in
  `notification-svc` (`secretKey`, `apiKey` = Key ID, `projectName` =
  Team ID, `applicationId` = Bundle ID, `secure` = production) are
  **TODO verifikasi** against a real Novu before the first iOS release.
- **Token storage.** Logto's refresh token sits in the app's own storage,
  readable on a rooted phone. Upgrade path: the OS keychain via a
  keyring/stronghold plugin.
- **Offline gate.** Two offline gates can admit the same ticket once each;
  the earliest upload wins and the later one comes back as a duplicate for
  staff to follow up. Tickets sold after the manifest download are refused
  offline. Both are the trade-off ADR 0009 accepted.
- **Novu token list race.** Registering reads, merges and writes the token
  list; two phones registering in the same instant can drop one token,
  which comes back at that phone's next app start.

## Not done here (needs a developer machine)

`tauri android init` / `tauri ios init`, `google-services.json`, the APNs
key and Push Notifications entitlement, camera usage strings
(`NSCameraUsageDescription`), signing, and store listings. This sandbox has
no Android SDK or Xcode, so the native projects are generated on a dev
machine; the README lists the steps.
