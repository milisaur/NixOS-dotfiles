**v0.3.0:** See [HABITS.md](HABITS.md) for the read-only Habit Observatory, its data semantics and upgrade instructions.

**v0.2.2:** See [TOMORROW.md](TOMORROW.md) for next-day preparation, separate snapshots and explicit write opt-in.

# Scriptorium · v0.1.1

Existing installation? **Read [UPGRADE.md](UPGRADE.md) before extracting this archive.** Use the companion patch, not a clean install.

A private, read-only daily dashboard and safe one-way calendar-to-Habitica synchronizer for a NixOS homeserver. Google Calendar and Habitica remain the source of truth. No AI service, new task database, Basics, Combo, or gamification engine.

## Try it immediately (demo, no credentials)

Requires Go 1.23+ (tested with Go 1.24.2), a C compiler (SQLite uses CGO), and Linux. All Go dependencies and HTMX are included; no downloading dependencies is necessary. Extract the ZIP, then:

```sh
cd scriptorium
cp config.example.json config.json
go build -mod=vendor -buildvcs=false -o scriptorium .
./scriptorium demo -config config.json
./scriptorium serve -config config.json
```

Open http://127.0.0.1:8787. The demo contains fictional events and character stats, clearly labelled. Use a separate database for real data (e.g. change `database` in config.json to `./data/live.db`). Stop the server with Ctrl+C.

The dashboard is English, responsive and does not contact external services from the browser. Its Refresh view button reloads the most recent local snapshot; it does not initiate network synchronization.

## Real integration

1. Choose a stable unique installation ID (e.g. run `cat /proc/sys/kernel/random/uuid`) and set `instance` in config.json. Do not change it after the first applied sync.
2. In Google Calendar, open the **claude** calendar's Settings and sharing → Integrate calendar → Secret address in iCal format. Copy the secret into a private file. This URL gives read access to your calendar; never commit or share it.
3. In Habitica Settings → API, get the User ID and API Token. Create the tags named exactly `📅 Kalender` and `⚡ Quest` if they do not exist, or set the exact existing names in the config.
4. For the local CLI, create files using your editor (no secrets in command history):

```sh
umask 077
mkdir -p secrets
chmod 700 secrets
touch secrets/calendar-url secrets/habitica-user secrets/habitica-key
chmod 600 secrets/*
```

Each file contains just its corresponding value on one line. config.example.json points to these files. Do not put secret values in JSON, a Nix expression, or a repository.
5. Run a dry-run and inspect the dashboard:

```sh
./scriptorium sync -config config.json
./scriptorium serve -config config.json
```

The sync fetches Google Calendar and Habitica, computes the actions and stores a private SQLite snapshot. It makes **zero remote writes**. Preview shows create/update/delete actions (deletions are not even planned unless explicitly requested).
6. After reviewing, apply:

```sh
./scriptorium sync -config config.json --apply
```

Inspect the tasks in Habitica. Repeat the dry-run: unchanged events should produce no actions. Completed tasks must remain completed. For guarded stale-task cleanup, review a deletion-inclusive preview before applying:

```sh
./scriptorium sync -config config.json --delete-stale
./scriptorium sync -config config.json --delete-stale --apply
```

The apply command recalculates the plan from fresh data, so new changes can appear between preview and apply. No public write endpoint is exposed. If the first run encounters a conflict or old automation-generated tasks, inspect them manually; Scriptorium never adopts or deletes tasks made by Claude during ordinary sync. An explicitly confirmed checklist migration is available; see UPGRADE.md.

## NixOS homeserver

The flake exports a package for x86_64-linux and aarch64-linux and a native NixOS module. Nix is not installed in the development environment; the flake/module have not been evaluated or deployed there. The Go package and vendored dependencies are tested independently. First, on NixOS, generate the lock file and verify:

```sh
cd /absolute/path/to/scriptorium
nix flake lock
nix build
nix flake check
```

Commit the resulting flake.lock along with the project if using Git. With an existing system flake, add an input:

```nix
inputs.scriptorium.url = "path:/absolute/path/to/scriptorium";
```

Add `inputs.scriptorium.nixosModules.default` to the NixOS host's modules, then configure:

```nix
services.scriptorium = {
  enable = true;
  instance = "mili-library-01"; # choose a unique stable ID
  calendarURLFile = "/run/secrets/scriptorium-calendar-url";
  habiticaUserFile = "/run/secrets/scriptorium-habitica-user";
  habiticaKeyFile = "/run/secrets/scriptorium-habitica-key";
  apply = false;
  deleteStale = false;
};
```

Use sops-nix/agenix to provide those runtime files, or use root-owned 0600 files under /etc/scriptorium-secrets and change the paths. Use quoted strings (not Nix path literals). systemd LoadCredential reads these files; the dashboard service never receives credentials. The database lives in /var/lib/scriptorium with a dedicated service user and private state directory.

Apply your configuration using your existing rebuild workflow, then:

```sh
sudo systemctl start scriptorium-sync.service
sudo journalctl -u scriptorium-sync.service -n 50 --no-pager
systemctl status scriptorium.service
systemctl list-timers scriptorium-sync.timer
```

After you have inspected successful previews, set `apply = true` and rebuild. Leave deleteStale false initially. If you later enable deleteStale, the timer can perform guarded stale deletions unattended, so make that choice deliberately. Disable the timer with `timer.enable = false` if needed.

Schedule (Europe/Berlin): 05:50, 12:50, 14:50, 19:50. Persistent=true makes up a missed run on boot (one activation, not every missed timestamp). The timer and manual commands should use the same database; an exclusive local file lock prevents simultaneous syncs.

### Private access over VPN

The server only listens on loopback; non-loopback configuration is rejected. No firewall ports are opened. Initially use an SSH local forward to the homeserver via your private VPN:

```sh
ssh -N -L 8787:127.0.0.1:8787 YOUR_USER@YOUR_VPN_HOST
```

Then open http://127.0.0.1:8787 on that device. For Tailscale users, you can optionally use private Tailscale Serve as an HTTPS proxy to localhost:8787, restricted by your tailnet access policy. Do not use Funnel or any public reverse proxy. For WireGuard, use an authenticated private reverse proxy or SSH forwarding. The dashboard has no independent login; do not expose it to untrusted machines or users. Verify VPN ACLs before enabling a proxy.

## Synchronization rules

- Reads the single configured iCal feed. Selects events **starting today** in Europe/Berlin; does not include overnight events that started yesterday. Skips all-day, cancelled, titles containing '(optional)', configured exact meal titles (case-insensitive).
- Supports standard RRULE recurrence, RDATE and EXDATE, recurring instance overrides, folded lines, UTC/TZID/floating times. Uses the Go IANA timezone database. The importer deliberately rejects unsupported custom timezone IDs, DURATION, recurrence ranges (THISANDFUTURE), high-frequency rules, period RDATE and malformed feeds rather than guessing. It does not implement arbitrary RFC 5545 extensions.
- Each event becomes a To-do with its title, a bold time line, and description prose without duplicated checklist lines. Markdown checkboxes, bullets and numbered items become checklist entries. Uppercase X is accepted; new checked entries are imported as checked, but existing Habitica completion states always win on normal sync. Basic Google HTML line breaks and lists are supported; arbitrary rich text is not fully parsed. QUEST in the description adds the configured Quest tag.
- Owned tasks are identified by a deterministic UUID derived from the installation ID, date and event identity, an exact versioned notes marker, task type, and Calendar tag. The compact v2 marker at the bottom of notes retains the complete event hash and date; the old first-line v1 marker is recognized. Existing task UUIDs are unchanged and unfinished tasks transition in place. Update/delete require all conditions. The managed title/notes/Quest tag follow Calendar; other tags and existing checklist items/check states are retained. Removed description bullets are intentionally not removed from existing checklists. Dry-run and applied sync print readable title, notes, tag and checklist changes (including private content, so keep terminal output and service logs private). The dashboard displays these diffs too.
- Existing completed To-dos, manually created tasks and previous days' tasks are not changed or deleted. New tasks use a client-assigned UUID; each requested remote mutation is preceded by a fresh task lookup to check for collisions/concurrent edits. This reduces but cannot entirely eliminate a race between GET and PUT/DELETE; Habitica does not provide a transactional sync here.
- Deletion requires explicit opt-in, affects only unfinished owned tasks from the current date, is blocked for an empty eligible event set or over five deletions, and runs after creates/updates. Previous days' unfinished tasks can remain in Habitica; review them manually.
- Dry-run is default. Requests are paced at least 2.1 seconds apart; on authorization failure or any unsuccessful request, processing stops. No automated retry of uncertain writes. A partial apply can have succeeded for earlier tasks; inspect the remote state and rerun dry-run. The completed task query returns the 30 most recent completions; direct lookups prevent recreating older completed tasks, but a missing completion can block a whole run for inspection.
- Explicit migration can transfer checklist entries and checked states from a personal Calendar-tagged legacy task to an existing unfinished current-event Scriptorium task. It never changes or deletes the source. A separate confirmation token binds the live preview; source and target are rechecked and checklist writes verified.
- No Google Calendar writes. Later planning changes must have separate authenticated write access and explicit confirmation before moving/deleting events.

## Operational notes

The database stores snapshots of real calendar descriptions and Habitica task data. Treat it as private, protect backups, and do not share it publicly. Back up via SQLite's online backup facility or stop both services before copying the complete state directory. Do not sync a live SQLite file through Nextcloud. Preview can run without any separate AI API. No data is exported to ChatGPT.

This v0.1 leaves daily-mode rules, check-ins, journal, learning plans and Nextcloud export for later. It is not a complete replacement for the original daily assistant yet. No live user credentials are supplied or required for demo mode.

## Development & tests

```sh
go test -mod=vendor -v ./...
go vet -mod=vendor ./...
go build -mod=vendor -buildvcs=false .
```

See TEST-RESULTS.txt for actual test output and known untested steps. Upstream Habitica documentation: https://apidoc.habitica.com/. API details checked against Habitica's publicly available server source; the real service has not been called. Dependencies: go-sqlite3, rrule-go, and HTMX (licenses included in vendor and web).
