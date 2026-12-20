# Hero carousel: automatic public content

- The first slide uses the configured cabinet hero image. Subsequent slides use published news thumbnails and public gallery item preview images; entries without a thumbnail are excluded. News appears before gallery items, each in API order.
- Existing additional manual hero images remain in settings but are not displayed. The settings preview shows only the configured cabinet photo; automatic content appears on the public homepage.
- Public API pages are fetched until exhausted. This uses existing gallery responses, which fetch items by category; performance should be assessed with a large content collection before production.
- A configured URL that later becomes unreachable still uses the existing image fallback; missing thumbnail fields are excluded.
- Verification: targeted slide composition and home rendering tests, TypeScript and Biome lint. Browser review: local cabinet and published news slide checked; no local gallery thumbnail available for manual gallery review. Manual UAT for gallery upload/removal, mobile swipe, and large datasets remains required.
