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
    opus-tools
    lame
  ];

  xdg.configFile."whipper/whipper.conf".text = ''
    [whipper.cd.rip]
    output_directory = ${config.home.homeDirectory}/Musik/CD-Rips
    track_template = %%A/%%d (%%y)/%%t %%n
    disc_template = %%A/%%d (%%y)/%%A - %%d

    [drive:hp%20%20%20%20%20%20%3ACDDVDW%20GP70N%20%20%20%20%3ARR01]
    vendor = hp
    model = CDDVDW GP70N
    release = RR01
    defeats_cache = True
    read_offset = 6
  '';
}
