import type { Metadata } from "next";
import { getLandingPageContent, isDemoContentEnabled } from "@/features/public/home/data/home-content";
import { PublicHome } from "@/features/public/home/public-home";
import { getPublicSiteOrigin } from "@/lib/seo/site-url";
import {
  getPublicArticlePage,
  getActiveAnnouncementPage,
  getPublicGalleryPage,
  getPublicOrganization,
  getPublicLandingSettings,
  getPublicRegistrationPage,
} from "@/features/content/api";
import type { Announcement, Article, GalleryCategory, PublicOrganization } from "@/features/content/types";
import { landingSocialLinks } from "@/features/public/home/data/landing-social-links";
import { buildHeroSlides } from "@/features/public/home/data/hero-slides";
import { buildRecentUpdates } from "@/features/public/home/data/recent-updates";

export const dynamic = "force-dynamic";

const publicSiteOrigin = getPublicSiteOrigin();

export const metadata: Metadata = {
  title: "Beranda",
  description:
    "Portal publik BEM FMIKOM UNUGHA untuk informasi organisasi, berita, kegiatan, pengumuman, dan layanan mahasiswa.",
  openGraph: {
    title: "BEM FMIKOM UNUGHA",
    description: "Portal informasi publik dan kegiatan BEM Fakultas Matematika dan Ilmu Komputer UNUGHA.",
    type: "website",
    locale: "id_ID",
  },
  robots: { index: true, follow: true },
  alternates: publicSiteOrigin ? { canonical: new URL("/", publicSiteOrigin).toString() } : undefined,
};

function plainText(html: string) {
  return html
    .replace(/<[^>]*>/g, " ")
    .replace(/\s+/g, " ")
    .trim();
}

function formatDate(value?: string | null) {
  if (!value) return "";
  return new Date(value).toLocaleDateString("id-ID", {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "Asia/Jakarta",
  });
}

function formatRegistrationDate(value: string) {
  return `${new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: "Asia/Jakarta",
  }).format(new Date(value))} WIB`;
}

async function getAllPages<T>(
  getPage: (
    page: number,
    limit: number,
  ) => Promise<{
    items: T[];
    meta: { total_pages: number };
  }>,
): Promise<T[]> {
  const first = await getPage(1, 100);
  const items = [...first.items];
  for (let page = 2; page <= first.meta.total_pages; page++) {
    const result = await getPage(page, 100);
    items.push(...result.items);
  }
  return items;
}

export default async function PublicHomePage() {
  const content = getLandingPageContent(isDemoContentEnabled());
  const [
    articleResult,
    announcementResult,
    galleryResult,
    organizationResult,
    settingsResult,
    registrationResult,
  ] = await Promise.allSettled([
    getAllPages(getPublicArticlePage),
    getAllPages(getActiveAnnouncementPage),
    getAllPages(getPublicGalleryPage),
    getPublicOrganization(),
    getPublicLandingSettings(),
    getAllPages(getPublicRegistrationPage),
  ]);
  const articles = articleResult.status === "fulfilled" ? articleResult.value : [];
  const announcements = announcementResult.status === "fulfilled" ? announcementResult.value : [];
  const galleries = galleryResult.status === "fulfilled" ? galleryResult.value : [];
  const organization: PublicOrganization | null =
    organizationResult.status === "fulfilled" ? organizationResult.value : null;
  const settings = settingsResult.status === "fulfilled" ? settingsResult.value : null;
  const registrations =
    registrationResult.status === "fulfilled"
      ? registrationResult.value.filter((item) => item.public_status !== "CLOSED")
      : [];
  if (settings) {
    content.hero.title = settings.hero_headline;
    content.hero.description = settings.hero_subheadline;
    content.hero.primaryAction = {
      label: settings.hero_primary_cta_label,
      href: settings.hero_primary_cta_url,
    };
    content.hero.secondaryAction =
      settings.hero_secondary_cta_label && settings.hero_secondary_cta_url
        ? { label: settings.hero_secondary_cta_label, href: settings.hero_secondary_cta_url }
        : null;
    content.hero.imageUrl = settings.hero_image_url;
    content.about.title = settings.about_title;
    content.about.description = settings.about_description;
    content.visionMission = { vision: settings.vision || null, mission: settings.missions };
    content.contact = {
      address: settings.contact_address ?? undefined,
      email: settings.contact_email ?? undefined,
      phone: settings.contact_phone ?? undefined,
      locationUrl: settings.location_url ?? undefined,
      socialLinks: landingSocialLinks(settings),
    };
  }
  content.organization = organization
    ? {
        period: organization.period,
        periodLabel: organization.period?.name,
        status: organization.period ? "ready" : "empty",
        // The landing renders a short BPH preview; divisions and member rosters
        // belong to the dedicated public detail page.
        leadership: organization.leadership.slice(0, 4).map((member, index) => ({
          id: `leadership-${index}`,
          name: member.name,
          role: member.position,
          photoUrl: member.photo_url,
        })),
      }
    : { period: null, leadership: [], status: "error" };
  content.hero.slides = buildHeroSlides(settings?.hero_image_url, articles, galleries);
  content.hero.imageUrl = content.hero.slides[0]?.imageUrl ?? null;
  content.news = articles.slice(0, 3).map((article: Article) => ({
    id: String(article.id),
    category: article.categories[0]?.name ?? "Berita",
    date: formatDate(article.published_at),
    title: article.title,
    excerpt: article.excerpt?.trim() || plainText(article.content_html).slice(0, 180),
    visualLabel: `Gambar berita: ${article.title}`,
    imageUrl: article.thumbnail_url ?? undefined,
    href: `/berita/${encodeURIComponent(article.slug)}`,
  }));
  content.announcements = announcements.map((announcement: Announcement) => ({
    id: String(announcement.id),
    title: announcement.title,
    content: plainText(announcement.content_html).slice(0, 220),
    image: announcement.image_url ? { src: announcement.image_url, alt: "" } : undefined,
    dateLabel: formatDate(announcement.start_at),
    href: `/pengumuman/${encodeURIComponent(announcement.slug)}`,
  }));
  content.gallery = galleries.slice(0, 4).map((category: GalleryCategory, index: number) => ({
    id: String(category.id),
    title: category.title,
    dateLabel: formatDate(category.event_date),
    division: category.division_name ?? undefined,
    visualLabel: `Galeri kegiatan: ${category.title}`,
    imageUrl: category.items?.find((item) => item.preview_image_url?.trim())?.preview_image_url ?? undefined,
    href: `/galeri/${encodeURIComponent(category.slug)}`,
    tone: (["navy", "blue", "amber", "slate"] as const)[index % 4],
  }));
  content.registrations = registrations.map((registration) => ({
    id: registration.slug,
    slug: registration.slug,
    title: registration.title,
    description: registration.description,
    division: registration.division_name ?? undefined,
    openDate: formatRegistrationDate(registration.open_at),
    closeDate: formatRegistrationDate(registration.close_at),
    status: registration.public_status === "UPCOMING" ? "AKAN DATANG" : "DIBUKA",
  }));
  return (
    <PublicHome
      content={content}
      recentUpdates={buildRecentUpdates(articles, registrations, announcements)}
    />
  );
}
