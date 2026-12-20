"use client";

import { useMemo } from "react";
import DepthCarousel from "@/components/react-bits/depth-carousel/DepthCarousel";
import { resolveMediaUrl } from "@/lib/media/resolve-media-url";
import type { LandingHeroSlide } from "../types";

export function HeroCarousel({
  slides,
  visualLabel,
  visualCaption,
}: {
  slides: LandingHeroSlide[];
  visualLabel: string;
  visualCaption: string;
}) {
  const items = useMemo(
    () =>
      slides.flatMap((slide) => {
        const image = resolveMediaUrl(slide.imageUrl);
        return image
          ? [{ image, label: slide.label ?? "BEM FMIKOM · UNUGHA", caption: slide.caption ?? visualCaption }]
          : [];
      }),
    [slides, visualCaption],
  );

  const labelledItems = useMemo(
    () =>
      items.map((item, index) => ({
        ...item,
        alt: `${visualLabel}, gambar ${index + 1} dari ${items.length}`,
      })),
    [items, visualLabel],
  );

  if (!labelledItems.length) return null;
  return (
    <section aria-label={visualLabel} className="hero-depth-carousel">
      <DepthCarousel
        items={labelledItems}
        ariaLabel={visualLabel}
        cardWidth={420}
        cardHeight={340}
        depth={220}
        spread={90}
        tilt={22}
        tiltDirection="right"
        perspective={1400}
        visibleCards={4}
        falloff={0.2}
        blur={6}
        autoplay
        autoplayDelay={5000}
        loop
        showControls={false}
      />
    </section>
  );
}
