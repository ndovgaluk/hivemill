import type { ComponentType } from "react";

import type { Envelope } from "../api.ts";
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
};
