# Test input

This directory holds the sample Visual Basic 3 programs used by the fixture-based tests and the examples in the root README. Each sample lives in its own directory together with the companion files it was distributed with, because the decompiler resolves custom controls (`.VBX`) and copies companion libraries from the executable's directory. Samples ship different versions of shared files (for example `THREED.VBX`), so they are not shared between directories.

The Go packages and command-line tools build without these files. Tests locate fixtures through `internal/fixture` and fail when a fixture they need is missing.

## Layout

```text
test_input/
  ff/        Final Fantasy Extreme (VBGuard-protected)
    names/   Control name mapping files for the -names option
  bascode/   BasCode for Windows 1.2 (unprotected; THREED.VBX, CMDIALOG.VBX)
  empire/    World Empire III (unprotected; THREED.VBX)
  blkrepl/   BlockReplacer v2 (unprotected; CMDIALOG.VBX, THREED.VBX)
  qdialer/   QDialer v2.07 (unprotected; CMDIALOG.VBX, CSFORM.VBX, GS.VBX, GSV.VBX)
  vugrafix/  VuGrafix v1.3 (unprotected; CMDIALOG.VBX, IMVB3.VBX)
  synthetic/ Original distributable VB3 test projects (source + .EXE + *_VG.EXE)
  */_archive Original distribution archives the sample was extracted from
```

## Samples

| Directory | Program | Executable | Notes |
| :--- | :--- | :--- | :--- |
| `ff/` | *Final Fantasy Extreme* | `FF.EXE` | Primary sample discussed in the root README. Control and form names were stripped by VBGuard. The `names/` files list the generated names (`frm1`, `control1`, ...), one line per control ID, as a template for assigning readable names by hand. |
| `bascode/` | BasCode for Windows 1.2 | `BASCODE.EXE` | Basic source code librarian. Keeps its form and control name tables; two code modules and six forms with nested 3D frames. |
| `empire/` | World Empire III | `EMPIRE.EXE` | Strategy game. Keeps its name tables; a declaration-only code module, control arrays, Line controls and many pictures. The game's data files (`.BMP`, `.MID`, `.VBL`, ...) are kept as distributed. |
| `blkrepl/` | BlockReplacer v2 | `BLKREPL.EXE` | Text block search/replace utility with `CMDIALOG.VBX` and `THREED.VBX`. |
| `qdialer/` | QDialer v2.07 | `QDIALER.EXE` | Modem/BBS dialer utility with `CMDIALOG.VBX`, `CSFORM.VBX`, `GS.VBX`, and `GSV.VBX`. |
| `vugrafix/` | VuGrafix v1.3 | `VUGRAFIX.EXE` | Image viewer/converter with `CMDIALOG.VBX` and `IMVB3.VBX`. |

- **`ff/FF.DLL`** is the Final Fantasy Extreme companion library. It is copied into generated project output but is not required to parse the executable.
- **`ff/MCI.VBX`** is the Microsoft Multimedia Control used by `FF.EXE`; its control model is read to decode `MMControl` properties and events.
- **`ff/VBRUN300.DLL`** is Microsoft's Visual Basic 3 runtime. The decompiler neither loads nor executes it; `cmd/vbrunprops` reads its control and global object models to regenerate `pkg/vbx/vbrun_tables.go`.

## Checksums (SHA-256)

| File | SHA-256 |
| :--- | :--- |
| `ff/FF.EXE` | `e11763a4728ca1709285b2af12f29bd84f678c0a479d0e00f8264513412cab6f` |
| `ff/FF.DLL` | `586713ad158f200f7d11750cd7208e0872e9a6eac51b97de79b3ed9cc70fdb7d` |
| `ff/MCI.VBX` | `5ddfe8dccea577264feb8acf27761aaf757bb538ebec78fe5ff48fbb04e8dbb1` |
| `ff/VBRUN300.DLL` | `eb66f71dd14b01eb3df7409b0ad73e41589046ad5bf16152f06617093f63087e` |
| `bascode/BASCODE.EXE` | `dfdb4d5e559c81c1e66d744bd8f3ca6313fd54a4307cf6b56e6b77a35a37a0a3` |
| `bascode/THREED.VBX` | `825fccdc01f2119c9584378eed46825791d5fd416d366b390122e508b85f65c4` |
| `bascode/CMDIALOG.VBX` | `e16247d7c0a2d157c3d52f81cb8c93b84698903c8e06100346c2802f7cf1b3ab` |
| `bascode/COMMDLG.DLL` | `b962e6787daaa2afb14dc56c854c00159410ac50e2d5ba902b9052ee3080000d` |
| `bascode/_archive/bascde12.zip` | `b840928ede94a83ec2e48df8db4b78f486f34f20e0f30d5fbda355000be158fa` |
| `empire/EMPIRE.EXE` | `314b2b991a8ca06acedd1bb7e58c6b7b730660c9195363d6f3df3604f6f9b512` |
| `empire/THREED.VBX` | `dca653cc793c8581504b2b614e275da9782573882da6ede2d8a64c9840671e09` |
| `empire/_archive/_9empwin.zip` | `40708faade452db5f57cc8ebb23f24e221ccbf655e059b2d6a82dc8f3104f4c5` |
| `blkrepl/BLKREPL.EXE` | `26b7f24e264aa93ec0d2dbadf625e32cd689574c5d2b9caaf8a68cc00180951b` |
| `blkrepl/_archive/BLKREPL2.ZIP` | `2f47890f45d5629797b8e71796b6d9c9213d77eed9fc809a155a5a7aa47327d9` |
| `qdialer/QDIALER.EXE` | `6dffd034d5f5bfacf01de497b2eca10dbc861c8ece874d74910c841603f089bb` |
| `qdialer/_archive/QDLR207.ZIP` | `95bb4e638877a109905a05ab378557d0f3e1a2216e3dea279fbad1a08e88cde4` |
| `vugrafix/VUGRAFIX.EXE` | `7eae3628229d09529cd49f8131f8d1905a9e296112d7de810f9e938cb100fcd0` |
| `vugrafix/_archive/VUGRAF13.ZIP` | `6a29024f9a78fbdd3b4c2536d18c4210294fd7261616885374474aee969da174` |

## Synthetic Fixtures (`synthetic/`)

Unlike the third-party shareware samples above, the projects under `test_input/synthetic/` are original Visual Basic 3.0 programs authored specifically for testing `vb3dec` and generating ground-truth binary layouts. Both their VB3 source files (`.MAK`, `.FRM`, `.FRX`, `.BAS`) and compiled binaries (`.EXE` plus VBGuard-simulated `*_VG.EXE` twins generated via `cmd/vbguard`) are versioned in this repository, with `.EXE` and `.FRX` binaries tracked via Git LFS (see [`.gitattributes`](../.gitattributes)).

| Directory | Executables | Purpose / Features Exercised |
| :--- | :--- | :--- |
| `synthetic/smoketest/` | `SMOKETST.EXE`, `SMOKETST_VG.EXE` | Minimal 1-form, 1-module toolchain smoke test. |
| `synthetic/syn_math/` | `SYN_MATH.EXE`, `SYN_MATH_VG.EXE` | Code-heavy numerical routines (Simpson integration, bisection, matrix ops, primes, recursion) across 3 `.BAS` modules. |
| `synthetic/syn_algo/` | `SYN_ALGO.EXE`, `SYN_ALGO_VG.EXE` | Code-heavy algorithms (QuickSort, binary search, Dijkstra, 0/1 knapsack DP, edit distance) across 3 `.BAS` modules. |
| `synthetic/syn_ui_a/` | `SYN_UI_A.EXE`, `SYN_UI_A_VG.EXE` | Resource-heavy multi-form UI with 24+ controls (`Menu`, `CheckBox`, `VScrollBar`, `DriveListBox`, `DirListBox`, `FileListBox`, `Shape`, `Timer`, `ComboBox`, `ListBox`, `Frame`). |
| `synthetic/syn_ui_b/` | `SYN_UI_B.EXE`, `SYN_UI_B_VG.EXE` | Resource-heavy multi-form dashboard with multi-member control arrays (`lblField`, `txtField`, `chkFlag`, `optTier`). |
| `synthetic/syn_strs/` | `SYN_STRS.EXE`, `SYN_STRS_VG.EXE` | Static-data-heavy `Select Case` string literal pools and multi-sentence text blocks. |
| `synthetic/syn_asst/` | `SYN_ASST.EXE`, `SYN_ASST_VG.EXE` | Static-data-heavy `.FRX` containers embedding 1 `.ico` and 7 `.bmp` assets across `PictureBox` and `Image` controls. |
| `synthetic/syn_game/` | `SYN_GAME.EXE`, `SYN_GAME_VG.EXE` | Balanced 3-form turn-based dungeon arena combining UI, `.FRX` icon/crest, combat logic, and globals. |
| `synthetic/syn_util/` | `SYN_UTIL.EXE`, `SYN_UTIL_VG.EXE` | Balanced 3-form CSV/checksum analyzer, hex converter, and log viewer. |
| `synthetic/syn_open/` | `SYN_OPEN.EXE`, `SYN_OPEN_VG.EXE` | 25 `Open` statement variants covering `Access` (`Read`, `Write`, `Read Write`), `Lock` (`Shared`, `Lock Read`, `Lock Write`, `Lock Read Write`), file modes, omitted `For`, and `Len =`. |

## Obtaining fixtures

The third-party samples (`ff/`, `bascode/`, `empire/`) are third-party software (BasCode and World Empire III are shareware). The decompiler only reads them; do not execute them. Place files here only when you have the legal right to possess and use them. Appropriate sources may include your own archival copy, an authorized Visual Basic 3 or Windows distribution, or another source whose license permits the relevant use. The project does not redistribute those third-party binaries as part of its source license, and each file may have separate copyright or redistribution terms.

The directory-level `.gitignore` is an allow list for third-party samples: only this README, the `.gitignore` itself, `ff/names/` mappings, and `synthetic/` (via its own `.gitignore`) are versioned, so locally supplied third-party programs, data files, and archives are not added by accident.

## Adding a sample

1. Create `test_input/<name>/` and extract the program's distribution into it, keeping the original archive under `_archive/`.
2. Add the directory to the tables above, with checksums of the executable and its companion files.
3. Add a constant for it in `internal/fixture` and write tests that open it through `fixture.Path`.

Candidate VB3 programs identified but not yet added: IGNITION v1.01, The Craps Engine 1.1, World Flags, 12 Months Screen Calendar 1.0, WinView v1.10.
