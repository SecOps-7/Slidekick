import { describe, expect, it } from "vitest";
import type { Theme } from "../../runtime/types";
import { themeGroups } from "./theme-groups";

const t = (name: string, label: string, collection?: string) => ({ name, label, collection }) as Theme;

describe("theme menu groups", () => {
  it("lists Slidekick's themes first, then each collection, sorted by name", () => {
    const groups = themeGroups([t("swiss", "Swiss"), t("cobalt-grid", "Cobalt Grid", "frontend-slides"), t("aurora", "Aurora"), t("bold-signal", "Bold Signal", "frontend-slides")]);
    expect(groups.map(([g, list]) => [g, list.map((x) => x.name)])).toEqual([
      ["Slidekick", ["aurora", "swiss"]],
      ["frontend-slides styles", ["bold-signal", "cobalt-grid"]],
    ]);
  });
  it("names an unknown collection by its key", () => {
    expect(themeGroups([t("x", "X", "other")])[0][0]).toBe("other");
  });
});
