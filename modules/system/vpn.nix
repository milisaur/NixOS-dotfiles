{pkgs, ...}: {
  environment.systemPackages = with pkgs; [
    proton-vpn
    proton-vpn-cli
  ];

  networking.firewall.checkReversePath = "loose";
}
