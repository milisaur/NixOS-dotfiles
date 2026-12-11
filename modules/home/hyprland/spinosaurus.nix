{...}: {
  wayland.windowManager.hyprland.settings = {
    env = [
      {_args = ["AQ_DRM_DEVICES" "/dev/dri/igpu"];}
      {_args = ["__EGL_VENDOR_LIBRARY_FILENAMES" "/run/opengl-driver/share/glvnd/egl_vendor.d/50_mesa.json"];}
    ];

    monitor = [
      {
        output = "";
        mode = "preferred";
        position = "auto";
        scale = "1";
      }
    ];

    config.input = {
      kb_layout = "de";
      kb_variant = "neo_qwertz";
      follow_mouse = 1;
      touchpad = {
        natural_scroll = false;
      };
    };
  };
}
