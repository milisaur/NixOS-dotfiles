{
  pkgs,
  lib,
  ...
}: let
  p = import ../palette.nix;
  hex = lib.removePrefix "#";
in {
  home.packages = [
    (pkgs.writeShellScriptBin "scratchpad-toggle" ''
      if hyprctl clients | grep -q "class: scratchpad"; then
        hyprctl dispatch togglespecialworkspace scratchpad
      else
        kitty --class scratchpad --title scratchpad
      fi
    '')
  ];

  xdg.portal.extraPortals = [pkgs.xdg-desktop-portal-gtk];

  wayland.windowManager.hyprland = {
    enable = true;
    configType = "hyprlang";

    settings = {
      "$mod" = "SUPER";
      device = {
        name = "ugreen-receiver--mouse";
        natural_scroll = true;
      };
      env = [
        "XCURSOR_THEME,Adwaita"
        "XCURSOR_SIZE,24"
      ];

      exec-once = [
        "waybar"
        "mako"
        "nm-applet --indicator"
        "hyprpaper"
        "wallpaper-control restore"
        "hypridle"
        "gnome-keyring-daemon --start --components=secrets"
      ];

      misc = {
        disable_hyprland_logo = true;
      };

      windowrule = [
        "match:class ^(pavucontrol)$, float true"
        "match:class ^(nm-connection-editor)$, float true"

        "match:class ^(xdg-desktop-portal-gtk)$, float true, size 60% 70%, center true"
        "match:title ^(Open File|Open Files|Open Folder|Save File|Save As|Select.*|File Upload|Datei öffnen|Dateien öffnen|Datei speichern|Speichern unter|Ordner auswählen).*$, float true, size 60% 70%, center true"

        "match:class ^(Mars)$, float true, center true, size 1400 900"

        "match:class ^(scratchpad)$, workspace special:scratchpad silent, float true, size 1200 700, center true"
      ];

      general = {
        layout = "dwindle";
        "col.active_border" = "rgb(${hex p.accent}) rgb(${hex p.accentLight}) 45deg";
        "col.inactive_border" = "rgb(${hex p.overlay})";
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

      bind = [
        "$mod SHIFT, x, exec, hyprctl dispatch exit"
        "$mod, Q, exec, kitty"
        "$mod, C, killactive"
        "$mod SHIFT, Q, exec, powermenu"
        "$mod, R, exec, rofi -show drun"

        "$mod, E, exec, kitty -e yazi"

        "$mod, V, exec, vivaldi"
        "$mod, D, exec, thunar"

        "$mod, T, exec, scratchpad-toggle"

        "$mod, M, exec, hyprlock"

        "$mod, N, exec, hyprctl hyprsunset identity"
        "$mod SHIFT, N, exec, systemctl --user restart hyprsunset.service"

        "$mod, F, fullscreen"
        "$mod SHIFT, V, togglefloating"

        "$mod, F9, exec, makoctl mode -t do-not-disturb && pkill -RTMIN+8 waybar"

        ",Print, exec, grim -g \"$(slurp)\" - | wl-copy"
        "SHIFT, Print, exec, sh -c 'mkdir -p ~/Pictures/Screenshots && grim -g \"$(slurp)\" ~/Pictures/Screenshots/$(date +%Y-%m-%d_%H-%M-%S).png'"
        ",Insert, exec, sh -c 'mkdir -p ~/Pictures/Screenshots && grim ~/Pictures/Screenshots/$(date +%Y-%m-%d_%H-%M-%S).png'"

        "$mod, W, exec, wallpaper-control next"
        "$mod SHIFT, W, exec, wallpaper-control previous"
        "$mod CTRL, W, exec, wallpaper-control random"

        "$mod, F9, exec, makoctl mode -t do-not-disturb"

        "$mod, h, movefocus, l"
        "$mod, l, movefocus, r"
        "$mod, k, movefocus, u"
        "$mod, j, movefocus, d"

        "$mod, left, movefocus, l"
        "$mod, right, movefocus, r"
        "$mod, up, movefocus, u"
        "$mod, down, movefocus, d"

        "$mod SHIFT, h, movewindow, l"
        "$mod SHIFT, l, movewindow, r"
        "$mod SHIFT, k, movewindow, u"
        "$mod SHIFT, j, movewindow, d"

        "$mod, 1, workspace, 1"
        "$mod, 2, workspace, 2"
        "$mod, 3, workspace, 3"
        "$mod, 4, workspace, 4"
        "$mod, 5, workspace, 5"
        "$mod, 6, workspace, 6"
        "$mod, 7, workspace, 7"
        "$mod, 8, workspace, 8"
        "$mod, 9, workspace, 9"
        "$mod, 0, workspace, 10"

        "$mod SHIFT, 1, movetoworkspace, 1"
        "$mod SHIFT, 2, movetoworkspace, 2"
        "$mod SHIFT, 3, movetoworkspace, 3"
        "$mod SHIFT, 4, movetoworkspace, 4"
        "$mod SHIFT, 5, movetoworkspace, 5"
        "$mod SHIFT, 6, movetoworkspace, 6"
        "$mod SHIFT, 7, movetoworkspace, 7"
        "$mod SHIFT, 8, movetoworkspace, 8"
        "$mod SHIFT, 9, movetoworkspace, 9"
        "$mod SHIFT, 0, movetoworkspace, 10"

        "$mod, S, togglespecialworkspace, magic"
        "$mod SHIFT, S, movetoworkspace, special:magic"

        # Corsair K55 G1–G6
        ", code:191, exec, wtype '['"
        ", code:192, exec, wtype ']'"
        ", code:193, exec, wtype '{'"
        ", code:194, exec, wtype '}'"
        ", code:195, exec, wtype '\\'"
        ", code:196, exec, wtype '|'"
      ];

      bindel = [
        ",XF86AudioRaiseVolume, exec, wpctl set-volume -l 1 @DEFAULT_AUDIO_SINK@ 5%+"
        ",XF86AudioLowerVolume, exec, wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%-"
        ",XF86AudioMute, exec, wpctl set-mute @DEFAULT_AUDIO_SINK@ toggle"
        ",XF86AudioMicMute, exec, wpctl set-mute @DEFAULT_AUDIO_SOURCE@ toggle"
        ",XF86MonBrightnessUp, exec, brightnessctl -e4 -n2 set 5%+"
        ",XF86MonBrightnessDown, exec, brightnessctl -e4 -n2 set 5%-"
      ];

      bindl = [
        ",XF86AudioNext, exec, playerctl next"
        ",XF86AudioPause, exec, playerctl play-pause"
        ",XF86AudioPlay, exec, playerctl play-pause"
        ",XF86AudioPrev, exec, playerctl previous"
      ];

      bindm = [
        "$mod, mouse:272, movewindow"
        "$mod, mouse:273, resizewindow"
      ];
    };
  };
}
