import type { Article, GalleryCategory } from "@/features/content/types";
import type { LandingHeroSlide } from "../types";

/** Build slides from public content only. The API lists are already ordered newest first. */
export function buildHeroSlides(
  cabinetImage: string | null | undefined,
  articles: Article[],
  galleries: GalleryCategory[],
): LandingHeroSlide[] {
  const slides: LandingHeroSlide[] = [];
  const cabinet = cabinetImage?.trim();
  if (cabinet) slides.push({ imageUrl: cabinet, caption: "Dokumentasi kabinet BEM FMIKOM UNUGHA." });
  for (const article of articles) {
    const imageUrl = article.thumbnail_url?.trim();
    if (imageUrl) slides.push({ imageUrl, caption: article.title, label: "Berita" });
  }
  for (const gallery of galleries) {
    for (const item of gallery.items ?? []) {
      const imageUrl = item.preview_image_url?.trim();
      if (imageUrl) slides.push({ imageUrl, caption: item.title || gallery.title, label: "Galeri" });
    }
  }
  return slides;
}
