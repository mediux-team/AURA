import { Bar, BarChart, CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts";

import { type StatisticsPeriod, formatBytes, formatNumber, formatPeriodDate } from "@/components/statistics/format";
import {
  type ChartConfig,
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
} from "@/components/ui/chart";

import type { DownloadPoint, Snapshot } from "@/types/statistics";

// The charts are short on phones and taller on larger screens
const CHART_CLASS = "aspect-auto h-52 w-full sm:h-64";

const axisProps = { tickLine: false, axisLine: false, tickMargin: 8, minTickGap: 24 } as const;

export type DownloadsMetric = "sets" | "images" | "failed" | "bytes";

const downloadsConfig: Record<DownloadsMetric, ChartConfig> = {
  sets: {
    sets: { label: "Sets downloaded", color: "var(--chart-1)" },
    updates: { label: "Sets updated", color: "var(--chart-2)" },
  },
  images: { images: { label: "Images", color: "var(--chart-1)" } },
  failed: { images_failed: { label: "Images failed", color: "var(--destructive)" } },
  bytes: { bytes: { label: "Downloaded", color: "var(--chart-3)" } },
};

// DownloadsChart is the downloads of each day, week or month
export function DownloadsChart({
  timeline,
  period,
  metric,
}: {
  timeline: DownloadPoint[];
  period: StatisticsPeriod;
  metric: DownloadsMetric;
}) {
  const config = downloadsConfig[metric];
  const keys = Object.keys(config);
  const formatValue = (value: number) => (metric === "bytes" ? formatBytes(value) : formatNumber(value));

  return (
    <ChartContainer config={config} className={CHART_CLASS}>
      <BarChart data={timeline} margin={{ left: 0, right: 8 }}>
        <CartesianGrid vertical={false} />
        <XAxis dataKey="date" {...axisProps} tickFormatter={(date: string) => formatPeriodDate(date, period)} />
        <YAxis {...axisProps} width={48} allowDecimals={false} tickFormatter={formatValue} />
        <ChartTooltip
          cursor={false}
          content={
            <ChartTooltipContent
              labelFormatter={(date) => formatPeriodDate(date, period, true)}
              valueFormatter={(value) => formatValue(value)}
            />
          }
        />
        {keys.length > 1 && <ChartLegend content={<ChartLegendContent />} />}
        {keys.map((key, index) => (
          <Bar
            key={key}
            dataKey={key}
            stackId="downloads"
            fill={`var(--color-${key})`}
            radius={index === keys.length - 1 ? [4, 4, 0, 0] : 0}
          />
        ))}
      </BarChart>
    </ChartContainer>
  );
}

const growthConfig = {
  movies: { label: "Movies", color: "var(--chart-1)" },
  shows: { label: "Shows", color: "var(--chart-2)" },
} satisfies ChartConfig;

// fitRange is an axis 3% of the range under the lowest value and over the highest, instead of from 0, with ticks on round steps inside it
const fitRange = (values: number[]): { domain: [number, number]; ticks: number[] } => {
  const min = Math.min(...values);
  const max = Math.max(...values);
  // A flat line sits in the middle
  const padding = max > min ? (max - min) * 0.03 : 1;
  const low = Math.max(0, min - padding);
  const high = max + padding;
  // About four whole-number ticks
  const rough = (high - low) / 4;
  const magnitude = 10 ** Math.floor(Math.log10(rough));
  const step = Math.max(
    1,
    [1, 2, 2.5, 5, 10]
      .map((m) => m * magnitude)
      .reduce((best, s) => (Math.abs(s - rough) < Math.abs(best - rough) ? s : best))
  );
  const ticks: number[] = [];
  for (let tick = Math.ceil(low / step) * step; tick <= high; tick += step) ticks.push(tick);
  return { domain: [low, high], ticks };
};

// GrowthChart is how many movies and shows the libraries had, by when they were added.
// Movies and shows each have their own axis, from just under their first point with items to just over today.
export function GrowthChart({
  growth,
  period,
}: {
  growth: { date: string; movies: number; shows: number }[];
  period: StatisticsPeriod;
}) {
  const last = growth[growth.length - 1];
  // A series without any items isn't shown
  const series = (["movies", "shows"] as const).filter((key) => last && last[key] > 0);

  // Each line starts at its first point with items, and its axis from there.
  // A line with items only in its last point keeps the point before, so it can be drawn.
  const starts = Object.fromEntries(
    series.map((key) => {
      const start = growth.findIndex((point) => point[key] > 0);
      return [key, Math.max(Math.min(start, growth.length - 2), 0)];
    })
  ) as Record<(typeof series)[number], number>;
  const data = growth.map((point, index) => ({
    date: point.date,
    movies: index < (starts.movies ?? 0) ? null : point.movies,
    shows: index < (starts.shows ?? 0) ? null : point.shows,
  }));

  return (
    <ChartContainer config={growthConfig} className={CHART_CLASS}>
      <LineChart data={data} margin={{ left: 0, right: 0 }}>
        <CartesianGrid vertical={false} />
        <XAxis dataKey="date" {...axisProps} tickFormatter={(date: string) => formatPeriodDate(date, period)} />
        {series.map((key, index) => {
          // Room above the line, so it doesn't run into the top
          const axis = fitRange([growth[starts[key]][key], last[key]]);
          return (
            <YAxis
              key={key}
              yAxisId={key}
              orientation={index === 0 ? "left" : "right"}
              {...axisProps}
              width={48}
              domain={axis.domain}
              ticks={axis.ticks}
              minTickGap={0}
              tick={{ fill: `var(--color-${key})` }}
              tickFormatter={formatNumber}
            />
          );
        })}
        <ChartTooltip
          content={<ChartTooltipContent labelFormatter={(date) => formatPeriodDate(date, period, true)} />}
        />
        <ChartLegend content={<ChartLegendContent />} />
        {series.map((key) => (
          <Line
            key={key}
            yAxisId={key}
            dataKey={key}
            type="monotone"
            stroke={`var(--color-${key})`}
            strokeWidth={2}
            dot={false}
          />
        ))}
      </LineChart>
    </ChartContainer>
  );
}

const historyConfig = {
  items: { label: "Media items", color: "var(--chart-2)" },
  items_with_sets: { label: "With saved sets", color: "var(--chart-1)" },
} satisfies ChartConfig;

// HistoryChart is the items, and the items with saved sets, recorded each day
export function HistoryChart({ history }: { history: Snapshot[] }) {
  const data = history.map((snapshot) => ({
    date: snapshot.date,
    items: snapshot.counts.items,
    items_with_sets: snapshot.items_with_sets,
  }));
  const axis = fitRange(data.flatMap((day) => [day.items, day.items_with_sets]));

  return (
    <ChartContainer config={historyConfig} className={CHART_CLASS}>
      <LineChart data={data} margin={{ left: 0, right: 8 }}>
        <CartesianGrid vertical={false} />
        <XAxis dataKey="date" {...axisProps} tickFormatter={(date: string) => formatPeriodDate(date, "day")} />
        <YAxis
          {...axisProps}
          width={48}
          allowDecimals={false}
          tickFormatter={formatNumber}
          domain={axis.domain}
          ticks={axis.ticks}
        />
        <ChartTooltip
          content={<ChartTooltipContent labelFormatter={(date) => formatPeriodDate(date, "day", true)} />}
        />
        <ChartLegend content={<ChartLegendContent />} />
        {(["items", "items_with_sets"] as const).map((key) => (
          <Line key={key} dataKey={key} type="monotone" stroke={`var(--color-${key})`} strokeWidth={2} dot={false} />
        ))}
      </LineChart>
    </ChartContainer>
  );
}
