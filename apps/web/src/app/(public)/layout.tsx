import type { ReactNode } from "react";
import { PageviewTracker } from "@/components/public/pageview-tracker";
import { PublicShell } from "@/components/public/public-shell";

export default function PublicLayout({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <PublicShell>
      <PageviewTracker />
      {children}
    </PublicShell>
  );
}
