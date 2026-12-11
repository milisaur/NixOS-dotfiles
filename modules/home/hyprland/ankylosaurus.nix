{...}: {
  wayland.windowManager.hyprland = {
    settings = {
      monitor = [
        {
          output = "desc:BNQ BenQ GL2780 ET24L00712SL0";
          mode = "1920x1080@60";
          position = "0x0";
          scale = "1";
        }
        {
          output = "desc:HP Inc. HP 27o 3CQ8261R5J";
          mode = "1920x1080@60";
          position = "1920x0";
          scale = "1";
        }
        {
          output = "desc:Samsung Electric Company S24F350 H4ZM906642";
          mode = "1920x1080@60";
          position = "3840x0";
          scale = "1";
        }
        {
          output = "";
          mode = "preferred";
          position = "auto";
          scale = "1";
        }
      ];

      workspace_rule = [
        {
          workspace = "1";
          monitor = "desc:BNQ BenQ GL2780 ET24L00712SL0";
          default = true;
        }
        {
          workspace = "2";
          monitor = "desc:HP Inc. HP 27o 3CQ8261R5J";
          default = true;
        }
        {
          workspace = "3";
          monitor = "desc:Samsung Electric Company S24F350 H4ZM906642";
          default = true;
        }
        {
          workspace = "11";
          monitor = "desc:BNQ BenQ GL2780 ET24L00712SL0";
        }
        {
          workspace = "12";
          monitor = "desc:HP Inc. HP 27o 3CQ8261R5J";
        }
        {
          workspace = "13";
          monitor = "desc:Samsung Electric Company S24F350 H4ZM906642";
        }
      ];

      config.input = {
        kb_layout = "de";
        kb_variant = "neo_qwertz";
        follow_mouse = 1;
      };
    };

    extraConfig = ''
      hl.on("hyprland.start", function()
        hl.exec_cmd("ckb-next -b")
      end)
    '';
  };
}
