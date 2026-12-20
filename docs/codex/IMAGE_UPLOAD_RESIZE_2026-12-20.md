# Automatic resize for large image dimensions

- When the server rejects dimensions, the admin uploader retries once with a browser-generated JPG, PNG or WebP copy scaled to at most 4,000 pixels per side and 10 million pixels. The original file is unchanged. Encoded output is still limited to 5 MiB; inputs above 40 million pixels are not automatically processed.
- Server limits, format validation, animated GIF restrictions and 5 MiB input limit are unchanged. Resizing re-encodes the image and may remove metadata. Other formats return an actionable error.
- Automated verification: uploader tests include the dimensions-error retry, TypeScript and Biome lint. Manual UAT remains required for a real high-resolution phone image and browser-dependent canvas encoding. The attached original could not be materialized for exact dimension verification.
