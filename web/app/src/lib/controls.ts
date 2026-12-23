import { buttonVariants } from "@/ui/button";
import { ButtonVariant } from "@/ui/constants";
import { cn } from "./utils";

/** HM-156: the one look of everything clickable that is not a kit component (hover and keyboard focus alike). */
const FOCUS = "focus-visible:outline-2 focus-visible:outline-ring";

/** The kit's small button size. */
const SM = "sm";

/** The kit's outline hover in dark and gray (input at 50 %) is too faint on the gray page: the accent fill instead. */
const OUTLINE_HOVER = "dark:hover:bg-accent dark:hover:text-accent-foreground";

/** HM-170: a link drawn as something else (a nav row, pill, chip or button) keeps its own text colour, no underline. */
const NOT_LINK = "text-[inherit] no-underline hover:no-underline";

export const Ctl = {
  NotLink: NOT_LINK,
  /** Plain form buttons: the kit's Button classes, for a native button inside a server form. */
  Button: cn(NOT_LINK, buttonVariants({ variant: ButtonVariant.Outline, size: SM }), OUTLINE_HOVER),
  Primary: cn(NOT_LINK, buttonVariants({ variant: ButtonVariant.Default, size: SM })),
  Danger: cn(NOT_LINK, buttonVariants({ variant: ButtonVariant.Outline, size: SM }), OUTLINE_HOVER, "border-destructive text-destructive dark:hover:text-destructive"),
  /** A disclosure's summary drawn as a box or a button. */
  Disclosure: cn("cursor-pointer rounded px-2 py-1 hover:bg-accent hover:text-accent-foreground", FOCUS),
  /** A clickable pill or chip (a link styled as a tab); a label that is not clickable keeps its own class. */
  Pill: cn(NOT_LINK, "rounded-full border px-2.5 py-0.5 hover:bg-accent hover:text-accent-foreground", FOCUS),
  PillOn: "bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground",
  /** A setting row: a slight highlight under the pointer or with focus inside. */
  Row: "-mx-2 rounded px-2 hover:bg-accent/50 focus-within:bg-accent/50",
} as const;
