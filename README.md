# thunder-rescue (Go single binary)

Windows-native Thunder fragment rescue tool. No Python, no SSH, no VNT,
no extra runtime dependencies — one static `.exe`.

## Build (any platform, cross-compiles to Windows)

    go build -trimpath -ldflags="-s -w" -o thunder-rescue.exe .

Requires Go >= 1.23 (module uses modernc.org/sqlite, pure Go; it is
compiled in — the exe has no DLL/runtime deps).

## Run on the Windows Thunder machine

1. Copy `thunder-rescue.exe` + `thunder-rescue.json` (from the .example) together.
2. Point `nas_share` at the NAS SMB share serving the qBittorrent save root,
   and `qbit_url` at the NAS qBittorrent WebUI (LAN address).
3. `thunder-rescue.exe status` — read-only sanity check.
4. `thunder-rescue.exe daemon` — sync (2m) / patrol (30m) / organize (60m) loops.
   Or run single shots: `sync --apply`, `organize --apply`, `patrol --apply`
   (all default to dry-run).

## Features

0b kick + replace, fragment organize (SHA-1/MD5-verified splicing),
pending-recheck flush — same semantics as the Python pipeline, minus
VNT tracker/webseed/SSH/pywinauto. Import uses ShellExecute on the
.torrent association + Win32 clicks on Thunder's "新建任务" dialog.

DB-direct task insertion was tested on 2026-12-24: Thunder accepts the
rows but does not auto-start such tasks, so `ui` import is the supported path.

## Patrol semantics

- **Kick**: active Thunder tasks that received 0 bytes ever and are older
  than `patrol_grace_min` are parked (CategoryId=3) and their zero-received
  `.bt.xltd` allocations freed. Kicked infohashes are remembered and never
  re-imported.
- **Replace**: when active downloads drop below `patrol_target_active`,
  candidates are picked from qBittorrent by evidence tier
  (proven swarm > progress+swarm traces > progress > small lottery),
  exported, optionally injected with tracker/webseed URLs, and imported
  into Thunder.
- **Broadcast**: after files land on the NAS share, pending rechecks are
  flushed (debounced) so qBittorrent marks the pieces as have — seeding
  to the swarm begins.

## Requirements

- Windows machine running Thunder (desktop session; UI import needs an
  interactive desktop)
- NAS reachable via SMB share + qBittorrent WebUI (LAN)

## Safety

- Dry-run by default; writes require `--apply` (daemon implies apply).
- Thunder DB is backed up (`.bak-rescue`) before every write; Thunder is
  stopped during DB updates.
- Only SHA-1/MD5-verified data is written during organize; only
  zero-received `.xltd` allocations are ever deleted.

## Results (evidence from the live deployment, 2026-12-24 CST)

Production deployment against a 4,908-torrent qBittorrent fleet.

**Aggregates (same day)**

- Synced files restored to NAS: 21,530 → 28,213.
- Fragment organizing: 3,218 verified slices / 14.88 GiB written in 3 runs; union fetching took 4 candidates.
- NAS webseed: 13,980 hits / 10.24 GiB sent cumulative.
- Patrol: 31/34 imports succeeded in 3 rounds; 18.3 GiB of zero-byte allocations reclaimed; 1 aged 0-byte task kicked (b40f32e03d97e2b5d940206873eba349672b64ca, 1.17 GiB freed, dead-listed).
- Thunder at 14:00: 710 tasks, 38 downloading in parallel, 372 offline-cache hits.

### Fully restored to 100%

| Infohash | Name | Result |
|---|---|---|
| `31ea7308f9e742fda7ca8f6fd151fac3c9bf4b1d` | r_2530000_minus_libgen.is,zlib.torrent | 100% seeding in qBittorrent (62 MiB left at 11:20) |
| `dcd178572f7ff6e1ae281cd216a4ba44a178ecf0` | m_781000.torrent | 100% uploading (99.36%, 165 MiB left) |
| `8d7600c17f92029328c800926359efbd5803a0b1` | m_1749000.torrent | 9.6 GiB downloaded complete inside Thunder within 1 h of patrol import |
| `71c069fc39008f33ca83bad8e6be8ed04308adcf` | m_195000.torrent | 7.7 GiB downloaded complete inside Thunder within 1 h of patrol import |

### Fragment-rescued (verified pieces spliced, completion in progress)

| Infohash | Name | Progress |
|---|---|---|
| `74a7763b608aca7104e7e7b2f0a53462d2909b59` | m_67000.torrent | 66.4% → 99.68% (208 SHA-1-verified pieces written, then rechecked) |
| `d65da01c90a59d55131e767c0078c4f4822a6df5` | m_682000.torrent | 86.5% → 98.96% |
