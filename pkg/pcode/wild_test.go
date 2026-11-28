package pcode_test

import (
	"testing"

	"vb3dec/internal/fixture"
	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
	"vb3dec/pkg/pcode"
)

func TestWildFixturesExtractAndDecompile(t *testing.T) {
	samples := []struct {
		dir string
		exe string
	}{
		{fixture.FF, "FF.EXE"},
		{fixture.Bascode, "BASCODE.EXE"},
		{fixture.Empire, "EMPIRE.EXE"},
		{fixture.Blkrepl, "BLKREPL.EXE"},
		{fixture.QDialer, "QDIALER.EXE"},
		{fixture.VuGrafix, "VUGRAFIX.EXE"},
	}

	for _, s := range samples {
		t.Run(s.exe, func(t *testing.T) {
			f, err := ne.Open(fixture.Path(t, s.dir, s.exe))
			if err != nil {
				t.Fatalf("ne.Open failed: %v", err)
			}
			opts := frm.ExtractOptions{VBXDirs: []string{fixture.Dir(t, s.dir)}}

			forms, _, err := frm.ExtractForms(f, opts)
			if err != nil {
				t.Fatalf("ExtractForms failed: %v", err)
			}
			if len(forms) == 0 {
				t.Fatalf("expected at least 1 form")
			}

			proj, err := pcode.ParseProject(f, opts)
			if err != nil {
				t.Fatalf("ParseProject failed: %v", err)
			}
			d := pcode.NewDisassembler(proj)
			localCount := 0
			for _, p := range proj.Procedures {
				if p.IsLocal {
					localCount++
				}
			}
			if localCount == 0 {
				t.Fatalf("expected local procedures > 0")
			}
			for _, mod := range proj.Modules {
				if _, err := d.DisassembleModule(mod); err != nil {
					t.Fatalf("DisassembleModule(%s) failed: %v", mod.Name, err)
				}
			}
		})
	}
}
