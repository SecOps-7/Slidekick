// The editor's theme menu: Slidekick's own themes, then each collection.
import type { Theme } from "../../runtime/types";

/** Collections a theme can come from, as the theme picker labels them. */
const COLLECTIONS: Record<string, string> = { "frontend-slides": "frontend-slides styles" };

/** The theme picker's groups: Slidekick's own themes first, then each collection, sorted by name. */
export function themeGroups(themes: Theme[]): [string, Theme[]][] {
  const groups = new Map<string, Theme[]>();
  for (const t of [...themes].sort((a, b) => a.label.localeCompare(b.label))) {
    const g = t.collection ? (COLLECTIONS[t.collection] ?? t.collection) : "Slidekick";
    groups.set(g, [...(groups.get(g) ?? []), t]);
  }
  return [...groups.entries()].sort(([a], [b]) => (a === "Slidekick" ? -1 : b === "Slidekick" ? 1 : a.localeCompare(b)));
}
