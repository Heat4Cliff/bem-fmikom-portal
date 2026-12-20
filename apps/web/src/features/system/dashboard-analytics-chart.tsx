"use client";

import * as React from "react";
import { Activity, Eye, ShieldAlert, TrendingUp } from "lucide-react";
import { Card } from "@/components/ui/primitives";
import { getDashboardAnalytics, type DashboardAnalytics, type DashboardDailyPoint } from "./api";

type TabKey = "traffic" | "activity";
type RangeKey = 7 | 14 | 30;

const PAGE_LABELS: Record<string, string> = {
  home: "Beranda",
  berita: "Berita",
  pendaftaran: "Pendaftaran",
  aspirasi: "Aspirasi",
  organisasi: "Organisasi & Struktur",
  lainnya: "Halaman Lainnya",
};

function formatShortDate(iso: string) {
  const date = new Date(`${iso}T00:00:00Z`);
  if (Number.isNaN(date.getTime())) return iso;
  return date.toLocaleDateString("id-ID", { day: "numeric", month: "short", timeZone: "UTC" });
}

type ChartSeries = {
  key: keyof Pick<
    DashboardDailyPoint,
    "page_views" | "unique_visitors" | "aspirations" | "registrations" | "security_events"
  >;
  label: string;
  stroke: string;
  fill?: string;
};

function AreaLineChart({
  data,
  series,
}: {
  data: DashboardDailyPoint[];
  series: ChartSeries[];
}) {
  const [hoverIdx, setHoverIdx] = React.useState<number | null>(null);
  const width = 760;
  const height = 250;
  const padLeft = 40;
  const padRight = 18;
  const padTop = 18;
  const padBottom = 34;
  const innerW = width - padLeft - padRight;
  const innerH = height - padTop - padBottom;

  const maxRaw = Math.max(
    1,
    ...data.flatMap((point) => series.map((s) => point[s.key])),
  );
  const maxY = maxRaw <= 4 ? 4 : Math.ceil(maxRaw / 4) * 4;
  const yTicks = [0, 0.25, 0.5, 0.75, 1].map((r) => Math.round(maxY * r));

  const xFor = (i: number) =>
    data.length <= 1 ? padLeft + innerW / 2 : padLeft + (i / (data.length - 1)) * innerW;
  const yFor = (val: number) => padTop + innerH - (val / maxY) * innerH;

  const linePath = (key: ChartSeries["key"]) =>
    data.map((point, i) => `${i === 0 ? "M" : "L"}${xFor(i).toFixed(1)},${yFor(point[key]).toFixed(1)}`).join(" ");

  const areaPath = (key: ChartSeries["key"]) => {
    if (data.length === 0) return "";
    const baseline = padTop + innerH;
    return `${linePath(key)} L${xFor(data.length - 1).toFixed(1)},${baseline} L${xFor(0).toFixed(1)},${baseline} Z`;
  };

  const labelStep = data.length <= 7 ? 1 : data.length <= 14 ? 2 : 5;
  const activePoint = hoverIdx !== null ? data[hoverIdx] : null;

  return (
    <div className="relative">
      <div className="mb-3 flex flex-wrap items-center gap-x-5 gap-y-2 text-xs text-muted">
        {series.map((s) => (
          <span key={s.key} className="inline-flex items-center gap-2 font-medium text-foreground/80">
            <span
              aria-hidden="true"
              className="inline-block size-2.5 rounded-full"
              style={{ backgroundColor: s.stroke }}
            />
            {s.label}
          </span>
        ))}
      </div>

      <div className="relative w-full overflow-x-auto">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          className="h-60 w-full min-w-[520px]"
          role="img"
          aria-label={`Grafik ${series.map((s) => s.label).join(" dan ")}`}
          onMouseLeave={() => setHoverIdx(null)}
        >
          {yTicks.map((tick) => {
            const y = yFor(tick);
            return (
              <g key={tick}>
                <line
                  x1={padLeft}
                  y1={y}
                  x2={width - padRight}
                  y2={y}
                  stroke="currentColor"
                  className="text-border"
                  strokeDasharray={tick === 0 ? undefined : "4 4"}
                  strokeWidth={1}
                />
                <text
                  x={padLeft - 8}
                  y={y + 4}
                  textAnchor="end"
                  className="fill-muted text-[11px] tabular-nums"
                >
                  {tick}
                </text>
              </g>
            );
          })}

          {series.map((s) =>
            s.fill ? (
              <path key={`${s.key}-area`} d={areaPath(s.key)} fill={s.fill} />
            ) : null,
          )}

          {series.map((s) => (
            <path
              key={`${s.key}-line`}
              d={linePath(s.key)}
              fill="none"
              stroke={s.stroke}
              strokeWidth={2.5}
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          ))}

          {data.map((point, i) => {
            const x = xFor(i);
            const showLabel = i % labelStep === 0 || i === data.length - 1;
            const colW = data.length <= 1 ? innerW : innerW / (data.length - 1);
            return (
              <g key={point.date}>
                {showLabel ? (
                  <text
                    x={x}
                    y={height - 10}
                    textAnchor="middle"
                    className="fill-muted text-[11px]"
                  >
                    {formatShortDate(point.date)}
                  </text>
                ) : null}
                {hoverIdx === i ? (
                  <line
                    x1={x}
                    y1={padTop}
                    x2={x}
                    y2={padTop + innerH}
                    stroke="currentColor"
                    className="text-primary/30"
                    strokeWidth={1}
                    strokeDasharray="3 3"
                  />
                ) : null}
                {series.map((s) => (
                  <circle
                    key={`${point.date}-${s.key}`}
                    cx={x}
                    cy={yFor(point[s.key])}
                    r={hoverIdx === i ? 4.5 : data.length <= 14 ? 3 : 0}
                    fill={s.stroke}
                    stroke="white"
                    strokeWidth={1.5}
                  />
                ))}
                <rect
                  x={x - colW / 2}
                  y={padTop}
                  width={Math.max(colW, 12)}
                  height={innerH + 10}
                  fill="transparent"
                  onMouseEnter={() => setHoverIdx(i)}
                />
              </g>
            );
          })}
        </svg>

        {activePoint && hoverIdx !== null ? (
          <div
            className="pointer-events-none absolute top-2 z-10 min-w-[160px] rounded-xl border border-border bg-surface/95 p-3 text-xs shadow-card backdrop-blur"
            style={{
              left: `${Math.min(Math.max((hoverIdx / Math.max(data.length - 1, 1)) * 100, 12), 78)}%`,
              transform: "translateX(-50%)",
            }}
          >
            <p className="mb-1.5 font-semibold text-primary">{formatShortDate(activePoint.date)}</p>
            <div className="space-y-1">
              {series.map((s) => (
                <div key={s.key} className="flex items-center justify-between gap-4">
                  <span className="inline-flex items-center gap-1.5 text-muted">
                    <span className="size-2 rounded-full" style={{ backgroundColor: s.stroke }} />
                    {s.label}
                  </span>
                  <span className="font-semibold tabular-nums text-foreground">
                    {activePoint[s.key].toLocaleString("id-ID")}
                  </span>
                </div>
              ))}
            </div>
          </div>
        ) : null}
      </div>
    </div>
  );
}

export function DashboardAnalyticsChart() {
  const [tab, setTab] = React.useState<TabKey>("traffic");
  const [days, setDays] = React.useState<RangeKey>(14);
  const [analytics, setAnalytics] = React.useState<DashboardAnalytics | null>(null);
  const [loading, setLoading] = React.useState(true);
  const [error, setError] = React.useState(false);

  React.useEffect(() => {
    let active = true;
    setLoading(true);
    setError(false);
    void getDashboardAnalytics(days)
      .then((data) => {
        if (active) setAnalytics(data);
      })
      .catch(() => {
        if (active) setError(true);
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [days]);

  const trafficSeries: ChartSeries[] = [
    { key: "page_views", label: "Kunjungan", stroke: "#1f5f3a", fill: "rgba(31, 95, 58, 0.14)" },
    { key: "unique_visitors", label: "Pengunjung unik", stroke: "#2b7fff", fill: "rgba(43, 127, 255, 0.08)" },
  ];

  const activitySeries: ChartSeries[] = [
    { key: "aspirations", label: "Aspirasi masuk", stroke: "#1f5f3a", fill: "rgba(31, 95, 58, 0.12)" },
    { key: "registrations", label: "Pendaftar baru", stroke: "#d97706", fill: "rgba(217, 119, 6, 0.10)" },
    ...(analytics?.security_visible
      ? [{ key: "security_events" as const, label: "Anomali / Suspend", stroke: "#dc2626" }]
      : []),
  ];

  const totalTopViews = (analytics?.top_pages ?? []).reduce((sum, p) => sum + p.views, 0);

  return (
    <Card className="mt-5 p-4 sm:p-6">
      <div className="flex flex-col gap-4 border-b border-border pb-4 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h2 className="flex items-center gap-2 text-base font-bold text-primary">
            <TrendingUp aria-hidden="true" className="size-4" />
            Trafik &amp; Aktivitas Portal
          </h2>
          <p className="mt-1 text-xs text-muted">
            Ringkasan agregat harian tanpa cookie pelacak atau penyimpanan IP mentah.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="inline-flex rounded-lg border border-border bg-surface-muted p-0.5" role="tablist" aria-label="Jenis grafik">
            <button
              type="button"
              role="tab"
              aria-selected={tab === "traffic"}
              onClick={() => setTab("traffic")}
              className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-semibold transition ${
                tab === "traffic" ? "bg-surface text-primary shadow-sm" : "text-muted hover:text-primary"
              }`}
            >
              <Eye aria-hidden="true" className="size-3.5" />
              Trafik Pengunjung
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={tab === "activity"}
              onClick={() => setTab("activity")}
              className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-semibold transition ${
                tab === "activity" ? "bg-surface text-primary shadow-sm" : "text-muted hover:text-primary"
              }`}
            >
              <Activity aria-hidden="true" className="size-3.5" />
              Aktivitas &amp; Keamanan
            </button>
          </div>

          <div className="inline-flex rounded-lg border border-border bg-surface-muted p-0.5" aria-label="Rentang waktu">
            {([7, 14, 30] as RangeKey[]).map((opt) => (
              <button
                key={opt}
                type="button"
                onClick={() => setDays(opt)}
                className={`rounded-md px-2.5 py-1.5 text-xs font-semibold tabular-nums transition ${
                  days === opt ? "bg-surface text-primary shadow-sm" : "text-muted hover:text-primary"
                }`}
              >
                {opt}H
              </button>
            ))}
          </div>
        </div>
      </div>

      {loading && !analytics ? (
        <div className="mt-5 h-64 animate-pulse rounded-xl bg-surface-muted" aria-label="Memuat grafik" />
      ) : error || !analytics ? (
        <p className="mt-5 rounded-xl border border-border bg-surface-muted/60 px-4 py-8 text-center text-sm text-muted">
          Data grafik belum dapat dimuat saat ini.
        </p>
      ) : (
        <div className={`mt-5 transition-opacity ${loading ? "opacity-60" : "opacity-100"}`}>
          {tab === "traffic" ? (
            <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_280px]">
              <div>
                <div className="mb-4 flex flex-wrap gap-6">
                  <div>
                    <p className="text-xs font-semibold uppercase tracking-wide text-muted">Total kunjungan</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums text-primary">
                      {analytics.totals.page_views.toLocaleString("id-ID")}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs font-semibold uppercase tracking-wide text-muted">Pengunjung unik</p>
                    <p className="mt-1 text-2xl font-bold tabular-nums text-primary">
                      {analytics.totals.unique_visitors.toLocaleString("id-ID")}
                    </p>
                  </div>
                </div>
                <AreaLineChart data={analytics.series} series={trafficSeries} />
              </div>

              <div className="rounded-xl border border-border bg-surface-muted/40 p-4">
                <h3 className="text-xs font-semibold uppercase tracking-wide text-muted">Halaman terpopuler</h3>
                {analytics.top_pages.length === 0 ? (
                  <p className="mt-4 text-xs leading-5 text-muted">
                    Belum ada data kunjungan publik dalam {analytics.days} hari terakhir. Buka halaman publik untuk mulai merekam grafik.
                  </p>
                ) : (
                  <ul className="mt-4 space-y-3">
                    {analytics.top_pages.map((page) => {
                      const pct = totalTopViews > 0 ? Math.round((page.views / totalTopViews) * 100) : 0;
                      return (
                        <li key={page.path_group}>
                          <div className="flex items-center justify-between text-xs">
                            <span className="font-medium text-foreground">
                              {PAGE_LABELS[page.path_group] ?? page.path_group}
                            </span>
                            <span className="tabular-nums text-muted">
                              {page.views.toLocaleString("id-ID")} ({pct}%)
                            </span>
                          </div>
                          <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-border/60">
                            <div
                              className="h-full rounded-full bg-primary transition-all"
                              style={{ width: `${Math.max(pct, 4)}%` }}
                            />
                          </div>
                        </li>
                      );
                    })}
                  </ul>
                )}
              </div>
            </div>
          ) : (
            <div>
              <div className="mb-4 flex flex-wrap gap-6">
                <div>
                  <p className="text-xs font-semibold uppercase tracking-wide text-muted">Aspirasi masuk</p>
                  <p className="mt-1 text-2xl font-bold tabular-nums text-primary">
                    {analytics.totals.aspirations.toLocaleString("id-ID")}
                  </p>
                </div>
                <div>
                  <p className="text-xs font-semibold uppercase tracking-wide text-muted">Pendaftar baru</p>
                  <p className="mt-1 text-2xl font-bold tabular-nums text-primary">
                    {analytics.totals.registrations.toLocaleString("id-ID")}
                  </p>
                </div>
                {analytics.security_visible ? (
                  <div>
                    <p className="flex items-center gap-1 text-xs font-semibold uppercase tracking-wide text-muted">
                      <ShieldAlert aria-hidden="true" className="size-3.5 text-red-600" />
                      Anomali / Suspend
                    </p>
                    <p className="mt-1 text-2xl font-bold tabular-nums text-red-600">
                      {analytics.totals.security_events.toLocaleString("id-ID")}
                    </p>
                  </div>
                ) : null}
              </div>
              <AreaLineChart data={analytics.series} series={activitySeries} />
            </div>
          )}
        </div>
      )}
    </Card>
  );
}
