# Scriptorium 0.2.2 – Tomorrow preparation

## Install safely on serversaurus

This is an incremental upgrade of the distributed v0.2.1 source to v0.2.2.
It does not install a second instance, copy credentials, replace the database,
change the existing instance ID or alter the selected calendar sources.

On ankylosaurus (adjust the download location if necessary):

```sh
unzip Scriptorium-v0.2.2.zip
scp -r Scriptorium-v0.2.2 mili@100.104.1.11:~/
ssh -t mili@100.104.1.11 'sudo -v && bash ~/Scriptorium-v0.2.2/install-serversaurus.sh && sudo systemctl start scriptorium-tomorrow.service && journalctl -u scriptorium-tomorrow.service -n 40 --no-pager'
```

The installer stages only manifest-listed source files after checking the exact
old or new SHA-256 for each changed file. It stops on local conflicts. It
preserves the host-specific module except for the package version and, if absent,
the normal Go/Node test hook. It runs the NixOS build with tests and an isolated
binary/SQLite/HTTP smoke test before touching the running service. It requires
both current and evening sync units to be in preview mode. It then backs up the
database directory on the mounted /srv/data disk, performs test activation,
checks the running dashboard, and persists the new system configuration.

No live Habitica writes are performed by the installation. The manual start
above fetches calendars and reads Habitica, then records only a preview locally.
The installation does not assume that calendar content exists or has refreshed.

## Review and enable real preparation

Visit https://serversaurus.tail104fec.ts.net/#tomorrow (Today dashboard, Tomorrow
section). The log should show the next Berlin date, dry run: true, the events
and proposed creates/updates. Zero events is a valid result if neither the
claude nor the configured Lernblöcke feed contains eligible events on that date.

Only after checking that the date, event titles and proposed changes are correct,
edit the existing host module on serversaurus:

```sh
cd ~/.dotfiles
nvim hosts/serversaurus/nixos/scriptorium.nix
```

Inside the existing services.scriptorium attribute set, add:

```nix
tomorrow.apply = true;
```

Then run:

```sh
sudo nixos-rebuild switch --flake .#serversaurus
sudo systemctl start scriptorium-tomorrow.service
journalctl -u scriptorium-tomorrow.service -n 40 --no-pager
systemctl list-timers --all | grep scriptorium
```

This is the explicit opt-in to real writes, including future scheduled runs.
The same-day sync retains its existing apply setting independently; it is
currently preview-only. To return to previews, remove the option above or set
it to false and rebuild. To disable the evening service and timer entirely,
set tomorrow.enable = false. Timer: daily 20:05 Europe/Berlin; Persistent=false
(no catch-up on boot after a missed schedule); no OnBootSec. The 19:50 timer,
other timers and Fennix briefings remain unchanged.

## CLI and invariants

```sh
scriptorium sync -config /path/to/config.json -tomorrow
# -apply is explicit; only use after reviewing the preview.
scriptorium sync -config /path/to/config.json -tomorrow -apply
```

On serversaurus use the systemd unit rather than the bare CLI because
LoadCredential supplies the existing private credentials. Tomorrow is a civil
date in Europe/Berlin, not 24 hours after now. The same day and identical
calendar occurrence have the same deterministic ownership marker and task ID
whether planned in the evening or in the morning. The shared sync file lock
prevents concurrent sync/migration. Existing completed tasks and checklist
item IDs/state are preserved by the existing planner and write verification.
Both calendar feeds use the same target date and the existing cross-feed
deduplication. A same-date, same-title/time owned task with a different key is treated as an ambiguous source change and blocks creation rather than being adopted. No stale deletion or legacy migration is allowed with -tomorrow.
Legacy migration remains explicitly confirmed and today-only.

The new SQLite tomorrow_snapshot table is additive. Current-day snapshot,
archive, notebook and calendar context are separate. A preview is not a
completed day's history and is never promoted into today's snapshot.
Kompass API has additive optional tomorrowSnapshot fields. The dashboard hides
expired or wrong-date future snapshots. Both preview and apply record status;
if a remote request fails, inspect the log and preview again. Writes are not
transactional across Habitica tasks; the existing planner verifies individual
task identity and completion before updates.

Notes now include the Berlin calendar date as well as time. Existing eligible
owned open tasks may receive a notes-only update on an apply run when their
old notes lack the date. This is not a Habitica due-date or notification
feature. Tasks become visible as soon as the evening write runs. Events that
were removed, moved to a different date, or had their identity changed are not
automatically deleted; inspect old tasks manually. A failed or interrupted run
may need a new preview before applying again. Dates on manual invocation are
always relative to the moment the run starts, even after midnight.

## Rollback

A source backup is printed by the installer, and a private production data
backup is placed under /srv/data/scriptorium-backups/. The previous system
generation can be reactivated with standard NixOS rollback. The SQLite schema
addition is backward-compatible: the old version ignores the new table.
Do not restore an older full database just to downgrade the code, since that
could erase newly recorded notes. Only restore a database backup if needed
after stopping all Scriptorium jobs and preserving the newer database.
Rolling back software does not undo remote Habitica writes.

See TEST-RESULTS-v0.2.2.txt for the verification status.
