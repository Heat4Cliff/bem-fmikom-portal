import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import gsap from "gsap";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { HeroCarousel } from "./hero-carousel";

describe("hero carousel", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.stubGlobal(
      "ResizeObserver",
      class {
        observe() {}
        disconnect() {}
      },
    );
    vi.stubGlobal(
      "matchMedia",
      vi.fn(() => ({ matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    );
  });
  afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });
  it("advances automatically even when hovered and supports manual selection", () => {
    render(
      <HeroCarousel
        slides={[{ imageUrl: "https://example.com/a.jpg" }, { imageUrl: "https://example.com/b.jpg" }]}
        visualLabel="Dokumentasi"
        visualCaption="Kegiatan"
      />,
    );
    const carousel = screen.getByRole("region", { name: "Dokumentasi" });
    fireEvent.mouseEnter(carousel);
    act(() => {
      vi.advanceTimersByTime(5000);
    });
    expect(screen.getByRole("img", { name: /gambar 2 dari 2/ })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Tampilkan gambar 1" }));
    expect(screen.getByRole("img", { name: /gambar 1 dari 2/ })).toBeInTheDocument();
  });
  it("advances automatically even with reduced motion enabled", () => {
    const animate = vi.spyOn(gsap, "to");
    vi.stubGlobal(
      "matchMedia",
      vi.fn(() => ({ matches: true, addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    );
    render(
      <HeroCarousel
        slides={[{ imageUrl: "https://example.com/a.jpg" }, { imageUrl: "https://example.com/b.jpg" }]}
        visualLabel="Dokumentasi"
        visualCaption="Kegiatan"
      />,
    );
    act(() => {
      vi.advanceTimersByTime(5000);
    });
    expect(screen.getByRole("img", { name: /gambar 2 dari 2/ })).toBeInTheDocument();
    expect(animate).toHaveBeenCalledWith(expect.anything(), expect.objectContaining({ duration: 0.7 }));
    fireEvent.click(screen.getByRole("button", { name: "Tampilkan gambar 1" }));
    expect(animate).toHaveBeenLastCalledWith(expect.anything(), expect.objectContaining({ duration: 0.7 }));
  });
});
