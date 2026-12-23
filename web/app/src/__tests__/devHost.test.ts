import { describe, expect, it } from "vitest";

import { DEFAULT_DEV_HOST, DEFAULT_DEV_PORT } from "../../dev/constants.ts";
import { DEV_SCHEME, toLoopback } from "../../dev/origin.ts";

const LOOPBACK = `${DEV_SCHEME}//${DEFAULT_DEV_HOST}:${DEFAULT_DEV_PORT}`;
const ARRIVED = `lan.example:${DEFAULT_DEV_PORT}`;
const OWN = `${DEV_SCHEME}//${ARRIVED}`;
const FOREIGN = "http://evil.example";

// HM-153 follow-up: the dev console opens to the network only when FORK_DEV_HOST is set, and keeps upstream's origin check.
describe("dev mode bind address", () => {
  it("defaults to loopback", () => {
    expect(DEFAULT_DEV_HOST).toBe("127.0.0.1");
  });

  it("hands Go loopback only for the dev server's own origin", () => {
    expect(toLoopback(OWN, ARRIVED, LOOPBACK)).toBe(LOOPBACK);
    expect(toLoopback(`${OWN}/settings/fork?x=1`, ARRIVED, LOOPBACK)).toBe(`${LOOPBACK}/settings/fork?x=1`);
    expect(toLoopback(FOREIGN, ARRIVED, LOOPBACK)).toBe(FOREIGN);
    expect(toLoopback(`${FOREIGN}/page`, ARRIVED, LOOPBACK)).toBe(`${FOREIGN}/page`);
    expect(toLoopback(undefined, ARRIVED, LOOPBACK)).toBeUndefined();
  });
});
