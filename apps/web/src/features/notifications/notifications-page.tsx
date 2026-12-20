"use client";

import Link from "next/link";
import * as React from "react";
import { AdminPageHeader } from "@/components/admin/admin-page-header";
import { useAuth } from "@/lib/auth/auth-provider";
import { markNotificationsSeen, useNotifications } from "./use-notifications";

export function NotificationsPage() {
  const { user } = useAuth();
  const { items, loading, error } = useNotifications(user?.id);
  React.useEffect(() => {
    if (user?.id && !loading && !error) markNotificationsSeen(user.id, items);
  }, [user?.id, items, loading, error]);
  return (
    <div className="space-y-5 p-4 md:p-6 lg:p-8">
      <AdminPageHeader
        title="Notifikasi"
        description="Aspirasi dan pendaftaran terbaru sesuai hak akses akun Anda."
      />
      <p className="text-sm text-muted">
        Menampilkan hingga 50 aktivitas terbaru. Penanda baru tersimpan di browser ini.
      </p>
      {loading ? (
        <p role="status" className="text-sm text-muted">
          Memuat notifikasi...
        </p>
      ) : error ? (
        <p role="alert" className="text-danger">
          Notifikasi belum dapat dimuat. Coba muat ulang halaman.
        </p>
      ) : items.length === 0 ? (
        <p className="rounded-xl border border-border bg-surface p-6 text-sm text-muted">
          Belum ada aktivitas masuk.
        </p>
      ) : (
        <ul className="divide-y divide-border overflow-hidden rounded-xl border border-border bg-surface">
          {items.map((item) => (
            <li key={`${item.kind}-${item.id}`}>
              <Link
                href={
                  item.kind === "aspiration"
                    ? `/admin/aspirasi/${item.id}`
                    : `/admin/pendaftaran/${item.form_id}/submissions/${item.id}`
                }
                className="flex min-h-20 flex-col justify-center gap-1 p-4 hover:bg-surface-muted focus-visible:outline-2 focus-visible:outline-primary sm:px-5"
              >
                <span className="font-semibold text-primary">
                  {item.kind === "aspiration" ? item.title : "Pendaftaran baru masuk"}
                </span>
                {item.kind === "registration" && (
                  <span className="break-words text-sm text-body">{item.title}</span>
                )}
                <time dateTime={item.submitted_at} className="text-xs text-muted">
                  {new Intl.DateTimeFormat("id-ID", {
                    dateStyle: "medium",
                    timeStyle: "short",
                    timeZone: "Asia/Jakarta",
                  }).format(new Date(item.submitted_at))}
                </time>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
