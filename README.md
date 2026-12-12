# NixOS-dotfiles

My NixOS configuration for four machines, built with flakes and Home Manager.

System and user config live in one repo. Everything shared is a module, and each host only imports what it needs.

## Project Status

In daily use and changing all the time. It is built for my hardware, so it will not work anywhere else without adjustments.

## Machines

All hosts are named after dinosaurs. `serversaurus` is the one that never sleeps. `compsognathus` is the smallest and the oldest.

| Host            | Purpose                                                       |
| --------------- | ------------------------------------------------------------- |
| `ankylosaurus`  | Gaming desktop. Four monitors, because three were not enough. |
| `spinosaurus`   | University and development laptop                             |
| `serversaurus`  | Home server for movies, shows and music. No monitor at all.   |
| `compsognathus` | Dell Latitude E6500 from 2008. Test machine, terminal only.   |

## Features

- Flakes with pinned inputs.
- Home Manager as a NixOS module, one rebuild for system and user.
- Shared modules, picked per host.
- Hyprland with Waybar, Rofi, Kitty and Mako.
- Neovim through Nixvim, with LSP, completion and debugging.
- One colour palette for every themed program. Currently orange. Very orange.
- Laptop power management, different on AC and on battery.
- Local LLM setup on the laptop with Ollama and Open WebUI.
- Headless home server with Jellyfin and hardware transcoding, reachable through Tailscale.
- Own packages for MARS, HADES, ASM-Simulator and Lumo.

## Installation

### Requirements

- NixOS with flakes enabled
- Git

Flakes are enabled in `configuration.nix`:

```nix
nix.settings.experimental-features = ["nix-command" "flakes"];
```

### Setup

Clone the repository:

```bash
git clone git@github.com:milisaur/NixOS-dotfiles.git ~/.dotfiles
cd ~/.dotfiles
```

For a new machine, copy one of the folders in `hosts/`, swap in your own `hardware-configuration.nix`, change the hostname in `configuration.nix` and add the host to `flake.nix`.

Rebuild:

```bash
sudo nixos-rebuild switch --flake .#<hostname>
```

## Usage

Stage and rebuild:

```bash
git add .
sudo nixos-rebuild switch --flake .#<hostname>
```

Commit when the rebuild went through:

```bash
git commit -m "message"
git push
```

New files have to be staged first, flakes only see tracked files.

Format:

```bash
nix fmt
```

The server and the test laptop have no desktop, they get rebuilt from another machine over SSH:

```bash
nixos-rebuild switch --flake .#serversaurus --target-host mili@serversaurus --sudo --ask-sudo-password
nixos-rebuild switch --flake .#compsognathus --target-host mili@compsognathus --sudo --ask-sudo-password --use-substitutes
```

## Project Structure

```text
NixOS-dotfiles/
├── assets/
├── hosts/
│   ├── ankylosaurus/
│   ├── compsognathus/
│   ├── serversaurus/
│   └── spinosaurus/
├── modules/
│   ├── home/
│   └── system/
├── pkgs/
├── flake.nix
├── flake.lock
├── README.md
└── LICENSE
```

| Path                             | Purpose                                            |
| -------------------------------- | -------------------------------------------------- |
| `flake.nix`                      | Entry point, inputs and one configuration per host |
| `hosts/<hostname>/nixos/`        | System and hardware configuration of a machine     |
| `hosts/<hostname>/home-manager/` | User configuration of a machine                    |
| `modules/system/`                | Shared NixOS modules                               |
| `modules/home/`                  | Shared Home Manager modules                        |
| `pkgs/`                          | Own packages                                       |
| `assets/`                        | Files the own packages need                        |

## Theming

Colours, font, gaps and radii are set once in `modules/home/palette.nix`. The themed modules import that file, so one changed value shows up everywhere after the next rebuild.

Wallpapers are not in the repo. They go in `~/.local/share/wallpapers/<hostname>/`, the lock screen image is `lock.png` (`lock.jpg` on `ankylosaurus`).

## Known Limitations

- Not plug-and-play.
- Hardware-specific values in several modules, like PCI bus IDs and monitor layouts.
- Some modules are still experimental.
- Keyboard layout is NeoQWERTZ. Good luck finding the brackets.
- The G-keys on my keyboard type brackets. Yes, on purpose.
- `compsognathus` has no UEFI, so it swaps the systemd-boot from `base.nix` for GRUB.

## License

MIT, see [LICENSE](LICENSE).
