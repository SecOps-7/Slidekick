# Writing a theme

A theme is a folder in `themes/` with two files. Slides only ever reference theme tokens, so a new theme restyles every deck without touching content.

```
themes/
  harbor/
    theme.json   tokens: colours, fonts, sizes, radius, motion
    theme.css    optional flourishes scoped to .sk-theme-harbor
```

## theme.json

```json
{
  "name": "harbor",
  "label": "Harbor",
  "description": "One sentence agents read when picking a theme.",
  "dark": true,
  "tokens": {
    "color": { "bg": "#0f1b24", "surface": "#18293a", "text": "#f1f5f9", "muted": "#94a3b8", "accent": "#38bdf8", "accent2": "#fbbf24" },
    "font": { "heading": "\"Space Grotesk\", sans-serif", "body": "\"Inter\", sans-serif", "mono": "\"JetBrains Mono\", monospace" },
    "fonts": ["space-grotesk", "inter", "jetbrains-mono"],
    "size": { "xs": 22, "sm": 28, "md": 36, "lg": 52, "xl": 76, "xxl": 120 },
    "radius": 12,
    "motion": { "fast": 220, "base": 460, "slow": 800, "easing": "cubic-bezier(0.22, 1, 0.36, 1)" }
  }
}
```

- All six colour tokens are required. Keep `text` and `muted` at 4.5:1 contrast or better against `bg` and `surface`; lint checks overrides against them.
- `size` values are pixels on the 1920×1080 stage.
- `motion` sets the speed and feel of every build and transition. Calm themes use longer durations and ease-in-out; punchy themes use shorter durations and an overshooting curve.
- `motion.bounce` (optional, 0 to 1) turns build entrances into physical springs ([Motion](https://motion.dev)): Ember uses 0.35, Meadow 0.15. Leave it out for a plain easing curve. Transitions keep `easing`.
- `fonts` lists self-hosted families by key. The available keys are in `themes/fonts/faces.json`. Add `playfair-display-italic` alongside `playfair-display` for real italics. To add a family, add it to `web/scripts/gen-fonts.mjs` (any Fontsource package under the SIL Open Font License), run `npm --prefix web run fonts`, and commit `themes/fonts`.

## theme.css

Scope every rule to `.sk-theme-<name>`. Useful hooks:

| Selector | What |
| --- | --- |
| `.sk-slide`, `.sk-slide::before`, `::after` | Slide background and ambient decoration (respect `prefers-reduced-motion`) |
| `.sk-layout-<layout>` | Per-layout tweaks, e.g. left-align the `title` layout |
| `.sk-el-heading h1/h2/h3`, `.sk-el-text`, `.sk-el-quote blockquote`, `.sk-stat-value` | Typography |
| `.sk-card` | The three cards of `grid-3` |
| `.sk-el-code pre` | Code blocks (colours come from tokens) |

Look at `themes/swiss` (hard grid, no decoration) and `themes/aurora` (animated glow) for two ends of the range.

## Bundled themes

Pick one with `set_theme` (or `theme` in `create_deck`). Every theme passes the same contrast checks (see [Check it](#check-it)).

| Theme | Mode | Fonts | Character |
| --- | --- | --- | --- |
| `aurora` (Aurora) | dark | Space Grotesk / Inter | Dark, cinematic. Deep navy with a slowly drifting teal-violet glow. Good for keynotes and product launches. |
| `paper` (Paper) | light | Fraunces / Source Sans 3 | Light, editorial. Warm off-white, serif headlines, a single vermilion accent. Good for strategy, research and reports. |
| `swiss` (Swiss) | light | Inter Tight | International style. Pure white, black type, one signal red, hard edges and left-aligned grids. Precise, fast motion. Good for product, design and engineering reviews. |
| `ember` (Ember) | dark | Archivo / Inter | Warm and bold. Charcoal with glowing orange and amber, chunky display type and springy motion. Good for launches, pitches and town halls. |
| `meadow` (Meadow) | light | DM Serif Display / Nunito Sans | Soft and friendly. Pale sage, deep green and terracotta, a warm serif with rounded cards and calm, slow motion. Good for education, health and community updates. |
| `boardroom` (Boardroom) | light | Inter Tight / Source Sans 3 | Light and corporate. Cool white, deep navy type, a confident blue and a touch of gold, with a navy header rule. Good for board updates, quarterly reviews and client proposals. |
| `noir` (Noir) | dark | Playfair Display / Inter | Midnight luxury. Near-black with ivory type, a gold hairline frame and high-contrast Playfair serif headlines. Slow, cinematic motion. Good for brand stories, premium launches and award decks. |
| `synthwave` (Synthwave) | dark | Unbounded / Space Grotesk | Neon retro. Deep violet night, hot magenta and cyan glow, a wide display face and a glowing grid horizon. Punchy, springy motion. Good for gaming, music, hackathons and bold product reveals. |
| `blueprint` (Blueprint) | dark | Oswald / Source Sans 3 | Technical drawing. Blueprint blue with a fine white grid, condensed uppercase headings, dashed outlines and pencil-yellow highlights. Precise motion. Good for architecture, engineering and system design. |
| `terminal` (Terminal) | dark | JetBrains Mono | Hacker console. Black screen, phosphor-green monospace everywhere, scanlines, prompt markers and a blinking cursor. Quick, clipped motion. Good for developer talks, security briefings and CLI demos. |
| `chalkboard` (Chalkboard) | dark | Caveat / Nunito Sans | Classroom slate. Green-black board, chalk-white text, handwritten Caveat headings, chalk-dust smudges and dashed chalk boxes. Calm motion. Good for teaching, workshops and explainers. |
| `sorbet` (Sorbet) | light | Fredoka / Nunito Sans | Pastel and playful. Cream with raspberry, teal and lavender, rounded Fredoka headings, floating confetti and bubbly cards. Bouncy motion. Good for kick-offs, celebrations, kids and community events. |
| `sunset` (Sunset) | dark | DM Serif Display / Inter | Warm dusk gradient. Plum sky melting into a coral and gold horizon glow, elegant DM Serif headlines and soft, unhurried motion. Good for vision talks, retrospectives and storytelling. |
| `ocean` (Ocean) | light | Space Grotesk / Nunito Sans | Fresh and coastal. Pale sea-glass background, deep-sea navy type, teal and coral accents and slow rolling waves along the bottom edge. Good for sustainability, travel, health and calm explainers. |
| `forest` (Forest) | dark | Fraunces / Source Sans 3 | Deep woodland. Pine-dark green, moss and amber accents, a soft Fraunces serif and layered tree silhouettes in the mist. Slow, grounded motion. Good for nature, sustainability and reflective keynotes. |
| `magazine` (Magazine) | light | Playfair Display / Source Sans 3 | Editorial magazine. Crisp white page, black Playfair display headlines, italic pull quotes, double masthead rules and a crimson accent. Good for thought leadership, research and long-form storytelling. |
| `brutalist` (Brutalist) | light | Oswald / JetBrains Mono | Raw and loud. Concrete off-white, heavy black borders, hard offset shadows, condensed uppercase Oswald headlines, monospace body and electric blue. Abrupt motion. Good for manifestos, design critiques and provocative pitches. |
| `contrast` (High Contrast) | dark | Atkinson Hyperlegible Next | Accessibility first. Pure black with white text, yellow and cyan accents at AAA contrast, Atkinson Hyperlegible type at larger sizes, clear outlines and no ambient motion. Good for accessible presentations, large rooms and low-vision audiences. |

## frontend-slides styles

46 more themes are Slidekick versions of the slideshow styles in [frontend-slides](https://github.com/zarazhangrui/frontend-slides) by Zara Zhang (MIT License, see [themes/README.md](../themes/README.md)): its 12 style presets and its bold template pack. Each keeps the source's palette, type pairing and signature decorations, translated into tokens and CSS. Where a source colour failed the contrast checks it was adjusted as little as needed, and fonts that aren't openly licensed (Clash Display, Satoshi, and the Windows system fonts) were replaced with the closest open fonts. Their `theme.json` says `"collection": "frontend-slides"`, `list_themes` reports it, and the editor's theme menu lists them in their own group.

| Theme | Mode | Fonts | Character |
| --- | --- | --- | --- |
| `8-bit-orbit` (8-Bit Orbit) | dark | Tektur / Chakra Petch | Pixel-art neon arcade. Deep navy void with a cyan grid, CRT scan lines and vignette, a twinkling pixel starfield, chunky Tektur headlines with stacked yellow and navy pixel shadows, Chakra Petch body, Space Mono labels and cyan corner brackets on square tiles. Good for gaming, web3, indie dev tools, hackathon demos and nostalgic tech talks. |
| `biennale-yellow` (Biennale Yellow) | light | Instrument Serif / Archivo | Art-biennale poster. Warm parchment with soft solar-yellow sun blooms and a faint ember glow, deep indigo ink for every line, tall Instrument Serif display type, wide-tracked Archivo labels, 1px hairline rules, numbered strand lists and a flooded yellow poster panel for quotes. No shadows, no rounded corners. Good for exhibitions, cultural institutions, design conferences, curatorial pitches and literary publications. |
| `block-frame` (BlockFrame) | light | Inter | Neobrutalist pop. Off-white and candy pastel grounds (pink, ice blue, spring green, yellow, cream), 4px black borders with hard 8px offset shadows, heavy uppercase Inter headlines, Space Grotesk labels, tilted tiles, a pink star burst and a striped sticker block. Snappy, springy motion. Good for indie SaaS launches, agency credentials, creative reviews and brand redesigns. |
| `blue-professional` (Blue Professional) | light | Space Grotesk / Inter | Consulting grade. Warm cream canvas, near-black Space Grotesk headlines over muted gray Inter body, one electric cobalt for every eyebrow rule, number and chart, softly tinted rounded cards with translucent cobalt borders, and quiet cover dots, a diagonal tint panel and concentric circles on open slides. Measured motion. Good for B2B pitches, consulting deliverables, investor reports and quarterly reviews. |
| `bold-poster` (Bold Poster) | light | Shrikhand / Libre Baskerville | Editorial poster. White sheet, brown-black ink and one fire-engine red, massive tilted Shrikhand display over a literary Libre Baskerville body, ink-ruled tables, red em-dash bullets and a red poster trim along the bottom. Good for brand manifestos, founder vision decks, cultural pitches and any few words that should land like a magazine cover. |
| `bold-signal` (Bold Signal) | dark | Archivo Black / Space Grotesk | Confident and high impact. A charcoal gradient, a signal-orange card as the focal point, heavy Archivo Black headlines with big section numerals and Space Grotesk body. Punchy motion. Good for pitches, launches and keynote openers. |
| `broadside` (Broadside) | dark | Barlow | Protest-poster editorial. Near-black canvas with warm cream type and a single fire orange that floods the cover, massive tight-tracked Barlow display, mono kickers, slash bullets and nothing but hairline rules. Good for manifestos, cultural pitches, design talks and founder vision statements that want one loud colour. |
| `capsule` (Capsule) | light | Bodoni Moda / Space Grotesk | Modular and pop. Warm bone canvas, glamorous Bodoni Moda headlines over Space Grotesk, every card a pill with a 2px ink outline and a soft offset shadow, candy coral, lime, sky and violet accents and tilted floating capsules in the corners. Good for lifestyle brands, creator portfolios, product launches and playful demos. |
| `cartesian` (Cartesian) | light | Playfair Display / Inter | Quiet museum catalogue. Warm sandstone paper, regular-weight Playfair Display headlines over Inter, warm taupe labels, single hairline rules and faint compass-drawn rings and guide lines behind the content. Calm, unhurried motion. Good for investment theses, white papers, advisory and research work and any deck where restraint is the message. |
| `cobalt-grid` (Cobalt Grid) | light | Newsreader / Hanken Grotesk | Two-colour trend report. Warm cream paper on a permanent cobalt graph-paper grid, electric cobalt Newsreader serifs over Hanken Grotesk and DM Mono, slim hairline frames, a stair-stepped pixel-glitch scanline column and a QR-style mosaic patch. Good for design and research bulletins, studio annuals, architecture and art decks and curated trend reports. |
| `coral` (Coral) | light | Bebas Neue / Inter | Warm magazine poster. Cream paper, near-black ink and coral meeting at hard edges as solid colour panels with a faint diagonal hatch, oversized tracked Bebas Neue caps over Inter, coral-topped cards and a light Inter pull quote on an ink panel. Good for fashion, beauty, fitness, food and lifestyle brands, agency credentials and warm, confident manifestos. |
| `creative-mode` (Creative Mode) | light | Archivo Black / Space Grotesk | Neo-brutalist studio deck. Warm cream paper, 4px ink borders and hard offset shadows, uppercase Archivo Black headlines over Space Grotesk with JetBrains Mono labels, and flat colour blocks in forest green, hot pink, burnt orange and sunshine yellow. Good for creative agency pitches, design studio credentials, brand and art-direction reviews and talks that lead with taste. |
| `creative-voltage` (Creative Voltage) | dark | Syne / Space Mono | Energetic retro-modern. Midnight navy split with an electric blue halftone panel, neon chartreuse badges and callouts, wide Syne headlines and Space Mono body with a hand-written flourish. Springy motion. Good for creative pitches, studio showcases, hackathons and launches. |
| `daisy-days` (Daisy Days) | light | Fredoka / Quicksand | Cheerful storybook pastel. Cream paper with a turquoise cover, chunky rounded Fredoka headlines over friendly Quicksand, white sticker cards with charcoal outlines and hard offset shadows, outlined pastel bullet dots, and daisies and a rainbow peeking in from the corners. Bouncy motion. Good for education, kids and family, wellness programmes, community workshops and warm, playful kick-offs. |
| `dark-botanical` (Dark Botanical) | dark | Cormorant / IBM Plex Sans | Elegant and premium. Near-black with warm ivory type, soft blurred circles of blush, terracotta and gold, thin vertical gold lines and italic Cormorant headlines over light IBM Plex Sans. Slow, graceful motion. Good for brand stories, art and design talks and premium product launches. |
| `editorial-forest` (Editorial Forest) | light | Source Serif 4 | Quiet literary quarterly. Oat-cream paper with deep forest green and dusty rose, Source Serif 4 headlines at a calm medium weight, tracked JetBrains Mono captions, 2px hairline rules, a rose monogram ring on green covers and colour-block tiles with no shadows. Unhurried motion. Good for quarterly reviews, internal readouts, studio updates, research recaps and team retrospectives. |
| `editorial-tri-tone` (Editorial Tri-Tone) | light | Bricolage Grotesque | Independent arts magazine in three inks. Golden butter paper, blush pink and deep burgundy, heavy Bricolage Grotesque headlines broken by Instrument Serif italic asides, tracked mono section marks, soft rounded value cards and a dot-row folio. Good for editorial pitches, fashion and lifestyle brands, art direction reviews and any deck that wants tri-tone discipline instead of neutrals. |
| `electric-studio` (Electric Studio) | light | Manrope | Bold, clean and professional. Crisp white split against electric blue, heavy Manrope headlines, a black accent bar on the panel edge and small corner marks, with quotes set as the hero. Good for agency pitches, product strategy and client presentations. |
| `emerald-editorial` (Emerald Editorial) | light | Bodoni Moda / Manrope | Magazine-cover playbill. Saturated emerald with deep navy ink and oat paper, heavy Bodoni Moda display at weight 900, tracked uppercase Manrope labels, double-rule ornaments bracketing the cover line, 4px ink rules, navy and paper tiles and not a single rounded corner. Confident, crisp motion. Good for leadership readouts, strategy briefings, planning reviews and product launches that want to feel considered rather than corporate. |
| `grove` (Grove) | dark | Playfair Display / Jost | Quiet monograph. Deep forest green with warm cream type and a single terracotta coral, Playfair Display never set bold with italic coral emphasis, light Jost body, thin mono labels, hairline chrome bars, short coral rules, em-dash bullets and parchment quote pages. Slow, patient motion. Good for sustainability and wellness brands, nature and food, literary and arts decks, and advisory reports that want patience over urgency. |
| `long-table` (Long Table) | light | Bricolage Grotesque / Newsreader | Supper-club program in one ink. Buttery cream paper with a faint printed dot texture, everything in warm rust terracotta, bold uppercase Bricolage Grotesque headlines, Newsreader italic body, jumbo italic numerals and outlined cards, pills and rules with no fills. Quick, soft motion. Good for hospitality and food brands, dinner series and events, membership pitches, community programs and lifestyle decks that want one warm accent. |
| `mat` (Mat) | dark | Bricolage Grotesque / DM Sans | Mid-century workbench. Dark sage green warmed by a low wood-brown glow from the bottom right, bone cream type, one burnt-orange accent, heavy mixed-case Bricolage Grotesque, DM Sans body, DM Mono labels, hairline chrome bands, orange em-dash bullets and cream paper cards inset on the green. Calm motion. Good for design studios, architecture and interiors, craft and furniture brands, and advisory decks that want an analog feel. |
| `monochrome` (Monochrome) | light | Jost | Ivory ledger in black ink. Cream paper with no colour at all, ultra-light Jost headlines, Lora italic for quotes and emphasis, tracked JetBrains Mono labels, 1px black chrome rules, short 36px rule accents, graphite em-dash bullets and softly rounded insight cards. Measured motion. Good for research synthesis, white papers, long-form reports, policy briefs and any deck that wants its words to be the only thing on the page. |
| `neo-grid-bold` (Neo-Grid Bold) | light | Space Grotesk | Editorial neo-brutalist poster. Ecru paper panels inset on a putty frame, near-black ink and one electric lemon yellow for signal blocks and highlighter swatches, heavy uppercase Space Grotesk, tracked JetBrains Mono labels, a 2x2 block corner mark and strictly square corners. Snappy motion. Good for design-led pitches, brand work, founder talks, keynotes and stat-heavy comparisons. |
| `neon-cyber` (Neon Cyber) | dark | Bricolage Grotesque / Manrope | Futuristic and techy. Deep navy with electric cyan and hot magenta, glowing neon headlines, a fading cyan grid and drifting light particles, in a bold Bricolage Grotesque over clean Manrope. Confident, smooth motion. Good for tech launches, AI and security talks, hackathons and product demos. |
| `notebook-tabs` (Notebook Tabs) | light | Bodoni Moda / DM Sans | Editorial and tactile. A cream paper page on a dark desk, binder holes down the left, colourful divider tabs on the right edge, classic Bodoni Moda headlines and clean DM Sans body. Good for reports, research readouts, lesson plans and organised walkthroughs. |
| `paper-and-ink` (Paper & Ink) | light | Cormorant Garamond / Source Serif 4 | Literary and thoughtful. Warm cream paper, charcoal ink and a single crimson, elegant Cormorant Garamond headlines over Source Serif body, crimson drop caps, ruled pull quotes and fine double rules with a diamond ornament. Unhurried motion. Good for essays, research, storytelling, book talks and reflective keynotes. |
| `pastel-geometry` (Pastel Geometry) | light | Plus Jakarta Sans | Friendly and organised. A soft white rounded card on powder blue, a column of pink, mint, sage and violet pills on the right edge, a corner action button and Plus Jakarta Sans throughout. Gentle, springy motion. Good for product overviews, onboarding, team updates and approachable explainers. |
| `peoples-platform` (People's Platform (Block & Bold)) | light | Alfa Slab One / Archivo Narrow | Activist poster. Warm paper with screen-print grain, uppercase Alfa Slab headlines, cobalt blue and amber with stacked red letterpress shadows, heavy ink borders and a handwritten Caveat Brush aside. Good for manifestos, civic and community decks, campaign pitches and mission statements. |
| `pin-and-paper` (Pin & Paper) | light | Space Grotesk | Field notebook. Yellow legal-pad paper with grain, deep cobalt ink, Space Grotesk headlines with handwritten Caveat notes, cream cards with hard ink shadows held down by safety pins. Good for research findings, founder reflections, brand stories and workshop debriefs. |
| `pink-script` (Pink Script (After Hours)) | dark | DM Serif Display / Inter | Late-night couture editorial. Warm black lit from one corner, a soft film grain and hairline inner frame, oversized DM Serif Display titles in hot fuchsia with a neon halo, light Inter prose and mono catalogue labels. Good for fashion and creator brands, nightlife launches, luxury reveals and editorial features. |
| `playful` (Playful) | light | Syne / Space Grotesk | Studio sketchbook. Sun-warm peach canvas with charcoal ink as the only colour, tight Syne display type over Space Grotesk, hand-drawn double outlines on slightly tilted cards, doodled squiggles and a soft ghost blob. Springy motion. Good for indie launches, creator portfolios, small-business pitches and community decks. |
| `raw-grid` (Raw Grid) | light | Archivo | Neo-brutalist grid. White canvas where 3px black borders are the layout, heavy uppercase grotesk headlines, blush pink and sage green region fills, black label tags, hard offset shadows and faint oversized numerals. Good for founder pitches, demo days, stat slides, comparisons and process flows. |
| `retro-windows` (Retro Windows) | light | IBM Plex Sans | Windows 95 nostalgia. Every slide is a beveled grey window on a grey desktop, with a navy title bar and its three buttons, faint CRT scanlines, navy headlines, Press Start 2P pixel titles and figures, and cards as little sub-windows. Good for retro gaming, Y2K brands, tech-history talks and tongue-in-cheek decks. |
| `retro-zine` (Retro Zine) | light | Bebas Neue / Space Grotesk | Riso-printed zine. Warm khaki paper with print grain, forest-green Bebas Neue headlines, Space Grotesk body and Caveat handwritten bylines, cream cards on offset green slabs, masking tape, drop caps and black marker highlights. Good for indie publications, music and arts brands, small-batch launches and community decks. |
| `sakura-chroma` (Sakura Chroma) | light | Big Shoulders Display / Albert Sans | Vintage Japanese cassette package. Warm cream paper with halftone grain and brown ink, condensed Big Shoulders headlines, diagonal rainbow ribbon bands, petal clusters of primary-colour circles, colour-tabbed catalogue cards and spec-box bullets. Good for hardware and music brands, release schedules, studio retrospectives and kawaii-tech launches. |
| `scatterbrain` (Scatterbrain) | light | Shrikhand / Zilla Slab | Workshop wall. Cream desk paper with a faint grid, pastel sticky notes pinned with thumbtacks and masking tape, chunky Shrikhand headlines, Zilla Slab body, Caveat handwriting and pencil doodles in the corners. Bouncy motion. Good for brainstorms, workshops, design-thinking sessions and creative pitches that should read as thinking in progress. |
| `signal` (Signal) | dark | Source Serif 4 / DM Sans | Literary intelligence briefing. Deep editorial navy with a near-invisible 80px grid, warm bone type, Source Serif headlines whose emphasis turns italic antique gold, DM Sans body, IBM Plex Mono labels and hairline rules, with two-column slides switching to cream paper. Good for investor and board decks, consulting deliverables, policy briefs and anything that should feel quietly authoritative. |
| `soft-editorial` (Soft Editorial) | light | Cormorant Garamond / Work Sans | Warm literary quarterly. Cream paper, Cormorant Garamond headlines with gentle italic emphasis, Work Sans body, generously rounded cards in dusty pink, lemon and sage, a row of pastel swatches on the cover and drop caps on opening paragraphs. Calm motion. Good for brand stories, founder essays, gallery and lifestyle decks, and research that wants Sunday-supplement warmth. |
| `split-pastel` (Split Pastel) | light | Outfit | Playful and modern. A peach and lavender split background with a fine grid over the right panel, mint, butter and pink badge pills, rounded outlined buttons and chunky Outfit type. Bouncy motion. Good for creative briefs, workshops, community events and friendly product updates. |
| `stencil-tablet` (Stencil & Tablet) | light | Stardos Stencil / Inter | Poster-loud field manual. Bone paper, huge uppercase Stardos Stencil headlines and numerals, heavy Barlow Condensed labels, Inter body, rounded tablet cards in retro-print orange, teal and mustard, a black divider slide for big numbers and a magenta quote panel. Blocky motion. Good for museum and heritage decks, architecture and craft brands, manifestos and research that should feel archival and graphic. |
| `studio` (Studio) | dark | Barlow | Design-studio manifesto. Warm near-black with acid yellow type, massive uppercase heavy Barlow headlines treated as graphic mass, IBM Plex Mono labels, hairline rules and em dash bullets, with big-number slides flipping to a full acid-yellow field. Sharp, quick motion. Good for studio credentials, agency pitches, brand showcases and any deck that should be a brand statement. |
| `swiss-modern` (Swiss Modern) | light | Archivo / Nunito | Bauhaus-inspired and precise. Pure white with a visible column grid, pure black Archivo ExtraBold headlines over Nunito, a signal red-orange, asymmetric flush-left layouts and bold geometric circles, squares and triangles. Crisp motion. Good for design reviews, architecture, product strategy and portfolio talks. |
| `terminal-green` (Terminal Green) | dark | JetBrains Mono | Developer editor. GitHub-dark charcoal, crisp white JetBrains Mono, terminal-green accents, a window title bar, a line-number gutter, faint scan lines, diff-style bullets, comment-style quotes and a blinking cursor. Quick motion. Good for engineering updates, dev tool launches, code walkthroughs and technical talks. |
| `vellum` (Vellum) | dark | Cormorant Garamond / DM Sans | Essay pinned to a gallery wall. A single deep periwinkle field, warm chartreuse-yellow italic Cormorant Garamond headlines centred on it, emphasis turning upright, DM Sans body, Courier Prime numbering and a small dusty teal pin mark in the bottom left corner. Near-still motion. Good for research synthesis, white papers, policy briefs, longform essays and calm, considered talks. |
| `vintage-editorial` (Vintage Editorial) | light | Fraunces / Work Sans | Witty and confident. Warm cream paper, heavy Fraunces display serif over Work Sans, a circle, line and dot ornament, a soft sand disc in the corner and bold black-bordered boxes with offset shadows. Good for opinion pieces, brand narratives, newsletters and personality-led talks. |

## Builds and transitions

Builds reveal an element on a step (`build.preset`); transitions bring a slide in (`transition.type`). Both take their speed and curve from the theme's `motion` tokens, and both respect `prefers-reduced-motion`: builds appear instantly and transitions become an instant crossfade. Going back through a deck plays a slide's transition mirrored (a push from the right becomes a push from the left).

### Build presets

| Preset | Effect |
| --- | --- |
| `fade` | Fades in. |
| `fade-up` | Fades in while rising slightly. The default. |
| `scale-in` | Grows in from slightly smaller. |
| `wipe` | Revealed by a left-to-right wipe. |
| `typewriter` | Text types in character by character (headings, text and quotes). |
| `draw` | Line art draws itself stroke by stroke (icons, diagrams and other SVG); anything else wipes in. |
| `fade-down` | Fades in while dropping slightly from above. |
| `fade-left` | Fades in while gliding left (enters from the right). |
| `fade-right` | Fades in while gliding right (enters from the left). |
| `slide-up` | Travels up from well below the slot. Bolder than fade-up. |
| `slide-down` | Travels down from well above the slot. |
| `slide-left` | Travels in leftwards from the right. |
| `slide-right` | Travels in rightwards from the left. |
| `zoom-in` | Zooms up from small. Bolder than scale-in. |
| `zoom-out` | Shrinks into place from oversized, as if landing on the slide. |
| `pop` | Pops in with a quick overshoot. Good for icons, stats and badges. |
| `drop` | Drops in from above and settles with a small bounce. |
| `bounce-in` | Springs in from small with a few bounces. Playful. |
| `flip-x` | Flips down into place around its horizontal axis (3D). |
| `flip-y` | Flips into place around its vertical axis, like turning a card (3D). |
| `rotate-in` | Spins in a little while growing to size. |
| `swing` | Swings down from a hinge on its top edge and settles (3D). |
| `blur-in` | Sharpens into focus from a blur. |
| `reveal` | Rises out of an invisible mask at its bottom edge. Elegant for headings and short text. |
| `wipe-down` | Revealed by a top-to-bottom wipe. |
| `iris` | Revealed from the centre by a growing circle. Good for images and icons. |
| `stretch` | Stretches open horizontally from its centre. |
| `highlight` | Fades in, then an accent marker sweeps across it and away. Draws the eye to one key line. |

### Transitions

| Type | Effect |
| --- | --- |
| `none` | Instant cut. |
| `fade` | Crossfade. |
| `slide` | New slide slides in from the right. |
| `zoom` | New slide scales up from slightly smaller. |
| `push` | New slide pushes the old one off to the left. |
| `zoom-out` | New slide settles down from slightly larger while the old one shrinks away, like stepping back for the big picture. |
| `fade-through` | Old slide fades out completely, then the new one fades in. A calm pause between sections. |
| `cover` | New slide slides in over the old one, which stays put and dims. |
| `uncover` | Old slide slides away to reveal the new one waiting underneath. |
| `push-up` | New slide comes up from below and pushes the old one off the top (vertical push). |
| `wipe` | New slide is revealed by a straight wipe from left to right. |
| `split` | New slide opens out from a vertical line in the centre, like curtains parting. |
| `iris` | New slide opens out from a growing circle in the centre. |
| `blur` | Old slide blurs out of focus as the new one sharpens into view. |
| `flip` | The slide flips over like a card to show the new one on its back (3D). |
| `cube` | Slides turn like the faces of a rotating cube (3D). |
| `swap` | Old and new slides trade places, one sliding behind the other. |
| `morph` | Elements that share an id with the previous slide glide to their new position and size; the rest crossfade. |

Adding one: put the name in the enum in `schema/deck.schema.json`, describe it in `schema/catalog.json` (agents and the editor read it there) and write it as a pure function in `web/runtime/presets.ts` with a test in `presets.test.ts`. A preset must end with the element in its natural state, so a static render or PDF looks the same as the end of the animation.

## Check it

1. `go test ./...`: themes are loaded and validated, the golden decks must lint clean in every theme, and every theme's `text`, `muted` and `accent` must reach 4.5:1 (`accent2` 3:1) on both `bg` and `surface`.
2. Run the server and switch a golden deck (`examples/*.json`) to your theme with `set_theme`.
3. `render_slide` every slide, or export a PDF, and look at all eight layouts.
