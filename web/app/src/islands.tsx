import type { ComponentType } from "react";
import { createRoot } from "react-dom/client";

import { ForkUi, Island, IslandAttr, type IslandName } from "./constants.ts";
import { Kit } from "./Kit.tsx";

export const islands: Record<IslandName, ComponentType> = {
  [Island.Kit]: Kit,
};

function isIsland(name: string | null): name is IslandName {
  return name !== null && Object.hasOwn(islands, name);
}

/** Renders every registered island found under root; unknown names are left alone. */
export function mountIslands(root: ParentNode = document): void {
  for (const el of root.querySelectorAll(`[${IslandAttr}]`)) {
    const name = el.getAttribute(IslandAttr);
    if (!isIsland(name)) continue;
    const Component = islands[name];
    createRoot(el).render(<Component />);
  }
  document.documentElement.dataset.forkUi = ForkUi.Ready;
}
