# Themes

Each folder here is a theme: `theme.json` (colour, font, size, radius and motion tokens) and an optional `theme.css`. See [docs/themes.md](../docs/themes.md) to write one. `fonts/` holds the self-hosted fonts (SIL Open Font License, from Fontsource), each with its licence in `fonts/licenses/`.

## frontend-slides styles

The themes whose `theme.json` says `"collection": "frontend-slides"` are Slidekick versions of the slideshow styles in [frontend-slides](https://github.com/zarazhangrui/frontend-slides) by Zara Zhang: its style presets and its bold template pack. Their palettes, type pairings and signature decorations follow that project's design notes, translated into Slidekick's theme tokens and CSS. Some colours are adjusted where needed to meet Slidekick's contrast checks, and fonts that aren't openly licensed are replaced with the closest open fonts.

frontend-slides is released under the MIT License; its notice is in [LICENSE-frontend-slides.txt](LICENSE-frontend-slides.txt).
