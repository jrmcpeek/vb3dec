package pcode

import (
	"encoding/binary"
	"strings"
	"testing"

	"vb3dec/pkg/vbx"
)

func findPToken(t *testing.T, tbl *OpcodeTable, tokenID uint16) uint16 {
	t.Helper()
	for pt := 0; pt < 0x10000; pt++ {
		info, _ := tbl.Lookup(uint16(pt))
		if info != nil && info.TokenID == tokenID {
			return uint16(pt)
		}
	}
	t.Fatalf("no pToken found for TokenID %d", tokenID)
	return 0
}

func TestObjectParameterInferenceFromMeAndControls(t *testing.T) {
	tbl := GetOpcodeTable()

	tokMe := findPToken(t, tbl, 327)       // Me
	tokVar := findPToken(t, tbl, 11)       // var
	tokPopVar := findPToken(t, tbl, 17)    // pop.var
	tokPopVarArr := findPToken(t, tbl, 19) // pop.var()
	tokPopVarEq := findPToken(t, tbl, 18)  // pop.var=
	tokConstInt := findPToken(t, tbl, 229) // c%
	tokCall := findPToken(t, tbl, 35)      // Call
	tokNL := findPToken(t, tbl, 0)         // nl
	tokEOS := findPToken(t, tbl, 9)        // eos

	appendU16 := func(buf *[]byte, vals ...uint16) {
		for _, v := range vals {
			*buf = append(*buf, byte(v), byte(v>>8))
		}
	}

	// Helper sub taking a Form (called with Me)
	var formHelperBC []byte
	appendU16(&formHelperBC, tokConstInt, 0, tokVar, 0x0010, tokPopVarEq, 0xC009, tokNL, tokEOS)
	formHelper := &Procedure{Name: "subWithForm", IsLocal: true, ModuleIndex: 1, Bytecode: formHelperBC}

	// Helper sub taking a CheckBox (called with Check1(0))
	var checkHelperBC []byte
	appendU16(&checkHelperBC, tokConstInt, 0, tokVar, 0x0010, tokPopVarEq, 0xC009, tokNL, tokEOS)
	checkHelper := &Procedure{Name: "subWithCheck", IsLocal: true, ModuleIndex: 1, Bytecode: checkHelperBC}

	// Helper sub taking mixed controls (called with Check1 and Text1)
	var mixedHelperBC []byte
	appendU16(&mixedHelperBC, tokConstInt, 0, tokVar, 0x0010, tokPopVarEq, 0xC008, tokNL, tokEOS)
	mixedHelper := &Procedure{Name: "subWithMixed", IsLocal: true, ModuleIndex: 1, Bytecode: mixedHelperBC}

	// Caller inside Form1:
	//   Call subWithForm(Me)
	//   Call subWithCheck(Me.Check1(0))
	//   Call subWithMixed(Me.Check1)
	//   Call subWithMixed(Me.Text1)
	var callerBC []byte
	appendU16(&callerBC, tokMe, tokCall, 1, 0x0010, tokNL)
	appendU16(&callerBC, tokConstInt, 0, tokMe, tokPopVarArr, 1, 0x8001, tokCall, 1, 0x0012, tokNL)
	appendU16(&callerBC, tokMe, tokPopVar, 0x8001, tokCall, 1, 0x0014, tokNL)
	appendU16(&callerBC, tokMe, tokPopVar, 0x8002, tokCall, 1, 0x0014, tokNL, tokEOS)

	basMod := &Module{
		Index:      1,
		Name:       "Module1",
		Procedures: []*Procedure{formHelper, checkHelper, mixedHelper},
	}
	formMod := &Module{
		Index:  2,
		Name:   "Form1",
		IsForm: true,
		ControlMap: map[uint16]string{
			0x0010: "subWithForm",
			0x0012: "subWithCheck",
			0x0014: "subWithMixed",
		},
		ControlByIndex: map[int]string{
			1: "Check1",
			2: "Text1",
		},
		ControlModels: map[string]*vbx.Model{
			"Me":     vbx.BuiltinModels["Form"],
			"Form1":  vbx.BuiltinModels["Form"],
			"Check1": vbx.BuiltinModels["Check"],
			"Text1":  vbx.BuiltinModels["Text"],
		},
		Procedures: []*Procedure{
			{Name: "Form_Load", IsLocal: true, ModuleIndex: 2, Bytecode: callerBC},
		},
	}
	proj := &Project{Modules: []*Module{basMod, formMod}}

	if err := resolveByValParameters(proj); err != nil {
		t.Fatalf("resolveByValParameters failed: %v", err)
	}

	d := NewDisassembler(proj)

	gotForm, err := d.DisassembleProcedure(formHelper)
	if err != nil {
		t.Fatalf("DisassembleProcedure(formHelper) failed: %v", err)
	}
	if !strings.Contains(gotForm, "Sub subWithForm (p0010 As Form)") {
		t.Errorf("expected Form parameter from Me call site, got:\n%s", gotForm)
	}
	if !strings.Contains(gotForm, "p0010.Enabled = 0") {
		t.Errorf("expected Form property 0xC009 to resolve to Enabled, got:\n%s", gotForm)
	}

	gotCheck, err := d.DisassembleProcedure(checkHelper)
	if err != nil {
		t.Fatalf("DisassembleProcedure(checkHelper) failed: %v", err)
	}
	if !strings.Contains(gotCheck, "Sub subWithCheck (p0010 As Control)") {
		t.Errorf("expected Control parameter from Check1(0) call site, got:\n%s", gotCheck)
	}
	if !strings.Contains(gotCheck, "p0010.Enabled = 0") {
		t.Errorf("expected CheckBox property 0xC009 to resolve to Enabled, got:\n%s", gotCheck)
	}

	gotMixed, err := d.DisassembleProcedure(mixedHelper)
	if err != nil {
		t.Fatalf("DisassembleProcedure(mixedHelper) failed: %v", err)
	}
	if !strings.Contains(gotMixed, "Sub subWithMixed (p0010 As Control)") {
		t.Errorf("expected Control parameter for mixed control call sites, got:\n%s", gotMixed)
	}
}

func TestSignedArrayLowerBounds(t *testing.T) {
	// Build a minimal modBytes buffer where parseModuleVarBounds sees a 1D
	// Integer array with 11 elements starting at -5 (i.e. -5 To 5).
	words := make([]uint16, 16)
	// off = 0 -> tokenIndex = 0, p027E = 3
	words[1] = 0x4001 // wMinus2: static array flag + 1 dimension
	words[2] = 0xC101 // wMinus1: 0xC100 array marker + Integer (1)
	// Dimension descriptor at p027E + 6 = 9
	words[9] = 11              // count
	words[10] = uint16(0xFFFB) // base = -5 (int16)

	modBytes := make([]byte, len(words)*2)
	for i, w := range words {
		binary.LittleEndian.PutUint16(modBytes[i*2:i*2+2], w)
	}

	bounds, typ := parseModuleVarBounds(modBytes, 0)
	if bounds != "(-5 To 5)" || typ != "Integer" {
		t.Errorf("parseModuleVarBounds = (%q, %q), want (%q, %q)", bounds, typ, "(-5 To 5)", "Integer")
	}
}
