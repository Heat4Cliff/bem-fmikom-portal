# Pemeriksaan keamanan dan pengujian lokal — 20 Desember 2026

## Lingkup dan batasan

Pemeriksaan menggunakan OWASP Top 10:2025 sebagai acuan risiko, bukan sertifikasi atau pengujian lengkap seluruh kategori. Pengujian HTTP aktif dibatasi pada API lokal; tidak ada pengujian pada server kampus. Integrasi backend menggunakan container MariaDB sementara yang terpisah dari database proyek. Tidak ada data pengguna yang digunakan sebagai fixture.

## Temuan dan perbaikan

- `govulncheck` awal melaporkan 13 advisori yang terjangkau pada Go 1.26.9, `golang.org/x/net` 0.60.0, dan `excelize` 2.11.0. Reachability bukan bukti bahwa setiap skenario eksploitasi dapat terjadi pada aplikasi. Go diperbarui ke 1.26.12, `x/net` ke 0.64.0, dan `excelize` ke 2.11.1 beserta dependency yang diperlukan. `govulncheck` setelah pembaruan melaporkan `No vulnerabilities found`.
- Linter gagal pada komponen DepthCarousel; aksesibilitas, key React, dan anotasi yang relevan disesuaikan. Pengecualian lint terbatas dan didokumentasikan pada implementasi carousel. Formatter merapikan 14 file frontend yang belum sesuai.
- Satu uji frontend lama gagal karena JSDOM tidak menyediakan `ResizeObserver`; fixture dan assertion diperbarui untuk komponen yang dipakai sekarang.
- Integration test migrasi masih mengasumsikan versi 13 adalah versi terakhir. Uji tersebut diperbaiki dan ditambah pemeriksaan naik-turun migrasi 14; helper `UpTo` memungkinkan pengujian versi migrasi tertentu.

## STATIC VERIFICATION

- Biome lint: lulus, 158 file.
- Biome format check: lulus, 158 file.
- TypeScript `tsc --noEmit`: lulus setelah perubahan format akhir.
- `go vet ./...` pada Go 1.26.12: lulus.
- `pnpm audit --prod --audit-level=moderate`: tidak menemukan kerentanan yang dikenal dalam dependency produksi pada saat pemeriksaan.
- `govulncheck` v1.9.0 setelah pembaruan: `No vulnerabilities found` pada saat pemeriksaan.

## AUTOMATED TEST

- Frontend: 31 file, 136 test lulus. Setelah format dan perubahan kecil berikutnya, 18 test terkait landing/carousel/notifikasi dijalankan ulang dan lulus.
- Backend: `go test -skip DatabaseIntegration ./...` pada Go 1.26.12 lulus.
- Unit test backend mencakup sanitasi rich text, pembatasan input, security headers, dan penanganan error; hasil tidak membuktikan tidak adanya kerentanan.

## INTEGRATION TEST

- `go test -p 1 -run DatabaseIntegration -count=1 ./...` pada Go 1.26.12 lulus terhadap MariaDB sementara.
- Suite mencakup alur autentikasi, pembatasan role dan divisi, akses dokumen, media, pendaftaran, aspirasi, serta migrasi.
- Pemeriksaan HTTP lokal: endpoint admin tanpa token 401, query duplikat 400, limit halaman berlebihan 400, origin asing tidak menerima `Access-Control-Allow-Origin`, marker HTML tidak dipantulkan dalam respons pencarian. Ini hanya sampel uji, bukan bukti seluruh jalur aman.

## VISUAL REVIEW / MANUAL UAT

- Tidak dilakukan visual review atau UAT menyeluruh pada tahap audit ini. MANUAL VERIFICATION REQUIRED untuk deployment, login dan alur pengguna pada lingkungan final.
- Build dan konfigurasi produksi, HTTPS/domain kampus, akun dan otorisasi nyata, pembatasan infrastruktur, pemantauan, backup, dan pemindaian menyeluruh pada target deployment belum diverifikasi.
- Pembaruan kode dan dependensi belum otomatis mengganti proses backend yang sudah berjalan; backend harus dibangun dan dijalankan ulang dengan Go 1.26.12 sebelum perubahan berlaku pada proses tersebut.
