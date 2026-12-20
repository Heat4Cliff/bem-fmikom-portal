# Admin notifications, user actions and hero motion

## Changes
- Added an authenticated recent activity endpoint. It returns up to 50 aspiration/registration events, removes private applicant/aspiration contents from summaries, and filters division-head data by division. Deleted registration forms are excluded.
- Added a notification page and polling bell (30 seconds while visible). A per-user last-seen timestamp is stored only in the current browser; it is not a synchronized server-side read state. Page visits mark the displayed events seen in that browser.
- Replaced the user actions details popover with a portaled Radix dropdown and kept mobile cards.
- Replaced dynamic inline card transforms with CSP-compatible styles; updated depth transforms and carousel timing. At the user's request, slides advance every five seconds without a visible play button, including when reduced motion is enabled. System-level reduced-motion styles still suppress transitions; keyboard users can pause.

## STATIC VERIFICATION
- TypeScript noEmit and Biome lint passed for changed frontend files; Go formatting applied.

## AUTOMATED TEST
- Targeted carousel, notification page, admin shell and public home tests passed (18 tests before the reduced-motion override; 3 focused notification/carousel tests subsequently passed including override).
- Go service and handler unit tests passed. The existing full router integration suite fails before reaching feature assertions: migration round-trip expects version 00013 immediately after one DOWN, but the current latest migration is 00014. No full-suite pass is claimed.

## INTEGRATION TEST
- Dedicated _test database integration test passed for two divisions and both event types, including rejection of cross-division items and no applicant/aspiration private fields in payload. Unauthenticated local endpoint returned 401. Test uses unique fixtures and deletes only its own rows.

## VISUAL REVIEW
- Desktop: checked notification page against existing local aspiration and registration, and the user menu no longer clips within the table. Compared against the provided screenshots and user management design reference.
- Emulated 400 px mobile: checked notification page, admin user cards, action menu and hero. Desktop and mobile screenshots observed; no claim of coverage across every device.
- The current Windows/browser environment requests reduced motion. The earlier play control was removed on request and automatic advance under reduced motion is covered by automated tests. Smooth transitions under the normal motion preference were not visually verified on this device.

## MANUAL UAT
- Remaining: submit fresh aspiration and registration while logged in as each role, verify update after polling, test on actual touch devices and verify visual animation under normal motion preference. The browser-local marker was set while checking existing notifications.
