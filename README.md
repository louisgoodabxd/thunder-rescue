# thunder-rescue (Go single binary)

**English** | [简体中文](README.zh-CN.md)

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


## Results (evidence from the live deployment, 2026-12-23 – 2026-12-24 CST)

Production deployment against a 4,908-torrent qBittorrent fleet.

**Aggregates**

- qBittorrent reached 100%: 16 torrents on 2026-12-23, 29 on 2026-12-24 (45 total; fleet complete count 0 → 45 across the two days).
- Completed inside Thunder: 3 tasks on 2026-12-23, 27 on 2026-12-24.
- Thunder imports: 467 tasks created on 2026-12-23, 243 on 2026-12-24; 323 + 189 of them received bytes.
- 2026-12-23 rescue report: 18,793 files (75.51 GiB) recovered and verified; 336 rescue-target seeds hit (275 of them zero-seed dead); 14.76 GiB uploaded back to the swarm across 188 seeds.
- Fragment organizing on 2026-12-24: 5,895 verified slices / 20.58 GiB written, 44 distinct seeds touched.
- File sync to NAS: 21,530 → 28,213 synced files during 2026-12-24.
- NAS webseed: 13,980 hits / 10.24 GiB sent cumulative.
- Patrol on 2026-12-24: 3 rounds, 31/34 imports succeeded, 1 aged 0-byte task(s) kicked and dead-listed, 18.3 GiB of zero-byte allocations reclaimed in round 1.


### Fully restored to 100% — 2026-12-23 (16)

| Infohash | Name | Evidence |
|---|---|---|
| `11068c4b76082eaca39affc0272d474caa23f0eb` | r_2878000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `1b22fc091e3c01a3eb74172f8cbf39c8b46ea6cd` | r_2791000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `24cc5513e632baaf7c679ce1012d3a4c5939b39a` | annas_archive_data__aacid__hathitrust_files_ | qBittorrent 100% |
| `2631e59025f7dd488957d92cb3d5653b1daa5e53` | r_2895000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `296acf6d3390e9b73d0969aec9dbe7802ad06ee9` | c_1063000.torrent | qBittorrent 100% |
| `37b3afdc88c6be5736293412c975a8ab6daf1cc2` | r_2524000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `423e0d89e89a9a74ff9e9102d08751615d493009` | c_2122000.torrent | qBittorrent 100% |
| `5ef6f8524fa96e29c21a214281da7c58ee46324c` | s_478000.torrent | completed inside Thunder, qBittorrent 100% |
| `6cd3ed62b52ebe5e9a5ad34ecf175b260d230e73` | r_2894000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `a3c4b7a9ae70112add72761af5d7749b06739c3d` | r_2889000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `b1495bfab79ea70f578af7ea76c889356684f6de` | r_3093000_minus_libgen.is,zlib.torrent | completed inside Thunder, qBittorrent 100% |
| `c517df78773904c86b058085dca102bd675bdbb2` | c_254000.torrent | qBittorrent 100% |
| `c868096800c19b0dfc8cf74fe862b7b4bd9dda1a` | annas_archive_data__aacid__ia2_acsmpdf_files | qBittorrent 100% |
| `d064fc2dbdd309ffaafe53be505f05bc9b2ad48b` | f_2326000.torrent | completed inside Thunder, qBittorrent 100% |
| `f6b6336250a4308c4c2bdbee5b6005b1c777c6ef` | r_2970000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `f6ed705567eba3245028006b6fe3651962e1f32c` | r_2724000_minus_libgen.is,zlib.torrent | qBittorrent 100% |

### Fully restored to 100% — 2026-12-24 (37)

| Infohash | Name | Evidence |
|---|---|---|
| `27df6c788e8dbd948b85e9f532b776528b2ba502` | 1292000 | completed inside Thunder |
| `31ea7308f9e742fda7ca8f6fd151fac3c9bf4b1d` | r_2530000_minus_libgen.is,zlib.torrent | completed inside Thunder, qBittorrent 100% |
| `38ae7bc483a1680c1306632978fb34a13075c4da` | m_1202000.torrent | completed inside Thunder, qBittorrent 100% |
| `3d1ac575b22e99076c9439e23e58ef8634b38c1e` | r_2719000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `3f57b94e210ea668fccc7068dd3d4db7205ed6fb` | c_2761000.torrent | qBittorrent 100% |
| `432bbeb962d5165beb7d9acc6e97b4ae7f06869b` | r_2689000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `44a4ff03ecf644265d0c9c7c68a2db638741a030` | r_2678000_minus_libgen.is,zlib.torrent | completed inside Thunder, qBittorrent 100% |
| `44f57bb257c464e17d857654de5d5aae1bc031cd` | m_276000.torrent | completed inside Thunder, qBittorrent 100% |
| `594059680ea719b0a2b0eb4b991e0b554c8d5c24` | annas_archive_data__aacid__upload_files_misc | completed inside Thunder, qBittorrent 100% |
| `5dae3c24f63f68f03f972233c262a3e067566105` | r_2815000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `6af22c177a1ea90d5117398a314fe4db8fe6209d` | m_825000.torrent | completed inside Thunder, qBittorrent 100% |
| `71c069fc39008f33ca83bad8e6be8ed04308adcf` | 195000 | completed inside Thunder |
| `72f984e06a76a7a9be3cadde9895f0030db29200` | s_951000.torrent | completed inside Thunder, qBittorrent 100% |
| `74a7763b608aca7104e7e7b2f0a53462d2909b59` | 67000 | completed inside Thunder |
| `7921d0ea32e67032ffd6db618c07d19279c11f77` | r_3001000_minus_libgen.is,zlib.torrent | completed inside Thunder, qBittorrent 100% |
| `7939f36b420bd88ee030090e69333e785ffa25b5` | r_2518000_minus_libgen.is,zlib.torrent | completed inside Thunder, qBittorrent 100% |
| `8d7600c17f92029328c800926359efbd5803a0b1` | 1749000 | completed inside Thunder |
| `94e09f4f4e302787676ff46af0d10f12ebad8ade` | m_1300000.torrent | completed inside Thunder, qBittorrent 100% |
| `977e914ba17aea39790b9ae98952307460230349` | annas_archive_data__aacid__hathitrust_files_ | qBittorrent 100% |
| `a5e48c5da7f12b5fcf6f44bfca8220da2b43e1fd` | m_1427000.torrent | completed inside Thunder, qBittorrent 100% |
| `a8e028cfddf90ffb6aa549c803de96464973deb0` | r_2874000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `ac9820409111e6a1be6c6b0e91541bb8955c50f9` | r_2938000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `b140b458a44bd643384bc80e8166e25ab0495385` | annas_archive_data__aacid__upload_files_misc | completed inside Thunder, qBittorrent 100% |
| `b275458231469c33892ba04a2da541b9f373767d` | 169000 | completed inside Thunder, qBittorrent 100% |
| `b68a02b71497261d62f4f84a06d525f05643df0d` | 168000 | completed inside Thunder |
| `bc75c9d892ade59529ef52921d31227a501f9ae3` | r_4049000_minus_libgen.is,zlib.torrent | completed inside Thunder, qBittorrent 100% |
| `bd2be50c93e5cc3cc9f46fee745fa999144c3123` | 3877000 | completed inside Thunder |
| `bdb81b2790aa249a3df3d6363c2f047057f88133` | 471000 | completed inside Thunder |
| `c45c3a3a116673397b0c1d69fcf48ebc00f04af1` | r_2738000_minus_libgen.is,zlib.torrent | completed inside Thunder, qBittorrent 100% |
| `c58e786f9d4ff83d9fe905ac1904c6138e08c2bf` | r_3060000_minus_libgen.is,zlib.torrent | qBittorrent 100% |
| `d47a6d54a17ea4e55c306e153757c9a3389b138f` | c_1571000.torrent | qBittorrent 100% |
| `d5e8b3083cf581810f6a0ab12bc046a1e8c42b64` | 1707000 | completed inside Thunder |
| `dcd178572f7ff6e1ae281cd216a4ba44a178ecf0` | m_781000.torrent | completed inside Thunder, qBittorrent 100% |
| `de820a88da724c5bac4c0e305bbdf4faf9b4e235` | m_1261000.torrent | completed inside Thunder, qBittorrent 100% |
| `e5f551b7762c8728768408001e9e5be5cc8cb48b` | m_829000.torrent | qBittorrent 100% |
| `e8ca7137fc7fbd7fc9844c6b0ab9d7a84edcd84e` | f_3130000.torrent | completed inside Thunder, qBittorrent 100% |
| `e8de775674b149bb8f35f5513dccbce306285763` | m_56000.torrent | completed inside Thunder, qBittorrent 100% |

### Fragment-rescued — 2026-12-24 (35)

Verified pieces spliced into NAS files by fragscan on 2026-12-24, not yet at 100%:

- `0622baefeda99b71d64ae6a67a79ca195494df60` r_5707000_minus_libgen.is,zlib.torrent (3000.0% → 31.5%)
- `0a7eb3ac20ba46abaa99a194e1fee0d16d2b314a` f_3129000.torrent (6035.0% → 62.5%)
- `0b74f654dab30c24ed9199db6bd12dfdbc229d19` r_2584000_minus_libgen.is,zlib.torrent (5556.0% → 64.4%)
- `0e1931d01eec70a5914b1019f30d3e754d72196e` m_1751000.torrent (7969.0% → 25.8%)
- `0f115670003a2ca039f2846a8c98215b23cf6a8a` r_292000.torrent (now 47.6%)
- `1412bec0a811beee5dc461d3612770683d5c496c` r_2978000_minus_libgen.is,zlib.torrent (1500.0% → 42.4%)
- `14bbb0cbe1f581985f64a651a8741eaeefbd6ed9` r_2882000_minus_libgen.is,zlib.torrent (1905.0% → 0.0%)
- `15b25967eb357e137ea20f1e48050b2190b233c8` r_5044000_minus_libgen.is,zlib.torrent (2451.0% → 25.9%)
- `1b101b170da6a3f0658daac73d6b84d775d8d66c` r_3656000_minus_libgen.is,zlib.torrent (7697.0% → 0.0%)
- `2747b69225709bdc3cfc50dddb009b663621850a` m_1686000.torrent (8482.0% → 0.0%)
- `2866af299dd3c1b1b60aff6e3b3b4a0e8aaef861` m_1693000.torrent (5327.0% → 0.0%)
- `28bbc3c43fa678cc79073847959ac594a470076d` r_2977000_minus_libgen.is,zlib.torrent (3000.0% → 0.0%)
- `28bf170f7d5312c9d76c9b6226a08d1c354cfd90` r_2919000_minus_libgen.is,zlib.torrent (3455.0% → 49.1%)
- `2d869de43585d9d3609c72f72a490490c6c4483d` r_5612000_minus_libgen.is,zlib.torrent (now 12.3%)
- `37f9bc466bbfc4b660bb99b50c13f84c05fb894d` m_1871000.torrent (2933.0% → 30.3%)
- `3836d05356b49f84e3583eea635939fa7bac22e2` f_2075000.torrent (now 0.0%)
- `410c53ed5897ded35b25df98941de3669b22b287` r_6623000.torrent (now 13.8%)
- `448ba8c3f706fec0f2268e26c7ba92350b43674e` r_3217000_minus_libgen.is,zlib.torrent (1107.0% → 11.2%)
- `44f2743230a3851da7fe151fad781c799f0151d3` r_5617000_minus_libgen.is,zlib.torrent (1053.0% → 10.9%)
- `451cc4dfadeffb58f9df4afa393f79806e282b4a` r_2671000_minus_libgen.is,zlib.torrent (now 42.8%)
- `498de29d3314300273479ad18dfe64348cd0181f` r_3047000_minus_libgen.is,zlib.torrent (4783.0% → 81.1%)
- `4d7d4355d6420ea2b99bd21215861f5935305ce8` r_2522000_minus_libgen.is,zlib.torrent (1250.0% → 33.0%)
- `56d0de66b107ec7055c967652bdb3ff1d114f1d4` r_4050000_minus_libgen.is,zlib.torrent (2857.0% → 45.7%)
- `5884ee6f5b2d5c52bfd5e1aff69a11a2a2323fe6` r_3835000_minus_libgen.is,zlib.torrent (now 36.8%)
- `78e02aca0fdbaa847b76d939f6d9a34156897f34` r_5573000_minus_libgen.is,zlib.torrent (now 12.0%)
- `807a7b8285471b0cdce5429170005e23a02a887a` r_5615000_minus_libgen.is,zlib.torrent (now 28.7%)
- `877ad954b020fd816471a9558b3c2182aa25863f` s_813000.torrent (3288.0% → 33.1%)
- `9bef6b86ac1baa8f3cb0cd5d18c1e3671d886eec` r_2929000_minus_libgen.is,zlib.torrent (5000.0% → 72.1%)
- `9d43caa5e886df709a3a9fae6a1b8436b783fd1c` r_3104000_minus_libgen.is,zlib.torrent (1364.0% → 28.2%)
- `ae9c41a948216e67f19079294513a1b104cf1f69` r_2915000_minus_libgen.is,zlib.torrent (now 17.5%)
- `b523dc8654ad6dfcf21daf780511d869cf2058df` f_3110000.torrent (5709.0% → 0.0%)
- `c5758bc136f80f084c624e54d096751772330e69` r_2948000_minus_libgen.is,zlib.torrent (1545.0% → 17.6%)
- `d468865b9d86e91fbad081de7564590c2aa0b972` r_5575000_minus_libgen.is,zlib.torrent (2743.0% → 28.0%)
- `d65da01c90a59d55131e767c0078c4f4822a6df5` m_682000.torrent (8656.0% → 63.1%)
- `dad68cd7a293831485b43a336577b86ae3d0c39c` m_1767000.torrent (8577.0% → 0.0%)

### Fragment-rescued — 2026-12-23, progress ≥50% (95)

- `00b53455d43d2b3ca11d569671bc978e2d743cb6` f_3127000.torrent (now 93.2%)
- `010c19349b2614191553a6adc3247a8c55aac0f5` r_2662000_minus_libgen.is,zlib.torrent (now 78.4%)
- `041d3970eb54491c36d8b9cd6b04860f91ac94db` r_2849000_minus_libgen.is,zlib.torrent (now 86.2%)
- `0a7eb3ac20ba46abaa99a194e1fee0d16d2b314a` f_3129000.torrent (6035.0% → 62.5%)
- `0b74f654dab30c24ed9199db6bd12dfdbc229d19` r_2584000_minus_libgen.is,zlib.torrent (5556.0% → 64.4%)
- `0e1931d01eec70a5914b1019f30d3e754d72196e` m_1751000.torrent (7969.0% → 25.8%)
- `0f78346fc11fc6dbf8c016512f5d81dad3489e4c` r_2700000_minus_libgen.is,zlib.torrent (now 89.2%)
- `147927c004848424778c833a219e64b4c659a6ac` r_2533000_minus_libgen.is,zlib.torrent (now 80.6%)
- `14bbb0cbe1f581985f64a651a8741eaeefbd6ed9` r_2882000_minus_libgen.is,zlib.torrent (1905.0% → 0.0%)
- `15885930157d133b0edf009e435c4b4133418bf4` r_2582000_minus_libgen.is,zlib.torrent (now 56.0%)
- `16ecd4aff251715e58a1f3103e56c6dc31540262` r_2538000_minus_libgen.is,zlib.torrent (now 79.5%)
- `17bbaffef788758eddb34eca494279e6432173e3` r_2922000_minus_libgen.is,zlib.torrent (now 70.4%)
- `187c11f2039dc116df65fa48db6807636b30d85a` f_3412000.torrent (now 69.4%)
- `1b101b170da6a3f0658daac73d6b84d775d8d66c` r_3656000_minus_libgen.is,zlib.torrent (7697.0% → 0.0%)
- `1b814637717c366ffd53c0de9243d6fd3aaf6326` f_3481000_minus_libgen.is,zlib.torrent (now 75.8%)
- `1ba39c535cc5f0119d13079aa7dd917dec3a34ec` r_2692000_minus_libgen.is,zlib.torrent (now 67.5%)
- `1bf2acfa5b446c2ba3423e28d2d3fbced9ae6358` f_3479000_minus_libgen.is,zlib.torrent (now 98.9%)
- `1c957c1cc710c69c793f6b35daba1dcfb7d5286c` r_2661000_minus_libgen.is,zlib.torrent (now 84.2%)
- `22348a7bef3f9a32bc0566087eddc5ff4ed7c0da` r_2682000_minus_libgen.is,zlib.torrent (now 62.9%)
- `2af365f0908a6ddc644c4b57d179f8ffff402e3b` r_3105000_minus_libgen.is,zlib.torrent (now 53.4%)
- `31749e526b47d7bcbfcf3b7939d1236849bab6ef` r_2607000_minus_libgen.is,zlib.torrent (now 81.4%)
- `3513a8796cdd17c9e6f7398d1af0cb8a2a3beed5` r_3085000_minus_libgen.is,zlib.torrent (now 77.3%)
- `35b87eed55733344648e3f900140b4b5168ccca0` r_2551000_minus_libgen.is,zlib.torrent (now 50.9%)
- `3836d05356b49f84e3583eea635939fa7bac22e2` f_2075000.torrent (now 0.0%)
- `40bb09a38834b7ca44a37990bc7c46a281d161ad` r_2527000_minus_libgen.is,zlib.torrent (now 63.0%)
- `48880c54917dc2e0f1c38c129967ecdad5265207` r_2493000_minus_libgen.is,zlib.torrent (now 67.3%)
- `498de29d3314300273479ad18dfe64348cd0181f` r_3047000_minus_libgen.is,zlib.torrent (4783.0% → 81.1%)
- `4bd0e84c91d94eb77181c6be8cafc76d440d15b7` r_2588000_minus_libgen.is,zlib.torrent (now 55.4%)
- `4f6a4f1aeff0e3afe0f52777db2555fb500ad973` r_3002000_minus_libgen.is,zlib.torrent (now 84.5%)
- `51757b01b9ea9eb82aef959c138e1ffaad5db57d` f_3477000_minus_libgen.is,zlib.torrent (now 98.4%)
- `5664f1a62f239ca50effb85b4b4060ed952ebea4` f_3124000.torrent (now 68.2%)
- `56c36e45de52723e43be4aa69bc0bb5a7668fac7` r_2765000_minus_libgen.is,zlib.torrent (now 73.6%)
- `59880e99fbb61aa1bfe74eefa03b1022c9cab716` r_2647000_minus_libgen.is,zlib.torrent (now 71.5%)
- `5e360a0416a93f357f8da0937ee4d4e19de5f57f` f_3475000_minus_libgen.is,zlib.torrent (now 61.7%)
- `5f2d9b18179b3873eacf7871f86406cb41f425d4` r_2500000_minus_libgen.is,zlib.torrent (now 79.3%)
- `5fc748c0c0118faa7749b68f4ab96983df5bed2f` f_3550000_minus_libgen.is,zlib.torrent (now 73.8%)
- `605d40619195cf719389d53b570605becbf57ff9` f_3134000.torrent (now 74.3%)
- `6351ce5952bef2c7c743f48a47a70c3f17a955dd` r_2581000_minus_libgen.is,zlib.torrent (now 73.8%)
- `6702b7a3704813d0cacf1a3556914f74b2962c5e` r_3602000_minus_libgen.is,zlib.torrent (now 65.0%)
- `690f04b313b4b7429458bf42d78da523bf31babf` r_2550000_minus_libgen.is,zlib.torrent (now 72.5%)
- `69d94607311e434456cd87c40e60f8d858e993e6` f_3128000.torrent (now 70.5%)
- `6ab8e58f6266a94a2596c845806969ef190ecb60` r_2862000_minus_libgen.is,zlib.torrent (now 66.1%)
- `6f676a3f59a20cdfd04179c75d2b02b7b51c2a14` r_2622000_minus_libgen.is,zlib.torrent (now 60.4%)
- `709beb20b110cca45706450724f996b13c580459` r_4051000_minus_libgen.is,zlib.torrent (now 99.2%)
- `70f97f3d6740209ec6730f4554c5f3d808dd1305` r_2605000_minus_libgen.is,zlib.torrent (now 88.0%)
- `736577d12acaecc3367e8b7caebdf5bb916d90a7` r_2680000_minus_libgen.is,zlib.torrent (now 50.5%)
- `7444ad076cdf720f5389062d23ac2d5ada2a3b06` f_3125000.torrent (now 63.8%)
- `77a2656dcf7e47126633752c9e7d116db58d5b1a` f_2869000.torrent (now 64.7%)
- `7a05ce837b920c8f3776e9c9e47eba8ad614a42d` r_2857000_minus_libgen.is,zlib.torrent (now 50.1%)
- `7c6dfc6c9a39a30a1bd3fe77fd834ca889e452ad` r_2683000_minus_libgen.is,zlib.torrent (now 56.1%)
- `7cd87d06b3d18e18e313363aeb431e1cccfc382b` r_3008000_minus_libgen.is,zlib.torrent (now 63.1%)
- `7d5e6770c48f746004d6e046bc810ec737bdc6e7` r_2740000_minus_libgen.is,zlib.torrent (now 54.6%)
- `8707458eef02d86a28e593d369f29632c3fd462d` r_2881000_minus_libgen.is,zlib.torrent (now 87.0%)
- `8a63c46a4f8142c694389329f2839948e08d47fd` r_2614000_minus_libgen.is,zlib.torrent (now 74.2%)
- `8b34dd4c32c8bbe30d654e85981ad12c771b847f` f_2966000.torrent (now 88.7%)
- `92774a31ecdcb4da5ac1343f39d4b15294b64f29` r_2639000_minus_libgen.is,zlib.torrent (now 63.3%)
- `933fb3976657591e92f74998b90efe4da81b998b` annas_archive_data__aacid__upload_files_ (now 68.2%)
- `961c7827c113854640e7638da4e3e6eede926faf` r_2597000_minus_libgen.is,zlib.torrent (now 55.5%)
- `9856ffa1a113d5d775aa3b724237ab0b71879863` r_2715000_minus_libgen.is,zlib.torrent (now 72.4%)
- `994b66de1832329606165c1c9f5057e10494ec58` r_2868000_minus_libgen.is,zlib.torrent (now 58.5%)
- `9a3a54d6f93461c69665303fde6476c232808081` r_3019000_minus_libgen.is,zlib.torrent (now 59.9%)
- `9bef6b86ac1baa8f3cb0cd5d18c1e3671d886eec` r_2929000_minus_libgen.is,zlib.torrent (5000.0% → 72.1%)
- `9d230d5f42026bfd709bb2e4ac2b7f93949f7a1a` r_3052000_minus_libgen.is,zlib.torrent (now 69.6%)
- `a4716109849742df5fcbea154826332c87661bb7` r_2972000_minus_libgen.is,zlib.torrent (now 62.2%)
- `ac0f8f881ae24e96cca48fda539e685c45d62f0c` f_3136000.torrent (now 52.5%)
- `af007483aa6bd1d623ebabf49974500749caba76` f_2896000.torrent (now 85.2%)
- `b15e2ebb944bfe824f959a59384dc00687e0510d` r_5638000_minus_libgen.is,zlib.torrent (now 64.1%)
- `b4c697cdf8b6838b7734317f7106396b6933008d` r_3015000_minus_libgen.is,zlib.torrent (now 84.4%)
- `b523dc8654ad6dfcf21daf780511d869cf2058df` f_3110000.torrent (5709.0% → 0.0%)
- `b69b84d164eaffac1ad1de32710b74eb727d1ffd` r_2621000_minus_libgen.is,zlib.torrent (now 78.8%)
- `b86ae26e1e097953073f8b0edaa30c838ee7cedb` r_3000000_minus_libgen.is,zlib.torrent (now 77.3%)
- `bcfc7887352ae0cfd536aef4a7213accbb342f2c` f_3453000.torrent (now 73.1%)
- `bd3905b5197dace0bdea50ae341c977d5c72d292` f_3131000.torrent (now 60.1%)
- `bdebfe3ff040070b21af72aedf9d2328087f1207` f_3102000.torrent (now 93.7%)
- `c00250e38f3635748b20bbee43814484c199138e` r_2851000_minus_libgen.is,zlib.torrent (now 57.1%)
- `c46fb365f2863dd39766c65e2f418a78995ca3a8` f_7692000.torrent (now 96.9%)
- `c6e72ce1a66716e2085b92b9c982f1166209373f` r_2834000_minus_libgen.is,zlib.torrent (now 69.6%)
- `c7731e5a94c4e067c0d4c2f33c9815cd19bde302` f_3137000.torrent (now 55.1%)
- `cbb274702e45674917fab31ab314f796d3063df9` r_2979000_minus_libgen.is,zlib.torrent (now 56.7%)
- `cd60a738894b14ad8e88f6e51ebf70bb5ccd0902` r_6477000.torrent (now 96.7%)
- `d25baf43c3790a85ae24a97f35e8396c0852d49a` f_3485000_minus_libgen.is,zlib.torrent (now 63.4%)
- `d65da01c90a59d55131e767c0078c4f4822a6df5` m_682000.torrent (8656.0% → 63.1%)
- `dad68cd7a293831485b43a336577b86ae3d0c39c` m_1767000.torrent (8577.0% → 0.0%)
- `dc7a8587b2a6e45e40bae280f89c298d1ec97991` m_1818000.torrent (now 97.8%)
- `dd6f0f4073b02eb9b14bb447beec88079a9b3340` f_3504000_minus_libgen.is,zlib.torrent (now 71.5%)
- `e516f80c71b938774a4a52909c4b8a6695b8ba04` f_3133000.torrent (now 71.5%)
- `e54afc78d14f93dd7e01ee6473dbd03d481c9ead` r_2890000_minus_libgen.is,zlib.torrent (now 60.6%)
- `e9beb78dd39a253655af3fe92f6159edb4171db3` r_3103000_minus_libgen.is,zlib.torrent (now 53.0%)
- `eae6972c44e8001360d20eb9844c390e08779f10` r_2984000_minus_libgen.is,zlib.torrent (now 51.6%)
- `efe153e7a096480ee0803414b11d207eddb4dbab` r_2790000_minus_libgen.is,zlib.torrent (now 60.1%)
- `f0bdf91209db7810e65808bf4e4e81f067252b8d` f_3135000.torrent (now 52.8%)
- `f2cb2eba3f2dfcd61f4a110c0900ee2171707043` f_2945000.torrent (now 55.8%)
- `f3d42ad762b56bbc329f1f8c3fd682ecdc032242` r_2562000_minus_libgen.is,zlib.torrent (now 56.9%)
- `f588bc8ab046ddd358afaba9bb5951ee563e42c1` r_2626000_minus_libgen.is,zlib.torrent (now 85.8%)
- `f5fe10a2010c0c47536c6464708885c57565ddfe` f_3480000_minus_libgen.is,zlib.torrent (now 55.7%)

### Fragment-rescued — 2026-12-23, progress <50% with verified fragments distributed (113)

- `08d7642ee239e8e52ea2e233ea8b1354a1a666f9` r_2658000_minus_libgen.is,zlib.torrent (now 2.9%)
- `0e8b1ec8a2e31a89044b0844f667e82b71f89e08` r_2751000_minus_libgen.is,zlib.torrent (now 24.0%)
- `0edefd53ef1e31e67919df711a2bb0f3b8b21e6c` r_5314000_minus_libgen.is,zlib.torrent (now 10.4%)
- `1214be6ed9f3bc9a3b64c0958e8efef464536e58` r_2549000_minus_libgen.is,zlib.torrent (now 4.3%)
- `1220974fd3a534a9a2d4661c9b34f01ad8e89475` r_3142000_minus_libgen.is,zlib.torrent (now 1.1%)
- `12a6f41411cf6d38cb2d0616452f9653d16cc727` r_5578000_minus_libgen.is,zlib.torrent (now 33.4%)
- `161b91b232eaafac6031668d493dd55ed57a18e4` r_5639000_minus_libgen.is,zlib.torrent (now 7.1%)
- `190dfa50d7351f2c8bf2dbc42bf901c17e767be2` r_6439000.torrent (now 6.6%)
- `199d2897ddda666816a094882fb9b667ccce656a` r_5648000_minus_libgen.is,zlib.torrent (now 5.2%)
- `19f88d9a6fe77c1a5c45064f94f6a35e8e71a2c6` r_3009000_minus_libgen.is,zlib.torrent (now 6.6%)
- `19fbc0de04c7b90209b06c4eb4ed521770c218d6` r_5488000_minus_libgen.is,zlib.torrent (now 3.3%)
- `1ac3f0be6bf150457d6ceffb02c7aeb1f9f2f4e4` r_6458000.torrent (now 0.5%)
- `1b32108f37d2dc9887910cd6b61c7c81cb8020ca` f_3141000.torrent (now 6.9%)
- `1d74dd08f3a3685618ec0166e21d90319f4602dd` r_2866000_minus_libgen.is,zlib.torrent (now 15.5%)
- `1d802e7ec56151108db897957c7c357b179e750e` r_3004000_minus_libgen.is,zlib.torrent (now 10.8%)
- `1f65b5acccfee49679e80efbc19f9f7e18cb6357` r_5313000_minus_libgen.is,zlib.torrent (now 6.2%)
- `240bddac5e86987b590a06a6727d487d9d287d87` r_3493000.torrent (now 3.2%)
- `24a0617d898852f69c91d49ee8df3036b26fdd9b` r_2871000_minus_libgen.is,zlib.torrent (now 3.2%)
- `24e329c3556d056e67937ecb49ed72ae4e4380d3` r_2749000_minus_libgen.is,zlib.torrent (now 4.6%)
- `28bf170f7d5312c9d76c9b6226a08d1c354cfd90` r_2919000_minus_libgen.is,zlib.torrent (3455.0% → 49.1%)
- `2c6f51809bfaaf37a87f4621e20c81929f1aeb06` r_5618000_minus_libgen.is,zlib.torrent (now 40.9%)
- `2ca7b201de1d3a42d4cff4944d66dd942d9a31ec` r_5439000_minus_libgen.is,zlib.torrent (now 23.6%)
- `2d23ab9efc7825789ec21e69e4fe1e91c31dd692` f_3143000.torrent (now 9.3%)
- `32e833a9c61b54f3dc8b020728b7805b97803175` f_3132000.torrent (now 46.8%)
- `3d9503b734eba9ead020bc96a03103daffeed04f` r_5568000_minus_libgen.is,zlib.torrent (now 8.2%)
- `3ebd64f98a4660033afd329f98c73b9a587e1a70` r_2508000_minus_libgen.is,zlib.torrent (now 23.3%)
- `3fadfde22b18db92daab2ed6ec496154c61c5d62` f_3123000.torrent (now 8.6%)
- `400f186eb3f46d0e84bfb918c8915eaf0f2cea62` f_3144000.torrent (now 20.0%)
- `430cf5cc4206a5a173d95cf423e2b411ba63dfec` r_3366000_minus_libgen.is,zlib.torrent (now 3.1%)
- `448ba8c3f706fec0f2268e26c7ba92350b43674e` r_3217000_minus_libgen.is,zlib.torrent (1107.0% → 11.2%)
- `44f2743230a3851da7fe151fad781c799f0151d3` r_5617000_minus_libgen.is,zlib.torrent (1053.0% → 10.9%)
- `47c159c3e263bbbc13c05b58913f7423ee270b43` r_3044000_minus_libgen.is,zlib.torrent (now 7.9%)
- `49899ce6508720f87d3b06b9559ace0adefa0d8f` r_2816000_minus_libgen.is,zlib.torrent (now 44.4%)
- `4a0b398f14ffe11e24dabdc8e14b6cc81bde0a92` r_6406000_minus_libgen.is,zlib.torrent (now 1.0%)
- `4a7c1f9ca0e7d15111d3781ccdd05f2fc68360be` f_3140000.torrent (now 11.6%)
- `4e036399277f29b37bddbedc9212f0705688285a` r_3144000_minus_libgen.is,zlib.torrent (now 1.1%)
- `4f9e6fc1f66485880d28b754e2d970344cbd50f5` f_3139000.torrent (now 28.7%)
- `50f1fea30044d7118e974fef4b17e207068c052c` r_3447000_minus_libgen.is,zlib.torrent (now 0.6%)
- `50fec18e27a95dc890433e8ea0df1309f7992a47` r_2543000_minus_libgen.is,zlib.torrent (now 18.4%)
- `51293685ed4818c2cd6db9910f2bb58980aee27a` r_3434000_minus_libgen.is,zlib.torrent (now 11.6%)
- `52498f076ffe7e827fc6d3025f7d9a3e6ecb3fbe` r_5574000_minus_libgen.is,zlib.torrent (now 12.3%)
- `556d0bb16836bcac9675f3c1a98632a289e5f6b5` r_3348000_minus_libgen.is,zlib.torrent (now 22.0%)
- `56d0de66b107ec7055c967652bdb3ff1d114f1d4` r_4050000_minus_libgen.is,zlib.torrent (2857.0% → 45.7%)
- `5d07ca8e786ea7f5c8e59237f3726191fdc14cf2` r_4139000_minus_libgen.is,zlib.torrent (now 24.3%)
- `61bb0f20f800405ef9c71d51a54e68679deefb29` r_6555000.torrent (now 0.9%)
- `655221d9264ddadf5dbf285ba51f43584deb9858` r_3337000_minus_libgen.is,zlib.torrent (now 2.4%)
- `6a5539109e214368c95b44f52bf098532e7e429a` r_5675000_minus_libgen.is,zlib.torrent (now 27.3%)
- `73befac6f57737f295106e4ef03eac2fd4d113c0` r_2560000_minus_libgen.is,zlib.torrent (now 5.8%)
- `776beed2b205ef3e8be66092e7b320278104a8c5` r_2558000_minus_libgen.is,zlib.torrent (now 5.5%)
- `77fde08623dde419a24369aa62d3df7639321184` r_5206000_minus_libgen.is,zlib.torrent (now 17.2%)
- `78f98ec70dea399216d899c924c727cfd2b49103` r_5608000_minus_libgen.is,zlib.torrent (now 1.0%)
- `7b857a87125d446b168f486ae34552b4418439ff` r_5636000_minus_libgen.is,zlib.torrent (now 1.2%)
- `7f7a86501a381c274235a808a051dfca0ceaec67` r_2747000_minus_libgen.is,zlib.torrent (now 4.8%)
- `803f6296be2da5a455863110fd60d2704385d16c` m_1860000.torrent (now 25.8%)
- `81fe06b377cb8a1deabc5169cd4c35941e60e9cf` r_6438000.torrent (now 15.7%)
- `84135238d44dabe36a410d8edf1b641380f4720f` r_2943000_minus_libgen.is,zlib.torrent (now 19.2%)
- `877ad954b020fd816471a9558b3c2182aa25863f` s_813000.torrent (3288.0% → 33.1%)
- `88022f453f09a4523a4455a5d4b9670b18bc174c` r_5570000_minus_libgen.is,zlib.torrent (now 8.7%)
- `8932712c645df2d59e699d5b188beb4fef28a505` r_5609000_minus_libgen.is,zlib.torrent (now 3.9%)
- `8a0fb096698ccd081ec4dc37df6a644a257f0f86` r_5465000_minus_libgen.is,zlib.torrent (now 5.3%)
- `8a6a98c73deb064a199efa964d84bc84474ae19d` r_2516000_minus_libgen.is,zlib.torrent (now 14.8%)
- `8dd5f90af29b9fc433ecfe0a3011a2c9d3d27f3b` r_3438000_minus_libgen.is,zlib.torrent (now 20.6%)
- `8e1fd3bbaa13705ac0f6989be6c5a83dc1e10862` r_5466000_minus_libgen.is,zlib.torrent (now 1.4%)
- `92993eaf74c9216a5fd480e0b92d139e2315c8a9` r_2685000_minus_libgen.is,zlib.torrent (now 22.0%)
- `92997409b54fe0d8ddebaf4a7bee81689544fbbd` r_3362000_minus_libgen.is,zlib.torrent (now 2.7%)
- `9a59c51cdd3bf728cb7bd74442984242ac241ebf` r_2566000_minus_libgen.is,zlib.torrent (now 46.3%)
- `9c57003d8d06bc5e0b450f3907d8f9e8d845390b` r_3358000_minus_libgen.is,zlib.torrent (now 7.2%)
- `9d3b6279060853df1601603bff9154fd23705708` r_3430000_minus_libgen.is,zlib.torrent (now 0.7%)
- `9d74097a9728306350f13c891bb5f38f60dbd699` f_3476000_minus_libgen.is,zlib.torrent (now 34.9%)
- `9e6080f333f3586d62c1b2d25a3cf084f312dec4` r_2606000_minus_libgen.is,zlib.torrent (now 47.3%)
- `9e89dacc64378c050b6f7327cd1fca66b6e0277d` r_3448000_minus_libgen.is,zlib.torrent (now 14.6%)
- `a05b2e3468e2f0213cb1fa1624f92ee122c6fc26` r_2995000_minus_libgen.is,zlib.torrent (now 7.3%)
- `a690729bfeb9825d3728c92d2d9fe0800937b8fc` r_5633000_minus_libgen.is,zlib.torrent (now 14.4%)
- `b250414b315a70f22df26d20892cf0e9eaa58335` r_2787000_minus_libgen.is,zlib.torrent (now 42.9%)
- `b6c6f4d5aa9ac89738d8985d75b2745ff6a4c212` f_3142000.torrent (now 1.5%)
- `bf7b6d4017b3ae94fb4aca7a8d0f2980df1ecb0b` r_2975000_minus_libgen.is,zlib.torrent (now 2.3%)
- `bfdba9b368013c8e3f4cfd5dc0ae036a25bf636f` r_2642000_minus_libgen.is,zlib.torrent (now 19.4%)
- `c14444bbe4200f868e0cf5002944877af397de40` r_2963000_minus_libgen.is,zlib.torrent (now 8.6%)
- `c1639f3b648395942a33a985d89ae951a1c6751d` r_2479000_minus_libgen.is,zlib.torrent (now 18.0%)
- `c2e2d0cad83b251f8a4a5f2c6e08b797ef3a9a9a` r_2569000_minus_libgen.is,zlib.torrent (now 31.5%)
- `c32f5529bb989d5dda14308f582a361b9b9b408c` r_2826000_minus_libgen.is,zlib.torrent (now 13.1%)
- `c34d77e83a75c28993428bef4d7d6173dfaba06f` r_6527000.torrent (now 0.8%)
- `c35db23409e42e3d900933036a66435c4344a694` r_3456000_minus_libgen.is,zlib.torrent (now 1.7%)
- `c46b592eaed9b565e5443828d8749d46816d41b9` r_3462000_minus_libgen.is,zlib.torrent (now 20.8%)
- `c5758bc136f80f084c624e54d096751772330e69` r_2948000_minus_libgen.is,zlib.torrent (1545.0% → 17.6%)
- `c95e349a4860d8ca14ebac8d4e33c5fd70fbd783` r_5580000_minus_libgen.is,zlib.torrent (now 2.7%)
- `d3705c20709e157a8f223bfa3aeceb562dc786aa` r_3417000_minus_libgen.is,zlib.torrent (now 40.2%)
- `d468865b9d86e91fbad081de7564590c2aa0b972` r_5575000_minus_libgen.is,zlib.torrent (2743.0% → 28.0%)
- `d48dfa999bfe2b224105091009266282424f0397` r_3342000_minus_libgen.is,zlib.torrent (now 1.3%)
- `d4cb3ff4e106adf8f6551a8b930e0424940b6779` s_976000.torrent (now 27.4%)
- `d5cba0efc3db96064f45fea5b2836f20abff7da3` r_6581000.torrent (now 1.6%)
- `da3a02990f51a37473e19d553c74b0b299f6b801` r_2537000_minus_libgen.is,zlib.torrent (now 8.1%)
- `dc8ce415f0788a0e83cfb0c0ec906b8fb260fc01` r_2918000_minus_libgen.is,zlib.torrent (now 20.7%)
- `e37bf82d3dd8f6e20d5480e2464bc6fd0b43be72` r_3435000_minus_libgen.is,zlib.torrent (now 12.9%)
- `e68d47b5522b88f91059cdb6cc8dce37ecec7c9b` r_5634000_minus_libgen.is,zlib.torrent (now 3.5%)
- `e7898122889d345738828c0eb7f0d63621ac69e8` r_2638000_minus_libgen.is,zlib.torrent (now 18.5%)
- `e80ecb1cbb5453dd473fd44786d686130d94506e` r_2870000_minus_libgen.is,zlib.torrent (now 4.5%)
- `e8bc0f53844820444088a1f4a499fb7c9e33dafa` r_3146000_minus_libgen.is,zlib.torrent (now 0.0%)
- `ea7d7abcadce7eebe70a95ea9e05e15b12bafe38` r_3440000_minus_libgen.is,zlib.torrent (now 3.7%)
- `eac2fe5723e6009aa7410b9ef47e17168be2859f` r_3319000_minus_libgen.is,zlib.torrent (now 11.7%)
- `ecdf33aeeb749b131f5f3dcef261da55284d0f5b` r_3460000_minus_libgen.is,zlib.torrent (now 2.4%)
- `edba02cec4613aecd258c079058954509f23f115` r_6565000.torrent (now 13.1%)
- `ef80106c4b4a4e0a74e13697740a7fb7b19ab5ea` r_2877000_minus_libgen.is,zlib.torrent (now 9.1%)
- `f1194f0953ca5453af2b424a24e69801e9c35cbb` r_5579000_minus_libgen.is,zlib.torrent (now 22.8%)
- `f45f8ee7e913bdeb259e1bed121f2d501cd0c1de` r_3365000_minus_libgen.is,zlib.torrent (now 12.3%)
- `f76d4dbcc70e8155a219f7ce8702d701bdcbee56` r_2964000_minus_libgen.is,zlib.torrent (now 12.3%)
- `f8aef30b4c93afcc410b6922c5e7f8911cef5319` r_3441000_minus_libgen.is,zlib.torrent (now 6.0%)
- `f93624ba3ba052738b9f1f88187c59d093e9f4bf` r_2833000_minus_libgen.is,zlib.torrent (now 9.0%)
- `f9ad7a1a032122b5b157b454b70ac4d1a1fe4c01` r_5407000_minus_libgen.is,zlib.torrent (now 41.3%)
- `fb5c2197d13acf7285d9ee3df2d9e9062ffe7ec1` r_2544000_minus_libgen.is,zlib.torrent (now 0.9%)
- `fb75960f777262259208d5848f4a70cc02605ef7` r_3451000_minus_libgen.is,zlib.torrent (now 19.6%)
- `fcc4ab30f2951e6c562c03afda4ca42542a226a6` r_6484000.torrent (now 6.5%)
- `fd684a280dd2f1094d760ccd00aeb18da4c86f76` m_1277000.torrent (now 22.9%)
