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
