/** Shape classes the copied primitives share (from Taskosaur's utils/data/shapeClasses). */
export const CARD_RADIUS_MD_CLASS = "rounded-[min(var(--radius-md),var(--radius-card))]";

/** Variant names of button.tsx and alert.tsx, for the fork's own components. */
export const ButtonVariant = { Default: "default", Outline: "outline", Ghost: "ghost", Link: "link" } as const;
export const AlertVariant = { Default: "default", Destructive: "destructive" } as const;
