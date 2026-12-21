import { Bar, BarChart, Cell, Line, LineChart, Pie, PieChart, ReferenceDot, Tooltip, XAxis, YAxis } from "recharts";

import { CHART_COLORS, CHART_INK, CHART_MUTED, CHART_SURFACE, ChartBox, ChartText, REDUCED_MOTION, type DayChart, type Series } from "./types.ts";

/** Animate only where the browser can say the reader allows motion; never under prefers-reduced-motion. */
function animate(): boolean {
  return typeof window !== "undefined" && !!window.matchMedia && !window.matchMedia(REDUCED_MOTION).matches;
}

/** The chart's text alternative: every drawn day with its values and total, in a visually hidden table. */
function Summary({ c, series }: { c: DayChart; series: Series[] }) {
  const many = series.length > 1;
  return (
    <table className="sr-only" aria-label={ChartText.Values(c.name)}>
      <thead>
        <tr>
          <th scope="col">{ChartText.Day}</th>
          {series.map((s) => (
            <th key={s.name} scope="col">
              {s.name}
            </th>
          ))}
          {many && <th scope="col">{ChartText.Total}</th>}
        </tr>
      </thead>
      <tbody>
        {c.days.map((d) => (
          <tr key={d.day}>
            <th scope="row">{d.day}</th>
            {d.vals.map((v, i) => (
              <td key={i}>{v}</td>
            ))}
            {many && <td>{d.vals.reduce((a, b) => a + b, 0)}</td>}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function DayTip({ active, payload }: { active?: boolean; payload?: { payload: { tip: string } }[] }) {
  if (!active || !payload?.length) return null;
  return <div className="rounded border bg-popover px-2 py-1 text-xs text-popover-foreground shadow">{payload[0]!.payload.tip}</div>;
}

/**
 * Thin stacked bars per day, the shape upstream's barChart draws: the same days, y ticks, top and the one direct label
 * on the highest day. The size follows barChart; CSS scales it down to the page.
 */
export function StackedBars({ c, series }: { c: DayChart; series: Series[] }) {
  const wide = Math.max(...c.ticks.map((t) => t.label.length));
  const ml = 10 + ChartBox.Char * wide;
  const n = c.days.length;
  const slot = Math.min((ChartBox.Full - ml - 24) / n, ChartBox.SlotMax);
  const mr = Math.max(8, 24 - slot / 2);
  const plot = Math.max(ChartBox.MinPlot, ChartBox.StepPx * (c.ticks.length - 1));
  const width = ml + slot * n + mr;
  const height = ChartBox.Top + plot + ChartBox.Bottom;
  const data = c.days.map((d) => ({ day: d.day, tip: d.tip, total: d.vals.reduce((a, b) => a + Math.max(b, 0), 0), ...Object.fromEntries(d.vals.map((v, i) => [`s${i}`, v])) }));
  const labels = new Map(c.days.filter((d) => d.label).map((d) => [d.day, d.label]));
  const tickLabel = new Map(c.ticks.map((t) => [t.v, t.label]));
  const last = series.length - 1;
  const peak = c.days[c.peak]!;
  const motion = animate();
  return (
    <div className="max-w-full overflow-x-auto" tabIndex={0} role="region" aria-label={`${c.name} chart`}>
      <BarChart
        width={width}
        height={height}
        data={data}
        margin={{ top: ChartBox.Top, right: mr, bottom: 0, left: 0 }}
        barCategoryGap="40%"
        role="img"
        aria-label={c.name}
        className="max-w-full"
        style={{ maxWidth: "100%" }}
      >
        <XAxis dataKey="day" height={ChartBox.Bottom} ticks={[...labels.keys()]} interval={0} tickFormatter={(d: string) => labels.get(d) ?? ""} tickLine={false} axisLine={{ stroke: CHART_INK }} tick={{ fill: CHART_INK, fontSize: 12 }} />
        <YAxis domain={[0, c.top]} ticks={c.ticks.map((t) => t.v)} tickFormatter={(v: number) => tickLabel.get(v) ?? ""} width={ml} tickLine={false} axisLine={false} tick={{ fill: CHART_INK, fontSize: 12 }} />
        <Tooltip content={<DayTip />} cursor={{ fill: CHART_MUTED }} isAnimationActive={false} />
        {series.map((s, i) => (
          <Bar key={s.name} name={s.name} dataKey={`s${i}`} stackId="day" fill={CHART_COLORS[i]} stroke={CHART_SURFACE} strokeWidth={series.length > 1 ? ChartBox.Gap / 2 : 0} radius={i === last ? [ChartBox.Radius, ChartBox.Radius, 0, 0] : 0} maxBarSize={24} isAnimationActive={motion} />
        ))}
        <ReferenceDot x={peak.day} y={data[c.peak]!.total} r={0} ifOverflow="visible" label={{ value: c.peak_label, position: "top", fill: "var(--foreground)", fontSize: 12 }} />
      </BarChart>
      <Summary c={c} series={series} />
    </div>
  );
}

/** One series of bars per day: StackedBars with a single series. */
export function BarSeries({ c, name }: { c: DayChart; name: string }) {
  return <StackedBars c={c} series={[{ name }]} />;
}

/** A 160 by 24 sparkline of a series (upstream's clSpark), named by its trend; the table repeats its values. */
export function Spark({ values, label, days }: { values: number[]; label: string; days: string[] }) {
  const data = values.map((v, i) => ({ v, day: days[i] }));
  return (
    <span className="inline-block align-middle">
      <LineChart width={160} height={24} data={data} margin={{ top: 2, right: 2, bottom: 2, left: 2 }} role="img" aria-label={label}>
        <YAxis hide domain={[0, Math.max(1, ...values)]} />
        <Line type="linear" dataKey="v" stroke={CHART_COLORS[0]} strokeWidth={2} dot={false} isAnimationActive={animate()} />
      </LineChart>
      <table className="sr-only" aria-label={label}>
        <tbody>
          {data.map((d) => (
            <tr key={d.day}>
              <th scope="row">{d.day}</th>
              <td>{d.v}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </span>
  );
}

/** A half-ring gauge of a share (upstream's qualityGauge): a neutral track with no thresholds, the share as text. */
export function Gauge({ pct, label }: { pct: number; label: string }) {
  const f = Math.max(0, Math.min(100, pct));
  return (
    <span className="relative inline-block h-14 w-24 align-middle" role="img" aria-label={label}>
      <PieChart width={96} height={56}>
        <Pie data={[{ v: f }, { v: 100 - f }]} dataKey="v" cx={48} cy={48} startAngle={180} endAngle={0} innerRadius={34} outerRadius={42} stroke="none" isAnimationActive={animate()}>
          <Cell fill={CHART_COLORS[0]} />
          <Cell fill={CHART_MUTED} />
        </Pie>
      </PieChart>
      <span className="absolute inset-x-0 bottom-1 text-center text-sm font-semibold tabular-nums" aria-hidden="true">
        {Math.round(pct)}%
      </span>
    </span>
  );
}
