# Scriptorium v0.3.0 – Habit Observatory

Upgrade from the distributed base **v0.2.2**, not a new install. The patch adds an English,
responsive `/habits` page linked from Today and Compass. It keeps calendar
sync, tomorrow preparation, Compass, the existing database and all credentials.
No AI API or new Go/Node dependency is added.

## What it tracks

- 7 / 30 / 90 / 365 days, newest first; choose Habit, Daily or both, and a Habitica tag.
- Per-task history heatmap, positive and negative reported click totals, observed
  Due/Done rate, latest Habitica streak, and checklist completion in cell details.
- Current task names and tags, archived tasks retained when they disappear from Habitica.
  Historical rows use the latest known title/tags (not a historical tag assignment).
- Not-due and Rest-mode observations, explicit planned pause dates and unknown
  cells are distinguished. A pause excludes Dailies from the local rate, not
  recorded Habit clicks. It never sets Habitica's schedule or Rest mode.
- Older history with explicit `scoredUp` / `scoredDown` counts is imported on
  collection. A completed Daily history record is shown as ✓* on the timestamp's
  Berlin date. It is not a verified Daily outcome and never enters the observed rate.

### Data semantics (important)

The official API exposes `GET /tasks/user?type=habits` and
`GET /tasks/user?type=dailys` (see https://apidoc.habitica.com/).
The existing Habitica client is reused. The collector only makes GET requests
to these two endpoints, /tags and /user (limited to lastCron and preferences).
No score, cron, create, delete, or update requests.

Habitica history may be pruned, incomplete, condensed or missing exact counts.
Only explicit non-negative counts are imported. The most recent reported
record per task and Berlin calendar date replaces its earlier version; records
are never blindly added together. The original source groups clicks, not
individual timestamps, so after midnight or changes to timezone/day-start a
record's date need not equal the exact day of every click. If there are multiple
records on one Berlin date, the latest is used conservatively. A missing record
(or missing +/- field) is unknown, not zero. Older value-only entries are
not converted to inferred counts.

The Daily rate is **checked due observations / all due observations** (last
verified sample per task per Habitica day), not a final success rate. An open
Daily could be completed after the collector runs; a completed one could be
unchecked. A delayed or missing Habitica reset leaves the date unverified and
no Daily observation is written. The collector uses the account's dayStart
in Europe/Berlin; ensure Habitica is using the correct local timezone. Habitica
creates incomplete history entries during cron, which may represent earlier or
multiple skipped days. We intentionally do not infer missed dates from those
entries or count historical check events as confirmed outcomes.
The actual Habitica streak is displayed as returned, not recomputed across
unknown days. For more information about the available history, see
https://tools.habitica.com/habitica_user_data_display.html.

The dashboard's Refresh view link only reloads SQLite. The systemd collector
runs at :15 and :45 (Berlin), plus once 3 minutes after boot. It uses the same
non-blocking file lock as Today/Tomorrow sync; a collision safely defers the
collection until the next run. Failed reads leave the previous successful
history intact. If credentials are changed to a different account, collection
stops rather than mixing accounts. No credentials enter the web process or
analytics tables. Account ID and activity are private local data.

## Installation on serversaurus (NixOS)

### 1. Transfer the downloaded patch

On ankylosaurus (adjust the downloads path):

```sh
scp ~/Downloads/Scriptorium-v0.3.0.patch mili@100.104.1.11:~/
ssh mili@100.104.1.11
```

All following commands run as mili on serversaurus, unless stated otherwise.
The source is `~/.dotfiles/pkgs/scriptorium`, and the host module is
`~/.dotfiles/hosts/serversaurus/nixos/scriptorium.nix`, as documented for v0.2.2.
If your current paths differ, substitute them; never overwrite another checkout.

### 2. Verify and apply to the existing Git checkout

```sh
cd ~/.dotfiles
git status --short
git diff -- pkgs/scriptorium hosts/serversaurus/nixos/scriptorium.nix
git apply --check --directory=pkgs/scriptorium ~/Scriptorium-v0.3.0.patch
```

**Stop if the last command reports any conflict.** The patch was generated
from the saved release archive, not from a live read of serversaurus. Local
changes made after v0.2.2 might need a manual merge. Do not force the patch.

Only after a clean check:

```sh
git apply --directory=pkgs/scriptorium ~/Scriptorium-v0.3.0.patch
git diff --stat
git status --short
```

Do not replace config.json, the stable instance ID, the database or secret files.
The patch only modifies version-controlled source/example config and documentation.

### 3. Enable only the new collector

Open the existing host module:

```sh
nvim hosts/serversaurus/nixos/scriptorium.nix
```

Inside the existing `services.scriptorium` attribute set, set
`habits.enable = true;`. Optionally add your planned breaks, for example:

```nix
habits.enable = true;
habits.pauseDates = [ "2026-12-24" "2026-12-25" ];
```

The example dates are not preconfigured. Remove them or change them as desired.
The settings only affect the new analytics feature; they never change task schedules.

If the host module has the existing local `pkgs.buildGoModule` override with
`version = "0.2.2";`, change just that line to `version = "0.3.0";`.
Keep the Go/Node test hook, mount safeguards, credentials and existing
`apply` / `tomorrow.apply` exactly as they are.

Check sources; Nix flakes ignore untracked files. Stage only the patch files
and the host change after reviewing them (if unrelated edits exist in these
files, review/stage those hunks separately):

```sh
git add pkgs/scriptorium/{HABITS.md,README.md,config.example.json,flake.nix,main.go,habits.go,habits_test.go}
git add pkgs/scriptorium/nix/module.nix
git add pkgs/scriptorium/web/{habits.html,habits.css,page.html,kompass.js}
git add hosts/serversaurus/nixos/scriptorium.nix
git diff --cached --stat
```

No commit or push is required to build. Keep credentials and data out of Git.

### 4. Build and verify before activation

From the repository root:

```sh
nix build --no-link --print-build-logs   .#nixosConfigurations.serversaurus.config.system.build.toplevel
nix eval --raw   .#nixosConfigurations.serversaurus.config.systemd.services.scriptorium-habits.serviceConfig.ExecStart
```

The new service's ExecStart must contain `habits -config` (not `sync` or
`-apply`). If the build fails, stop and inspect the errors.
For an independent source test (or non-NixOS development):

```sh
cd ~/.dotfiles/pkgs/scriptorium
nix shell nixpkgs#go nixpkgs#gcc nixpkgs#nodejs -c bash -c   'CGO_ENABLED=1 go test -mod=vendor -count=1 ./... && node --test tests/*.test.cjs'
cd ~/.dotfiles
```

### 5. Back up SQLite before the first activation

The existing production database lives on the mounted /srv/data filesystem.
Confirm both mounts before proceeding; stop if either is missing.

```sh
findmnt --mountpoint /srv/data
findmnt --mountpoint /var/lib/scriptorium
sudo test -f /var/lib/scriptorium/scriptorium.db
```

Make a private, consistent SQLite online backup (no raw copy of a live WAL database):

```sh
sudo install -d -m 0700 /srv/data/scriptorium-backups
backup="/srv/data/scriptorium-backups/before-habits-$(date +%Y%m%d-%H%M%S).db"
sudo install -m 0600 /dev/null "$backup"
nix shell nixpkgs#sqlite -c bash -c   'sudo "$(command -v sqlite3)" /var/lib/scriptorium/scriptorium.db ".timeout 10000" ".backup \"$1\""'   _ "$backup"
nix shell nixpkgs#sqlite -c bash -c   'sudo "$(command -v sqlite3)" "$1" "PRAGMA integrity_check;"' _ "$backup"
```

Expected final result: `ok`. If backup or integrity check fails, do not activate.

### 6. Activate and collect

```sh
sudo nixos-rebuild test --flake .#serversaurus
sudo systemctl start scriptorium-habits.service
journalctl -u scriptorium-habits.service -n 40 --no-pager
systemctl list-timers --all | grep scriptorium
curl -fsS http://127.0.0.1:8787/habits | head -15
```

Open https://serversaurus.tail104fec.ts.net/habits over your existing private
Tailscale connection. Confirm the Last successful import timestamp, tasks,
tags and date range. If Dailies show unknown with a reset warning, open Habitica
normally so its own daily reset can finish (do not force cron via an API call),
then start the collector again. Verify several task results against Habitica.
Only when satisfied, persist the configuration:

```sh
sudo nixos-rebuild switch --flake .#serversaurus
```

The new timer is independent of the existing sync settings; regular existing
timers retain their configured permissions and can run normally (including
preexisting write-enabled calendar sync). The new collector is read-only
with respect to Habitica. There is no new external exposure.

For a non-NixOS/local test with private credential files and config:
`./scriptorium habits -config config.json` then `./scriptorium serve -config config.json`.
Without the collector, `/habits` shows an empty state; demo does not invent analytics.

## Migration and rollback

On first database open, three new SQLite tables and one index are created
with IF NOT EXISTS: habit_observatory_meta, habit_observatory_task,
habit_observatory_day. All collection changes commit together. Existing tables
and the previous data format are left alone. There is no destructive migration.

Disable collection by setting `habits.enable = false;` in the host module and
rebuilding; the collected data remains stored. To roll back the whole software,
use the previous NixOS generation (e.g. `sudo nixos-rebuild switch --rollback`)
and revert the source changes using your reviewed Git diff/commit. The previous
binary ignores the additive tables. Do **not** restore an older full database
just to downgrade, since that could erase newly collected or entered data.

## Verification included in this release

- Mock HTTP Habitica integration: only GET, exact paths, authentication headers,
  repeat import without duplication, updated counts, missing values, pause,
  filtered and escaped HTML, archived task retention, failure atomicity,
  account-mixing protection, previous snapshot preservation and POST rejection.
- Berlin logical-day/reset handling, Rest mode, timestamp parsing, persistent DB
  and additive migration from the old schema; empty view and filter validation.
- Existing Go regression tests and 33 existing Node tests.
- A clean patch apply check and binary build/smoke test are performed against
  the saved v0.2.2 archive, not the live system (see delivery summary).
- NixOS module evaluation/deployment and actual Habitica credentials are not
  tested here. Run the above build and inspection on serversaurus.

Next phase (not included): locally created habits with explicit tracking,
optional targets, editable pauses in the UI and a weekly report. Habitica remains
the source of truth for this read-only first phase.
