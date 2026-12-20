import type { ComponentType } from "react";

declare const DepthCarousel: ComponentType<{
  items: { image: string; alt: string; label: string; caption: string }[];
  ariaLabel: string;
  cardWidth: number;
  cardHeight: number;
  depth: number;
  spread: number;
  tilt: number;
  tiltDirection: "left" | "right";
  perspective: number;
  visibleCards: number;
  falloff: number;
  blur: number;
  autoplay: boolean;
  autoplayDelay: number;
  loop: boolean;
  showControls: boolean;
}>;

export default DepthCarousel;
