/** Dev mode opened to the network (FORK_DEV_HOST): which Origin or Referer the proxy may hand to Go as loopback. */

/** The dev server speaks plain http. */
export const DEV_SCHEME = "http:";

/**
 * value, rewritten onto loopbackOrigin only when it comes from the dev server itself: its origin is the scheme plus the
 * Host the request arrived with. A foreign origin passes unchanged, so upstream's same-origin check refuses it; a
 * missing value stays missing; a Referer keeps its path and query.
 */
export function toLoopback(value: string | undefined, arrivedHost: string | undefined, loopbackOrigin: string): string | undefined {
  if (!value || !arrivedHost) return value;
  let u: URL;
  try {
    u = new URL(value);
  } catch {
    return value; // not a URL (e.g. "null"): upstream refuses it as it is
  }
  if (u.origin !== new URL(`${DEV_SCHEME}//${arrivedHost}`).origin) return value;
  return loopbackOrigin + (u.pathname === "/" && !value.endsWith("/") ? "" : u.pathname) + u.search;
}
