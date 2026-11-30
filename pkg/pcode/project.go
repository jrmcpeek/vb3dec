package pcode

import (
	"encoding/binary"
	"fmt"
	"sort"
	"strings"

	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
	"vb3dec/pkg/vbx"
	"vb3dec/pkg/win1252"
)

// ror3 performs a 16-bit right rotation by 3 bits.
func ror3(v uint16) uint16 {
	return (v >> 3) | ((v & 7) << 13)
}

// rol3 performs a 16-bit left rotation by 3 bits.
func rol3(v uint16) uint16 {
	return (v << 3) | ((v >> 13) & 7)
}

// Procedure represents a disassembled or declared procedure in a VB3 executable.
type Procedure struct {
	Index       int            // 1-based global procedure index (1..N)
	Name        string         // e.g. "fn006F", "sub009D", "control1_Click", "Form_Load"
	NameID      uint16         // 16-bit identifier from descriptor word 2
	DescOffset  uint16         // In-segment offset in Segment 3 (e.g. 0x0790)
	ProcPtr     uint16         // Procedure descriptor pointer (currProcPtr, e.g. 1936)
	ModuleID    uint16         // Parent module ID (desc word 10)
	ModuleIndex int            // 1-based module index
	SubOrFunc   uint16         // Procedure type flags (desc word 6)
	PubOrPriv   uint16         // Public/Private flags (desc word 7)
	IsExt       uint16         // Flags (desc word 11)
	IsLocal     bool           // true if isExt & 1 == 1 (has bytecode body)
	CodeSeg     int            // 1-based NE segment index (e.g. 4..17)
	CodeOffset  uint16         // Start offset in code segment
	CodeSize    uint16         // End offset / size in code segment
	Bytecode    []byte         // Raw P-code bytecode
	DeclString  string         // Emitted procedure declaration / header
	Decompiled  string         // Decompiled procedure source text
	LibName     string         // Dynamically resolved library for external declarations (e.g. "ff.dll", "User", "kernel")
	AliasName   string         // Dynamically resolved alias for external declarations (e.g. "FindChildByClass")
	ParamByVal  map[int]bool   // 0-based parameter index -> true if ByVal
	ParamTypes  map[int]string // 0-based parameter index -> inferred parameter type
	// ParamModels maps a 0-based parameter index to the model of the form or
	// control that every call site passes for it.
	ParamModels map[int]*vbx.Model
	IsEvent     bool         // Event procedure of a form or control
	EventParams []EventParam // Parameters of an event procedure
	// ExternParams is the parameter list of an external declaration, inferred
	// from its call sites (nil if it is never called).
	ExternParams []string
}

// IsFunction reports whether the descriptor carries a return type.
// VB3 encodes zero for Subs and the return type code in the high byte for Functions.
func (p *Procedure) IsFunction() bool {
	return p != nil && ((p.SubOrFunc>>8)&7) != 0
}

// DeclaredName returns the public name used in declarations and invocations.
func (p *Procedure) DeclaredName() string {
	if !p.IsLocal && (strings.HasPrefix(p.Name, "sub") || strings.HasPrefix(p.Name, "fn")) {
		return "ext" + p.Name
	}
	return p.Name
}

// Module represents a code module or form code container in the VB3 project.
type Module struct {
	Index          int                   // 1-based module index (1..N)
	ID             uint16                // Module identifier (e.g. 0x0048, 0x0950)
	Name           string                // e.g. "Module1", "frm1", "frm5"
	IsForm         bool                  // true if module is backed by a form
	FormIndex      int                   // 1-based form index if Form
	Procedures     []*Procedure          // Procedures belonging to this module
	ControlMap     map[uint16]string     // Data segment offset -> control name or form name
	ControlModels  map[string]*vbx.Model // Form or control name -> model ("Me" is the form)
	ControlByIndex map[int]string        // 1-based control index -> control name (e.g. 1 -> "control1")
	FileName       string                // Form file name for form modules (e.g. "FRM1.FRM")
	ModuleVars     []string              // Module-level variable declarations (e.g. "Dim m001E As Integer")
	ModBytes       []byte                // Raw module data bytes from RT_RCDATA 2
}

// Project represents the discovered code structure of a VB3 executable.
type Project struct {
	NEFile       *ne.File
	VBStartSeg   int
	Modules      []*Module
	Procedures   []*Procedure
	ProcByPtr    map[uint16]*Procedure // Procedure lookup by pointer / descriptor offset
	GlobalVars   []string              // Project-wide global variable declarations (e.g. "Global gv0006(1 To 30, 1 To 2) As String")
	GlobalVarMap map[uint16]string     // Global offset in SomeDataBuff -> variable name (e.g. 0x0006 -> "gv0006")
	FormTags     map[byte]string       // Form instance tag -> form name
}

// ParseProject scans the NE executable for VB3 procedure descriptors, module tables,
// and resolves segment relocation chains to reconstruct all code blocks. The form
// extraction options are reused when resolving control event procedure names.
func ParseProject(f *ne.File, formOpts frm.ExtractOptions) (*Project, error) {
	// Find RT_RCDATA ID 2 (VB3 Runtime structures)
	entry2, err := f.FindResource(ne.ResTypeRCData, 2)
	if err != nil {
		return nil, fmt.Errorf("locating RT_RCDATA ID 2: %w", err)
	}

	data2, err := f.ReadResourceData(entry2)
	if err != nil {
		return nil, fmt.Errorf("reading RT_RCDATA ID 2: %w", err)
	}

	if len(data2) < 0x60 {
		return nil, fmt.Errorf("RT_RCDATA ID 2 too small (%d bytes)", len(data2))
	}

	procPtr := binary.LittleEndian.Uint16(data2[0x56:0x58])
	modPtr := binary.LittleEndian.Uint16(data2[0x5A:0x5C])

	// Determine VBStartSeg (first code segment with RELOCINFO that is not EntryCS)
	vbStartSeg := 3
	for _, seg := range f.Segments {
		if seg.Flags&ne.SegFlagRelocInfo != 0 && seg.Index != int(f.Header.EntryCS) {
			vbStartSeg = seg.Index
			break
		}
	}

	if vbStartSeg > len(f.Segments) {
		return nil, fmt.Errorf("invalid VBStartSeg %d (total segments: %d)", vbStartSeg, len(f.Segments))
	}

	seg3 := f.Segments[vbStartSeg-1]
	fileBytes := f.Bytes()
	seg3Start := seg3.FileOffset
	seg3End := seg3.FileOffset + seg3.FileLength

	if int(seg3End) > len(fileBytes) {
		return nil, fmt.Errorf("segment 3 end %d exceeds file length %d", seg3End, len(fileBytes))
	}
	seg3Data := fileBytes[seg3Start:seg3End]

	// Read relocation chains from Segment 3
	descToSeg := make(map[uint16]int)
	if seg3.Flags&ne.SegFlagRelocInfo != 0 && int(seg3End+2) <= len(fileBytes) {
		relocCount := binary.LittleEndian.Uint16(fileBytes[seg3End : seg3End+2])
		pos := seg3End + 2

		for i := 0; i < int(relocCount); i++ {
			if int(pos+8) > len(fileBytes) {
				break
			}
			offInSeg := binary.LittleEndian.Uint16(fileBytes[pos+2 : pos+4])
			targetSeg := binary.LittleEndian.Uint16(fileBytes[pos+4 : pos+6])
			pos += 8

			currOff := offInSeg
			visited := make(map[uint16]struct{})
			for currOff != 0xFFFF {
				if _, ok := visited[currOff]; ok {
					return nil, fmt.Errorf("cyclic relocation chain at segment offset 0x%04X", currOff)
				}
				visited[currOff] = struct{}{}
				if currOff < 0x26 {
					return nil, fmt.Errorf("invalid relocation offset 0x%04X", currOff)
				}
				descBase := currOff - 0x26
				descToSeg[descBase] = int(targetSeg)

				if int(currOff)+2 > len(seg3Data) {
					return nil, fmt.Errorf("relocation offset 0x%04X exceeds segment data", currOff)
				}
				nextInChain := binary.LittleEndian.Uint16(seg3Data[currOff : currOff+2])
				currOff = nextInChain
			}
		}
	}

	// Form records in the project directory identify each form's code module.
	var formByModule map[uint16]frm.FormRef
	formTags := make(map[byte]string)
	if info, err := frm.ParseVBProject(f); err == nil {
		formByModule = make(map[uint16]frm.FormRef)
		for _, fr := range info.Forms {
			formByModule[fr.ModuleID] = fr
			formTags[byte(fr.InstanceTag)] = fr.FormName
		}
	}

	// 1. Discover all modules
	var modules []*Module
	codeModules := 0
	modMap := make(map[uint16]*Module)
	currModPtr := modPtr
	modIndex := 1
	visitedModules := make(map[uint16]struct{})

	for currModPtr != 0xFFFF && currModPtr != 0 {
		if _, ok := visitedModules[currModPtr]; ok {
			return nil, fmt.Errorf("cyclic module descriptor chain at 0x%04X", currModPtr)
		}
		visitedModules[currModPtr] = struct{}{}
		rolVal := ror3(currModPtr)
		inSegOff := int(rolVal&0x1FFF) * 8

		if inSegOff < 0 || inSegOff+64 > len(seg3Data) {
			return nil, fmt.Errorf("module descriptor at segment offset 0x%X is truncated", inSegOff)
		}
		descBytes := seg3Data[inSegOff : inSegOff+64]

		modID := currModPtr
		// Word 13: procCount
		// Word 15: nextModPtr
		procCount := binary.LittleEndian.Uint16(descBytes[26:28])
		nextMod := binary.LittleEndian.Uint16(descBytes[30:32])

		// Skip the project root descriptor at the head of the chain. Other
		// modules without procedures (e.g. declaration-only code modules) are
		// kept: they own module data blocks.
		if procCount == 0 && currModPtr == modPtr {
			currModPtr = nextMod
			continue
		}

		m := &Module{
			Index: modIndex,
			ID:    modID,
		}
		if fr, ok := formByModule[modID]; ok {
			// The project directory names the form whose code this module holds.
			m.IsForm = true
			m.FormIndex = fr.Index
			m.Name = fr.FormName
			m.FileName = fr.FileName
		} else if formByModule == nil && modIndex > 1 {
			// Without a project directory, assume the layout of a single code
			// module followed by the forms in project order.
			m.IsForm = true
			m.FormIndex = modIndex - 1
			m.Name = fmt.Sprintf("frm%d", m.FormIndex)
			m.FileName = strings.ToUpper(m.Name) + ".FRM"
		} else {
			codeModules++
			m.Name = fmt.Sprintf("Module%d", codeModules)
		}
		modules = append(modules, m)
		modMap[modID] = m

		currModPtr = nextMod
		modIndex++
		if modIndex > 50 {
			break
		}
	}

	// External declarations reference their library and entry point names by
	// offset into the declaration string block of RT_RCDATA ID 2.
	declStrBase, hasDeclStrings := declarationStringBase(data2)

	// 2. Discover all procedures
	var procs []*Procedure
	procByPtr := make(map[uint16]*Procedure)
	currProcPtr := procPtr
	procIndex := 1
	visitedProcs := make(map[uint16]struct{})

	for currProcPtr != 0xFFFF && currProcPtr != 0 {
		if _, ok := visitedProcs[currProcPtr]; ok {
			return nil, fmt.Errorf("cyclic procedure descriptor chain at 0x%04X", currProcPtr)
		}
		visitedProcs[currProcPtr] = struct{}{}
		rolVal := ror3(currProcPtr)
		inSegOff := uint16((rolVal & 0x1FFF) * 8)

		if int(inSegOff)+48 > len(seg3Data) {
			break
		}
		descBytes := seg3Data[inSegOff : inSegOff+48]

		nameID := binary.LittleEndian.Uint16(descBytes[4:6])
		subOrFunc := binary.LittleEndian.Uint16(descBytes[12:14])
		pubOrPriv := binary.LittleEndian.Uint16(descBytes[14:16])
		modID := binary.LittleEndian.Uint16(descBytes[20:22])
		isExt := binary.LittleEndian.Uint16(descBytes[22:24])
		codeOff := binary.LittleEndian.Uint16(descBytes[24:26])
		nextProc := binary.LittleEndian.Uint16(descBytes[26:28])
		codeSize := binary.LittleEndian.Uint16(descBytes[36:38])

		isLocal := (isExt & 1) == 1
		targetSegNum := descToSeg[inSegOff]

		prefix := "sub"
		funcType := (subOrFunc >> 8) & 7
		if funcType != 0 {
			prefix = "fn"
		}
		pName := fmt.Sprintf("%s%04X", prefix, nameID)

		var bytecode []byte
		if isLocal && targetSegNum > 0 && targetSegNum <= len(f.Segments) {
			targetSeg := f.Segments[targetSegNum-1]
			segFileStart := targetSeg.FileOffset
			segFileEnd := targetSeg.FileOffset + targetSeg.FileLength

			start := segFileStart + uint32(codeOff)
			end := segFileStart + uint32(codeSize)
			if end > segFileEnd {
				end = segFileEnd
			}
			if start < end && int(end) <= len(fileBytes) {
				bytecode = fileBytes[start:end]
			}
		}

		modIdx := 0
		if m, ok := modMap[modID]; ok {
			modIdx = m.Index
		}

		var libName, aliasName string
		if !isLocal && hasDeclStrings {
			w20 := binary.LittleEndian.Uint16(descBytes[40:42])
			w23 := binary.LittleEndian.Uint16(descBytes[46:48])
			if w20 != 0 {
				libName = strings.TrimSuffix(pascalStringAt(data2, declStrBase+int(w20)), ".")
			}
			if w23 != 0 {
				aliasName = pascalStringAt(data2, declStrBase+int(w23))
			}
		}

		p := &Procedure{
			Index:       procIndex,
			Name:        pName,
			NameID:      nameID,
			DescOffset:  inSegOff,
			ProcPtr:     currProcPtr,
			ModuleID:    modID,
			ModuleIndex: modIdx,
			SubOrFunc:   subOrFunc,
			PubOrPriv:   pubOrPriv,
			IsExt:       isExt,
			IsLocal:     isLocal,
			CodeSeg:     targetSegNum,
			CodeOffset:  codeOff,
			CodeSize:    codeSize,
			Bytecode:    bytecode,
			LibName:     libName,
			AliasName:   aliasName,
		}

		procs = append(procs, p)
		procByPtr[currProcPtr] = p
		procByPtr[inSegOff] = p

		if m, ok := modMap[modID]; ok {
			m.Procedures = append(m.Procedures, p)
		}

		currProcPtr = nextProc
		procIndex++
		if procIndex > 500 {
			break
		}
	}

	proj := &Project{
		NEFile:       f,
		VBStartSeg:   vbStartSeg,
		Modules:      modules,
		Procedures:   procs,
		ProcByPtr:    procByPtr,
		GlobalVarMap: make(map[uint16]string),
		FormTags:     formTags,
	}

	forms, _, err := frm.ExtractForms(f, formOpts)
	if err != nil {
		forms = nil
	}
	resolveControlTypes(proj, forms)
	resolveModuleEvents(modules, forms, procByPtr)
	resolveGlobalsAndFixups(data2, proj)
	if err := resolveByValParameters(proj); err != nil {
		return nil, err
	}

	return proj, nil
}

func resolveControlTypes(proj *Project, forms []*frm.ExtractedForm) {
	for _, ef := range forms {
		if ef.Form == nil {
			continue
		}
		for _, m := range proj.Modules {
			if m.IsForm && m.FormIndex == ef.Ref.Index {
				if m.ControlModels == nil {
					m.ControlModels = make(map[string]*vbx.Model)
				}
				if m.ControlByIndex == nil {
					m.ControlByIndex = make(map[int]string)
				}
				m.ControlModels["Me"] = ef.Form.Root.Model
				m.ControlModels[m.Name] = ef.Form.Root.Model
				for _, c := range ef.Form.Controls {
					ctrlIdx := c.ID
					if ctrlIdx <= 0 {
						continue
					}
					ctrlName := c.Name
					if ctrlName == "" {
						ctrlName = fmt.Sprintf("control%d", ctrlIdx)
					}
					m.ControlByIndex[ctrlIdx] = ctrlName
					m.ControlModels[ctrlName] = c.Model
				}
			}
		}
	}
}

// resolveModuleEvents names the event procedures of each form module from the
// event tables of its form and controls. Each table slot indexes the event
// list of the control's model; procedures bound to unknown slots keep their
// generic names.
func resolveModuleEvents(modules []*Module, forms []*frm.ExtractedForm, procByPtr map[uint16]*Procedure) {
	for _, m := range modules {
		if !m.IsForm {
			continue
		}
		var form *frm.Form
		for _, ef := range forms {
			if ef.Form != nil && ef.Ref.Index == m.FormIndex {
				form = ef.Form
			}
		}
		if form == nil {
			continue
		}
		bind := func(owner string, isArray bool, b frm.EventBinding) {
			proc, ok := procByPtr[b.ProcRef]
			if !ok || proc.ModuleIndex != m.Index || b.Event.Name == "" {
				return
			}
			proc.Name = owner + "_" + b.Event.Name
			proc.IsEvent = true
			proc.EventParams = eventParams(b.Event, isArray)
		}
		for _, b := range form.Root.Events {
			bind("Form", false, b)
		}
		for _, c := range form.Controls {
			for _, b := range c.Events {
				bind(c.Name, c.IsArray, b)
			}
		}
	}
}

// eventParams returns the parameter list of an event procedure. Handlers of
// control array members receive the member's Index first. Custom controls
// describe their event parameters in a profile string; the parameters of the
// built-in events are those documented for Visual Basic 3.
func eventParams(ev vbx.Event, isArray bool) []EventParam {
	var params []EventParam
	if isArray {
		params = append(params, EventParam{"Index", "Integer"})
	}
	switch defs, known := eventParamDefs[ev.Name]; {
	case ev.Profile != "":
		params = append(params, parseParamProfile(ev.Profile)...)
	case known && len(defs) == ev.Params:
		params = append(params, defs...)
	default:
		for i := 1; i <= ev.Params; i++ {
			params = append(params, EventParam{fmt.Sprintf("p%d", i), "Variant"})
		}
	}
	return params
}

// parseParamProfile parses a parameter profile such as
// "Button As Integer, Shift As Integer".
func parseParamProfile(profile string) []EventParam {
	var params []EventParam
	for _, decl := range strings.Split(profile, ",") {
		fields := strings.Fields(decl)
		if len(fields) == 0 {
			continue
		}
		p := EventParam{Name: fields[0], Type: "Variant"}
		if len(fields) >= 3 && strings.EqualFold(fields[1], "As") {
			p.Type = strings.Join(fields[2:], " ")
		}
		params = append(params, p)
	}
	return params
}

// declarationStringBase returns the base that external procedure descriptors
// add to their library and alias offsets. RT_RCDATA ID 2 holds, from offset
// 0x60, a length-prefixed block, a flags word, the length-prefixed global data
// buffer and a length-prefixed fixup block; the declaration string block
// follows, and descriptor offsets count from five bytes into it.
func declarationStringBase(data2 []byte) (int, bool) {
	word := func(pos int) (int, bool) {
		if pos+2 > len(data2) {
			return 0, false
		}
		return int(binary.LittleEndian.Uint16(data2[pos : pos+2])), true
	}
	pos := 0x60
	n, ok := word(pos) // leading block
	if !ok {
		return 0, false
	}
	pos += 2 + n + 2            // block, then the flags word
	if n, ok = word(pos); !ok { // global data buffer
		return 0, false
	}
	pos += 2 + n
	if n, ok = word(pos); !ok { // fixup block
		return 0, false
	}
	pos += 2 + n
	if pos+5 > len(data2) {
		return 0, false
	}
	return pos + 5, true
}

// pascalStringAt returns the length-prefixed Windows-1252 string at off,
// decoded to UTF-8, or "" if it is out of range.
func pascalStringAt(data []byte, off int) string {
	if off < 0 || off >= len(data) {
		return ""
	}
	n := int(data[off])
	if off+1+n > len(data) {
		return ""
	}
	return win1252.Decode(data[off+1 : off+1+n])
}

// globalObjectTags maps the instance tags of VB3's global objects. Form
// instance tags are listed in the project directory; these are not.
var globalObjectTags = map[byte]string{
	0x32: "Printer", // Identified from printing code (Printer.NewPage, Printer.EndDoc)
	0x33: "Screen",  // Identified from form-centering code (Screen.Height / 2 - Form.Height / 2)
	0x34: "Clipboard",
	0x3D: "App", // Identified from App.Path used as the directory of data files
}

func resolveGlobalsAndFixups(data2 []byte, proj *Project) {
	proj.GlobalVarMap = make(map[uint16]string)

	for _, m := range proj.Modules {
		if m.ControlMap == nil {
			m.ControlMap = make(map[uint16]string)
		}
	}

	if len(data2) < 0x70 {
		return
	}

	// 1. Read SomeDataBuff
	i := 0x60
	len1 := int(binary.LittleEndian.Uint16(data2[i : i+2]))
	i += 2 + len1
	if i+4 > len(data2) {
		return
	}
	i += 2 // fBuff1
	gv09B6 := int(binary.LittleEndian.Uint16(data2[i : i+2]))
	i += 2
	gv0B8E := i
	wordsCount := gv09B6 / 2
	if gv0B8E+gv09B6 > len(data2) {
		return
	}
	buff := make([]uint16, wordsCount)
	for w := 0; w < wordsCount; w++ {
		buff[w] = binary.LittleEndian.Uint16(data2[gv0B8E+w*2 : gv0B8E+w*2+2])
	}

	// 2. Read Global Arrays table immediately following SomeDataBuff
	afterSomeData := gv0B8E + gv09B6
	globalDecls := make(map[uint16]string)

	if afterSomeData+6 <= len(data2) {
		arrCount := int(binary.LittleEndian.Uint16(data2[afterSomeData+2 : afterSomeData+4]))
		i3 := binary.LittleEndian.Uint16(data2[afterSomeData+4 : afterSomeData+6])
		tablePos := afterSomeData + 6
		if i3 == 0x001E && tablePos+arrCount*2 <= len(data2) {
			for k := 0; k < arrCount; k++ {
				arrOff := binary.LittleEndian.Uint16(data2[tablePos+k*2 : tablePos+k*2+2])
				wordIdx := int(arrOff / 2)
				if wordIdx+3 > len(buff) {
					continue
				}
				typeWord := buff[wordIdx+2]
				typ := DataTypes[(typeWord & 0xF)]
				if typ == "" {
					typ = "Variant"
				}
				dimWord := buff[wordIdx+1]
				numDims := int(dimWord & 0xFF)

				dimPos := wordIdx + 9
				var dims []string
				for d := 0; d < numDims && dimPos+2 <= len(buff); d++ {
					cnt := int(buff[dimPos])
					lBound := int(int16(buff[dimPos+1]))
					uBound := cnt + lBound - 1
					dimPos += 2
					if lBound != 0 {
						dims = append(dims, fmt.Sprintf("%d To %d", lBound, uBound))
					} else {
						dims = append(dims, fmt.Sprintf("%d", uBound))
					}
				}
				// Reverse dimensions so inner prepends to outer
				for l, r := 0, len(dims)-1; l < r; l, r = l+1, r-1 {
					dims[l], dims[r] = dims[r], dims[l]
				}
				decl := fmt.Sprintf("Global gv%04X(%s) As %s", arrOff, strings.Join(dims, ", "), typ)
				globalDecls[arrOff] = decl
				proj.GlobalVarMap[arrOff] = fmt.Sprintf("gv%04X", arrOff)
			}
		}
	}

	// 3. Scan modBytes for each module:
	gfrmOffset := afterSomeData
	if afterSomeData+2 <= len(data2) {
		fSize := int(binary.LittleEndian.Uint16(data2[afterSomeData : afterSomeData+2]))
		gfrmOffset = afterSomeData + 2 + fSize
		if gfrmOffset+2 <= len(data2) {
			fSize2 := int(binary.LittleEndian.Uint16(data2[gfrmOffset : gfrmOffset+2]))
			gfrmOffset = gfrmOffset + 2 + fSize2
		}
	}

	curr := gfrmOffset
	// Module data blocks are identified by module descriptor pointer.
	modByID := make(map[uint16]*Module)
	for _, m := range proj.Modules {
		modByID[m.ID] = m
	}
	for assigned := 0; assigned < len(proj.Modules) && curr+4 <= len(data2); {
		hdr := binary.LittleEndian.Uint16(data2[curr : curr+2])
		curr += 2
		if hdr == 0 || hdr == 0xFFFF {
			break
		}
		modDataLen := int(binary.LittleEndian.Uint16(data2[curr : curr+2]))
		curr += 2
		if curr+modDataLen > len(data2) {
			break
		}
		modBytes := data2[curr : curr+modDataLen]
		curr += modDataLen

		mod := modByID[hdr]
		if mod == nil {
			// Not a decompiled module; decode into a scratch module so its
			// fixup blocks are still consumed.
			mod = &Module{ID: hdr, ControlMap: make(map[uint16]string)}
		} else {
			assigned++
		}
		mod.ModBytes = modBytes

		// 3a. First scan form/module instance tags (0x8048..0x805A, 0x8034)
		for b := 0; b+4 <= len(modBytes); b += 2 {
			w := binary.LittleEndian.Uint16(modBytes[b : b+2])
			if w&0xFF00 == 0x8000 {
				targetVal := binary.LittleEndian.Uint16(modBytes[b+2 : b+4])
				if targetVal == 0 {
					continue
				}
				tag := byte(w & 0x00FF)
				target := proj.FormTags[tag]
				if target == "" {
					target = globalObjectTags[tag]
				}
				if target != "" {
					slot := uint16(b + 2)
					mod.ControlMap[slot] = target
				}
			}
		}

		// 3b. Map procedure call targets and global variables (do not overwrite form instances)
		callSlots := callTargetSlots(mod)
		for b := 0; b+2 <= len(modBytes); b += 2 {
			slot := uint16(b)
			if _, exists := mod.ControlMap[slot]; exists {
				continue
			}

			w := binary.LittleEndian.Uint16(modBytes[b : b+2])

			// Skip negative stack offsets (0xF800..0xFFFF)
			if w&0xF800 == 0xF800 {
				continue
			}

			// Array descriptors and variables can hold values that coincide
			// with procedure pointers, so only slots the code calls through
			// are procedure references.
			if proc, ok := proj.ProcByPtr[w]; ok && callSlots[slot] {
				mod.ControlMap[slot] = proc.DeclaredName()
			} else if proc, ok := proj.ProcByPtr[w&^1]; ok && callSlots[slot] {
				mod.ControlMap[slot] = proc.DeclaredName()
			}
		}

		// Walk fixup blocks to map form child controls
		for curr+6 <= len(data2) {
			fSize := binary.LittleEndian.Uint16(data2[curr : curr+2])
			val2 := binary.LittleEndian.Uint16(data2[curr+2 : curr+4])
			val3 := binary.LittleEndian.Uint16(data2[curr+4 : curr+6])
			if val3 != 0x001E {
				break
			}
			curr += 6
			if val2 == 0 {
				cnt := int(fSize-4) / 3
				for k := 0; k < cnt && curr+3 <= len(data2); k++ {
					fType := data2[curr]
					fOff := binary.LittleEndian.Uint16(data2[curr+1 : curr+3])
					curr += 3

					if fType == 9 && int(fOff)+2 <= len(modBytes) {
						w := binary.LittleEndian.Uint16(modBytes[fOff : fOff+2])
						if w&0xF000 == 0x8000 {
							ctrlIdx := int(w & 0x00FF)
							ctrlName := fmt.Sprintf("control%d", ctrlIdx)
							if mapped, ok := mod.ControlByIndex[ctrlIdx]; ok && mapped != "" {
								ctrlName = mapped
							}
							mod.ControlMap[fOff] = ctrlName
						}
					}
				}
			} else {
				curr += int(val2) * 2
			}
		}
	}

	resolveGlobalVariables(proj, globalDecls)

	// Populate proj.GlobalVars sorted by offset
	var sortedOffsets []int
	for off := range globalDecls {
		sortedOffsets = append(sortedOffsets, int(off))
	}
	sort.Ints(sortedOffsets)
	for _, off := range sortedOffsets {
		proj.GlobalVars = append(proj.GlobalVars, globalDecls[uint16(off)])
	}

	// 4. Cross-procedure module-level variable detection:
	// Any variable offset accessed in >= 2 distinct local procedures within a module
	// is an invariant module-level variable (mXXXX).
	tbl := GetOpcodeTable()
	for _, m := range proj.Modules {
		varRefCounts := make(map[uint16]int)
		varTypes := make(map[uint16]string)
		varIsArray := make(map[uint16]bool)
		for _, p := range m.Procedures {
			if !p.IsLocal || len(p.Bytecode) == 0 {
				continue
			}
			seenInProc := make(map[uint16]bool)
			bc := p.Bytecode
			pc := 0
			for pc+2 <= len(bc) {
				tok := binary.LittleEndian.Uint16(bc[pc : pc+2])
				pc += 2
				info, _ := tbl.Lookup(tok)
				if info == nil {
					continue
				}
				if info.Case == 8 {
					if pc+2 <= len(bc) {
						totLen := int(binary.LittleEndian.Uint16(bc[pc : pc+2]))
						pc += totLen + 2
					}
					continue
				}
				var params []uint16
				for i := 0; i < info.NumParams && pc+2 <= len(bc); i++ {
					pVal := binary.LittleEndian.Uint16(bc[pc : pc+2])
					pc += 2
					params = append(params, pVal)
				}
				if strings.HasPrefix(info.Keyword, "var") {
					var varSlot uint16
					if (info.Keyword == "var()" || info.Keyword == "var()=") && len(params) >= 2 {
						varSlot = params[1]
					} else if len(params) >= 1 {
						varSlot = params[0]
					}
					if varSlot != 0 {
						seenInProc[varSlot] = true
						_, iToken1, iToken2 := tbl.LookupControl(tok)
						if info.Keyword == "var()" || info.Keyword == "var()=" || iToken2 == ctlKindArray || iToken1 == ctlModeArrayHeader {
							varIsArray[varSlot] = true
						}
						if iToken2 >= 1 && iToken2 <= 7 {
							varTypes[varSlot] = DataTypes[uint16(iToken2)]
						}
					}
				}
			}
			for v := range seenInProc {
				varRefCounts[v]++
			}
		}

		for off, count := range varRefCounts {
			if count >= 2 && off < 0x0500 {
				if _, ok := m.ControlMap[off]; !ok {
					name := fmt.Sprintf("m%04X", off)
					m.ControlMap[off] = name
					bounds, arrType := parseModuleVarBounds(m.ModBytes, off)
					if bounds != "" {
						t := arrType
						if t == "" {
							t = varTypes[off]
						}
						if t == "" {
							t = "Integer"
						}
						m.ModuleVars = append(m.ModuleVars, fmt.Sprintf("Dim %s%s As %s", name, bounds, t))
					} else if varIsArray[off] {
						t := varTypes[off]
						if t == "" {
							t = "Integer"
						}
						m.ModuleVars = append(m.ModuleVars, fmt.Sprintf("Dim %s() As %s", name, t))
					} else {
						t := varTypes[off]
						if t == "" {
							t = "Integer"
						}
						m.ModuleVars = append(m.ModuleVars, fmt.Sprintf("Dim %s As %s", name, t))
					}
				}
			}
		}
		sort.Strings(m.ModuleVars)
	}
}

// Control-token kinds (iToken2) of variable references that are not data
// types: address-of (passing a variable ByRef; a 4-byte value read in mode
// ctlModeValue4), object references, array elements and procedure calls.
// Kinds 1..7 are the data types of DataTypes.
const (
	ctlKindAddress = 8
	ctlKindObject  = 9
	ctlKindArray   = 10
	ctlKindCall    = 12
)

// Control-token addressing modes (iToken1) of variable references.
const (
	ctlModeGlobal      = 10 // Slot holds an offset into the global data area
	ctlModeArrayHeader = 12 // Whole-array reference (ReDim, Erase); scope follows the slot
	ctlModeValue4      = 14 // 4-byte value of a local
)

// walkInstructions decodes a procedure's instruction stream, calling fn with
// each instruction's token, opcode and parameter words.
func walkInstructions(bc []byte, tbl *OpcodeTable, fn func(tok uint16, info *OpcodeInfo, params []uint16)) {
	for pc := 0; pc+2 <= len(bc); {
		tok := binary.LittleEndian.Uint16(bc[pc : pc+2])
		pc += 2
		info, _ := tbl.Lookup(tok)
		if info == nil {
			continue
		}
		if info.Case == 8 {
			if pc+2 > len(bc) {
				return
			}
			pc += int(binary.LittleEndian.Uint16(bc[pc:pc+2])) + 2
			continue
		}
		if info.Case == 13 {
			if pc+2 > len(bc) {
				return
			}
			pc += 2 + int(binary.LittleEndian.Uint16(bc[pc:pc+2]))/2*2
			continue
		}
		var params []uint16
		for i := 0; i < info.NumParams && pc+2 <= len(bc); i++ {
			params = append(params, binary.LittleEndian.Uint16(bc[pc:pc+2]))
			pc += 2
		}
		fn(tok, info, params)
	}
}

// varSlot returns the module data slot referenced by a variable instruction.
func varSlot(info *OpcodeInfo, params []uint16) (uint16, bool) {
	if !strings.HasPrefix(info.Keyword, "var") || len(params) == 0 {
		return 0, false
	}
	if (info.Keyword == "var()" || info.Keyword == "var()=") && len(params) >= 2 {
		return params[1], true
	}
	return params[0], true
}

// callTargetSlots returns the module data slots that the module's procedures
// call through.
func callTargetSlots(mod *Module) map[uint16]bool {
	tbl := GetOpcodeTable()
	slots := make(map[uint16]bool)
	for _, p := range mod.Procedures {
		walkInstructions(p.Bytecode, tbl, func(tok uint16, info *OpcodeInfo, params []uint16) {
			if info.Keyword != "var()" || len(params) < 2 {
				return
			}
			if _, _, kind := tbl.LookupControl(tok); kind == ctlKindCall {
				slots[params[1]] = true
			}
		})
	}
	return slots
}

// globalVar accumulates what the code reveals about one global variable.
type globalVar struct {
	typeVotes map[byte]int // data type kind -> number of accesses
	isArray   bool
	elemType  uint16 // array element type word (0xC000 | type)
}

// resolveGlobalVariables names the global variables referenced by every
// module and adds a declaration for each one that globalDecls (the static
// arrays) does not already declare. A variable reference whose addressing mode
// is global holds the variable's offset in the global data area; its data
// type is the reference's kind. An array reference slot is followed by the
// dimension word and the element type word.
func resolveGlobalVariables(proj *Project, globalDecls map[uint16]string) {
	tbl := GetOpcodeTable()
	vars := make(map[uint16]*globalVar)
	headerSlots := make(map[*Module]map[uint16]bool)

	for _, m := range proj.Modules {
		mb := m.ModBytes
		for _, p := range m.Procedures {
			walkInstructions(p.Bytecode, tbl, func(tok uint16, info *OpcodeInfo, params []uint16) {
				slot, ok := varSlot(info, params)
				if !ok || int(slot)+2 > len(mb) {
					return
				}
				_, mode, kind := tbl.LookupControl(tok)
				if mode == ctlModeArrayHeader {
					if headerSlots[m] == nil {
						headerSlots[m] = make(map[uint16]bool)
					}
					headerSlots[m][slot] = true
					return
				}
				if mode != ctlModeGlobal || kind == ctlKindObject || kind == ctlKindCall {
					return
				}
				if _, mapped := m.ControlMap[slot]; mapped && !strings.HasPrefix(m.ControlMap[slot], "gv") {
					return // form, control or procedure reference
				}
				off := binary.LittleEndian.Uint16(mb[slot : slot+2])
				g := vars[off]
				if g == nil {
					g = &globalVar{typeVotes: make(map[byte]int)}
					vars[off] = g
				}
				switch {
				case kind == ctlKindArray:
					g.isArray = true
					if int(slot)+6 <= len(mb) {
						g.elemType = binary.LittleEndian.Uint16(mb[slot+4 : slot+6])
					}
				case kind >= 1 && kind <= 7:
					g.typeVotes[kind]++
				}
				m.ControlMap[slot] = fmt.Sprintf("gv%04X", off)
			})
		}
	}

	// Whole-array references to a global array use the same slot layout.
	for m, slots := range headerSlots {
		for slot := range slots {
			if _, mapped := m.ControlMap[slot]; mapped || int(slot)+2 > len(m.ModBytes) {
				continue
			}
			off := binary.LittleEndian.Uint16(m.ModBytes[slot : slot+2])
			if g, ok := vars[off]; ok && g.isArray {
				m.ControlMap[slot] = fmt.Sprintf("gv%04X", off)
			}
		}
	}

	for off, g := range vars {
		name := fmt.Sprintf("gv%04X", off)
		proj.GlobalVarMap[off] = name
		if _, declared := globalDecls[off]; declared {
			continue
		}
		if g.isArray {
			typ := DataTypes[g.elemType&0x7]
			if typ == "" {
				typ = "Variant"
			}
			// Static arrays are listed in the global arrays table; any other
			// global array is dynamic and dimensioned with ReDim.
			globalDecls[off] = fmt.Sprintf("Global %s() As %s", name, typ)
			continue
		}
		typ := "Variant"
		best := 0
		for kind := byte(1); kind <= 7; kind++ {
			if n := g.typeVotes[kind]; n > best {
				best, typ = n, DataTypes[uint16(kind)]
			}
		}
		globalDecls[off] = fmt.Sprintf("Global %s As %s", name, typ)
	}
}

// parseModuleVarBounds parses array dimensions and type from modBytes at var offset off
func parseModuleVarBounds(modBytes []byte, off uint16) (string, string) {
	if len(modBytes) < int(off)+4 {
		return "", ""
	}
	words := make([]uint16, len(modBytes)/2)
	for i := 0; i < len(words); i++ {
		words[i] = binary.LittleEndian.Uint16(modBytes[i*2 : i*2+2])
	}
	tokenIndex := int(off / 2)
	p027E := tokenIndex + 3
	if p027E >= len(words) || p027E < 2 {
		return "", ""
	}

	wMinus1 := words[p027E-1]
	wMinus2 := words[p027E-2]

	var l0280 int
	switch wMinus1 & 0xFFC0 {
	case 0xC000, 0xC500, 0xC600, 0x4600:
		l0280 = 0
	case 0xC100, 0xC200:
		if (wMinus2 & 0x4000) != 0 {
			l0280 = int(wMinus2 & 0xFF)
		}
	default:
		if p027E+2 < len(words) {
			w := words[p027E+2]
			if (w & 0x7FC0) == 0x5000 {
				l0280 = int(w & 0xFF)
			}
		}
	}

	if l0280 <= 0 {
		return "", ""
	}

	typeCode := wMinus1 & 0x07
	typeName := DataTypes[typeCode]
	if typeName == "" {
		typeName = "Integer"
	}

	iStr := ")"
	p027E += 6
	dimsLeft := l0280
	for dimsLeft > 0 {
		if p027E+1 >= len(words) {
			break
		}
		count := int(words[p027E])
		base := int(int16(words[p027E+1]))
		upper := count + base - 1
		dimStr := fmt.Sprintf("%d", upper)
		if base != 0 {
			dimStr = fmt.Sprintf("%d To %d", base, upper)
		}
		iStr = dimStr + iStr
		dimsLeft--
		if dimsLeft > 0 {
			iStr = ", " + iStr
		}
		p027E += 2
	}
	return "(" + iStr, typeName
}

// resolveByValParameters analyzes call sites across all modules in the project
// to determine which procedure parameters are declared ByVal.
func resolveByValParameters(proj *Project) error {
	tbl := GetOpcodeTable()

	procByName := make(map[string]*Procedure)
	for _, mod := range proj.Modules {
		for _, proc := range mod.Procedures {
			proc.ParamByVal = make(map[int]bool)
			proc.ParamTypes = make(map[int]string)
			proc.ParamModels = make(map[int]*vbx.Model)
			procByName[proc.Name] = proc
			procByName[proc.DeclaredName()] = proc
		}
	}

	type paramCallRecord struct {
		hasByVal bool
		hasByRef bool
	}
	procRecords := make(map[*Procedure]map[int]*paramCallRecord)

	// paramModelVote collects the models of the objects passed for a
	// parameter; mixed is set once call sites disagree or pass a non-object.
	// allControls stays true when every call site passes a control model.
	type paramModelVote struct {
		model       *vbx.Model
		mixed       bool
		allControls bool
		sawAny      bool
	}
	isControlModel := func(m *vbx.Model) bool {
		return m != nil && m != vbx.BuiltinModels["Form"] && m != vbx.BuiltinModels["MDIForm"]
	}
	modelVotes := make(map[*Procedure]map[int]*paramModelVote)

	formModules := make(map[string]*Module)
	for _, m := range proj.Modules {
		if m.IsForm {
			formModules[m.Name] = m
		}
	}

	type stackItem struct {
		isByVal  bool
		typeName string
		coerced  string     // Type the value was coerced to (C<typ>), if known
		byRef    bool       // Address of a variable (passed ByRef)
		cString  bool       // String passed to an external procedure ByVal
		model    *vbx.Model // Model of the form or control the value refers to
		form     *Module    // Form module of a form reference
	}
	externCalls := make(map[*Procedure][]externCall)

	for _, mod := range proj.Modules {
		for _, caller := range mod.Procedures {
			if !caller.IsLocal || len(caller.Bytecode) == 0 {
				continue
			}
			bc := caller.Bytecode
			pc := 0

			var stack []stackItem
			argBytes := -1 // Argument bytes of the external call being set up

			for pc < len(bc) {
				if pc+2 > len(bc) {
					return fmt.Errorf("truncated bytecode in procedure %s at offset %d", caller.DeclaredName(), pc)
				}
				token := binary.LittleEndian.Uint16(bc[pc : pc+2])
				pc += 2
				info, altToken := tbl.Lookup(token)
				if info == nil {
					continue
				}

				if info.Case == 8 {
					if pc+4 > len(bc) {
						return fmt.Errorf("truncated string literal in procedure %s at offset %d", caller.DeclaredName(), pc)
					}
					totLen := int(binary.LittleEndian.Uint16(bc[pc : pc+2]))
					if totLen < 4 || pc+4+totLen-4 > len(bc) {
						return fmt.Errorf("truncated string literal in procedure %s at offset %d", caller.DeclaredName(), pc)
					}
					pc += 4
					strLen := 0
					if totLen > 2 {
						if pc+2 > len(bc) {
							return fmt.Errorf("truncated string literal in procedure %s at offset %d", caller.DeclaredName(), pc)
						}
						strLen = int(binary.LittleEndian.Uint16(bc[pc : pc+2]))
						pc += 2
					}
					if pc+strLen > len(bc) {
						return fmt.Errorf("truncated string literal in procedure %s at offset %d", caller.DeclaredName(), pc)
					}
					pc += strLen
					rem := totLen - strLen - 4
					if rem > 0 {
						if pc+rem > len(bc) {
							return fmt.Errorf("truncated string literal in procedure %s at offset %d", caller.DeclaredName(), pc)
						}
						pc += rem
					}
					stack = append(stack, stackItem{typeName: "String"})
					continue
				}

				if info.Case == 13 {
					if pc+2 > len(bc) {
						return fmt.Errorf("truncated jump table in procedure %s at offset %d", caller.DeclaredName(), pc)
					}
					cnt := int(binary.LittleEndian.Uint16(bc[pc:pc+2])) / 2
					if pc+2+cnt*2 > len(bc) {
						return fmt.Errorf("truncated jump table in procedure %s at offset %d", caller.DeclaredName(), pc)
					}
					pc += 2 + cnt*2
					continue
				}

				var params []uint16
				for i := 0; i < info.NumParams; i++ {
					if pc+2 > len(bc) {
						return fmt.Errorf("truncated instruction parameters in procedure %s at offset %d", caller.DeclaredName(), pc)
					}
					params = append(params, binary.LittleEndian.Uint16(bc[pc:pc+2]))
					pc += 2
				}

				kw := info.Keyword

				switch {
				case info.Case == 5 || kw == "nl" || info.Case == 4 || kw == "eos":
					stack = stack[:0]

				case token == tokExternArgBytes && len(params) == 1:
					argBytes = int(params[0])

				case token == tokByValString:
					if len(stack) > 0 {
						stack[len(stack)-1].cString = true
					}

				case token == 0x6A63 || token == 0x6A02:
					if len(stack) > 0 {
						stack[len(stack)-1].isByVal = true
					}

				case kw == "exe":
					// Other exe instructions - no stack change

				case kw == "var()" || kw == "call" || kw == "Call ":
					numArgs := 0
					var slot uint16
					if len(params) >= 2 {
						numArgs = int(params[0])
						slot = params[1]
					} else if len(params) == 1 {
						numArgs = int(params[0])
					}

					var targetProc *Procedure
					if targetName, ok := mod.ControlMap[slot]; ok {
						targetProc = procByName[targetName]
					}
					if targetProc == nil && len(params) >= 2 {
						targetProc = proj.ProcByPtr[slot]
					}

					// Pop the arguments, padding missing leading ones. A
					// whole-array reference (e.g. Erase) carries 0x8000 here,
					// which is not an argument count.
					take := numArgs
					if take > len(stack) {
						take = len(stack)
					}
					var argItems []stackItem
					if numArgs < 0x8000 {
						argItems = make([]stackItem, numArgs-take, numArgs)
					}
					argItems = append(argItems, stack[len(stack)-take:]...)
					stack = stack[:len(stack)-take]

					if targetProc != nil && !targetProc.IsLocal {
						call := externCall{argBytes: argBytes}
						for _, item := range argItems {
							typ := item.coerced
							if typ == "" {
								typ = item.typeName
							}
							call.args = append(call.args, externArg{byRef: item.byRef, byValString: item.cString, typ: typ})
						}
						externCalls[targetProc] = append(externCalls[targetProc], call)
						argBytes = -1
					}
					if targetProc != nil && targetProc.IsLocal {
						if procRecords[targetProc] == nil {
							procRecords[targetProc] = make(map[int]*paramCallRecord)
						}
						for p := 0; p < len(argItems); p++ {
							rec := procRecords[targetProc][p]
							if rec == nil {
								rec = &paramCallRecord{}
								procRecords[targetProc][p] = rec
							}
							if argItems[p].isByVal {
								rec.hasByVal = true
							} else {
								rec.hasByRef = true
							}
							if argItems[p].typeName != "" && targetProc.ParamTypes[p] == "" {
								targetProc.ParamTypes[p] = argItems[p].typeName
							}
						}
						if modelVotes[targetProc] == nil {
							modelVotes[targetProc] = make(map[int]*paramModelVote)
						}
						for p, item := range argItems {
							vote := modelVotes[targetProc][p]
							if vote == nil {
								vote = &paramModelVote{}
								modelVotes[targetProc][p] = vote
							}
							if !vote.sawAny {
								vote.sawAny = true
								vote.allControls = isControlModel(item.model)
							} else if !isControlModel(item.model) {
								vote.allControls = false
							}
							switch {
							case item.model == nil:
								vote.mixed = true
							case vote.model == nil:
								vote.model = item.model
							case vote.model != item.model:
								vote.mixed = true
							}
						}
					}

					// A Call statement leaves no return value.
					if kw == "Call " {
						break
					}
					retTypeName := ""
					if targetProc != nil {
						fnType := (targetProc.SubOrFunc >> 8) & 7
						retTypeName = DataTypes[fnType]
					}
					stack = append(stack, stackItem{typeName: retTypeName})

				case kw == "C<typ>":
					if len(stack) > 0 {
						stack[len(stack)-1].coerced = coercionTargets[token]
					}

				case kw == "Me":
					var model *vbx.Model
					var form *Module
					if mod.IsForm {
						model = mod.ControlModels["Me"]
						if model == nil {
							model = vbx.BuiltinModels["Form"]
						}
						form = mod
					}
					stack = append(stack, stackItem{model: model, form: form})

				case kw == "pop.var()":
					numArgs := 1
					var propID uint16
					if len(params) > 0 {
						numArgs = int(params[0])
					}
					if len(params) > 1 {
						propID = params[1]
					}
					var target stackItem
					if len(stack) > 0 {
						target = stack[len(stack)-1]
						stack = stack[:len(stack)-1]
					}
					if numArgs > len(stack) {
						numArgs = len(stack)
					}
					stack = stack[:len(stack)-numArgs]
					var model *vbx.Model
					if propID&0xC000 == 0x8000 {
						fm := target.form
						if fm == nil && mod.IsForm {
							fm = mod
						}
						if fm != nil {
							model = fm.ControlModels[fm.ControlByIndex[int(propID&0x3FFF)]]
						}
					}
					stack = append(stack, stackItem{model: model})

				case kw == "var" || kw == "pop.var":
					// Track references to forms and to their controls
					// (pop.var with a control index applied to a form).
					var model *vbx.Model
					var form *Module
					if kw == "pop.var" {
						var target stackItem
						if len(stack) > 0 {
							target = stack[len(stack)-1]
							stack = stack[:len(stack)-1]
						}
						if len(params) > 0 && params[0]&0xC000 == 0x8000 {
							fm := target.form
							if fm == nil && mod.IsForm {
								fm = mod
							}
							if fm != nil {
								model = fm.ControlModels[fm.ControlByIndex[int(params[0]&0x3FFF)]]
							}
						}
					} else if len(params) > 0 {
						name := mod.ControlMap[params[0]]
						if fm := formModules[name]; fm != nil {
							model, form = fm.ControlModels[fm.Name], fm
						} else if cm := mod.ControlModels[name]; cm != nil {
							model = cm
						}
					}
					var tName string
					_, iToken1, iToken2 := tbl.LookupControl(token)
					if iToken2 == ctlKindAddress {
						// Mode 14 reads a 4-byte value (Long or Single);
						// otherwise the variable's address is pushed.
						stack = append(stack, stackItem{byRef: iToken1 != ctlModeValue4, model: model, form: form})
						break
					}
					if iToken2 >= 1 && iToken2 <= 7 {
						tName = DataTypes[uint16(iToken2)]
					} else {
						typeCode := (altToken >> 10) & 0x07
						if typeCode == 7 {
							tName = "String"
						}
					}
					stack = append(stack, stackItem{typeName: tName, model: model, form: form})

				case kw == "c%":
					stack = append(stack, stackItem{typeName: "Integer"})
				case kw == "c&":
					stack = append(stack, stackItem{typeName: "Long"})
				case kw == "c!":
					stack = append(stack, stackItem{typeName: "Single"})
				case kw == "c#":
					stack = append(stack, stackItem{typeName: "Double"})
				case kw == "c@":
					stack = append(stack, stackItem{typeName: "Currency"})
				case kw == "c$":
					stack = append(stack, stackItem{typeName: "String"})

				case strings.HasPrefix(kw, "var="):
					if len(stack) > 0 {
						stack = stack[:len(stack)-1]
					}

				default:
					switch kw {
					case "&":
						if len(stack) >= 2 {
							stack = stack[:len(stack)-1]
							stack[len(stack)-1] = stackItem{typeName: "String"}
						}
					case "+", "-", "*", "/", "\\", "Mod", "=", "<>", "<", ">", "<=", ">=", "And", "Or", "Xor", "Eqv", "Imp":
						if kw == "-" && altToken&0x01FF == altUnaryMinus {
							// Negation keeps the operand's type.
							break
						}
						if len(stack) >= 2 {
							t1 := stack[len(stack)-1].typeName
							stack = stack[:len(stack)-1]
							if kw == "+" && t1 == "String" {
								stack[len(stack)-1] = stackItem{typeName: "String"}
							} else {
								stack[len(stack)-1] = stackItem{}
							}
						}
					case "LCase$", "UCase$", "Mid$", "Left$", "Right$", "Chr$", "String$", "Space$", "Format$", "Trim$", "Hex$", "Oct$", "Str$":
						if len(stack) > 0 {
							stack[len(stack)-1] = stackItem{typeName: "String"}
						}
					case "Len", "Asc":
						if len(stack) > 0 {
							stack[len(stack)-1] = stackItem{typeName: "Integer"}
						}
					case "Not", "Neg", "C<typ>":
						if len(stack) > 0 {
							// Keep existing item on stack
						}
					}
				}
			}
		}
	}

	for proc, records := range procRecords {
		for paramIdx, rec := range records {
			if rec.hasByVal && !rec.hasByRef {
				proc.ParamByVal[paramIdx] = true
			}
		}
	}

	for proc, votes := range modelVotes {
		for paramIdx, vote := range votes {
			if vote.model != nil && !vote.mixed {
				proc.ParamModels[paramIdx] = vote.model
			} else if vote.allControls && proc.ParamTypes[paramIdx] == "" {
				proc.ParamTypes[paramIdx] = "Control"
			}
		}
	}

	for proc, calls := range externCalls {
		proc.ExternParams = inferExternParams(calls)
	}
	return nil
}

// coercionTargets maps C<typ> coercion tokens to the type they convert to.
// The tokens address conversion routines in VBRUN300.DLL; their targets were
// established from the assignments that consume the converted value.
var coercionTargets = map[uint16]string{
	0x0E7B: "Long",    // from Integer
	0x0EB0: "Variant", // from Integer
	0x0EC5: "Integer",
	0x0F1C: "Variant", // from Long
	0x0F67: "Integer",
	0x0F7B: "Long",
	0x1050: "Integer", // from Variant
	0x1060: "Long",    // from Variant
	0x106D: "Single",
	0x10A3: "String",  // from Variant
	0x11C3: "Variant", // from String
}

// altUnaryMinus is the alternate token of the unary negation form of "-".
const altUnaryMinus = 0x00F9

// tokByValString converts the string on top of the stack into a ByVal
// (null-terminated) string argument for an external procedure.
const tokByValString = 0x1972

// tokExternArgBytes sets up a call to an external procedure; its operand is
// the number of argument bytes the call pushes.
const tokExternArgBytes = 0x67EA

// externCall is one call to an external procedure.
type externCall struct {
	args     []externArg
	argBytes int // Bytes of arguments pushed, or -1 if unknown
}

// externArg describes how one call site passes one argument to an external
// procedure.
type externArg struct {
	byRef       bool   // Address of a variable
	byValString bool   // String converted to a ByVal C string
	typ         string // Value type, or "" if unknown
}

// externArgSize returns the bytes an argument occupies on the stack, or 0 if
// its type is unknown.
func externArgSize(a externArg) int {
	switch {
	case a.byRef, a.byValString:
		return 4 // far pointer
	}
	switch a.typ {
	case "Integer":
		return 2
	case "Long", "Single":
		return 4
	case "Double", "Currency":
		return 8
	}
	return 0
}

// onlyIntegersUnknown reports whether the arguments of unknown type in a call
// account for exactly two bytes each; only Integer values are that size.
func onlyIntegersUnknown(c externCall) bool {
	if c.argBytes < 0 {
		return false
	}
	known, unknown := 0, 0
	for _, a := range c.args {
		if sz := externArgSize(a); sz > 0 {
			known += sz
		} else {
			unknown++
		}
	}
	return unknown > 0 && c.argBytes-known == 2*unknown
}

// externTypeSuffix maps parameter types to Basic type-declaration characters.
var externTypeSuffix = map[string]string{
	"Integer":  "%",
	"Long":     "&",
	"Single":   "!",
	"Double":   "#",
	"Currency": "@",
	"String":   "$",
}

// inferExternParams derives a Declare parameter list from the arguments of
// every call to the declaration. VB3 does not keep Declare parameter lists in
// compiled programs; each call site instead converts and pushes its arguments
// as the declaration requires. A parameter is ByVal unless some call passes a
// variable's address, and its type is the type the calls convert to. Returns
// nil when the declaration is never called.
func inferExternParams(calls []externCall) []string {
	n := 0
	for _, c := range calls {
		if len(c.args) > n {
			n = len(c.args)
		}
	}
	if n == 0 {
		return nil
	}
	params := make([]string, n)
	for i := 0; i < n; i++ {
		// Calls passing different types need an "As Any" parameter.
		byRef := false
		types := make(map[string]bool)
		for _, c := range calls {
			if i >= len(c.args) {
				continue
			}
			a := c.args[i]
			if a.typ == "" && !a.byRef && !a.byValString && onlyIntegersUnknown(c) {
				a.typ = "Integer"
			}
			byRef = byRef || a.byRef
			switch {
			case a.byValString:
				types["ByVal String"] = true
			case a.typ != "" && a.typ != "Variant":
				types[a.typ] = true
			}
		}
		typ := ""
		if len(types) == 1 {
			for t := range types {
				typ = t
			}
		}
		name := fmt.Sprintf("p%d", i+1)
		switch {
		case byRef:
			params[i] = name + " As Any"
		case typ == "ByVal String":
			params[i] = "ByVal " + name + "$"
		case externTypeSuffix[typ] != "" && typ != "String":
			params[i] = "ByVal " + name + externTypeSuffix[typ]
		default:
			params[i] = "ByVal " + name + " As Any"
		}
	}
	return params
}
