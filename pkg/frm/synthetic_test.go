package frm_test

import (
	"testing"

	"vb3dec/internal/fixture"
	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
)

func TestSyntheticUIAShapeControl(t *testing.T) {
	f, err := ne.Open(fixture.Path(t, fixture.Synthetic, "syn_ui_a", "SYN_UI_A.EXE"))
	if err != nil {
		t.Fatalf("ne.Open failed: %v", err)
	}
	forms, proj, err := frm.ExtractForms(f, frm.ExtractOptions{})
	if err != nil {
		t.Fatalf("ExtractForms failed: %v", err)
	}
	if len(proj.Warnings) != 0 {
		t.Errorf("unexpected project warnings: %v", proj.Warnings)
	}
	if len(forms) != 3 {
		t.Fatalf("expected 3 forms, got %d", len(forms))
	}

	mainForm := forms[0].Form
	if len(mainForm.Warnings) != 0 {
		t.Errorf("unexpected form warnings: %v", mainForm.Warnings)
	}

	var foundShape *frm.ControlNode
	var walk func(nodes []*frm.ControlNode)
	walk = func(nodes []*frm.ControlNode) {
		for _, n := range nodes {
			if n.Name == "shpLed" {
				foundShape = n
				return
			}
			walk(n.Children)
		}
	}
	walk(mainForm.Root.Children)

	if foundShape == nil {
		t.Fatalf("expected control shpLed on MAIN.FRM")
	}
	if foundShape.TypeName != frm.CtrlShape {
		t.Errorf("expected shpLed TypeName=%q, got %q", frm.CtrlShape, foundShape.TypeName)
	}
}
