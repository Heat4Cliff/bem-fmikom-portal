"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ArrowRight, BellRing } from "lucide-react";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/overlays";
import { MediaImage } from "@/components/ui/media-image";
import type { RecentUpdate } from "../data/recent-updates";

const storageKey = "bem-recent-updates-seen";

function readSeen(): string[] {
  try {
    const value: unknown = JSON.parse(sessionStorage.getItem(storageKey) ?? "[]");
    return Array.isArray(value) ? value.filter((key): key is string => typeof key === "string") : [];
  } catch {
    return [];
  }
}

export function RecentUpdatesPopup({ updates }: { updates: RecentUpdate[] }) {
  const [pending, setPending] = useState<RecentUpdate[]>([]);

  useEffect(() => {
    const seen = new Set(readSeen());
    setPending(updates.filter((item) => !seen.has(item.key)));
  }, [updates]);

  function close() {
    try {
      sessionStorage.setItem(
        storageKey,
        JSON.stringify([...new Set([...readSeen(), ...pending.map((item) => item.key)])]),
      );
    } catch {
      // The popup can still be dismissed if browser storage is unavailable.
    }
    setPending([]);
  }

  return (
    <Dialog
      open={pending.length > 0}
      onOpenChange={(open) => {
        if (!open) close();
      }}
    >
      <DialogContent className="max-h-[calc(100dvh-2rem)] w-[min(92vw,38rem)] overflow-y-auto p-5 sm:p-7">
        <div className="flex items-center gap-3 pr-10">
          <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-primary/10 text-primary">
            <BellRing aria-hidden="true" className="size-5" />
          </span>
          <div>
            <DialogTitle className="font-heading text-xl font-bold text-primary">
              Informasi terbaru
            </DialogTitle>
            <DialogDescription className="mt-1 text-sm text-muted">
              Berita, pengumuman, dan pendaftaran terbaru dalam satu minggu terakhir.
            </DialogDescription>
          </div>
        </div>
        <div className="mt-5 grid gap-3">
          {pending.map((item) => (
            <article key={item.key} className="min-w-0 rounded-xl border border-border bg-surface-muted p-4">
              <p className="text-xs font-bold uppercase tracking-wide text-secondary">{item.kind}</p>
              <div className="mt-2 flex gap-3">
                {item.imageUrl ? (
                  <div className="relative hidden size-20 shrink-0 overflow-hidden rounded-lg sm:block">
                    <MediaImage value={item.imageUrl} alt="" fill sizes="80px" className="object-cover" />
                  </div>
                ) : null}
                <div className="min-w-0">
                  <h3 className="break-words font-heading text-base font-bold text-primary">{item.title}</h3>
                  {item.description ? (
                    <p className="mt-1 line-clamp-3 break-words text-sm leading-6 text-body">
                      {item.description}
                    </p>
                  ) : null}
                  <Link
                    href={item.href}
                    onClick={close}
                    className="mt-3 inline-flex min-h-10 items-center gap-2 text-sm font-semibold text-primary underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-secondary"
                  >
                    {item.kind === "Berita baru"
                      ? "Baca berita"
                      : item.kind === "Pengumuman baru"
                        ? "Baca pengumuman"
                        : "Lihat pendaftaran"}{" "}
                    <ArrowRight aria-hidden="true" className="size-4" />
                  </Link>
                </div>
              </div>
            </article>
          ))}
        </div>
      </DialogContent>
    </Dialog>
  );
}
