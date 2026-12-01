package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
	"vb3dec/pkg/pcode"
)

const (
	classCode       = 0
	classResource   = 1
	classStaticData = 2
)

// ByteRange represents a single verified byte-offset interval in a VB3 binary.
type ByteRange struct {
	FileID      string `json:"file_id"`
	FileName    string `json:"file_name"`
	FileSize    int    `json:"file_size"`
	StartOffset int    `json:"start_offset"`
	EndOffset   int    `json:"end_offset"`
	ClassID     int    `json:"class_id"`
	ClassName   string `json:"class_name"`
	Subtype     string `json:"subtype"`
}

type rangeMeta struct {
	fileID   string
	fileName string
	fileSize int
}

func classNameForID(id int) string {
	switch id {
	case classCode:
		return "code"
	case classResource:
		return "resource"
	case classStaticData:
		return "static_data"
	default:
		return "unknown"
	}
}

func newRange(m rangeMeta, start, end, classID int, subtype string) ByteRange {
	return ByteRange{
		FileID:      m.fileID,
		FileName:    m.fileName,
		FileSize:    m.fileSize,
		StartOffset: start,
		EndOffset:   end,
		ClassID:     classID,
		ClassName:   classNameForID(classID),
		Subtype:     subtype,
	}
}

// extractVerifiedRanges extracts non-overlapping, verified byte intervals from a VB3 NE binary.
func extractVerifiedRanges(exePath string) ([]ByteRange, error) {
	f, err := ne.Open(exePath)
	if err != nil {
		return nil, fmt.Errorf("opening NE file: %w", err)
	}

	raw := f.Bytes()
	sum := sha256.Sum256(raw)
	meta := rangeMeta{
		fileID:   hex.EncodeToString(sum[:])[:12],
		fileName: filepath.Base(exePath),
		fileSize: len(raw),
	}

	opts := frm.ExtractOptions{
		VBXDirs: []string{filepath.Dir(exePath)},
	}

	extractedForms, projInfo, err := frm.ExtractForms(f, opts)
	if err != nil {
		return nil, fmt.Errorf("extracting forms: %w", err)
	}

	pcodeProj, err := pcode.ParseProject(f, opts)
	if err != nil {
		return nil, fmt.Errorf("parsing p-code project: %w", err)
	}

	var ranges []ByteRange

	// P-code procedures (Class 0: code) and inline string literals (Class 2: static_data).
	tbl := pcode.GetOpcodeTable()
	for _, proc := range pcodeProj.Procedures {
		if !proc.IsLocal || len(proc.Bytecode) == 0 {
			continue
		}
		if proc.CodeSeg < 1 || proc.CodeSeg > len(f.Segments) {
			continue
		}
		seg := f.Segments[proc.CodeSeg-1]
		procStart := int(seg.FileOffset) + int(proc.CodeOffset)
		procEnd := procStart + len(proc.Bytecode)
		if procStart < 0 || procEnd > meta.fileSize {
			continue
		}
		ranges = append(ranges, splitProcedureRanges(meta, procStart, proc.Bytecode, tbl)...)
	}

	// VB3 RT_RCDATA project directory and runtime metadata (Class 1: resource).
	if entry1, err := f.FindResource(ne.ResTypeRCData, 1); err == nil && entry1.Offset > 0 && entry1.Length > 0 {
		ranges = append(ranges, splitTrailingZeroPad(meta, raw, int(entry1.Offset), int(entry1.Offset+entry1.Length), classResource, "project_dir")...)
	}
	if entry2, err := f.FindResource(ne.ResTypeRCData, 2); err == nil && entry2.Offset > 0 && entry2.Length > 0 {
		ranges = append(ranges, splitTrailingZeroPad(meta, raw, int(entry2.Offset), int(entry2.Offset+entry2.Length), classResource, "runtime_meta")...)
	}

	// Form streams (Class 1: resource), embedded .FRX assets (Class 2: static_data), and odd name tables.
	handledRCData := map[uint16]bool{1: true, 2: true}
	for i, formRef := range projInfo.Forms {
		handledRCData[formRef.ResourceID] = true
		if entry, err := f.FindResource(ne.ResTypeRCData, formRef.ResourceID); err == nil && entry.Offset > 0 && entry.Length > 0 {
			var ef *frm.ExtractedForm
			if i < len(extractedForms) {
				ef = extractedForms[i]
			}
			ranges = append(ranges, splitFormRanges(meta, raw, int(entry.Offset), int(entry.Offset+entry.Length), ef)...)
		}

		oddID := formRef.ResourceID + 1
		handledRCData[oddID] = true
		if oddEntry, err := f.FindResource(ne.ResTypeRCData, oddID); err == nil && oddEntry.Offset > 0 && oddEntry.Length > 0 {
			ranges = append(ranges, splitTrailingZeroPad(meta, raw, int(oddEntry.Offset), int(oddEntry.Offset+oddEntry.Length), classResource, "name_table")...)
		}
	}

	// Standard NE resources (icons, bitmaps, version info, menus, dialogs).
	for _, rt := range f.Resources {
		for _, res := range rt.Resources {
			if res.Offset == 0 || res.Length == 0 {
				continue
			}
			start := int(res.Offset)
			end := int(res.Offset + res.Length)
			switch rt.TypeID {
			case ne.ResTypeIcon:
				ranges = append(ranges, newRange(meta, start, end, classStaticData, "icon_asset"))
			case ne.ResTypeBitmap:
				ranges = append(ranges, newRange(meta, start, end, classStaticData, "bitmap_asset"))
			case ne.ResTypeGroupIcon, ne.ResTypeGroupCursor, ne.ResTypeVersion, ne.ResTypeMenu, ne.ResTypeDialog:
				ranges = append(ranges, newRange(meta, start, end, classResource, "ne_resource"))
			case ne.ResTypeRCData:
				if res.IsInteger && !handledRCData[res.ID] {
					// Leave unknown RT_RCDATA resources out rather than guessing.
				}
			}
		}
	}

	// Sort and enforce strict non-overlap integrity rules.
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].StartOffset != ranges[j].StartOffset {
			return ranges[i].StartOffset < ranges[j].StartOffset
		}
		return ranges[i].EndOffset < ranges[j].EndOffset
	})

	if err := validateRanges(ranges, meta.fileSize); err != nil {
		return nil, fmt.Errorf("%s: %w", meta.fileName, err)
	}

	return ranges, nil
}

// splitProcedureRanges separates inline string literals (Case 8) as static_data
// from surrounding P-code instructions (code).
func splitProcedureRanges(meta rangeMeta, procStart int, bc []byte, tbl *pcode.OpcodeTable) []ByteRange {
	type span struct{ start, end int }
	var strSpans []span

	pc := 0
	for pc+2 <= len(bc) {
		tok := binary.LittleEndian.Uint16(bc[pc : pc+2])
		info, _ := tbl.Lookup(tok)
		pc += 2
		if info == nil {
			// Stop scanning string literals on an unknown opcode; emit the remainder as pcode_proc.
			break
		}
		if info.Case == 8 {
			if pc+6 <= len(bc) {
				strStart := pc
				totLen := int(binary.LittleEndian.Uint16(bc[pc : pc+2]))
				pc += 4 // totLen + dummy
				strLen := 0
				if totLen > 2 && pc+2 <= len(bc) {
					strLen = int(binary.LittleEndian.Uint16(bc[pc : pc+2]))
					pc += 2
				}
				if pc+strLen <= len(bc) {
					pc += strLen
				}
				rem := totLen - strLen - 4
				if rem > 0 && pc+rem <= len(bc) {
					pc += rem
				}
				if pc > strStart {
					strSpans = append(strSpans, span{start: procStart + strStart, end: procStart + pc})
				}
			}
			continue
		}
		if info.Case == 13 {
			if pc+2 <= len(bc) {
				cnt := int(binary.LittleEndian.Uint16(bc[pc:pc+2])) / 2
				pc += 2 + cnt*2
			}
			continue
		}
		pc += info.NumParams * 2
	}

	var out []ByteRange
	cur := procStart
	procEnd := procStart + len(bc)
	for _, sp := range strSpans {
		if sp.start > cur {
			out = append(out, newRange(meta, cur, sp.start, classCode, "pcode_proc"))
		}
		out = append(out, newRange(meta, sp.start, sp.end, classStaticData, "string_literal"))
		cur = sp.end
	}
	if cur < procEnd {
		out = append(out, newRange(meta, cur, procEnd, classCode, "pcode_proc"))
	}
	return out
}

// splitFormRanges locates embedded .FRX assets inside a form's RT_RCDATA stream
// as static_data, emits surrounding form/control metadata as resource, and tags
// trailing sector zero-padding as static_data (zero_pad).
func splitFormRanges(meta rangeMeta, raw []byte, start, end int, ef *frm.ExtractedForm) []ByteRange {
	if start >= end || end > len(raw) {
		return nil
	}

	// Trim trailing 0x00 sector padding (>= 16 bytes) as zero_pad.
	dataEnd := end
	for dataEnd > start && raw[dataEnd-1] == 0 {
		dataEnd--
	}
	padLen := end - dataEnd
	if padLen < 16 {
		dataEnd = end
	}

	type assetSpan struct {
		start   int
		end     int
		subtype string
	}
	var assets []assetSpan
	if ef != nil && len(ef.Assets) > 0 {
		stream := raw[start:dataEnd]
		overlapsExisting := func(s, e int) bool {
			for _, ex := range assets {
				if s < ex.end && e > ex.start {
					return true
				}
			}
			return false
		}
		for _, a := range ef.Assets {
			if len(a.Data) == 0 {
				continue
			}
			off := 0
			for off+len(a.Data) <= len(stream) {
				idx := bytes.Index(stream[off:], a.Data)
				if idx < 0 {
					break
				}
				absStart := start + off + idx
				absEnd := absStart + len(a.Data)
				if !overlapsExisting(absStart, absEnd) {
					subtype := "bitmap_asset"
					lowerName := strings.ToLower(a.FileName)
					if strings.HasSuffix(lowerName, ".ico") || strings.HasSuffix(lowerName, ".cur") {
						subtype = "icon_asset"
					}
					assets = append(assets, assetSpan{start: absStart, end: absEnd, subtype: subtype})
					break
				}
				off += idx + 1
			}
		}
		sort.Slice(assets, func(i, j int) bool {
			return assets[i].start < assets[j].start
		})
	}

	var out []ByteRange
	cur := start
	for _, a := range assets {
		if a.start > cur {
			out = append(out, newRange(meta, cur, a.start, classResource, "form_def"))
		}
		out = append(out, newRange(meta, a.start, a.end, classStaticData, a.subtype))
		cur = a.end
	}
	if cur < dataEnd {
		out = append(out, newRange(meta, cur, dataEnd, classResource, "form_def"))
	}
	if dataEnd < end {
		out = append(out, newRange(meta, dataEnd, end, classStaticData, "zero_pad"))
	}
	return out
}

func splitTrailingZeroPad(meta rangeMeta, raw []byte, start, end, classID int, subtype string) []ByteRange {
	if start >= end || end > len(raw) {
		return nil
	}
	dataEnd := end
	for dataEnd > start && raw[dataEnd-1] == 0 {
		dataEnd--
	}
	if end-dataEnd < 16 || dataEnd == start {
		return []ByteRange{newRange(meta, start, end, classID, subtype)}
	}
	return []ByteRange{
		newRange(meta, start, dataEnd, classID, subtype),
		newRange(meta, dataEnd, end, classStaticData, "zero_pad"),
	}
}

func validateRanges(ranges []ByteRange, fileSize int) error {
	for i, r := range ranges {
		if r.StartOffset < 0 || r.StartOffset >= r.EndOffset || r.EndOffset > fileSize {
			return fmt.Errorf("invalid range [%d, %d) for file_size=%d (subtype=%s)",
				r.StartOffset, r.EndOffset, fileSize, r.Subtype)
		}
		if i > 0 && ranges[i-1].EndOffset > r.StartOffset {
			return fmt.Errorf("overlapping ranges: [%d, %d) (%s) and [%d, %d) (%s)",
				ranges[i-1].StartOffset, ranges[i-1].EndOffset, ranges[i-1].Subtype,
				r.StartOffset, r.EndOffset, r.Subtype)
		}
	}
	return nil
}

func runExportRanges(outPath string, targets []string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	outFile, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating %s: %w", outPath, err)
	}
	defer outFile.Close()

	bw := bufio.NewWriter(outFile)
	enc := json.NewEncoder(bw)

	for _, target := range targets {
		ranges, err := extractVerifiedRanges(target)
		if err != nil {
			return err
		}

		var classBytes [3]int
		for _, r := range ranges {
			if err := enc.Encode(r); err != nil {
				return fmt.Errorf("writing JSONL: %w", err)
			}
			if r.ClassID >= 0 && r.ClassID <= 2 {
				classBytes[r.ClassID] += r.EndOffset - r.StartOffset
			}
		}

		verified := classBytes[0] + classBytes[1] + classBytes[2]
		fileSize := 0
		if len(ranges) > 0 {
			fileSize = ranges[0].FileSize
		}
		pct := 0.0
		if fileSize > 0 {
			pct = float64(verified) * 100.0 / float64(fileSize)
		}
		fmt.Printf("%-18s %6d / %6d bytes (%5.1f%%) | intervals=%4d | code=%5d res=%5d static=%5d\n",
			filepath.Base(target), verified, fileSize, pct, len(ranges),
			classBytes[0], classBytes[1], classBytes[2])
	}

	return bw.Flush()
}
