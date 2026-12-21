import type { ComponentType } from "react";

import type { Envelope } from "../api.ts";

export interface ScreenProps {
  env: Envelope;
}

/** Screens by page kind; later tasks add theirs. A kind without one gets the fallback screen. */
export const screens: Record<string, ComponentType<ScreenProps>> = {};
