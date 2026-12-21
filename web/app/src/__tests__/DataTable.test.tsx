import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { DataTable, SortDir, type Column } from "../components/DataTable.tsx";

interface Row {
  key: string;
  usd: number;
}

const CAPTION = "Tasks";
const SORT_HREF = "/tasks?dir=desc&sort=usd";
const EMPTY = "No tasks match";
const MORE = "/tasks?limit=200";
const ROWS: Row[] = [
  { key: "T-1", usd: 1.5 },
  { key: "T-2", usd: 20 },
];
const COLUMNS: Column<Row>[] = [
  { key: "key", label: "Task", cell: (r) => r.key },
  { key: "usd", label: "Cost", numeric: true, sortHref: SORT_HREF, sorted: SortDir.Desc, cell: (r) => r.usd.toFixed(2) },
];

const table = (rows: Row[]) =>
  render(<DataTable caption={CAPTION} columns={COLUMNS} groups={[{ label: "Open", rows }]} rowKey={(r) => r.key} more={{ href: MORE }} empty={EMPTY} />);

describe("DataTable", () => {
  it("renders heads and rows", () => {
    table(ROWS);
    const t = screen.getByRole("table", { name: CAPTION });
    expect(within(t).getAllByRole("columnheader").map((h) => h.textContent)).toEqual(["Task", "Cost", "Open"]);
    expect(within(t).getByRole("cell", { name: "T-2" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Show more" }).getAttribute("href")).toBe(MORE);
  });

  it("a sortable head is a link with the server's href", () => {
    table(ROWS);
    const head = screen.getByRole("columnheader", { name: "Cost" });
    expect(within(head).getByRole("link").getAttribute("href")).toBe(SORT_HREF);
    expect(head.getAttribute("aria-sort")).toBe(SortDir.Desc);
    expect(screen.getByRole("columnheader", { name: "Task" }).getAttribute("aria-sort")).toBeNull();
  });

  it("numeric columns are right aligned", () => {
    table(ROWS);
    expect(screen.getByRole("cell", { name: "20.00" }).className).toContain("text-right");
    expect(screen.getByRole("cell", { name: "T-1" }).className).not.toContain("text-right");
  });

  it("empty state", () => {
    table([]);
    expect(screen.queryByRole("table")).toBeNull();
    expect(screen.getByRole("status").textContent).toBe(EMPTY);
  });
});
