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

## Monitoring (Prometheus textfile)

`deploy/transmission-textfile.sh` turns the local transmission RPC into a
Prometheus textfile for the node_exporter textfile collector. It uses only
`bash`/`awk`/`curl` (no `jq`), and writes atomically (temp file + rename) so the
collector never reads a partial file. On an RPC error it leaves the previous
file intact rather than emitting zeros.

```
TEXTFILE_DIR=/var/lib/node_exporter/textfile_collector \
  ./transmission-textfile.sh
```

- Output dir: `$1`, else `$TEXTFILE_DIR`, else
  `/var/lib/node_exporter/textfile_collector`.
- RPC: `$TRANSMISSION_URL` (default `http://127.0.0.1:9091/transmission/rpc`);
  optional `$TRANSMISSION_AUTH` (`user:pass`) for an auth-enabled RPC.
- Metrics: `transmission_{up,down}_speed_bytes`,
  `transmission_{uploaded,downloaded}_bytes_total`,
  `transmission_torrents{state=...}`, `transmission_torrents_{finished,active}`,
  `transmission_content_bytes{kind=have|total|left}`, and a write timestamp.

Run it on a short interval (~30s) from a systemd timer:

```nix
systemd.services.transmission-textfile = {
  serviceConfig = {
    Type = "oneshot";
    User = "swarmseed";
    ExecStart = "/path/to/transmission-textfile.sh";
  };
};
systemd.timers.transmission-textfile = {
  wantedBy = [ "timers.target" ];
  timerConfig = { OnBootSec = "1min"; OnUnitActiveSec = "30s"; };
};
```

`deploy/grafana-dashboard.json` is a Grafana dashboard (import with a Prometheus
datasource) covering seeding (acquisition %, UL/DL ratio over time, speeds,
torrents by state), swarmhealth (`swarmhealth_*` from torrent-swarm-health's
`output.prometheus`), and fleet vitals (node_exporter load, CPU iowait, disk).

The node_exporter / Prometheus / Grafana services, their scrape targets, and the
monitoring network path are deployed from the private flake (internal addresses
stay out of this public repo).
