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

The Python pipeline this binary re-implements ran in production against a
4,908-torrent qBittorrent fleet. Same-day evidence (all values measured):

**Aggregates**

- File sync back to NAS: 21,530 → **28,213 synced files** restored after the
  `.bt.xltd` padding fix (21 files previously stuck at 0 progress per round
  synced in the first fixed round, 42 MiB / 7 torrents).
- Fragment organizing (3 broadcast runs): **3,218 SHA-1/MD5-verified slices,
  14.88 GiB written** to NAS; the NAS∪Thunder union path fetched real
  candidates for the first time (4 files) after being enabled.
- NAS webseed serving: **13,980 hits / 10.24 GiB sent** cumulative by 14:00
  (morning baseline 7,810 hits / 4.29 GiB).
- Patrol (3 rounds): **31/34 replacement imports succeeded**; **18.3 GiB** of
  dead zero-byte `.bt.xltd` allocations reclaimed in round 1; first aged
  0-byte task kicked and dead-listed in round 3 (1.17 GiB freed).
- Thunder snapshot at 14:00: 710 tasks, **38 downloading in parallel**,
  372 offline-cache hits, E: 273.6 GiB free.

**Case studies (torrent progress before → after)**

| Torrent | Before | After | Mechanism |
|---|---|---|---|
| `74a7763b…` m_67000 | 66.4% | **99.68%** | 208 verified pieces spliced by fragscan + recheck |
| `31ea7308…` r_2530000 | 62 MiB left | **100% seeding** | sync + recheck flush |
| `d65da01c…` m_682000 | 86.5% | **98.96%** | sync + recheck flush |
| `dcd178572f…` m_781000 | 99.36% | **100% uploading** | completion-line flush |
| `8d7600c1…` | not in Thunder | **completed in Thunder <1h (9.6 GiB)** | patrol import (tier-0 evidence) |
| `71c069fc…` | not in Thunder | **completed in Thunder <1h (7.7 GiB)** | patrol import (tier-0 evidence) |
| `a38054b9…` | "synced" by size check | 0% after recheck | counterexample: size-only sync accepted a dead file; SHA-1 gates + flush dead-guard contain it |

(qBittorrent fleet: 4,908 torrents, 45 fully seeding at snapshot time.)
