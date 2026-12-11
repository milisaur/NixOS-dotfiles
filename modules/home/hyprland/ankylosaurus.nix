{lib, ...}: {
  wayland.windowManager.hyprland.settings = {
    monitor = [
      "desc:BNQ BenQ GL2780 ET24L00712SL0,1920x1080@60,0x0,1"
      "desc:HP Inc. HP 27o 3CQ8261R5J,1920x1080@60,1920x0,1"
      "desc:Samsung Electric Company S24F350 H4ZM906642,1920x1080@60,3840x0,1"
      ",preferred,auto,1"
    ];

    workspace = [
      "1, monitor:desc:BNQ BenQ GL2780 ET24L00712SL0, default:true"
      "2, monitor:desc:HP Inc. HP 27o 3CQ8261R5J, default:true"
      "3, monitor:desc:Samsung Electric Company S24F350 H4ZM906642, default:true"
      "11, monitor:desc:BNQ BenQ GL2780 ET24L00712SL0"
      "12, monitor:desc:HP Inc. HP 27o 3CQ8261R5J"
      "13, monitor:desc:Samsung Electric Company S24F350 H4ZM906642"
    ];

    input = {
      kb_layout = "de";
      kb_variant = "neo_qwertz";
      follow_mouse = 1;
    };

    exec-once = lib.mkAfter [
      "ckb-next -b"
    ];
  };
}
