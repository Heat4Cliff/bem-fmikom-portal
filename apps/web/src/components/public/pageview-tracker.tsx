"use client";

import * as React from "react";
import { usePathname } from "next/navigation";
import { recordPublicPageView } from "@/features/system/api";

export function PageviewTracker() {
  const pathname = usePathname();
  const lastTrackedRef = React.useRef<string | null>(null);

  React.useEffect(() => {
    if (!pathname || pathname.startsWith("/admin")) return;
    if (lastTrackedRef.current === pathname) return;
    lastTrackedRef.current = pathname;
    void recordPublicPageView(pathname).catch(() => {
      // Non-blocking analytics beacon; ignore transient failures.
    });
  }, [pathname]);

  return null;
}
