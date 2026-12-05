# swarm-seeder

A small seeder that keeps a rotating set of weakly-seeded torrents alive. It
reads a swarm-health manifest (the `torrents.json` produced by
[torrent-swarm-health](https://github.com/zrthstr/torrent-swarm-health)),
picks the torrents that most need help, and seeds them through a torrent client
up to a disk budget — all from magnet links, so no `.torrent` files are stored.

It does not process the whole swarm. A pluggable selection strategy chooses a
small set each run; the default seeds the least-seeded torrents that still have
at least one seeder.

## Design

- **Manifest** — an array of torrents with `infohash`, `name`, `size_bytes`,
  `collection`, `trackers`, `seeders`, `leechers`. Loaded from one or more
  sources (HTTP URL or local file); the first that succeeds wins.
- **Selection strategy** (pluggable) — `least-seeded` (default): keep torrents
  with `seeders >= min_seeders` (and `<= max_seeders` if set), optionally
  restricted to `collections`, sorted by fewest seeders first, then added
  greedily until the disk budget or `max_add_per_run` is reached.
- **Client backend** (pluggable) — `transmission` (default) over its RPC. Other
  backends (qBittorrent, rtorrent) plug in behind the same interface.
- **Disk budget** — `max_disk_bytes`. Each run queries the client for what it is
  already seeding, subtracts that from the budget, and only adds what fits.

Each run is stateless: query the client, pick, add. Drive it from a timer.

## Build

```
go build -o swarmseed ./cmd/swarmseed
```

## Use

```
./swarmseed generate-config config.json   # write a starter config
./swarmseed run -config config.json        # one seeding round
```

Secrets stay out of the repo: the transmission RPC password and any manifest
basic-auth password are read from files (`password_file`), never committed.

## Layout

```
cmd/swarmseed        CLI entrypoint
internal/config      config loading + defaults
internal/manifest    swarm-health manifest loader (HTTP or file)
internal/selector    selection strategies (Strategy interface + least-seeded)
internal/client      torrent-client interface + transmission backend
internal/magnet      magnet-link builder
nix/module.nix       NixOS service module (used by flake.nix)
deploy/              deploy guide
```

## Deploy

A Nix flake exposes the binary (`packages.<system>.swarmseed`) and a NixOS
module (`nixosModules.swarmseed`) — a hardened `DynamicUser` oneshot + timer that
runs one seeding round per tick against an existing `transmission-daemon`. See
[deploy/README.md](deploy/README.md).
