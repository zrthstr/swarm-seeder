# Deploying swarm-seeder (NixOS)

The flake exposes `packages.<system>.swarmseed` (the binary) and
`nixosModules.swarmseed` (a hardened oneshot + timer). It assumes a
`transmission-daemon` is already running on the host with its RPC reachable at
`client.rpc_url` (loopback by default).

```nix
{
  inputs.swarm-seeder.url = "github:zrthstr/swarm-seeder";

  outputs = { self, nixpkgs, swarm-seeder, ... }: {
    nixosConfigurations.swarmseed = nixpkgs.lib.nixosSystem {
      system = "x86_64-linux";
      modules = [
        swarm-seeder.nixosModules.swarmseed
        {
          services.swarmseed = {
            enable = true;
            schedule = "hourly";
            # The manifest basic-auth password is delivered via LoadCredential,
            # so it never lands in the public repo or the Nix store.
            manifestPasswordFile = "/var/lib/swarmseed/manifest-pass";
            settings = {
              manifest.sources = [ "http://<swarmhealth-host>:8193/torrents.json" ];
              manifest.username = "<basic-auth-user>";
              client.rpc_url = "http://127.0.0.1:9091/transmission/rpc";
              selection = {
                strategy = "least-seeded";
                min_seeders = 1;
                collections = [ ];              # empty = all
                max_add_per_run = 20;
                max_disk_bytes = 2199023255552; # 2 TiB
              };
            };
          };
        }
      ];
    };
  };
}
```

Notes:

- The service runs as a systemd `DynamicUser` (no user to create, sandboxed). It
  needs no persistent state — each run queries transmission, picks, and adds.
- `manifestPasswordFile` points at a plain file on the host containing just the
  password. It is exposed to the service at
  `/run/credentials/swarmseed.service/manifest-pass` and referenced from the
  rendered config automatically.
- If the transmission RPC has auth enabled, set `client.username` and a
  `client.password_file` the same way (via a host file; do not inline secrets).
- `vendorHash` is `null` because the module has no external Go dependencies, so
  `nix build` needs no hash step.
