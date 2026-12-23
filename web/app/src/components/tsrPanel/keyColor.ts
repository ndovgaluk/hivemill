// HM-160: Orca's taskosaur-key-color.ts, ported as it is: a Taskosaur card colour made readable as text.
const HEX_COLOR = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i;
const DARK_MODE_MIN_LUMINANCE = 0.35;
const LIGHT_MODE_MAX_LUMINANCE = 0.25;
const MIX_STEP = 0.05;
const CHANNEL_MAX = 255;
const HEX_RADIX = 16;
// WCAG relative luminance (sRGB)
const LINEAR_KNEE = 0.03928;
const LINEAR_DIV = 12.92;
const GAMMA_OFFSET = 0.055;
const GAMMA_DIV = 1.055;
const GAMMA = 2.4;
const LUMA = [0.2126, 0.7152, 0.0722] as const;

type Rgb = [number, number, number];

function linearChannel(channel: number): number {
  const c = channel / CHANNEL_MAX;
  return c <= LINEAR_KNEE ? c / LINEAR_DIV : ((c + GAMMA_OFFSET) / GAMMA_DIV) ** GAMMA;
}

function relativeLuminance([r, g, b]: Rgb): number {
  return LUMA[0] * linearChannel(r) + LUMA[1] * linearChannel(g) + LUMA[2] * linearChannel(b);
}

function mix(rgb: Rgb, target: number, amount: number): Rgb {
  const toward = (channel: number) => Math.round(channel + (target - channel) * amount);
  return [toward(rgb[0]), toward(rgb[1]), toward(rgb[2])];
}

function toHex(rgb: Rgb): string {
  return `#${rgb.map((channel) => channel.toString(HEX_RADIX).padStart(2, "0")).join("")}`;
}

/** A Taskosaur card colour, lightened (dark mode) or darkened (light mode) until it reads as text. */
export function taskKeyDisplayColor(hex: string | null | undefined, isDark: boolean): string | null {
  const match = hex ? HEX_COLOR.exec(hex) : null;
  if (!match) return null;
  const base: Rgb = [Number.parseInt(match[1]!, HEX_RADIX), Number.parseInt(match[2]!, HEX_RADIX), Number.parseInt(match[3]!, HEX_RADIX)];
  const target = isDark ? CHANNEL_MAX : 0;
  const readable = (rgb: Rgb) => (isDark ? relativeLuminance(rgb) >= DARK_MODE_MIN_LUMINANCE : relativeLuminance(rgb) <= LIGHT_MODE_MAX_LUMINANCE);
  for (let amount = 0; amount <= 1; amount += MIX_STEP) {
    const candidate = mix(base, target, amount);
    if (readable(candidate)) return toHex(candidate);
  }
  return toHex(mix(base, target, 1));
}
