import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { Announcement, Article } from "@/features/content/types";
import type { ActivePublicRegistration } from "@/features/content/api";
import { buildRecentUpdates } from "../data/recent-updates";
import { RecentUpdatesPopup } from "./recent-updates-popup";

const now = Date.parse("2026-12-20T12:00:00Z");
const article = (id: number, date: string, status: Article["status"] = "PUBLISHED"): Article => ({
  id,
  title: `Berita ${id}`,
  slug: `berita-${id}`,
  status,
  published_at: date,
  content_html: "<p>Ringkasan</p>",
  created_at: date,
  updated_at: date,
  categories: [],
});
const registration = (open: string, close = "2026-12-25T00:00:00Z"): ActivePublicRegistration => ({
  title: "Pendaftaran BEM",
  slug: "bem",
  description: "Ayo daftar",
  period_name: "2026",
  division_name: null,
  open_at: open,
  close_at: close,
  public_status: "OPEN",
});
const announcement: Announcement = {
  id: 1,
  title: "Pengumuman baru",
  slug: "info",
  content_html: "<p>Info</p>",
  start_at: "2026-12-19T00:00:00Z",
  end_at: null,
  is_active: true,
  status: "ACTIVE",
};

describe("informasi terbaru", () => {
  afterEach(() => {
    cleanup();
    sessionStorage.clear();
    document.body.style.pointerEvents = "";
  });

  it("includes only recent published news and recently opened registrations that are still open", () => {
    const updates = buildRecentUpdates(
      [
        article(1, "2026-12-19T12:00:00Z"),
        article(2, "2026-12-13T12:00:00Z"),
        article(3, "2026-12-21T12:00:00Z"),
        article(4, "2026-12-19T12:00:00Z", "DRAFT"),
      ],
      [registration("2026-12-18T12:00:00Z"), registration("2026-12-19T12:00:00Z", "2026-12-20T11:00:00Z")],
      [announcement, { ...announcement, id: 2, start_at: "2026-12-01T00:00:00Z" }],
      now,
    );
    expect(updates.map((item) => item.title)).toEqual(["Berita 1", "Pengumuman baru", "Pendaftaran BEM"]);
    expect(updates.map((item) => item.href)).toEqual([
      "/berita/berita-1",
      "/pengumuman/info",
      "/pendaftaran/bem",
    ]);
  });

  it("shows updates together and remembers dismissal during the session", () => {
    const updates = buildRecentUpdates(
      [article(1, "2026-12-19T12:00:00Z")],
      [registration("2026-12-18T12:00:00Z")],
      [announcement],
      now,
    );
    const view = render(<RecentUpdatesPopup updates={updates} />);
    expect(screen.getByRole("dialog", { name: "Informasi terbaru" })).toBeVisible();
    expect(screen.getByRole("link", { name: /Baca berita/ })).toHaveAttribute("href", "/berita/berita-1");
    expect(screen.getByRole("link", { name: /Lihat pendaftaran/ })).toHaveAttribute(
      "href",
      "/pendaftaran/bem",
    );
    expect(screen.getByRole("link", { name: /Baca pengumuman/ })).toHaveAttribute("href", "/pengumuman/info");
    fireEvent.click(screen.getByRole("button", { name: "Tutup dialog" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    view.unmount();
    render(<RecentUpdatesPopup updates={updates} />);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});
