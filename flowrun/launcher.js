// Flowrun launcher 0.1.0. Made by Flowrun: do not edit it, a new version replaces it.

/** The form of an id in Flowrun. Nothing else gets into a link. */
const ID = /^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$/;

const NAME = "flowrun-launcher";
const STYLE = `
:host { all: initial !important; position: fixed !important; right: 16px !important; bottom: 16px !important; z-index: 2147483647 !important; direction: ltr !important; }
details { display: flex; flex-direction: column-reverse; font: 14px/1.4 system-ui, sans-serif; color: #1a1a1a; }
summary { align-self: flex-end; width: fit-content; margin-left: auto; padding: 6px 14px; border: 1px solid #9ca3af; border-radius: 16px; background: #1f2937; color: #fff; cursor: pointer; list-style: none; }
summary::-webkit-details-marker { display: none; }
:focus-visible { outline: 3px solid #2563eb; outline-offset: 2px; }
div { box-sizing: border-box; width: min(320px, 100vw - 32px); max-height: min(420px, 100vh - 90px); margin-bottom: 8px; padding: 12px; overflow: auto; border: 1px solid #6b7280; border-radius: 8px; background: #fff; }
ul { margin: 0; padding: 0; list-style: none; }
a { display: block; padding: 6px 4px; color: #0645ad; overflow-wrap: anywhere; }
p { margin: 8px 4px 0; color: #4b5563; font-size: 12px; overflow-wrap: anywhere; }
@media print { :host { display: none !important; } }
`;

/** A new element with a text in it. A text is never read as HTML. */
function made(name, text = "") {
  const element = document.createElement(name);
  element.textContent = text;
  return element;
}

function draw(app, flowruns) {
  // The file may be started twice.
  if (document.querySelector(NAME)) return;
  const list = made("ul");
  for (const [id, about] of flowruns) {
    const link = made("a", about);
    link.href = `flowrun://play/${app}/${id}`;
    // In the page's own tab the app would think that the person leaves, and may ask about unsaved input.
    link.target = "_blank";
    link.rel = "noopener";
    const item = made("li");
    item.append(link);
    list.append(item);
  }
  const panel = made("div");
  panel.append(list, made("p", `Nothing opens? Run: flowrun open flowrun://play/${app}/${flowruns[0][0]}`));
  const details = made("details");
  details.append(made("summary", "Flowrun"), panel);

  const host = made(NAME);
  host.lang = "en";
  const root = host.attachShadow({ mode: "open" });
  // Set from script, so that a strict rule for styles does not stop it.
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(STYLE);
  root.adoptedStyleSheets = [sheet];
  root.append(details);
  // Not meant for the app: its shortcuts, and menus that close on a press outside.
  for (const event of ["click", "pointerdown", "mousedown", "keydown", "keyup"]) host.addEventListener(event, (pressed) => pressed.stopPropagation());
  document.body.append(host);
}

/**
 * Shows a small button with a link for each flowrun. A link opens Flowrun on this computer, and nothing runs before the
 * person presses Play there. `scenarios` is that part of registry.json: a line for each id.
 */
export function showLauncher(app, scenarios) {
  // While Flowrun plays it would be in the way.
  if (navigator.webdriver) return;
  const flowruns = Object.entries(scenarios ?? {}).filter(([id, about]) => ID.test(id) && typeof about === "string");
  if (typeof app !== "string" || !ID.test(app) || flowruns.length === 0) return;
  // Later than a framework that takes over a finished page.
  const start = () => setTimeout(() => draw(app, flowruns));
  if (document.readyState === "complete") start();
  else addEventListener("load", start, { once: true });
}
