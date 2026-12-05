self:
{ config, lib, pkgs, ... }:
let
  cfg = config.services.swarmseed;
  jsonFormat = pkgs.formats.json { };
  credPath = "/run/credentials/swarmseed.service/manifest-pass";
  effectiveSettings = lib.recursiveUpdate cfg.settings (
    lib.optionalAttrs (cfg.manifestPasswordFile != null) {
      manifest.password_file = credPath;
    }
  );
  configFile =
    if cfg.configFile != null
    then cfg.configFile
    else jsonFormat.generate "swarmseed-config.json" effectiveSettings;
in
{
  options.services.swarmseed = {
    enable = lib.mkEnableOption "swarm-seeder torrent seeder";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.swarmseed;
      defaultText = lib.literalExpression "swarm-seeder flake package for the host platform";
      description = "The swarmseed package to run.";
    };

    settings = lib.mkOption {
      type = jsonFormat.type;
      description = ''
        Contents of config.json, rendered to the Nix store. The deployer MUST
        set manifest.sources and selection.max_disk_bytes. Do not put secrets
        here (the repo is public) — use manifestPasswordFile instead.
      '';
      default = {
        manifest = {
          sources = [ ];
          timeout_seconds = 30;
          username = "";
          password_file = "";
        };
        client = {
          type = "transmission";
          rpc_url = "http://127.0.0.1:9091/transmission/rpc";
          username = "";
          password_file = "";
        };
        selection = {
          strategy = "least-seeded";
          min_seeders = 1;
          max_seeders = 0;
          collections = [ ];
          sample_size = 0;
          max_add_per_run = 10;
          max_disk_bytes = 53687091200;
        };
      };
    };

    configFile = lib.mkOption {
      type = lib.types.nullOr lib.types.path;
      default = null;
      description = "If set, use this config file verbatim instead of `settings`.";
    };

    manifestPasswordFile = lib.mkOption {
      type = lib.types.nullOr lib.types.path;
      default = null;
      description = ''
        Path on the host to a file holding the manifest HTTP basic-auth
        password. Delivered to the service via systemd LoadCredential (never
        world-readable, never in the Nix store); the rendered config points
        manifest.password_file at the credential.
      '';
    };

    schedule = lib.mkOption {
      type = lib.types.str;
      default = "hourly";
      description = "systemd OnCalendar for the seeding round.";
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.swarmseed = {
      description = "swarm-seeder: seed weakly-seeded torrents from the manifest";
      after = [ "network-online.target" ];
      wants = [ "network-online.target" ];
      serviceConfig = {
        Type = "oneshot";
        DynamicUser = true;
        ExecStart = "${lib.getExe cfg.package} run -config ${configFile}";
        LoadCredential = lib.optional (cfg.manifestPasswordFile != null)
          "manifest-pass:${cfg.manifestPasswordFile}";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        PrivateDevices = true;
        ProtectKernelTunables = true;
        ProtectControlGroups = true;
        RestrictAddressFamilies = [ "AF_UNIX" "AF_INET" "AF_INET6" ];
        RestrictNamespaces = true;
        LockPersonality = true;
        MemoryMax = "512M";
        CPUQuota = "100%";
      };
    };

    systemd.timers.swarmseed = {
      description = "swarm-seeder seeding round";
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnCalendar = cfg.schedule;
        RandomizedDelaySec = 600;
        Persistent = true;
      };
    };
  };
}
