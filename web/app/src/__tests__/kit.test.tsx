import { act } from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import {
  Badge,
  Button,
  Card,
  CardContent,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
  Input,
  Table,
  TableBody,
  TableCell,
  TableRow,
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@/ui";

const Text = {
  Button: "Save",
  Badge: "held",
  Card: "card body",
  Input: "Title",
  Cell: "T-1",
  Tab: "First",
  TabBody: "first tab body",
  Open: "Open",
  DialogTitle: "Dialog title",
  DialogBody: "Dialog body",
} as const;

describe("the copied kit", () => {
  it("renders the primitives with their roles", () => {
    render(
      <div>
        <Button>{Text.Button}</Button>
        <Badge>{Text.Badge}</Badge>
        <Card>
          <CardContent>{Text.Card}</CardContent>
        </Card>
        <Input aria-label={Text.Input} />
        <Table>
          <TableBody>
            <TableRow>
              <TableCell>{Text.Cell}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <Tabs defaultValue={Text.Tab}>
          <TabsList>
            <TabsTrigger value={Text.Tab}>{Text.Tab}</TabsTrigger>
          </TabsList>
          <TabsContent value={Text.Tab}>{Text.TabBody}</TabsContent>
        </Tabs>
      </div>,
    );
    expect(screen.getByRole("button", { name: Text.Button })).toBeTruthy();
    expect(screen.getByText(Text.Badge)).toBeTruthy();
    expect(screen.getByText(Text.Card)).toBeTruthy();
    expect(screen.getByRole("textbox", { name: Text.Input })).toBeTruthy();
    expect(screen.getByRole("table")).toBeTruthy();
    expect(screen.getByRole("cell", { name: Text.Cell })).toBeTruthy();
    expect(screen.getByRole("tab", { name: Text.Tab })).toBeTruthy();
    expect(screen.getByRole("tabpanel")).toBeTruthy();
  });

  it("opens a dialog from its trigger", async () => {
    render(
      <Dialog>
        <DialogTrigger asChild>
          <Button>{Text.Open}</Button>
        </DialogTrigger>
        <DialogContent>
          <DialogTitle>{Text.DialogTitle}</DialogTitle>
          <DialogDescription>{Text.DialogBody}</DialogDescription>
        </DialogContent>
      </Dialog>,
    );
    expect(screen.queryByRole("dialog")).toBeNull();
    await act(async () => fireEvent.click(screen.getByRole("button", { name: Text.Open })));
    expect(screen.getByRole("dialog", { name: Text.DialogTitle })).toBeTruthy();
  });
});
