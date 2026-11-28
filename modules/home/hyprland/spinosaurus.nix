{...}: {
  wayland.windowManager.hyprland.settings = {
    env = [
      "AQ_DRM_DEVICES,/dev/dri/igpu"
      "__EGL_VENDOR_LIBRARY_FILENAMES,/run/opengl-driver/share/glvnd/egl_vendor.d/50_mesa.json"
    ];
    monitor = [
      ",preferred,auto,1"
    ];

    input = {
      kb_layout = "de";
      kb_variant = "neo_qwertz";
      follow_mouse = 1;
      touchpad = {
        natural_scroll = false;
      };
    };
  };
}
