import { useSyncExternalStore } from "react";
import { Toaster as Sonner, type ToasterProps } from "sonner";

import { getTheme, Theme } from "@/theme";

export const TOAST_POSITION = "bottom-right" satisfies ToasterProps["position"];

// The fork's theme is a class on the root element; follow it when it changes.
function subscribe(onChange: () => void): () => void {
  const observer = new MutationObserver(onChange);
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
  return () => observer.disconnect();
}

const Toaster = ({ ...props }: ToasterProps) => {
  const theme = useSyncExternalStore(subscribe, getTheme);

  return (
    <Sonner
      theme={(theme === Theme.Gray ? Theme.Dark : theme) as ToasterProps["theme"]}
      className="toaster group"
      position={TOAST_POSITION}
      style={
        {
          "--normal-bg": "var(--popover)",
          "--normal-text": "var(--popover-foreground)",
          "--normal-border": "var(--border)",
        } as React.CSSProperties
      }
      {...props}
    />
  );
};

export { Toaster };
