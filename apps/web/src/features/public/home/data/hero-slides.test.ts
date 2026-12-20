import { describe, expect, it } from "vitest";
import type { Article, GalleryCategory } from "@/features/content/types";
import { buildHeroSlides } from "./hero-slides";

describe("buildHeroSlides", () => {
  it("puts the cabinet first and skips news and gallery items without a thumbnail", () => {
    const articles = [
      { title: "Berita tanpa gambar", thumbnail_url: null },
      { title: "Berita bergambar", thumbnail_url: "/berita.jpg" },
    ] as Article[];
    const galleries = [
      {
        title: "Kegiatan",
        items: [
          { title: "Tanpa thumbnail", preview_image_url: null },
          { title: "Album foto", preview_image_url: "/galeri.jpg" },
        ],
      },
    ] as GalleryCategory[];
    expect(buildHeroSlides("/kabinet.jpg", articles, galleries)).toEqual([
      { imageUrl: "/kabinet.jpg", caption: "Dokumentasi kabinet BEM FMIKOM UNUGHA." },
      { imageUrl: "/berita.jpg", caption: "Berita bergambar", label: "Berita" },
      { imageUrl: "/galeri.jpg", caption: "Album foto", label: "Galeri" },
    ]);
  });

  it("shows available news when no cabinet photo is configured", () => {
    expect(
      buildHeroSlides(null, [{ title: "Berita", thumbnail_url: "/berita.jpg" }] as Article[], []),
    ).toEqual([{ imageUrl: "/berita.jpg", caption: "Berita", label: "Berita" }]);
    expect(buildHeroSlides(" ", [], [])).toEqual([]);
  });
});
