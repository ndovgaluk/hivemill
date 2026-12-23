import type { Ref } from "react";

import type { Envelope } from "../api.ts";
import { NavCurrent } from "../constants.ts";
import { HaltButton } from "../components/Control.tsx";
import { ProjectPicker } from "./ProjectPicker.tsx";
import { UserMenu } from "./UserMenu.tsx";
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbSeparator, Button } from "@/ui";
import { ButtonVariant } from "@/ui/constants";

/** Two rows: breadcrumb with "as of", Reload and the project controls; then the title, what waits and the section links the sidebar does not show. */
export function TopBar({ env, headingRef, onReload }: { env: Envelope; headingRef: Ref<HTMLHeadingElement>; onReload: () => void }) {
  const shell = env.derived.shell;
  const asOf = new Date(env.now);
  const covered = new Set((env.nav.groups ?? []).flatMap((g) => g.items.map((i) => i.href)));
  const section = (env.nav.section ?? []).filter((item) => !covered.has(item.Href)); // HM-155: no link twice
  return (
    <header className="border-b border-border px-4 py-2 space-y-1">
      <div className="flex items-center justify-between gap-3">
        <Breadcrumb>
          <BreadcrumbList>
            <BreadcrumbItem>
              <BreadcrumbLink href={shell?.home ?? "/"}>Home</BreadcrumbLink>
            </BreadcrumbItem>
            {(env.crumbs ?? []).map((c) => (
              <span key={c.Href} className="contents">
                <BreadcrumbSeparator />
                <BreadcrumbItem>
                  <BreadcrumbLink href={c.Href}>{c.Label}</BreadcrumbLink>
                </BreadcrumbItem>
              </span>
            ))}
          </BreadcrumbList>
        </Breadcrumb>
        <div className="flex items-center gap-2">
          <p className="text-xs text-muted-foreground">
            As of {Number.isNaN(asOf.getTime()) ? env.now : asOf.toLocaleTimeString()}{" "}
            <Button size="sm" variant={ButtonVariant.Ghost} onClick={onReload}>
              Reload
            </Button>
          </p>
          <ProjectPicker env={env} />
          <HaltButton env={env} />
          {env.user && <UserMenu user={env.user} />}
        </div>
      </div>
      <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1">
        <h1 ref={headingRef} tabIndex={-1} className="text-lg leading-6 font-semibold outline-none">
          {env.title}
        </h1>
        {shell?.waits && (
          <a href={shell.home} className="text-sm">
            {shell.waits}
          </a>
        )}
        {section.length > 0 && (
          <nav aria-label="Section">
            <ul className="flex gap-3 text-sm">
              {section.map((item) => (
                <li key={item.Label}>
                  <a href={item.Href} aria-current={item.Current === NavCurrent.Page ? "page" : undefined} className={item.Current ? "font-medium" : undefined}>
                    {item.Label}
                  </a>
                </li>
              ))}
            </ul>
          </nav>
        )}
      </div>
    </header>
  );
}
