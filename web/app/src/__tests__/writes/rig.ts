import { vi } from "vitest";

import type { Envelope } from "../../api.ts";
import { POST, PostField } from "../../lib/submit.ts";
import { jsonResponse } from "../envelope.ts";

export const FIXTURE_CSRF = "csrf-fixture";
export const SAVED_FLASH = "Saved.";

export interface Rig {
  fetchImpl: typeof fetch;
  posts: { url: string; body: URLSearchParams; headers: Record<string, string> }[];
  gets: string[];
}

/** A fetch that answers GETs with the page and POSTs with the queued answers, in order, recording what was sent. */
export function rig(page: Envelope, answers: unknown[]): Rig {
  const r: Rig = { fetchImpl: fetch, posts: [], gets: [] };
  r.fetchImpl = vi.fn(async (url: string, init?: RequestInit) => {
    if (init?.method === POST) {
      r.posts.push({ url, body: new URLSearchParams(init.body as URLSearchParams), headers: init.headers as Record<string, string> });
      return jsonResponse(answers.shift() ?? {});
    }
    r.gets.push(url);
    return jsonResponse(page);
  }) as unknown as typeof fetch;
  return r;
}

export const sent = (r: Rig, i = 0) => r.posts[i]!.body;
export const tokenOf = (r: Rig, i = 0) => sent(r, i).get(PostField.Csrf);
