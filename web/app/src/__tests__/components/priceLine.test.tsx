import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { PriceLine, PriceText, priceTone, type PriceDerived } from "../../components/PriceLine.tsx";
import { Tone } from "../../components/text.ts";

const price: PriceDerived = { unit: "story", size: "S", limit: 50, spent_usd: 12.5, tokens: 1000, held: false };

describe("PriceLine (HM-150)", () => {
  it("shows spent of the limit", () => {
    render(<PriceLine price={price} />);
    expect(screen.getByText(PriceText.Value(12.5, 50, false))).toBeTruthy();
    expect(screen.getByRole("meter", { name: PriceText.Label("S", "story") })).toBeTruthy();
  });

  it("turns amber at 75% and red at the limit", () => {
    expect(priceTone(37, 50)).toBe(Tone.Ok);
    expect(priceTone(37.5, 50)).toBe(Tone.Warn);
    expect(priceTone(50, 50)).toBe(Tone.Bad);
  });

  it("is absent without a link", () => {
    const { container } = render(<PriceLine />);
    expect(container.innerHTML).toBe("");
  });
});
