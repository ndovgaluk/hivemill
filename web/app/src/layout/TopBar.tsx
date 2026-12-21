import type { Ref } from "react";

import type { Envelope } from "../api.ts";
import { NavCurrent } from "../constants.ts";
import { ThemeSwitch } from "./ThemeSwitch.tsx";
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbSeparator, Button } from "@/ui";
import { ButtonVariant } from "@/ui/constants";

/** Breadcrumb, title, what waits, theme, section navigation and the "as of" line with Reload. */
export function TopBar({ env, headingRef, onReload }: { env: Envelope; headingRef: Ref<HTMLHeadingElement>; onReload: () => void }) {
  const shell = env.derived.shell;
  const asOf = new Date(env.now);
  return (
    <header className="border-b border-border px-6 py-3 space-y-2">
      <div className="flex items-center justify-between gap-4">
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
        <ThemeSwitch />
      </div>
      <h1 ref={headingRef} tabIndex={-1} className="text-xl font-semibold outline-none">
        {env.title}
      </h1>
      {shell?.waits && (
        <a href={shell.home} className="text-sm underline">
          {shell.waits}
        </a>
      )}
      {(env.nav.section?.length ?? 0) > 0 && (
        <nav aria-label="Section">
          <ul className="flex gap-3 text-sm">
            {(env.nav.section ?? []).map((item) => (
              <li key={item.Label}>
                <a href={item.Href} aria-current={item.Current === NavCurrent.Page ? "page" : undefined} className={item.Current ? "font-medium underline" : "hover:underline"}>
                  {item.Label}
                </a>
              </li>
            ))}
          </ul>
        </nav>
      )}
      <p className="text-xs text-muted-foreground">
        As of {Number.isNaN(asOf.getTime()) ? env.now : asOf.toLocaleTimeString()}{" "}
        <Button size="sm" variant={ButtonVariant.Link} onClick={onReload}>
          Reload
        </Button>
      </p>
    </header>
  );
}
