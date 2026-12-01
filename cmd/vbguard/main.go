package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"vb3dec/pkg/ne"
)

type rcEntryLoc struct {
	entryPos int
	offset   uint32
	length   uint32
}

type guardStats struct {
	strippedForms  int
	strippedTables int
}

func main() {
	outFlag := flag.String("o", "", "Output path (only valid with a single input file; defaults to <stem>_VG<ext>)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [-o output.exe] <vb3-exe>...\n\n", filepath.Base(os.Args[0]))
		fmt.Fprintf(os.Stderr, "Simulates VBGuard protection on compiled 16-bit VB3 NE executables by\n")
		fmt.Fprintf(os.Stderr, "stripping form filenames from RT_RCDATA ID 1 and zeroing form/control\n")
		fmt.Fprintf(os.Stderr, "name-table resources (odd RT_RCDATA IDs).\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() == 0 || (*outFlag != "" && flag.NArg() > 1) {
		flag.Usage()
		os.Exit(2)
	}

	for _, src := range flag.Args() {
		dst := *outFlag
		if dst == "" {
			ext := filepath.Ext(src)
			dst = strings.TrimSuffix(src, ext) + "_VG" + ext
		}
		stats, err := protectFile(src, dst)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error protecting %s: %v\n", src, err)
			os.Exit(1)
		}
		fmt.Printf("%s -> %s (stripped %d form names, %d name tables)\n",
			filepath.Base(src), filepath.Base(dst), stats.strippedForms, stats.strippedTables)
	}
}

func protectFile(srcPath, dstPath string) (guardStats, error) {
	f, err := ne.Open(srcPath)
	if err != nil {
		return guardStats{}, err
	}

	raw := f.Bytes()
	data := make([]byte, len(raw))
	copy(data, raw)

	rcLocs, err := findRCDataLocations(data, f.NEOffset, &f.Header)
	if err != nil {
		return guardStats{}, err
	}

	projLoc, ok := rcLocs[1]
	if !ok {
		return guardStats{}, fmt.Errorf("missing RT_RCDATA ID 1 (project table)")
	}
	if int(projLoc.offset+projLoc.length) > len(data) || projLoc.length < 19 {
		return guardStats{}, fmt.Errorf("invalid RT_RCDATA ID 1 bounds")
	}

	projData := data[projLoc.offset : projLoc.offset+projLoc.length]
	newProj, formResIDs, strippedForms, err := stripProjectTable(projData)
	if err != nil {
		return guardStats{}, err
	}
	copy(data[projLoc.offset:projLoc.offset+projLoc.length], newProj)

	strippedTables := 0
	for _, fid := range formResIDs {
		oddID := fid + 1
		if loc, exists := rcLocs[oddID]; exists {
			if loc.offset > 0 && int(loc.offset+loc.length) <= len(data) {
				clear(data[loc.offset : loc.offset+loc.length])
			}
			binary.LittleEndian.PutUint16(data[loc.entryPos:loc.entryPos+2], 0)
			strippedTables++
		}
	}

	if err := os.WriteFile(dstPath, data, 0644); err != nil {
		return guardStats{}, err
	}
	return guardStats{strippedForms: strippedForms, strippedTables: strippedTables}, nil
}

func findRCDataLocations(data []byte, neOffset uint32, hdr *ne.Header) (map[uint16]rcEntryLoc, error) {
	if hdr.ResourceTableOffset == hdr.ResidentNameTableOffset {
		return nil, fmt.Errorf("empty NE resource table")
	}

	resTab := int(neOffset) + int(hdr.ResourceTableOffset)
	if resTab+2 > len(data) {
		return nil, fmt.Errorf("resource table offset out of range")
	}

	alignShift := binary.LittleEndian.Uint16(data[resTab : resTab+2])
	pos := resTab + 2
	locs := make(map[uint16]rcEntryLoc)

	for pos+8 <= len(data) {
		typeID := binary.LittleEndian.Uint16(data[pos : pos+2])
		if typeID == 0 {
			break
		}
		count := int(binary.LittleEndian.Uint16(data[pos+2 : pos+4]))
		pos += 8

		for i := 0; i < count; i++ {
			if pos+12 > len(data) {
				return nil, fmt.Errorf("truncated NE resource entry")
			}
			offS := binary.LittleEndian.Uint16(data[pos : pos+2])
			lenS := binary.LittleEndian.Uint16(data[pos+2 : pos+4])
			rawID := binary.LittleEndian.Uint16(data[pos+6 : pos+8])
			if typeID == ne.ResTypeRCData && (rawID&0x8000) != 0 {
				locs[rawID&0x7FFF] = rcEntryLoc{
					entryPos: pos,
					offset:   uint32(offS) << alignShift,
					length:   uint32(lenS) << alignShift,
				}
			}
			pos += 12
		}
	}

	return locs, nil
}

func stripProjectTable(projData []byte) ([]byte, []uint16, int, error) {
	projTitleLen := int(binary.LittleEndian.Uint16(projData[15:17]))
	helpFileLen := int(binary.LittleEndian.Uint16(projData[17:19]))
	rpos := 19 + projTitleLen + helpFileLen
	if rpos > len(projData) {
		return nil, nil, 0, fmt.Errorf("project header exceeds RT_RCDATA ID 1")
	}

	out := make([]byte, 0, len(projData))
	out = append(out, projData[:rpos]...)

	var formResIDs []uint16
	strippedForms := 0

	for rpos+11 <= len(projData) {
		recType := projData[rpos]
		if recType == 0 {
			break
		}

		var hdr [11]byte
		copy(hdr[:], projData[rpos:rpos+11])
		nameLen := int(hdr[1])
		resIDAssoc := binary.LittleEndian.Uint16(hdr[2:4])
		rpos += 11

		var nameBytes []byte
		if nameLen == 0xFF {
			if rpos >= len(projData) {
				break
			}
			extraLen := int(projData[rpos])
			end := min(rpos+1+extraLen, len(projData))
			nameBytes = projData[rpos:end]
			rpos = end
		} else {
			end := min(rpos+nameLen, len(projData))
			nameBytes = projData[rpos:end]
			rpos = end
		}

		var subBytes []byte
		if (recType == 0x46 || recType == 0x58) && rpos+2 <= len(projData) {
			subCount := int(int16(binary.LittleEndian.Uint16(projData[rpos : rpos+2])))
			subLen := 2
			if subCount > 0 {
				subLen += subCount * 4
			}
			end := min(rpos+subLen, len(projData))
			subBytes = projData[rpos:end]
			rpos = end
		}

		if recType == 0x46 {
			formResIDs = append(formResIDs, resIDAssoc&0x7FFF)
			hdr[1] = 0
			out = append(out, hdr[:]...)
			out = append(out, subBytes...)
			strippedForms++
		} else {
			out = append(out, hdr[:]...)
			out = append(out, nameBytes...)
			out = append(out, subBytes...)
		}
	}

	if len(out) > len(projData) {
		return nil, nil, 0, fmt.Errorf("rewritten project table (%d) exceeds original (%d)", len(out), len(projData))
	}
	for len(out) < len(projData) {
		out = append(out, 0)
	}
	return out, formResIDs, strippedForms, nil
}
