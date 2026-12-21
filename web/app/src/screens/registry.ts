import type { ComponentType } from "react";

import type { Envelope } from "../api.ts";
import { Changelog } from "./insights/Changelog.tsx";
import { Flow } from "./insights/Flow.tsx";
import { Quality } from "./insights/Quality.tsx";
import { Spend } from "./insights/Spend.tsx";
import { InsightsKind } from "./insights/types.ts";
import { Board } from "./overview/Board.tsx";
import { Home } from "./overview/Home.tsx";
import { Hub } from "./overview/Hub.tsx";
import { Limits } from "./overview/Limits.tsx";
import { Machines } from "./overview/Machines.tsx";
import { OverviewKind } from "./overview/types.ts";
import { Session } from "./task/Session.tsx";
import { Task } from "./task/Task.tsx";
import { TaskKind } from "./task/types.ts";
import { Goals } from "./work/Goals.tsx";
import { Project } from "./work/Project.tsx";
import { Tasks } from "./work/Tasks.tsx";
import { WorkKind } from "./work/types.ts";

export interface ScreenProps {
  env: Envelope;
}

/** Screens by page kind; later tasks add theirs. A kind without one gets the fallback screen. */
export const screens: Record<string, ComponentType<ScreenProps>> = {
  [WorkKind.Tasks]: Tasks,
  [WorkKind.Goals]: Goals,
  [WorkKind.Project]: Project,
  [TaskKind.Task]: Task,
  [TaskKind.Session]: Session,
  [OverviewKind.Now]: Home,
  [OverviewKind.Board]: Board,
  [OverviewKind.Machines]: Machines,
  [OverviewKind.Limits]: Limits,
  [OverviewKind.Hub]: Hub,
  [InsightsKind.Flow]: Flow,
  [InsightsKind.Quality]: Quality,
  [InsightsKind.Spend]: Spend,
  [InsightsKind.Changelog]: Changelog,
};

/** Kinds whose screen reads its page again every REFRESH_MS (layout/useLiveRefetch.ts). */
export const liveKinds: ReadonlySet<string> = new Set(Object.values(OverviewKind));
