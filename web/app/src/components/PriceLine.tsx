import { Meter } from "@/components/pieces";
import { Tone } from "@/components/text";
import type { Envelope } from "../api.ts";

/** derived.price of the Task and Goal pages (fork_price_writeback.go, HM-150): what the ceiling counts against it. */
export const PRICE_DERIVED = "price";

export interface PriceDerived {
  unit: string;
  size: string;
  limit: number;
  spent_usd: number;
  tokens: number;
  held: boolean;
}

/** Part of the limit from which the bar turns amber. */
export const PRICE_WARN = 0.75;

export const PriceText = {
  Label: (size: string, unit: string) => `Price (size ${size}, per ${unit})`,
  Value: (spent: number, limit: number, held: boolean) =>
    `$${spent.toFixed(2)} of $${limit.toFixed(2)}${held ? " · held for you" : ""}`,
} as const;

export function priceOf(env: Envelope): PriceDerived | undefined {
  return env.derived[PRICE_DERIVED] as PriceDerived | undefined;
}

export function priceTone(spent: number, limit: number): string {
  if (spent >= limit) return Tone.Bad;
  return spent >= limit * PRICE_WARN ? Tone.Warn : Tone.Ok;
}

/** The "Price" line: spent of the limit, amber from 75%, red at the limit; nothing without a sized link. */
export function PriceLine({ price }: { price?: PriceDerived }) {
  if (!price) return null;
  return (
    <Meter
      label={PriceText.Label(price.size, price.unit)}
      value={Math.min(price.spent_usd, price.limit)}
      max={price.limit}
      text={PriceText.Value(price.spent_usd, price.limit, price.held)}
      tone={priceTone(price.spent_usd, price.limit)}
    />
  );
}
