# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.5.0] - 2026-12-03

### Added
- README screenshots updated, with a new one of a zoomed pane and tabs at the left grouped as a
  folder.
- Zoom with the mouse: each pane header of a split tab has a `⊞` button that zooms the pane, and the
  frame of the zoomed window has a `⊟` button at its top right that puts it back in its place.
- Join tabs with the mouse: drag a tab off the tab bar and the tab under the pointer is shown; release
  it there and a dialog adds the dragged tab to that tab as a split (side by side or one above the
  other).
- Split a pane off with the mouse: drag a pane of a split tab by its header onto the tab bar and it
  becomes a tab of its own, after the tab under the pointer.
- Groups of tabs as a menu: `ui.group_style: menu` (Settings → Appearance → Group tabs of a host)
  shows a group as one entry: at the top or bottom its lead tab with `▾N` that drops down the list of
  the group's tabs, at the left or right a folder with its tabs that a click closes and opens. The
  default `chips` keeps the lead tab with the others as chips.

## [1.4.0] - 2026-12-03

### Added
- Tabs at the left or right: `ui.tabs_position: left | right` (Settings → Appearance → Tabs) shows the
  tabs as a column beside the sessions, one per row, with the buttons in its first row; the column
  scrolls to keep the active tab visible, tabs are dragged up and down to move them, and a window
  narrower than 60 columns shows the tabs at the top.
- Tabs can be moved with the mouse: drag a tab along the tab bar with the left button (a tab of a
  group moves the whole group). The new order is kept with the saved tabs.

### Changed
- Zoom (prefix `z`) shows the pane of a split tab as a framed window over the other panes, 5 columns
  from the left and right edges and 3 rows from the top and bottom, with the session title on the
  frame. `z` again or a click beside the window puts the pane back in its place. The margin is
  `ui.zoom_margin` (Settings → Appearance → Zoomed pane margin); `0` fills the tab as before; a window
  too small for the margin also zooms to the full size.

## [1.3.0] - 2026-12-02

### Added
- Very old devices with an insecure host key (RSA under 1024 bits, e.g. UPS and PDU network cards
  with `SSH-2.0-cryptlib`) can be connected to: instead of the error "crypto/rsa: 768-bit keys are
  insecure", an "Insecure host key" dialog warns and asks (Reject is focused; accept once, or accept
  and remember in the file `weak_host_keys` next to `known_hosts`, by host and fingerprint; not in
  config.yaml, which an older Vaultcrab running at the same time would refuse). Every connection that
  uses a weak host key or weak algorithms (`ssh.legacy_algorithms`) prints a yellow warning in the
  terminal.
- With `ssh.debug`, a connection that drops after the shell started shows its debug steps too: when
  the first output came, the window-change requests, a failed keepalive, how the session channel and
  the SSH connection were closed (with the disconnect reason of the server) and how many bytes came.

### Fixed
- A server that closes the session right after the login without any output (APC network cards do
  this when their own check of the login or the password fails, or when all their sessions are in
  use) is reported as such instead of "connection lost".
- APC network cards (cryptlib) no longer drop the session 15 s after the login: their SSH server
  disconnects on a keepalive request, so Vaultcrab sends none to cryptlib servers (the debug says
  "SSH keepalive off"); TCP keepalive still notices a dead connection.

### Changed
- The README screenshots are made again, in color and with what is new up to 1.2.0 (color labels,
  marked hosts, split panes, the External programs settings), and the README has a gallery of all
  themes. `scripts/screenshots.sh` renders them with the version of the code; `tools/ansi2svg -light`
  draws a light terminal for the light themes.

## [1.2.0] - 2026-11-19

### Added
- Tab size "fit the window" (Settings → Appearance → Tab size, `ui.tab_fit: true`): no fixed tab
  width; the tabs share the width of the window and their titles shorten evenly as tabs are added,
  down to the number of each tab (the `+N` of a split tab and the tabs of a group stay).
- Several hosts can be opened at once: `Space` (or `Insert`, `Ctrl`/`Alt`+click) marks hosts in the
  list (`✓`), `Enter` asks "Open N sessions at once?" and opens them all; `Esc` clears the marks.

### Changed
- The unlock dialog opens over any open dialog (the item form, the settings) instead of replacing it:
  after unlocking, or `Esc`, that dialog is back with what was typed.
- The paste dialog no longer blocks the other tabs: while it is open, other tabs and the host list
  can be switched to (prefix + digit, `Ctrl+PgDn`/`PgUp`, a click on the tab bar); the dialog waits on
  its tab (marked `✎`) and is shown again there.

### Fixed
- A narrow tab width (`ui.tab_width`) no longer hides the pane count (`+N`) of a split tab: only the
  name is shortened.

## [1.1.0] - 2026-11-18

### Added
- When the server refuses the login and password of an SSH item (or the item has none), a login
  dialog opens with the login of the item and the password focused; the login can be changed. After
  the connection works, Vaultcrab offers to save the new login and password to the vault item (only
  those two change, in the format of the item).

## [1.0.0] - 2026-11-18

The first stable release: from now on the config keys, the vault item fields and the command line
options change only in a new major version.

### Added
- The paste dialog has a page **To a file (EOF)** (`f`): the text is written into a file on the server
  by a here-document typed into the shell. `Tab` completes the path from a listing made in a separate
  SSH channel (also in the local shell); relative paths are taken from the home directory. An existing
  file is replaced after a confirmation, `Ctrl+O` appends.
- Themes (`ui.theme`, Settings → Appearance → Theme) color the whole interface: accent, selection,
  pane borders, session states and organizations. `default` (the terminal colors, the look so far),
  `ocean`, `forest`, `sunset`, `mono`, `nord`, `gruvbox`, `gruvbox-light`, `dracula`, `solarized`,
  `solarized-light`, `catppuccin`, `catppuccin-latte`. The accent and the selection color are `theme`
  by default; a color chosen there wins over the theme, and picking a theme sets both back to `theme`.
- Color labels of hosts: the field `color` of an item (also the **Color** field of the item form),
  `ui.tag_colors` or `ui.folder_colors` give a host a color; its name in the host list and the title
  of its tabs and pane headers are drawn in it (on it when active), so that e.g. production servers
  stand out.
- More interface colors: 23 accent and 25 selection colors (`ui.accent`, `ui.selection_color`). Besides
  the terminal colors there are their bright variants (`bright-cyan`, …) and fixed colors of the
  256-color palette: orange, amber, gold, coral, pink, purple, violet, teal, sky, lime, slate.
- A color of your own for the accent or the selection in the config: `"#rrggbb"` or a number 0-255;
  the text on a selection of your own is black or white, whichever reads better.

### Changed
- A settings row with more choices than fit shows a window around the chosen one, marked with `…`.

### Fixed
- Pasting text of several lines into `mcedit` stopped after the first line (the editor kept running
  and the session stayed connected): line breaks of a paste are now sent as CR, as real terminals do,
  not as LF. A bracketed-paste end marker inside pasted text is dropped, so the text cannot end the
  paste early.
- A large paste (megabytes) from the outer terminal took seconds to arrive, growing as the square of
  its size (2 MB: 5.5 s); it is now read in linear time (2 MB: under 0.1 s).

## [0.9.0] - 2026-11-14

### Changed
- The terminal of a session rewraps its output on a resize instead of cutting it: a narrower
  window wraps the long lines onto the next ones, a wider one joins them again; the scrollback is
  rewrapped too (when it is next shown). A lower window moves the top lines to the scrollback instead
  of dropping the bottom ones, and a taller one brings them back. Full-screen programs on the
  alternate screen (`mc`, `vim`) redraw themselves as before.

### Fixed
- Copying a line that wrapped at the right edge gives one line of text, not one per screen row
  (mouse and keyboard selection, also from the scrollback); a triple click selects the whole
  wrapped line.
- A wide character (CJK, emoji) that does not fit at the end of a line goes to the next line whole
  instead of being lost.

## [0.8.0] - 2026-11-14

### Added
- Sessions through a jump host stay out of the tab bar: the `↪N` button by the settings (colored by
  the worst state) opens a menu of them, like `⇄N` for the tunnels; a click shows one, `[close]`
  closes it. The active one stays in the bar while it is active. `ui.jump_tabs_menu` (Settings →
  Appearance → Jump sessions in a menu), on by default.
- VNC sessions (the client behind a local proxy) go to the same menu: `ui.vnc_tabs_menu` (Settings →
  Appearance → VNC sessions in a menu), on by default.

### Changed
- A group of tabs no longer opens and folds: the lead tab is shown in full with its number first,
  the other tabs of the host by state and number after it (`● 4:web-01 ✕ ●5 ✗6`; `‹5 ‹6` in the
  color mode). A click on one makes it the active lead, the previous lead goes back among the others.
  The lead closes like any tab, so the mouse closes grouped tabs also in the color mode.

### Fixed
- After a resize of the window (macOS Terminal) a column of the old session content could stay at
  the right edge: the screen is now cleared and painted in full after a resize and once more when
  the resize is over.
- The mouse works again after `bw login` (`L`) had the terminal: Bubble Tea restored the screen but
  not the mouse reports.
- macOS: an unlock dialog that opens by itself after a lock waits for Enter before it asks for
  Touch ID, also when you are at the computer (`u` still asks at once).
- A failed unlock with the PIN or Touch ID no longer deletes the stored master password unless bw
  answers "Invalid master password": after a long idle bw serve could fail or time out, and the
  password was deleted as if it had been changed.

## [0.7.0] - 2026-11-09

### Added
- Port knocking before a connection: the custom fields `knock` (`7000,8000/udp,9000`) and
  `knock_delay` (`200ms`) of an item; for a jump host also `knock:` / `knock_delay:` of a jump
  template (Settings → Jump hosts → Knock). The knocks appear in the connection debug.
- Every dialog has a `✕` in its top border: a click closes it (like Esc until it is gone).
- Mouse buttons in each row of the Tunnels list: `[open] [edit] [del] [x]` on a running tunnel,
  `[start] [edit] [del]` on a stopped one (`del` asks with a second click).
- The Knock field in the item form (SSH hosts): the port knocking sequence, saved in the field
  `knock` of the item.
- `scripts/screenshots.sh` renders the README screenshots from scenes with a demo vault; new
  screenshots of the tunnels, the jump picker and the connection debug.

### Changed
- A search shows the hosts it finds in folded folders: the folders open for the search (and can
  be folded during it); clearing it brings the folds of the list back.
- The event log stays with the host list like the settings: the other tabs can be used while it is
  open, and it is read again on the return.
- `D` twice (and `[del]`) in the Tunnels list also stops the removed tunnel.

## [0.6.0] - 2026-11-09

### Added
- Tunnels (port forwarding, like `ssh -L`) through a jump host: `Ctrl+T` in step 2 of the jump picker
  (the target's port and an optional local port), `T` on an SSH host of the list (a port of that host
  or of one it reaches), and SOCKS5 proxies (`type: socks`, like `ssh -D`). The Tunnels list (prefix
  `T`, the `⇄N` button of the tab bar, Settings → Tunnels) shows the state, `local → jump → target`,
  the time and the connections; start, stop, restart, copy the URL, open it in the browser (a
  warning about self-signed certificates for https), add, edit, save, remove.
- Saved tunnels (`tunnels:`: name, jump template or SSH host, target, `local_port: auto` or a number,
  `open`, `type`, `bind`) and `tunnel:` (`browser`, `attempts`), applied without a restart.
- Tunnels listen on `127.0.0.1` only unless `bind` says otherwise (with a warning); a busy local port
  is replaced by a free one, and the form offers it.
- A lost connection to the jump host is noticed by keepalives (also after a sleep): the tunnels
  connect again with a backoff (1 s … 1 min, `tunnel.attempts` times), the status bar says so; a
  failed tunnel tries again on `r` or a new connection to its port. Quitting closes the tunnels.

### Changed
- The shells and the tunnels through the same jump host (same user and key) share one SSH connection
  to it; it is closed when the last of them ends.

### Fixed
- After a lost connection, the mouse wheel no longer types `64;62;28M…` into the shell of the next
  connection: the modes an application of the old connection turned on (mouse tracking and its
  encodings, bracketed paste, application keys, the alternate screen) are reset when it ends.
- Windows: editing or copying an item right after it was created, or connecting with the password
  of a new copy at once, no longer fails with "Not found" (bw serve does not see a new item for a
  moment there); such answers are retried for 5 s for items Vaultcrab has just created.

## [0.5.0] - 2026-11-09

### Added
- Tab bar (Settings → Appearance): `✕` on the active tab closes it, connected or not
  (`ui.tab_close_button`, on); a click on the state icon or number closes a tab, the active one after a
  confirmation (`ui.tab_status_close`, off); the tabs of one host are grouped into one entry that opens
  and folds on a click (`ui.group_tabs`, on).
- Connection debug (Settings → Behavior, `ssh.debug`, on by default): each attempt is traced like
  `ssh -vvv` (DNS, TCP, versions, host key check, authentication methods, jump channel, PTY; no
  secrets); a failed attempt shows the steps in its pane, `y` or `[Copy debug]` copies them.
- Show the password in the item form (`Ctrl+R` or `[Show]` next to the field): what is typed, and the
  current password of the item read from the vault (a private key by its first line); `[Hide]` masks
  it again and forgets it.
- Connections through a jump host (`j` in the host list, prefix `j` anywhere): a two-step picker,
  first the jump host (a template or any SSH host; used ones first, fuzzy search), then the target
  (an IP or `[user@]host[:port]` typed, a target used before, or a host of the list). Built-in SSH
  over a channel of the jump host, the agent is never forwarded; tabs show `↪ jump → target` and
  reconnect through both hops.
- Jump templates (`jump_templates:`, Settings → Jump hosts, `J` on a host): the jump host, user, port,
  keys (a file with the passphrase asked once and kept in memory, the ssh-agent, or a vault item) and
  the host key check (`ask` by default, `accept-new`, `strict`); a changed host key of a known address
  is always refused, on both hops.
- Credentials of addresses typed through a jump host (`Ctrl+K` in step 2): a password typed once
  per jump host (kept in memory until exit), the ssh-agent, a key file, or a vault item (an SSH host,
  or a Login item marked with the field `credential` = `true`); the choice is remembered per jump host.
  `key: password` in a template does the same.
- A local history of the jump connections (names and addresses only, frecency order, limit 200,
  `jump.history` turns it off, `vaultcrab history clear` deletes it).
- Rename a tab (prefix `R`); the name is kept with the saved tabs.
- Errors of connections through a jump host name the stage: the jump host unreachable, the target
  unreachable from it, the authentication on either, a host key.

### Changed
- The jump picker stays with the host list like the settings and the item form: the other tabs can
  be switched to while it is open (tab 0 shows `0:Hosts ↪`), and it is there again with the step and
  the typed address on the return; prefix `j` on a session tab opens it on the host list.
- `j` in the host list opens the jump picker instead of moving down (arrows move; `ui.keys.jump`
  picks another key).

## [0.4.0] - 2026-11-08

### Added
- Auto-lock (Settings → Security, `unlock:` in the config, applied without a restart): lock the
  vaults after 15 min / 1 h / 8 h (default) / 1 day / 3 days / 5 days without input, or never; time
  asleep counts (the first key after it opens the unlock dialog). Longer than 8 h and never show a
  warning (the unlocked `bw serve` answers any program of the user).
- Lock with the screen (`unlock.lock_on_screen_lock`, off by default): Linux (D-Bus screensaver,
  logind), Windows (session lock), macOS (`com.apple.screenIsLocked`, needs cgo). A sleep by itself
  does not lock.

- Quick unlock with a PIN (Settings → Security → PIN unlock): the master password is kept in the
  macOS Keychain / Windows Credential Manager / Linux Secret Service, encrypted with an argon2id key of
  the PIN; 5 wrong PINs (`pin_attempts`) delete it; the master password is required again after a
  restart and every 14 days; a logout or a changed master password deletes it; change the PIN with
  `p`. The README describes why a PIN is weaker than the master password.
- Touch ID on macOS (Settings → Security → Touch ID, `unlock.touch_id`): asked first, then the PIN,
  then the master password; changed fingerprints delete its data; the README explains why this
  variant (an unsigned app) is weaker than a biometric Keychain item of a signed app. Ignored on Linux
  and Windows. Enter on the empty input (or Ctrl+T) asks for Touch ID again in the unlock dialog; a
  dialog that opened by itself while nobody was at the Mac (auto-lock during a sleep) waits for Enter
  before showing the prompt, and a prompt nobody touched says it timed out.
- `vaultcrab forget` deletes the PIN, the Touch ID data and every stored master password.
- No core dumps on Linux and macOS (and no ptrace by other processes of the user on Linux).

### Changed
- The macOS release binaries are built natively on a macOS runner with cgo (for the screen lock
  detection); Linux and Windows stay static without cgo. The macOS CI job uploads native test
  binaries.
- Separate states and messages: *Offline: server unreachable, local copy* (passwords still work),
  *bw serve stopped, restarting…*, *bw serve unreachable*, *Locked* (with the reason when bw or a
  restart locked it). A connection attempt during a restart waits for it.
- No periodic checks any more: the vault is synced every `bw.sync_interval`, and while the server or
  `bw serve` is unreachable it is checked again after 15 s, 30 s, 1 min, … up to 5 min. The event log
  records why (the crash line of bw, the failed server check).

### Fixed
- After a sleep of a few hours with the VPN still down, the vault no longer asks for the master
  password. bw serve exits when it cannot refresh its expired access token (the first sync after
  the sleep); Vaultcrab now checks that the server is reachable before a sync and skips it while it
  is not, and restarts a crashed `bw serve` with the session key of the old one, so the vault stays
  unlocked. `s` no longer restarts a running `bw serve` (which locked the vault).

## [0.3.0] - 2026-11-02

### Added
- The multi-line paste dialog has an **Edit** button (`e`): the text opens in an editor with line
  numbers; `Ctrl+S` pastes the edited text, `Esc` returns to the preview with the changes.
- Settings → Tab status (`ui.tab_status: color`): instead of the state icon, the tab number is
  coloured (green connected, yellow connecting, red broken, blue new output).
- Each pane header of a split tab has a `✕` button that closes just that pane (a live session asks
  first); `Ctrl+D` closes a broken or finished pane. The status bar and the help mention both.
- Prefix `c` (`clone_tab`) opens a new tab with a new connection to the host of the focused pane.
- Splitting a pane offers the host of the current pane first and selected, so `Enter` clones it
  into the new pane.
- Event log (Settings → Behavior → Event log, `log.enabled`, `log.file`): vault states, unlock
  results, connections, external programs, scripts, config reloads and errors in `vaultcrab.log`
  (rotated at 1 MiB; never passwords, keys typed or terminal output). While it is on, a `≡` button
  in the tab bar and prefix `g` open a viewer.
- Several vaults: further Bitwarden/Vaultwarden vaults (`vaults:` in the config, Settings → Vaults:
  add with `bw config server` + `bw login`, log in, unlock, sync, remove), each with its own bw data
  directory, `bw serve` and cache. Their items appear under a folder named after the vault; the
  host card shows the vault, account and server; the status bar shows each vault's state; the
  unlock dialog names the vault (also with a single vault: account and server).
- `imports/README.md`: how to import sessions of other programs into the vault (Bitwarden JSON,
  `bw import` / `bw export`), with a converter for SecureCRT.
  coloured (green connected, yellow connecting, red broken, blue new output).

### Fixed
- With many tabs the `0:Hosts` tab no longer scrolls out of the tab bar.

## [0.2.0] - 2026-11-02

### Added
- Release archives for Linux arm64 (static), in addition to Linux amd64, Windows amd64 and macOS
  amd64/arm64. Releases ship `.tar.gz`/`.zip` archives with `README.md`, `LICENSE` and
  `THIRD_PARTY_NOTICES.md`, and a `checksums.txt` (SHA-256).

### Changed
- `vaultcrab --version` prints the version without the leading `v` (e.g. `vaultcrab 0.1.0`).
- Dependencies: `github.com/jezek/xgb` (X11 clipboard) 1.1.1 → 1.3.1.

### Fixed
- A config file saved in place by an editor is reloaded only after the write has finished; reading
  it while it was truncated briefly applied an empty configuration.
- Windows: saving settings no longer fails with "Access is denied" while another Vaultcrab (or the
  automatic reload) is reading `config.yaml`; the file is replaced with POSIX rename semantics.

## [0.1.0] - 2026-10-30

### Added
- First public release: host list from Bitwarden/Vaultwarden (`bw serve`), built-in SSH client and
  terminal emulator, tabs and split panes, VNC/SMB/FTP/SFTP/RDP through external clients, filters,
  item editing, scripts, widgets, local shell, settings inside the program.
- On the first start, offer to copy the config directory of the project's former name.

[Unreleased]: https://github.com/sichkarmg/vaultcrab/compare/v1.5.0...HEAD
[1.5.0]: https://github.com/sichkarmg/vaultcrab/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/sichkarmg/vaultcrab/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/sichkarmg/vaultcrab/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/sichkarmg/vaultcrab/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/sichkarmg/vaultcrab/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.9.0...v1.0.0
[0.9.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/sichkarmg/vaultcrab/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/sichkarmg/vaultcrab/releases/tag/v0.1.0
