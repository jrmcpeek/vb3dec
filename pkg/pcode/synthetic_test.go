package pcode_test

import (
	"strings"
	"testing"

	"vb3dec/internal/fixture"
	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
	"vb3dec/pkg/pcode"
)

func TestSyntheticUnloadMeAndZeroUnhandled(t *testing.T) {
	samples := [][]string{
		{"smoketest", "SMOKETST.EXE"},
		{"syn_algo", "SYN_ALGO.EXE"},
		{"syn_asst", "SYN_ASST.EXE"},
		{"syn_game", "SYN_GAME.EXE"},
		{"syn_math", "SYN_MATH.EXE"},
		{"syn_open", "SYN_OPEN.EXE"},
		{"syn_strs", "SYN_STRS.EXE"},
		{"syn_ui_a", "SYN_UI_A.EXE"},
		{"syn_ui_b", "SYN_UI_B.EXE"},
		{"syn_util", "SYN_UTIL.EXE"},
	}

	for _, s := range samples {
		t.Run(s[1], func(t *testing.T) {
			f, err := ne.Open(fixture.Path(t, fixture.Synthetic, s[0], s[1]))
			if err != nil {
				t.Fatalf("ne.Open failed: %v", err)
			}
			proj, err := pcode.ParseProject(f, frm.ExtractOptions{})
			if err != nil {
				t.Fatalf("ParseProject failed: %v", err)
			}
			d := pcode.NewDisassembler(proj)

			var sawUnloadMe bool
			for _, mod := range proj.Modules {
				code, err := d.DisassembleModule(mod)
				if err != nil {
					t.Fatalf("DisassembleModule(%s) failed: %v", mod.Name, err)
				}
				if strings.Contains(code, "vb3dec: unhandled P-code:") {
					t.Errorf("module %s had unhandled P-code:\n%s", mod.Name, code)
				}
				if strings.Contains(code, "Unload Me") {
					sawUnloadMe = true
				}
			}
			if s[1] == "SYN_UI_A.EXE" && !sawUnloadMe {
				t.Errorf("expected 'Unload Me' in SYN_UI_A.EXE decompiled output")
			}
		})
	}
}

func TestSyntheticOpenAccessLock(t *testing.T) {
	wantOpenStmts := []string{
		"Open p0010 For Binary Access Read Shared As #l0014",
		"Open p0010 For Binary Access Read Lock Read As #l0014",
		"Open p0010 For Binary Access Read Lock Write As #l0014",
		"Open p0010 For Binary Access Read Lock Read Write As #l0014",
		"Open p0010 For Binary Access Write Shared As #l0014",
		"Open p0010 For Binary Access Write Lock Read As #l0014",
		"Open p0010 For Binary Access Write Lock Write As #l0014",
		"Open p0010 For Binary Access Write Lock Read Write As #l0014",
		"Open p0010 For Binary Access Read Write Shared As #l0014",
		"Open p0010 For Binary Access Read Write Lock Read As #l0014",
		"Open p0010 For Binary Access Read Write Lock Write As #l0014",
		"Open p0010 For Binary Access Read Write Lock Read Write As #l0014",
		"Open p0010 For Binary Access Read As #l0014",
		"Open p0010 For Binary Access Write As #l0014",
		"Open p0010 For Binary Access Read Write As #l0014",
		"Open p0010 For Binary Shared As #l0014",
		"Open p0010 For Binary Lock Read As #l0014",
		"Open p0010 For Binary Lock Write As #l0014",
		"Open p0010 For Binary Lock Read Write As #l0014",
		"Open p0010 For Binary As #l0014",
		"Open p0010 For Random Access Read Write Lock Read Write As #l0014 Len = 64",
		"Open p0010 For Input Access Read Shared As #l0014 Len = 512",
		"Open p0010 For Output Lock Write As #l0014",
		"Open p0010 For Append Access Write Lock Read Write As #l0014",
		"Open p0010 For Random As #l0014",
	}

	for _, exe := range []string{"SYN_OPEN.EXE", "SYN_OPEN_VG.EXE"} {
		t.Run(exe, func(t *testing.T) {
			f, err := ne.Open(fixture.Path(t, fixture.Synthetic, "syn_open", exe))
			if err != nil {
				t.Fatalf("ne.Open failed: %v", err)
			}
			proj, err := pcode.ParseProject(f, frm.ExtractOptions{})
			if err != nil {
				t.Fatalf("ParseProject failed: %v", err)
			}
			d := pcode.NewDisassembler(proj)

			var combined strings.Builder
			for _, mod := range proj.Modules {
				code, err := d.DisassembleModule(mod)
				if err != nil {
					t.Fatalf("DisassembleModule(%s) failed: %v", mod.Name, err)
				}
				if strings.Contains(code, "vb3dec: unhandled P-code:") {
					t.Errorf("module %s had unhandled P-code:\n%s", mod.Name, code)
				}
				combined.WriteString(code)
				combined.WriteByte('\n')
			}

			out := combined.String()
			for i, want := range wantOpenStmts {
				if !strings.Contains(out, want) {
					t.Errorf("case %d: missing %q in decompiled output", i+1, want)
				}
			}
		})
	}
}
