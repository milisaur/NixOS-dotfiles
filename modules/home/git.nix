{pkgs, ...}: let
  ghHelper = [
    ""
    "!${pkgs.gh}/bin/gh auth git-credential"
  ];
in {
  programs.ssh = {
    enable = true;
    enableDefaultConfig = false;
    settings = {
      "github.com" = {
        IdentityFile = "~/.ssh/id_ed25519";
        IdentitiesOnly = true;
      };
      "github-zweit" = {
        HostName = "github.com";
        User = "git";
        IdentityFile = "~/.ssh/github_zweit";
        IdentitiesOnly = true;
      };
      "github-dritt" = {
        HostName = "github.com";
        User = "git";
        IdentityFile = "~/.ssh/github_dritt";
        IdentitiesOnly = true;
      };
    };
  };

  programs.git = {
    enable = true;
    settings = {
      user = {
        name = "milisaur";
        email = "milisaur@proton.me";
        signingkey = "8E13B6162A284C54";
      };
      commit.gpgsign = true;
      tag.gpgSign = true;
      pull.rebase = true;
      credential."https://github.com".helper = ghHelper;
      credential."https://gist.github.com".helper = ghHelper;
    };
    includes = [
      {
        condition = "hasconfig:remote.*.url:git@github-zweit:*/**";
        path = "~/.config/git/zweit";
      }
      {
        condition = "hasconfig:remote.*.url:git@github-dritt:*/**";
        path = "~/.config/git/dritt";
      }
      {
        condition = "gitdir:~/git/zweit/";
        path = "~/.config/git/zweit";
      }
      {
        condition = "gitdir:~/git/dritt/";
        path = "~/.config/git/dritt";
      }
    ];
  };
}
