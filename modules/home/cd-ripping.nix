{
  pkgs,
  config,
  ...
}: {
  home.packages = with pkgs; [
    whipper
    picard
    cdrkit
    xorriso
    cdrdao
    cdparanoia
  ];

  xdg.configFile."whipper/whipper.conf".text = ''
    [whipper.cd.rip]
    output_directory = ${config.home.homeDirectory}/Musik/CD-Rips
    track_template = %%A/%%d (%%y)/%%t %%n
    disc_template = %%A/%%d (%%y)/%%A - %%d
  '';
}
