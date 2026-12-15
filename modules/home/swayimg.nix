{...}: let
  swayimg = ["swayimg.desktop"];
in {
  xdg.mimeApps = {
    enable = true;

    defaultApplications = {
      "image/png" = swayimg;
      "image/jpeg" = swayimg;
      "image/gif" = swayimg;
      "image/webp" = swayimg;
      "image/bmp" = swayimg;
      "image/tiff" = swayimg;
      "image/avif" = swayimg;
      "image/heic" = swayimg;
      "image/jxl" = swayimg;
      "image/svg+xml" = swayimg;
      "image/x-portable-anymap" = swayimg;
      "image/x-tga" = swayimg;
    };
  };
}
