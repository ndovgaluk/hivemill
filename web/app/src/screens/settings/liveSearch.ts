import type { SetHit } from "./types.ts";

/** The URL key that carries the live settings search from tab to tab. */
export const LIVE_Q = "sq";

const CONTROLS = "input:not([type=hidden]),select,textarea";
const KEEP_ALWAYS = "h2,h3,legend";

/** searchSettings (obs_settings_search.go) in the browser: every word of q in the entry's text; "_" counts as a space. */
export function matchSettings(index: SetHit[], q: string): SetHit[] {
  const words = q.toLowerCase().replace(/_/g, " ").split(/\s+/).filter(Boolean);
  return words.length ? index.filter((h) => words.every((w) => h.text.includes(w))) : [];
}

/** The block a hit stands for: a section heading means its section; a control means the largest block holding only it. */
function blockOf(root: HTMLElement, h: SetHit): HTMLElement | null {
  let el = (h.anchor && root.querySelector<HTMLElement>(`[id="${CSS.escape(h.anchor)}"]`)) || (h.key && root.querySelector<HTMLElement>(`[id="f-${CSS.escape(h.key)}"]`)) || null;
  if (!el) return null;
  if (el.matches(KEEP_ALWAYS)) return el.parentElement;
  while (el.parentElement && el.parentElement !== root && el.parentElement.querySelectorAll(CONTROLS).length <= 1) el = el.parentElement;
  return el;
}

/**
 * Hides every part of the page under root that is not one of the hits: their blocks, the blocks' ancestors, the
 * headings of those ancestors and the submit buttons of the forms around them stay. Returns the undo.
 * shortcut: rows a live refetch adds later are not hidden until the query changes; a MutationObserver if that matters.
 */
export function filterPage(root: HTMLElement, hits: SetHit[]): () => void {
  const keep = new Set<Element>();
  for (const h of hits) {
    const b = blockOf(root, h);
    if (!b) continue;
    keep.add(b);
    b.closest("form")?.querySelectorAll("button[type=submit],button:not([type])").forEach((btn) => keep.add(btn));
  }
  const path = new Set<Element>();
  for (const k of keep) for (let e = k.parentElement; e && e !== root; e = e.parentElement) path.add(e);
  const hidden: HTMLElement[] = [];
  const walk = (el: Element) => {
    for (const ch of Array.from(el.children)) {
      if (keep.has(ch)) continue;
      if (path.has(ch)) {
        walk(ch);
        continue;
      }
      if (ch.matches(KEEP_ALWAYS) && path.has(el)) continue;
      if (ch instanceof HTMLElement && !ch.hidden) {
        ch.hidden = true;
        hidden.push(ch);
      }
    }
  };
  walk(root);
  return () => hidden.forEach((h) => (h.hidden = false));
}
