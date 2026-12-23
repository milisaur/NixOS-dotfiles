# Calendar sources (0.2.1)

The existing claude feed stays in its configured runtime credential. Additional
feeds are private files, not Nix options or browser inputs. On serversaurus run
the included configure-calendar-sources.sh after installing the upgrade.

| Calendar | Compass | Habitica |
|---|---|---|
| claude | read-only | existing sync |
| Lernblöcke | read-only | same eligible timed-event sync |
| Me | read-only | no writes |
| Birthdays | read-only if a feed exists | no writes |
| M+I | read-only | no writes |
| M3b | read-only | no writes |
| Routinen | read-only | no writes |
| Tasks | read-only if a feed exists | no writes |

Google Calendar's setting is "Secret address in iCal format", under the
individual calendar's Integrate calendar section. Use it only on your own
server; never paste it into ChatGPT, Git, an issue, or a terminal command.
Some special calendars (notably Tasks) may not provide a private iCal URL.
Skip those in the helper; they remain visibly unconnected. A separate
Google API/OAuth integration would be needed where no feed is available.

Compass refreshes independently every 30 minutes. It displays the current
day and the next seven days, including all-day and multi-day events.
Only eligible same-day timed events are proposed as plan items; review
before confirming. The reader also archives observed current-day events
for weekly reports; historical days before this upgrade cannot be
reconstructed automatically. Partial or failed feeds are not proof that
a day is free.

Only claude and Lernblöcke participate in the existing Habitica synchronization.
The existing claude ownership keys are unchanged. Lernblöcke uses independent
deterministic event identities; identical title/time copies in claude take
precedence in the remote sync. Failed configured Lernblöcke imports stop
the sync before any remote writes. Stale deletion is disabled in
multi-calendar mode. The installation does **not** enable Habitica writes;
the existing NixOS apply setting still governs them. Review a dry-run first.
The existing automatic Fennix briefings stay exactly as they are.

Troubleshooting:
  systemctl status scriptorium-context.timer
  sudo journalctl -u scriptorium-context.service -n 25 --no-pager
  sudo systemctl start scriptorium-context.service

The source status list in Compass > Calendar shows ready, stale, failed,
or unconnected. The context service does not receive Habitica credentials
and never modifies Calendar, Habitica, or the confirmed local plan.

Limitations: iCal is not a general Google Tasks API, and special or
restricted calendars without private URLs cannot be connected here.
The parser still rejects unsupported calendar constructs such as DURATION
and ranged recurrence exceptions rather than silently pretending an import
succeeded. Historical reports describe imported data, not a complete record.
