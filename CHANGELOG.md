# Changelog

Each release lists its changes by type: New, Changed, Fixed and Internal (also Security, Removed and Deprecated when a release has them). The about page badges every note with its type.

## 1.2.4 (2026-12-18)

### New
- 46 new themes: the slideshow styles of [frontend-slides](https://github.com/zarazhangrui/frontend-slides) by Zara Zhang (MIT License), its 12 style presets and its bold template pack, from Bold Signal and Dark Botanical to Cobalt Grid, Neo Grid Bold, Scatterbrain and Retro Windows. Each keeps its palette, type and signature decorations and passes the same contrast and readability checks as the other themes. They come with 40 more self-hosted, openly licensed font families. The editor's theme menu lists them as their own group, and `list_themes` says which collection a theme comes from.

### Security
- github.com/klauspost/compress 1.20.2 (used by the S3 storage client): fixes a panic on two-block zstd frames.

### Internal
- Dependency updates: the Node base image used to build the web app, and DOMPurify 3.5.1.

## 1.2.3 (2026-11-29)

### New
- Record AI-voiced presentations: tick **Record presentation** when starting **Present with AI voice**, and the run is recorded as a video (MP4, H.264 1080p with Opus audio) with the slides exactly as shown and the narration in sync, until the end or until it's stopped. Recordings stay on your server, under the data folder. The new **Recordings** page (in the account menu) lists them with deck, date, length and size, to download or delete, and shows the space used against a cap (`SLIDEKICK_RECORDINGS_MAX_GB`, default 20). A recording cut short (a restart, the cap) is kept and marked partial. Browser voices can't be recorded, and the dialog says so. Recording needs the new `record` permission: admins, and editors on their own decks. Deleting a deck keeps its recordings.

### Fixed
- Settings → Voices: Save shows it worked. The button reads Saving… while it saves, then ✓ Saved appears beside it. Errors and progress messages show next to the buttons instead of at the top of the long form, where they were off screen. An invalid base URL no longer says "base URL" twice.

## 1.2.2 (2026-11-24)

### New
- Named voices: each voice provider keeps several voices under Settings → Voices, each with a name people pick it by (filled in from the provider's own name for it) and one marked as the provider's default. Providers set up earlier keep their voice, named by its ID.
- Present with AI voice asks which voice to use first, from any provider or the presenting browser's own voices, opening on the voice used last on that device. The button has an AI sparkle.
- The presenter view shows how many viewers are watching: each device with the viewer link open counts once, and a cast TV counts as one. Only people who can present see the count.

- The presenter view has **Exit presenter view**: back to the page it was opened from, or the tab closes when the editor opened it in a new one. An AI voice run, a cast TV and viewers carry on.

### Fixed
- Signed-in people get the full deck page again (arrow keys, clicks and swipes, Edit, Present, lint, follow mode, narration sound and captions, back to the library). Only viewer links are view-only.
- The presenter view shows **Captions** and the sound button only while the AI voice speaks.
- The presenter view's buttons line up at one height. Present with AI voice is a purple bar that stands out, and Exit presenter view is red, on its own at the bottom right.
- The presenter view's next-slide preview fills its box at any window size and in the deck's own aspect (it kept its first size after a resize, and was always 16:9).
- The sign-in page fits the window again on wide screens: it no longer needs scrolling at 1920 pixels wide and above. The home page had the same extra height.
- The account menu and deck menus on the home page open next to their button again on wide screens, instead of off the edge of the window.

## 1.2.1 (2026-11-23)

### Changed
- MCP tools state all four hints (read-only, destructive, idempotent, open-world), so agent apps can tell a read from an edit and warn before a destructive call such as `delete_slide` or `set_deck_access` with `rotate`. Before, most tools sent none, which clients read as destructive and open-world. The descriptions of `focus_slide`, `set_deck_access` and `update_live` no longer say they return a new deck version, which they don't.

## 1.2.0 (2026-11-23)

### New
- Public access: give Slidekick its own domain through a reverse proxy or a tunnel (such as Cloudflare Tunnel) so people can watch from anywhere. Under Settings > General, an admin sets the public URL, which every link Slidekick hands out then uses (viewer, presenter and share links, Copy link, and agents' links to exports and uploads), and the proxies to trust, without a restart. The section shows how your own request arrived, to check the proxy, and offers to trust a proxy whose headers are being ignored. Cast TVs keep using the local address, single sign-on returns people to the address they started on, and a public URL can't be set before the first admin exists.

### Fixed
- Docker: the documented stdio command with a new named volume (`-v slidekick-data:/data`) stopped with "unable to open database file", because the image's `/data` belonged to root while the server runs as another user. `/data` now belongs to the server's user; bind mounts are unaffected.

## 1.1.0 (2026-11-22)

### New
- Local HTTPS: Slidekick can serve HTTPS itself on the local network (Settings > General, off by default), on `SLIDEKICK_HTTPS_ADDR` (`:7443`) next to plain HTTP, with your own certificate or one from its own name-constrained certificate authority, which you download and trust on your devices. Generated certificates renew themselves; private keys are stored encrypted. Plain HTTP stays available for proxies and cast TVs, and casting uses it.
- Live slides: a ninth layout, Live (a headline figure, a chart and a status line), whose content an agent changes while the deck is shown, for network or home stats. `update_live` (or `POST /api/decks/<id>/live`) sets new values, adds and removes elements; each change is checked like an edit, kept as the slide's current content without adding versions, limited to 5 a second per slide, and applied in place on the viewer, audience window, presenter view and cast TV: no redraw, the presenter keeps their place, values just change (or animate with `animate`), added and removed elements ease in and out, and a small last-updated time shows unless the slide hides it. Off by default (Settings > General); only the deck's owner, an admin or the deck's edit token can send updates.
- Sharing: viewer links can be embedded in other sites an admin lists (Settings > General, off by default). Only viewer link pages relax framing, for exactly those sites; everything else stays unframeable.

### Fixed
- Exports: PDF and PNG exports showed a live slide's last-updated time in the server's time zone (UTC in the container). Exports from the editor now use the browser's time zone, `export_deck` takes a `timezone`, and the server's `TZ` is the fallback.
- Charts: long or many x-axis labels on bar and line charts no longer run into each other. Labels that fit are unchanged; otherwise a line chart shows every 2nd or 3rd label (always the first and the last), and a bar chart, or a line chart that would hide too much, angles its labels at 35° and makes room below; a label still too long is shortened with an ellipsis, its full text kept for hover and screen readers. The layout depends only on the labels, so it's the same on every screen and export, and a live update that changes only values never moves them.

## 1.0.0 (2026-11-21)

First public release.

### New
- Presenting: the built-in AI and MCP agents present a deck on their own. `start_presentation` runs the whole deck, `present_slide` drives it step by step, and each step waits until the line has been heard before moving on.
- Presenting: the voice plays on the cast TV or the audience window (the presenter view starts muted, with a Mute voice / Unmute voice button) and for remote viewers on the deck's link. Captions show only in the presenter view. The editor shows a status chip with Stop while a presentation runs.
- Voices: text-to-speech through Fish Audio, ElevenLabs, OpenAI, Cartesia, Deepgram Aura or any OpenAI-compatible server (Kokoro, Piper, LocalAI), plus free browser voices. Keys are stored encrypted and managed under Settings > Voices with a sample player and a default narration voice.
- Casting: cast a deck to a Chromecast from the editor, the presenter or an agent (`cast_deck`). The TV shows a full-screen, sign-in-free view that follows the presenter.
- Casting: cast devices on the server's network are found automatically and appear in the Cast menu; others can be added by address, saved, renamed or hidden under Settings > Cast devices.
- Sharing: two kinds of link. A viewer link is view-only (Fullscreen is its one control; clicks, swipes and keys don't move it), or with Loop plays it by itself on repeat for kiosk screens; a presenter link presents it without signing in: it moves the slides for everyone watching, uses the laser pointer and audience window, runs the AI voice and casts. Both can expire after 30 minutes to 24 hours (or never, the default); Make new links revokes every link at once.
- About page (Settings > About): the build, the system it runs on, these release notes, and every Go module, web library and font in the build with its licence.
- Agents (MCP): 28 tools over streamable HTTP (`/mcp`, bearer token) or stdio: create and edit decks, JSON Patch, lint, `render_slide` screenshots, uploads, HTML/PDF/PNG export, comments, history and undo.
- Agents (MCP): every write returns the new version, lint findings and the number of open human comments.
- Agents (MCP): deck edit tokens. An `ske_...` token edits, presents and exports one deck only (MCP and REST), and an MCP session can't be reused under another token.
- Agents (MCP): resources (schema, catalogues, design guide, per-deck comments) and prompts (`outline_to_deck`, `polish_deck`, `restyle_deck`).
- Agents (MCP): `focus_slide` brings the slide an agent is working on into the user's view; edits move the view to the changed slide on their own.
- Decks: a JSON Schema contract with 8 layouts and 13 element types (heading, text, bullets, image, code, stat, quote, chart, diagram, icon, shape, embed, and a sandboxed `html` escape hatch that lint always flags), styled with theme tokens only.
- Decks: 18 themes with self-hosted fonts (Aurora, Paper, Swiss, Ember, Meadow, Boardroom, Noir, Synthwave, Blueprint, Terminal, Chalkboard, Sorbet, Sunset, Ocean, Forest, Magazine, Brutalist and High Contrast). Tests lint the example decks in every theme and enforce token contrast.
- Decks: 28 build presets (including `draw`, which traces icons and line art) with spring entrances and stagger from Motion, per-item bullet builds, count-up stats and drawn-in charts; 18 transitions through the View Transitions API with a FLIP fallback. All respect reduced motion.
- Decks: delete a deck from the library (owners and admins, with confirmation); anyone watching is told it's gone.
- Library: every deck is a live miniature of its first slide in its own theme, with search, sort, an All/Mine filter and a menu for copying links and deleting.
- Brand: a logo (a slide kicked into motion) and a wordmark, used as the favicon, Apple touch icon, and in the app header, editor, sign-in pages, viewer and standalone exports.
- Accounts: admin, editor and viewer roles, enforced on every REST route, the live WebSocket and MCP. Decks have owners; everyone signed in can view every deck, and only owners and admins change one (or every editor, with an instance setting).
- Accounts: sign-in with username and password (argon2id), 14-day session cookies with CSRF protection, per-address and per-username lockout. The first admin comes from `SLIDEKICK_ADMIN_*` or `/setup` with a one-time code; `slidekick admin` resets access from the host.
- Accounts: single sign-on with OpenID Connect, several providers at once (Entra, Google, Authentik, Keycloak...), with PKCE, state, nonce, issuer and audience checks, group and email role rules and optional account creation.
- Accounts: personal agent tokens (`skp_...`) let agents act as a user with that user's role.
- AI: admins connect AI providers (OpenAI, Anthropic, Google, any OpenAI-compatible endpoint including local models) with a base URL, an encrypted key and allowed models.
- AI: a chat panel in the editor with streamed replies and each step shown; the editor follows the changes, Stop cancels and Undo restores the deck to before the run. It edits through Slidekick's own MCP tools as the signed-in user, so roles, ownership, validation and lint all apply.
- People: a live viewer for shared links, on another computer or someone else's laptop: it follows the presenter and agent edits, highlights changes, and offers only Fullscreen (no editing or presenting controls).
- People: private decks, whose links carry a view key; rotating it disconnects old viewers.
- People: an editor that follows the slide the agent is editing, with a Share menu (viewer and presenter links, deck tokens), a schema check on every edit and a slide sorter.
- People: a presenter view with notes, next slide, timer, build progress, laser pointer, an audience window and remote followers.
- Operations: one static Go binary with the web app embedded, SQLite storage, and one image for amd64 and arm64 with headless Chromium built in for screenshots and PDF/PNG export.
- Operations: optional S3-compatible storage (AWS S3, MinIO and others) for uploaded and exported files via `SLIDEKICK_S3_*`; files are served with ETag and Range support either way.
- Operations: TLS on the LAN through a reverse proxy. `SLIDEKICK_TRUSTED_PROXIES` names the proxy, cookies are `Secure` on https requests, and lockouts use the real client address.

### Changed
- New decks are private by default: watching one needs a sign-in or its private link. Existing decks and links are unchanged.
- Deck ownership stays simple: one owner, everyone signed in views, the owner or an admin edits, no per-deck collaborators (decision of 2026-11-20).
- The server token is documented as an all-powerful emergency key that stays configured as a backstop (decision of 2026-11-20).
- The AI presenter talks about each slide's content and data, using the speaker notes as talking points rather than reading them out, and no longer needs notes to start.
- The AI chat works only on the open deck: it can't create decks out of view, every call is pinned to the open deck, and naming a slide in a message ("slide 4") brings it into view.
- The sign-in and first-run setup pages lead with the brand: a dark stage with the logo and wordmark at full size and a deck kicked into motion, beside the form (stacked on phones).
- Slidekick's own dialogs replace the browser's pop-ups everywhere, with a clear action on the button and Cancel focused for anything destructive.
- Pages fill the window and scale up on large screens.
- Diagrams use Mermaid 12, pinned to its classic look and dagre layout so existing diagrams keep their shape; the full standalone export grows to about 7 MB as a result.

### Fixed
- PDF export: gradient headings and big numbers (Aurora, Ember, Sunset and Ocean) could show as an empty bar in some PDF viewers, which drop the clip that shapes the gradient into letters. PDFs and printouts now use the theme's solid colours for that text; the screen and PNG screenshots keep the gradient.
- Copy link did nothing on plain-HTTP network addresses, and copied a private deck's bare address, which only works for people who sign in. It now copies the private link and works everywhere.
- The AI presenter read stage directions aloud ("the first point builds in now"); a filter now removes talk about slides, builds and transitions before anything is spoken.
- Cast discovery mistook the container's own Docker network for the LAN; it now searches only the network the server is on.

### Internal
- Security: token lockout, egress-filtered rendering, a strict CSP, sandboxed uploads, size and connection limits, and secrets encrypted with AES-256-GCM (`SLIDEKICK_SECRET_KEY` or a generated key file).
- Tests: Go unit and integration tests, Vitest for animation presets and the editor's schema check, and golden screenshots of every example deck compared in CI.
- The TypeScript types and the editor's validator are generated from the JSON Schema, so the browser and the server share one contract.
- Build: Docker base images pinned by multi-arch digest, GitHub Actions on Node 24 majors, and Dependabot keeping both current weekly.
