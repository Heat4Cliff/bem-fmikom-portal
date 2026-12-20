import type { ActivePublicRegistration } from "@/features/content/api";
import type { Announcement, Article } from "@/features/content/types";

export type RecentUpdate = {
  key: string;
  kind: "Berita baru" | "Pengumuman baru" | "Pendaftaran dibuka";
  title: string;
  description: string;
  href: string;
  date: string;
  imageUrl?: string;
};

export function buildRecentUpdates(
  articles: Article[],
  registrations: ActivePublicRegistration[],
  announcements: Announcement[] = [],
  now = Date.now(),
): RecentUpdate[] {
  const week = 7 * 24 * 60 * 60 * 1000;
  const recent = (date: string | null | undefined) => {
    const time = date ? Date.parse(date) : NaN;
    return Number.isFinite(time) && time <= now && now - time < week;
  };
  const news: RecentUpdate[] = articles
    .filter((article) => article.status === "PUBLISHED" && recent(article.published_at))
    .map((article) => ({
      key: `news:${article.id}:${article.published_at}`,
      kind: "Berita baru",
      title: article.title,
      description:
        article.excerpt?.trim() ||
        article.content_html
          .replace(/<[^>]*>/g, " ")
          .replace(/\s+/g, " ")
          .trim()
          .slice(0, 180),
      href: `/berita/${encodeURIComponent(article.slug)}`,
      date: article.published_at ?? "",
      imageUrl: article.thumbnail_url ?? undefined,
    }));
  const forms: RecentUpdate[] = registrations
    .filter(
      (item) => item.public_status === "OPEN" && recent(item.open_at) && Date.parse(item.close_at) > now,
    )
    .map((item) => ({
      key: `registration:${item.slug}:${item.open_at}`,
      kind: "Pendaftaran dibuka",
      title: item.title,
      description: item.description?.trim() ?? "",
      href: `/pendaftaran/${encodeURIComponent(item.slug)}`,
      date: item.open_at,
    }));
  const notices: RecentUpdate[] = announcements
    .filter(
      (item) =>
        item.is_active &&
        item.status === "ACTIVE" &&
        recent(item.start_at) &&
        (!item.end_at || Date.parse(item.end_at) > now),
    )
    .map((item) => ({
      key: `announcement:${item.id}:${item.start_at}`,
      kind: "Pengumuman baru",
      title: item.title,
      description: item.content_html
        .replace(/<[^>]*>/g, " ")
        .replace(/\s+/g, " ")
        .trim()
        .slice(0, 180),
      href: `/pengumuman/${encodeURIComponent(item.slug)}`,
      date: item.start_at,
      imageUrl: item.image_url ?? undefined,
    }));
  return [...news, ...forms, ...notices].sort((a, b) => Date.parse(b.date) - Date.parse(a.date));
}
