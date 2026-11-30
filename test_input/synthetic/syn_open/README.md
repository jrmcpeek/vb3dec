# Synthetic VB3 `Open` Access/Lock fixture

**Purpose:** A tiny, independently written Visual Basic 3 project intended for
Jamie McPeek's `vb3dec` test suite, based on his response in
https://github.com/jrmcpeek/vb3dec/issues/1.

## Files

- `VB3OPEN.MAK` — standard VB3 project file, with the main form first.
- `MAIN.FRM` — one button and a list of results.
- `OPENMOD.BAS` — 20 literal VB3 `Open` statements.

The fixture covers all **12 combinations** of three `Access` choices
(`Read`, `Write`, `Read Write`) and four sharing/locking choices (`Shared`,
`Lock Read`, `Lock Write`, `Lock Read Write`), plus three access-only,
four lock-only and one unqualified control case. All use `For Binary` so
that only the target flags vary.

## User-side VB3 test

1. Extract the archive to a writable, short-path folder (for example
   `C:\VB3TEST`).
2. Open `VB3OPEN.MAK` in Visual Basic 3. If needed, select **Start Up From:
   frmMain** in Options / Project.
3. Compile to `VB3OPEN.EXE`. The contributor successfully compiled this
   project using the original Visual Basic 3 environment on 2026-11-30.
   If another VB3 installation rejects a line, record the **exact error
   text, line, and VB3 version**.
4. Optionally run the executable and choose **Run Open variants**. It creates
   only `VB3OPEN.TMP` in the current working directory if that name is free;
   it will refuse to overwrite an existing file and tries to remove its own
   file after the test. **Use a disposable, writable test directory.**
5. Some combinations may produce **runtime errors** depending on the OS,
   file-sharing configuration or filesystem. The key evidence for Jamie is
   whether the source compiles and how `vb3dec` reconstructs each `Open`.
6. Compare the source statements in `OPENMOD.BAS` to the decompiled output.

## Test-fixture rights

No Descent Master code, binary, save file, historical resource or icon is
included. This is independently authored synthetic source. The contributor
may offer it to the `vb3dec` project as a freely reusable regression fixture;
confirm the preferred license with the maintainer before adding it upstream.

## Compilation status

**Verified by the contributor on 2026-11-30:** compiled successfully with
Visual Basic 3 and executed all 20 cases; the test UI reported OK for all
cases and confirmed removal of the temporary file. This verifies the VB3
source and its observed runtime behavior in that environment, **not** yet
the accuracy of `vb3dec`'s recovered Access/Lock flags. No compiled EXE is
included in this contribution.
