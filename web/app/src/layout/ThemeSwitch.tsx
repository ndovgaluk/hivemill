import { useState } from "react";

import { THEMES, getTheme, setTheme, type ThemeName } from "../theme.ts";
import { Button } from "@/ui";
import { ButtonVariant } from "@/ui/constants";

/** Light, Dark and Gray: a class on the root element, stored for the next visit. */
export function ThemeSwitch() {
  const [theme, setState] = useState<ThemeName>(getTheme);
  return (
    <div className="flex gap-1" role="group" aria-label="Theme">
      {THEMES.map((t) => (
        <Button
          key={t}
          size="sm"
          variant={t === theme ? ButtonVariant.Default : ButtonVariant.Ghost}
          aria-pressed={t === theme}
          onClick={() => {
            setTheme(t);
            setState(t);
          }}
        >
          {t}
        </Button>
      ))}
    </div>
  );
}
