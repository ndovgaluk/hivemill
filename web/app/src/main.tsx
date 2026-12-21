import "./styles/index.css";

import { createRoot } from "react-dom/client";

import { APP_ROOT_ID, ForkUi } from "./constants.ts";
import { mountIslands } from "./islands.tsx";
import { AppShell } from "./layout/AppShell.tsx";
import { applyTheme, getTheme } from "./theme.ts";

applyTheme(getTheme());
const root = document.getElementById(APP_ROOT_ID);
if (root) {
  createRoot(root).render(<AppShell />);
  document.documentElement.dataset.forkUi = ForkUi.Ready;
} else {
  mountIslands();
}
