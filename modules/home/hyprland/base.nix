{
  pkgs,
  lib,
  ...
}: let
  p = import ../palette.nix;
  hex = lib.removePrefix "#";
in {
  imports = [./unimodus.nix];
  home.packages = [
    (pkgs.writeShellScriptBin "scratchpad-toggle" ''
      if hyprctl clients | grep -q "class: scratchpad"; then
        hyprctl dispatch 'hl.dsp.workspace.toggle_special("scratchpad")'
      else
        kitty --class scratchpad --title scratchpad
      fi
    '')
  ];

  xdg.portal.extraPortals = [pkgs.xdg-desktop-portal-gtk];

  wayland.windowManager.hyprland = {
    enable = true;
    configType = "lua";

    settings = {
      config = {
        general = {
          layout = "dwindle";
          col = {
            active_border = {
              colors = ["rgb(${hex p.accent})" "rgb(${hex p.accentLight})"];
              angle = 45;
            };
            inactive_border = "rgb(${hex p.overlay})";
          };
          gaps_in = p.gap.inner;
          gaps_out = p.gap.outer;
          border_size = p.border;
        };

        decoration = {
          rounding = 8;
        };

        dwindle = {
          preserve_split = true;
        };

        misc = {
          disable_hyprland_logo = true;
        };
      };

      device = {
        name = "ugreen-receiver--mouse";
        natural_scroll = true;
      };

      env = [
        {_args = ["XCURSOR_THEME" "Adwaita"];}
        {_args = ["XCURSOR_SIZE" "24"];}
      ];

      window_rule = [
        {
          match.class = "^(pavucontrol)$";
          float = true;
        }
        {
          match.class = "^(nm-connection-editor)$";
          float = true;
        }
        {
          match.class = "^(xdg-desktop-portal-gtk)$";
          float = true;
          size = "monitor_w*0.6 monitor_h*0.7";
          center = true;
        }
        {
          match.title = "^(Open File|Open Files|Open Folder|Save File|Save As|Select.*|File Upload|Datei öffnen|Dateien öffnen|Datei speichern|Speichern unter|Ordner auswählen).*$";
          float = true;
          size = "monitor_w*0.6 monitor_h*0.7";
          center = true;
        }
        {
          match.class = "^(Mars)$";
          float = true;
          center = true;
          size = "1400 900";
        }
        {
          match.class = "^(scratchpad)$";
          workspace = "special:scratchpad silent";
          float = true;
          size = "1200 700";
          center = true;
        }
      ];
    };

    extraConfig = ''
      hl.on("hyprland.start", function()
        hl.exec_cmd("waybar")
        hl.exec_cmd("mako")
        hl.exec_cmd("nm-applet --indicator")
        hl.exec_cmd("hyprpaper")
        hl.exec_cmd("wallpaper-control restore")
        hl.exec_cmd("hypridle")
        hl.exec_cmd("gnome-keyring-daemon --start --components=secrets")
      end)

      hl.bind("SUPER + SHIFT + x", hl.dsp.exit())
      hl.bind("SUPER + Q", hl.dsp.exec_cmd("kitty"))
      hl.bind("SUPER + C", hl.dsp.window.close())
      hl.bind("SUPER + SHIFT + Q", hl.dsp.exec_cmd("powermenu"))
      hl.bind("SUPER + R", hl.dsp.exec_cmd("rofi -show drun"))

      hl.bind("SUPER + E", hl.dsp.exec_cmd("kitty -e yazi"))

      hl.bind("SUPER + V", hl.dsp.exec_cmd("vivaldi"))
      hl.bind("SUPER + D", hl.dsp.exec_cmd("thunar"))

      hl.bind("SUPER + T", hl.dsp.exec_cmd("scratchpad-toggle"))

      hl.bind("SUPER + M", hl.dsp.exec_cmd("hyprlock"))

      hl.bind("SUPER + N", hl.dsp.exec_cmd("hyprctl hyprsunset identity"))
      hl.bind("SUPER + SHIFT + N", hl.dsp.exec_cmd("systemctl --user restart hyprsunset.service"))

      hl.bind("SUPER + F", hl.dsp.window.fullscreen())
      hl.bind("SUPER + SHIFT + V", hl.dsp.window.float({ action = "toggle" }))

      hl.bind("SUPER + F9", hl.dsp.exec_cmd("makoctl mode -t do-not-disturb && pkill -RTMIN+8 waybar"))

      hl.bind("Print", hl.dsp.exec_cmd([[grim -g "$(slurp)" - | wl-copy]]))
      hl.bind("SHIFT + Print", hl.dsp.exec_cmd([[sh -c 'mkdir -p ~/Pictures/Screenshots && grim -g "$(slurp)" ~/Pictures/Screenshots/$(date +%Y-%m-%d_%H-%M-%S).png']]))
      hl.bind("Insert", hl.dsp.exec_cmd([[sh -c 'mkdir -p ~/Pictures/Screenshots && grim ~/Pictures/Screenshots/$(date +%Y-%m-%d_%H-%M-%S).png']]))

      hl.bind("SUPER + W", hl.dsp.exec_cmd("wallpaper-control next"))
      hl.bind("SUPER + SHIFT + W", hl.dsp.exec_cmd("wallpaper-control previous"))
      hl.bind("SUPER + CTRL + W", hl.dsp.exec_cmd("wallpaper-control random"))

      hl.bind("SUPER + h", hl.dsp.focus({ direction = "left" }))
      hl.bind("SUPER + l", hl.dsp.focus({ direction = "right" }))
      hl.bind("SUPER + k", hl.dsp.focus({ direction = "up" }))
      hl.bind("SUPER + j", hl.dsp.focus({ direction = "down" }))

      hl.bind("SUPER + left", hl.dsp.focus({ direction = "left" }))
      hl.bind("SUPER + right", hl.dsp.focus({ direction = "right" }))
      hl.bind("SUPER + up", hl.dsp.focus({ direction = "up" }))
      hl.bind("SUPER + down", hl.dsp.focus({ direction = "down" }))

      hl.bind("SUPER + SHIFT + h", hl.dsp.window.move({ direction = "left" }))
      hl.bind("SUPER + SHIFT + l", hl.dsp.window.move({ direction = "right" }))
      hl.bind("SUPER + SHIFT + k", hl.dsp.window.move({ direction = "up" }))
      hl.bind("SUPER + SHIFT + j", hl.dsp.window.move({ direction = "down" }))

      hl.bind("SUPER + S", hl.dsp.workspace.toggle_special("magic"))
      hl.bind("SUPER + SHIFT + S", hl.dsp.window.move({ workspace = "special:magic" }))

      -- Corsair K55 G1–G6
      hl.bind("code:191", hl.dsp.exec_cmd("wtype '['"))
      hl.bind("code:192", hl.dsp.exec_cmd("wtype ']'"))
      hl.bind("code:193", hl.dsp.exec_cmd("wtype '{'"))
      hl.bind("code:194", hl.dsp.exec_cmd("wtype '}'"))
      hl.bind("code:195", hl.dsp.exec_cmd([[wtype '\']]))
      hl.bind("code:196", hl.dsp.exec_cmd("wtype '|'"))

      hl.bind("XF86AudioRaiseVolume", hl.dsp.exec_cmd("wpctl set-volume -l 1 @DEFAULT_AUDIO_SINK@ 5%+"), { locked = true, repeating = true })
      hl.bind("XF86AudioLowerVolume", hl.dsp.exec_cmd("wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%-"), { locked = true, repeating = true })
      hl.bind("XF86AudioMute", hl.dsp.exec_cmd("wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle"), { locked = true, repeating = true })
      hl.bind("XF86AudioMicMute", hl.dsp.exec_cmd("wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle"), { locked = true, repeating = true })
      hl.bind("XF86MonBrightnessUp", hl.dsp.exec_cmd("brightnessctl -e4 -n2 set 5%+"), { locked = true, repeating = true })
      hl.bind("XF86MonBrightnessDown", hl.dsp.exec_cmd("brightnessctl -e4 -n2 set 5%-"), { locked = true, repeating = true })

      hl.bind("XF86AudioNext", hl.dsp.exec_cmd("playerctl next"), { locked = true })
      hl.bind("XF86AudioPause", hl.dsp.exec_cmd("playerctl play-pause"), { locked = true })
      hl.bind("XF86AudioPlay", hl.dsp.exec_cmd("playerctl play-pause"), { locked = true })
      hl.bind("XF86AudioPrev", hl.dsp.exec_cmd("playerctl previous"), { locked = true })

      hl.bind("SUPER + mouse:272", hl.dsp.window.drag(), { mouse = true })
      hl.bind("SUPER + mouse:273", hl.dsp.window.resize(), { mouse = true })
    '';
  };
}
