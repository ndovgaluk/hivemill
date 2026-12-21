import type { ReactNode } from "react";

import { cn } from "@/lib/utils";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/ui";
import { TableText } from "./text.ts";

export const Align = { Start: "start", End: "end" } as const;
export type AlignName = (typeof Align)[keyof typeof Align];

/** aria-sort values of a sorted column head. */
export const SortDir = { Asc: "ascending", Desc: "descending" } as const;
export type SortDirName = (typeof SortDir)[keyof typeof SortDir];

export interface Column<R> {
  key: string;
  label: string;
  /** Numbers: right aligned and tabular figures. */
  numeric?: boolean;
  align?: AlignName;
  /** The server's sort link for this head (upstream's TaskHead.Href); no link without it. */
  sortHref?: string;
  /** Set on the column the rows are sorted by. */
  sorted?: SortDirName;
  cell: (row: R) => ReactNode;
}

export interface RowGroup<R> {
  /** A header row above the group; none when empty. */
  label?: ReactNode;
  rows: R[];
}

export interface DataTableProps<R> {
  caption: string;
  columns: Column<R>[];
  groups: RowGroup<R>[];
  rowKey: (row: R) => string;
  /** "Show more": the server's link (upstream's More) and its label. */
  more?: { href: string; label?: string };
  empty?: ReactNode;
}

/** A table of server rows: heads with the server's sort links, optional group headers, "show more" and an empty state. */
export function DataTable<R>({ caption, columns, groups, rowKey, more, empty }: DataTableProps<R>) {
  const n = groups.reduce((s, g) => s + g.rows.length, 0);
  if (n === 0) return <div role="status">{empty ?? TableText.Empty}</div>;
  const end = (c: Column<R>) => c.numeric || c.align === Align.End;
  return (
    <div>
      <Table>
        <caption className="sr-only">{caption}</caption>
        <TableHeader>
          <TableRow>
            {columns.map((c) => (
              <TableHead key={c.key} scope="col" aria-sort={c.sorted} className={cn(end(c) && "text-right")}>
                {c.sortHref ? <a href={c.sortHref}>{c.label}</a> : c.label}
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        {groups.map((g, gi) => (
          <TableBody key={gi}>
            {g.label != null && (
              <TableRow>
                <TableHead scope="colgroup" colSpan={columns.length}>
                  {g.label}
                </TableHead>
              </TableRow>
            )}
            {g.rows.map((r) => (
              <TableRow key={rowKey(r)}>
                {columns.map((c) => (
                  <TableCell key={c.key} className={cn(end(c) && "text-right", c.numeric && "tabular-nums")}>
                    {c.cell(r)}
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        ))}
      </Table>
      {more && (
        <p className="mt-2">
          <a href={more.href}>{more.label ?? TableText.ShowMore}</a>
        </p>
      )}
    </div>
  );
}
