{
  pkgs,
  config,
  ...
}: {
  home.packages = [pkgs.dosbox-staging];

  home.file."dos/.keep".text = "";

  xdg.configFile."dosbox/dosbox-staging.conf".text = ''
    [sblaster]
    sbtype = sb16
    sbbase = 220
    irq = 7
    dma = 1
    oplmode = auto

    [autoexec]
    keyb gr
    mount c ${config.home.homeDirectory}/dos
    c:
  '';
}
