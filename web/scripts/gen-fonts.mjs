// Copies the theme fonts (SIL OFL, from Fontsource) into themes/fonts so the
// server and exports never depend on Google Fonts. Only Latin and Latin
// Extended subsets are kept. Writes themes/fonts/faces.json, which the Go
// server turns into @font-face rules for each theme.
//
//   npm run fonts      (run after changing FONTS below, then commit themes/fonts)
import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const web = join(dirname(fileURLToPath(import.meta.url)), "..");
const out = join(web, "..", "themes", "fonts");

// key -> package, css file (axis set), family name used in theme tokens.
// prefix: the package's file-name prefix when it differs from the key (an
// italic face kept under its own key, so only themes that ask for it ship it).
const FONTS = {
  "inter": { pkg: "@fontsource-variable/inter", css: "wght.css", family: "Inter" },
  "inter-tight": { pkg: "@fontsource-variable/inter-tight", css: "wght.css", family: "Inter Tight" },
  "space-grotesk": { pkg: "@fontsource-variable/space-grotesk", css: "wght.css", family: "Space Grotesk" },
  "jetbrains-mono": { pkg: "@fontsource-variable/jetbrains-mono", css: "wght.css", family: "JetBrains Mono" },
  "fraunces": { pkg: "@fontsource-variable/fraunces", css: "opsz.css", family: "Fraunces" },
  "source-sans-3": { pkg: "@fontsource-variable/source-sans-3", css: "wght.css", family: "Source Sans 3" },
  "archivo": { pkg: "@fontsource-variable/archivo", css: "wdth.css", family: "Archivo" },
  "nunito-sans": { pkg: "@fontsource-variable/nunito-sans", css: "wght.css", family: "Nunito Sans" },
  "ibm-plex-mono": { pkg: "@fontsource/ibm-plex-mono", css: "400.css", family: "IBM Plex Mono" },
  "dm-serif-display": { pkg: "@fontsource/dm-serif-display", css: "400.css", family: "DM Serif Display" },
  "playfair-display": { pkg: "@fontsource-variable/playfair-display", css: "wght.css", family: "Playfair Display" },
  "playfair-display-italic": { pkg: "@fontsource-variable/playfair-display", css: "wght-italic.css", family: "Playfair Display", prefix: "playfair-display" },
  "fredoka": { pkg: "@fontsource-variable/fredoka", css: "wght.css", family: "Fredoka" },
  "oswald": { pkg: "@fontsource-variable/oswald", css: "wght.css", family: "Oswald" },
  "caveat": { pkg: "@fontsource-variable/caveat", css: "wght.css", family: "Caveat" },
  "atkinson-hyperlegible-next": { pkg: "@fontsource-variable/atkinson-hyperlegible-next", css: "wght.css", family: "Atkinson Hyperlegible Next" },
  "unbounded": { pkg: "@fontsource-variable/unbounded", css: "wght.css", family: "Unbounded" },
  // The frontend-slides styles (see themes/README.md).
  "manrope": { pkg: "@fontsource-variable/manrope", css: "wght.css", family: "Manrope" },
  "syne": { pkg: "@fontsource-variable/syne", css: "wght.css", family: "Syne" },
  "cormorant": { pkg: "@fontsource-variable/cormorant", css: "wght.css", family: "Cormorant" },
  "cormorant-italic": { pkg: "@fontsource-variable/cormorant", css: "wght-italic.css", family: "Cormorant", prefix: "cormorant" },
  "ibm-plex-sans": { pkg: "@fontsource-variable/ibm-plex-sans", css: "wght.css", family: "IBM Plex Sans" },
  "bodoni-moda": { pkg: "@fontsource-variable/bodoni-moda", css: "wght.css", family: "Bodoni Moda" },
  "bodoni-moda-italic": { pkg: "@fontsource-variable/bodoni-moda", css: "wght-italic.css", family: "Bodoni Moda", prefix: "bodoni-moda" },
  "dm-sans": { pkg: "@fontsource-variable/dm-sans", css: "wght.css", family: "DM Sans" },
  "plus-jakarta-sans": { pkg: "@fontsource-variable/plus-jakarta-sans", css: "wght.css", family: "Plus Jakarta Sans" },
  "outfit": { pkg: "@fontsource-variable/outfit", css: "wght.css", family: "Outfit" },
  "work-sans": { pkg: "@fontsource-variable/work-sans", css: "wght.css", family: "Work Sans" },
  "nunito": { pkg: "@fontsource-variable/nunito", css: "wght.css", family: "Nunito" },
  "cormorant-garamond": { pkg: "@fontsource-variable/cormorant-garamond", css: "wght.css", family: "Cormorant Garamond" },
  "cormorant-garamond-italic": { pkg: "@fontsource-variable/cormorant-garamond", css: "wght-italic.css", family: "Cormorant Garamond", prefix: "cormorant-garamond" },
  "source-serif-4": { pkg: "@fontsource-variable/source-serif-4", css: "wght.css", family: "Source Serif 4" },
  "source-serif-4-italic": { pkg: "@fontsource-variable/source-serif-4", css: "wght-italic.css", family: "Source Serif 4", prefix: "source-serif-4" },
  "tektur": { pkg: "@fontsource-variable/tektur", css: "wght.css", family: "Tektur" },
  "libre-baskerville": { pkg: "@fontsource-variable/libre-baskerville", css: "wght.css", family: "Libre Baskerville" },
  "libre-baskerville-italic": { pkg: "@fontsource-variable/libre-baskerville", css: "wght-italic.css", family: "Libre Baskerville", prefix: "libre-baskerville" },
  "newsreader": { pkg: "@fontsource-variable/newsreader", css: "wght.css", family: "Newsreader" },
  "newsreader-italic": { pkg: "@fontsource-variable/newsreader", css: "wght-italic.css", family: "Newsreader", prefix: "newsreader" },
  "hanken-grotesk": { pkg: "@fontsource-variable/hanken-grotesk", css: "wght.css", family: "Hanken Grotesk" },
  "quicksand": { pkg: "@fontsource-variable/quicksand", css: "wght.css", family: "Quicksand" },
  "bricolage-grotesque": { pkg: "@fontsource-variable/bricolage-grotesque", css: "wght.css", family: "Bricolage Grotesque" },
  "jost": { pkg: "@fontsource-variable/jost", css: "wght.css", family: "Jost" },
  "lora": { pkg: "@fontsource-variable/lora", css: "wght.css", family: "Lora" },
  "lora-italic": { pkg: "@fontsource-variable/lora", css: "wght-italic.css", family: "Lora", prefix: "lora" },
  "archivo-narrow": { pkg: "@fontsource-variable/archivo-narrow", css: "wght.css", family: "Archivo Narrow" },
  "big-shoulders-display": { pkg: "@fontsource-variable/big-shoulders-display", css: "wght.css", family: "Big Shoulders Display" },
  "albert-sans": { pkg: "@fontsource-variable/albert-sans", css: "wght.css", family: "Albert Sans" },
  "archivo-black": { pkg: "@fontsource/archivo-black", css: "400.css", family: "Archivo Black" },
  "space-mono": { pkg: "@fontsource/space-mono", css: "400.css", family: "Space Mono" },
  "space-mono-700": { pkg: "@fontsource/space-mono", css: "700.css", family: "Space Mono", prefix: "space-mono" },
  "chakra-petch": { pkg: "@fontsource/chakra-petch", css: "400.css", family: "Chakra Petch" },
  "chakra-petch-700": { pkg: "@fontsource/chakra-petch", css: "700.css", family: "Chakra Petch", prefix: "chakra-petch" },
  "instrument-serif": { pkg: "@fontsource/instrument-serif", css: "400.css", family: "Instrument Serif" },
  "instrument-serif-400-italic": { pkg: "@fontsource/instrument-serif", css: "400-italic.css", family: "Instrument Serif", prefix: "instrument-serif" },
  "shrikhand": { pkg: "@fontsource/shrikhand", css: "400.css", family: "Shrikhand" },
  "barlow": { pkg: "@fontsource/barlow", css: "400.css", family: "Barlow" },
  "barlow-600": { pkg: "@fontsource/barlow", css: "600.css", family: "Barlow", prefix: "barlow" },
  "barlow-800": { pkg: "@fontsource/barlow", css: "800.css", family: "Barlow", prefix: "barlow" },
  "dm-mono": { pkg: "@fontsource/dm-mono", css: "400.css", family: "DM Mono" },
  "dm-mono-500": { pkg: "@fontsource/dm-mono", css: "500.css", family: "DM Mono", prefix: "dm-mono" },
  "bebas-neue": { pkg: "@fontsource/bebas-neue", css: "400.css", family: "Bebas Neue" },
  "alfa-slab-one": { pkg: "@fontsource/alfa-slab-one", css: "400.css", family: "Alfa Slab One" },
  "caveat-brush": { pkg: "@fontsource/caveat-brush", css: "400.css", family: "Caveat Brush" },
  "zilla-slab": { pkg: "@fontsource/zilla-slab", css: "400.css", family: "Zilla Slab" },
  "zilla-slab-700": { pkg: "@fontsource/zilla-slab", css: "700.css", family: "Zilla Slab", prefix: "zilla-slab" },
  "stardos-stencil": { pkg: "@fontsource/stardos-stencil", css: "400.css", family: "Stardos Stencil" },
  "stardos-stencil-700": { pkg: "@fontsource/stardos-stencil", css: "700.css", family: "Stardos Stencil", prefix: "stardos-stencil" },
  "barlow-condensed": { pkg: "@fontsource/barlow-condensed", css: "500.css", family: "Barlow Condensed" },
  "barlow-condensed-800": { pkg: "@fontsource/barlow-condensed", css: "800.css", family: "Barlow Condensed", prefix: "barlow-condensed" },
  "bowlby-one": { pkg: "@fontsource/bowlby-one", css: "400.css", family: "Bowlby One" },
  "courier-prime": { pkg: "@fontsource/courier-prime", css: "400.css", family: "Courier Prime" },
  "courier-prime-700": { pkg: "@fontsource/courier-prime", css: "700.css", family: "Courier Prime", prefix: "courier-prime" },
  "vt323": { pkg: "@fontsource/vt323", css: "400.css", family: "VT323" },
  "press-start-2p": { pkg: "@fontsource/press-start-2p", css: "400.css", family: "Press Start 2P" },
};
const SUBSETS = ["latin", "latin-ext"];

rmSync(out, { recursive: true, force: true });
mkdirSync(join(out, "licenses"), { recursive: true });

const faces = {};
for (const [key, f] of Object.entries(FONTS)) {
  const dir = join(web, "node_modules", f.pkg);
  const css = readFileSync(join(dir, f.css), "utf8");
  faces[key] = [];
  for (const block of css.match(/\/\*[^*]*\*\/\s*@font-face\s*{[^}]*}/g) ?? []) {
    const file = /url\(\.\/files\/([^)]+\.woff2)\)/.exec(block)?.[1];
    const prefix = f.prefix ?? key;
    if (!file || !file.startsWith(`${prefix}-`)) continue;
    // "<prefix>-<subset>-<axis|weight>-<style>.woff2" -> subset
    const subset = file.slice(prefix.length + 1).replace(/\.woff2$/, "").split("-").slice(0, -2).join("-");
    if (!SUBSETS.includes(subset)) continue;
    const prop = (name) => new RegExp(`${name}:\\s*([^;]+);`).exec(block)?.[1].trim() ?? "";
    copyFileSync(join(dir, "files", file), join(out, file));
    faces[key].push({
      family: f.family,
      file,
      style: prop("font-style") || "normal",
      weight: prop("font-weight") || "400",
      stretch: prop("font-stretch"),
      unicodeRange: prop("unicode-range"),
    });
  }
  if (!faces[key].length) {
    console.error(`gen-fonts: no faces found for ${key}`);
    process.exit(1);
  }
  copyFileSync(join(dir, "LICENSE"), join(out, "licenses", `${key}.txt`));
}
writeFileSync(join(out, "faces.json"), JSON.stringify(faces, null, 2) + "\n");
writeFileSync(
  join(out, "README.md"),
  "Theme fonts, self-hosted. All are licensed under the SIL Open Font License 1.1 (see licenses/).\nGenerated by web/scripts/gen-fonts.mjs from the Fontsource packages; do not edit by hand.\n",
);
console.log(`gen-fonts: ${Object.values(faces).flat().length} faces for ${Object.keys(faces).length} families`);
