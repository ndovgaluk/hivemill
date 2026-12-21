import { useState } from "react";
import { useForm } from "react-hook-form";
import { Bar, BarChart, XAxis } from "recharts";
import { toast } from "sonner";

import { THEMES, getTheme, setTheme, type ThemeName } from "@/theme";
import {
  Alert,
  AlertDescription,
  AlertTitle,
  Avatar,
  AvatarFallback,
  Badge,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
  Button,
  Calendar,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Checkbox,
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
  EmptyState,
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  IconButton,
  Input,
  Label,
  LoadingSkeleton,
  Modal,
  Pagination,
  PaginationContent,
  PaginationItem,
  PaginationLink,
  Popover,
  PopoverContent,
  PopoverTrigger,
  RemovableBadge,
  ScrollArea,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Separator,
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
  Skeleton,
  Switch,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
  Textarea,
  Toaster,
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/ui";

// Sample content of the gallery; none of it is console data.
const SAMPLE = {
  Rows: [
    ["T-1", "Port the shell", "running"],
    ["T-2", "Copy the kit", "held"],
  ],
  Options: ["light", "dark", "gray"],
  ToastText: "Toast from the kit gallery",
  Chart: [
    { day: "Mon", runs: 4 },
    { day: "Tue", runs: 7 },
    { day: "Wed", runs: 5 },
  ],
} as const;

// Variant names of the copied primitives (button.tsx, badge.tsx).
const Variant = {
  Default: "default",
  Secondary: "secondary",
  Destructive: "destructive",
  Outline: "outline",
  Ghost: "ghost",
} as const;

const CHART_CONFIG = { runs: { label: "Runs", color: "var(--chart-1)" } } satisfies ChartConfig;
const CHART_KEY = { X: "day", Value: "runs" } as const;
const FORM_FIELD = "name";

function KitForm() {
  const form = useForm({ defaultValues: { [FORM_FIELD]: "" } });
  return (
    <Form {...form}>
      <form className="max-w-sm" onSubmit={(e) => e.preventDefault()}>
        <FormField
          control={form.control}
          name={FORM_FIELD}
          render={({ field }) => (
            <FormItem>
              <FormLabel>Form field</FormLabel>
              <FormControl>
                <Input placeholder="react-hook-form" {...field} />
              </FormControl>
              <FormDescription>A field of the copied form helpers.</FormDescription>
            </FormItem>
          )}
        />
      </form>
    </Form>
  );
}

/** Every copied primitive once, with a theme switch (shown with ?forkkit=1). */
export function Kit() {
  const [theme, setThemeState] = useState<ThemeName>(getTheme);
  const [modalOpen, setModalOpen] = useState(false);
  const pick = (t: ThemeName) => {
    setTheme(t);
    setThemeState(t);
  };

  return (
    <TooltipProvider>
      <section aria-label="Fork UI kit" className="bg-background text-foreground p-6 space-y-6">
        <div className="flex gap-2" role="group" aria-label="Theme">
          {THEMES.map((t) => (
            <Button key={t} variant={t === theme ? Variant.Default : Variant.Outline} onClick={() => pick(t)}>
              {t}
            </Button>
          ))}
        </div>

        <Breadcrumb>
          <BreadcrumbList>
            <BreadcrumbItem>
              <BreadcrumbLink href="/">Home</BreadcrumbLink>
            </BreadcrumbItem>
            <BreadcrumbSeparator />
            <BreadcrumbItem>
              <BreadcrumbPage>Kit</BreadcrumbPage>
            </BreadcrumbItem>
          </BreadcrumbList>
        </Breadcrumb>

        <div className="flex flex-wrap items-center gap-2">
          <Button>Default</Button>
          <Button variant={Variant.Secondary}>Secondary</Button>
          <Button variant={Variant.Destructive}>Destructive</Button>
          <Badge>Badge</Badge>
          <Badge variant={Variant.Outline}>Outline</Badge>
          <RemovableBadge onRemove={() => undefined}>Removable</RemovableBadge>
          <IconButton icon="+" title="Icon button" />
          <Avatar>
            <AvatarFallback>HM</AvatarFallback>
          </Avatar>
        </div>

        <Alert>
          <AlertTitle>Alert</AlertTitle>
          <AlertDescription>An alert with a title and a description.</AlertDescription>
        </Alert>

        <Card>
          <CardHeader>
            <CardTitle>Card</CardTitle>
            <CardDescription>Card description</CardDescription>
          </CardHeader>
          <CardContent>Card content</CardContent>
        </Card>

        <div className="grid gap-2 max-w-sm">
          <Label htmlFor="kit-input">Input</Label>
          <Input id="kit-input" placeholder="Type here" />
          <Textarea aria-label="Textarea" placeholder="Textarea" />
          <div className="flex items-center gap-2">
            <Checkbox id="kit-check" />
            <Label htmlFor="kit-check">Checkbox</Label>
            <Switch aria-label="Switch" />
          </div>
          <Select>
            <SelectTrigger aria-label="Select">
              <SelectValue placeholder="Select" />
            </SelectTrigger>
            <SelectContent>
              {SAMPLE.Options.map((o) => (
                <SelectItem key={o} value={o}>
                  {o}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <Tabs defaultValue="one">
          <TabsList>
            <TabsTrigger value="one">One</TabsTrigger>
            <TabsTrigger value="two">Two</TabsTrigger>
          </TabsList>
          <TabsContent value="one">First tab</TabsContent>
          <TabsContent value="two">Second tab</TabsContent>
        </Tabs>

        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Task</TableHead>
              <TableHead>Title</TableHead>
              <TableHead>State</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {SAMPLE.Rows.map((r) => (
              <TableRow key={r[0]}>
                {r.map((c) => (
                  <TableCell key={c}>{c}</TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>

        <div className="flex flex-wrap gap-2">
          <Dialog>
            <DialogTrigger asChild>
              <Button variant={Variant.Outline}>Open dialog</Button>
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Dialog</DialogTitle>
                <DialogDescription>A dialog from the kit.</DialogDescription>
              </DialogHeader>
            </DialogContent>
          </Dialog>
          <Sheet>
            <SheetTrigger asChild>
              <Button variant={Variant.Outline}>Open sheet</Button>
            </SheetTrigger>
            <SheetContent>
              <SheetTitle>Sheet</SheetTitle>
            </SheetContent>
          </Sheet>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant={Variant.Outline}>Menu</Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent>
              <DropdownMenuItem>Item one</DropdownMenuItem>
              <DropdownMenuItem>Item two</DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
          <Popover>
            <PopoverTrigger asChild>
              <Button variant={Variant.Outline}>Popover</Button>
            </PopoverTrigger>
            <PopoverContent>Popover content</PopoverContent>
          </Popover>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button variant={Variant.Outline}>Tooltip</Button>
            </TooltipTrigger>
            <TooltipContent>Tooltip text</TooltipContent>
          </Tooltip>
          <Button variant={Variant.Outline} onClick={() => toast(SAMPLE.ToastText)}>
            Toast
          </Button>
          <Button variant={Variant.Outline} onClick={() => setModalOpen(true)}>
            Modal
          </Button>
        </div>
        <Modal isOpen={modalOpen} onClose={() => setModalOpen(false)} title="Modal">
          A modal from the kit.
        </Modal>

        <Collapsible>
          <CollapsibleTrigger asChild>
            <Button variant={Variant.Ghost}>Collapsible</Button>
          </CollapsibleTrigger>
          <CollapsibleContent>Hidden content</CollapsibleContent>
        </Collapsible>

        <Command className="max-w-sm border">
          <CommandInput placeholder="Command" />
          <CommandList>
            <CommandEmpty>No match</CommandEmpty>
            <CommandGroup heading="Group">
              <CommandItem>First</CommandItem>
              <CommandItem>Second</CommandItem>
            </CommandGroup>
          </CommandList>
        </Command>

        <ScrollArea className="h-16 max-w-sm border">
          <p className="p-2">Scroll area line one. Line two. Line three. Line four. Line five. Line six.</p>
        </ScrollArea>

        <KitForm />
        <ChartContainer config={CHART_CONFIG} className="h-40 max-w-sm">
          <BarChart data={[...SAMPLE.Chart]}>
            <XAxis dataKey={CHART_KEY.X} />
            <ChartTooltip content={<ChartTooltipContent />} />
            <Bar dataKey={CHART_KEY.Value} fill={`var(--color-${CHART_KEY.Value})`} />
          </BarChart>
        </ChartContainer>

        <Separator />
        <Calendar />
        <Pagination>
          <PaginationContent>
            <PaginationItem>
              <PaginationLink href="#" isActive>
                1
              </PaginationLink>
            </PaginationItem>
            <PaginationItem>
              <PaginationLink href="#">2</PaginationLink>
            </PaginationItem>
          </PaginationContent>
        </Pagination>
        <div className="flex gap-2 items-center">
          <Skeleton className="h-4 w-24" />
          <LoadingSkeleton className="h-4 w-24" />
        </div>
        <EmptyState icon="∅" title="Empty state" description="Nothing here yet." />
        <Toaster />
      </section>
    </TooltipProvider>
  );
}
