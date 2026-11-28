package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"vb3dec/pkg/frm"
	"vb3dec/pkg/ne"
	"vb3dec/pkg/pcode"
	"vb3dec/pkg/win1252"
)

func main() {
	hadErrors := false
	formsFlag := flag.Bool("forms", true, "Extract and decompile form resources (.FRM / .FRX)")
	codeFlag := flag.Bool("code", true, "Disassemble and decompile P-code procedures (.BAS)")
	outDirFlag := flag.String("out", "./out_decompiled", "Output directory for extracted files")
	namesDirFlag := flag.String("names", "", "Optional directory containing external name mapping files (frmX.FRM.txt)")
	rawFlag := flag.Bool("raw", false, "Also dump raw binary form streams (.raw.bin)")
	assetsFlag := flag.Bool("assets", true, "Extract standalone resource files (.ico, .bmp, .gif, etc.) from .FRX containers")
	assetsDirFlag := flag.String("assets-dir", "", "Custom directory for standalone assets (default: <out>/assets)")
	encodingFlag := flag.String("encoding", "windows-1252", "Encoding of the .FRM, .BAS and .MAK files: windows-1252 (for loading in VB3) or utf-8 (for viewing with modern tools only)")
	exportRangesFlag := flag.String("export-ranges", "", "Export verified byte-offset intervals to a JSONL file instead of decompiling")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Visual Basic 3 Decompiler (vb3dec)\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <path-to-vb3-exe> [output-dir]\n\n", filepath.Base(os.Args[0]))
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *exportRangesFlag != "" {
		if flag.NArg() < 1 {
			flag.Usage()
			os.Exit(2)
		}
		if err := runExportRanges(*exportRangesFlag, flag.Args()); err != nil {
			fmt.Fprintf(os.Stderr, "Error exporting ranges: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if flag.NArg() < 1 || flag.NArg() > 2 {
		flag.Usage()
		os.Exit(2)
	}
	targetExe := flag.Arg(0)

	outDir := *outDirFlag
	if flag.NArg() > 1 {
		outDir = flag.Arg(1)
	}

	textEnc, err := frm.ParseTextEncoding(*encodingFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: -encoding: %v\n", err)
		os.Exit(2)
	}

	fmt.Printf("Visual Basic 3 Decompiler (vb3dec)\n")
	fmt.Printf("Target: %s\n", targetExe)
	fmt.Printf("Output: %s\n", outDir)
	if textEnc != frm.EncodingWindows1252 {
		fmt.Printf("Encoding: %s (for viewing only; VB3 reads Windows-1252)\n", textEnc)
	}
	fmt.Println()

	f, err := ne.Open(targetExe)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening NE file: %v\n", err)
		os.Exit(1)
	}

	// Parse project directory
	proj, err := frm.ParseVBProject(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading VB project structure: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Project Info:\n")
	fmt.Printf("  Title:           %s\n", proj.Title)
	if proj.StartupIndex < 0 {
		fmt.Printf("  Startup:         Sub Main\n")
	} else {
		fmt.Printf("  Startup Form:    Index %d\n", proj.StartupIndex)
	}
	fmt.Printf("  VBGuard Status:  %s\n", formatVBGuardStatus(proj.VBGuard))
	if len(proj.CustomVBXs) > 0 {
		fmt.Printf("  Custom VBXs:     %v\n", proj.CustomVBXs)
	}
	fmt.Printf("  Forms Found:     %d\n\n", len(proj.Forms))

	extractOpts := frm.ExtractOptions{
		NamesDir: *namesDirFlag,
		VBXDirs:  []string{filepath.Dir(targetExe)},
	}

	var extracted []*frm.ExtractedForm
	if *formsFlag {
		var extractedProj *frm.ProjectInfo
		var err error
		extracted, extractedProj, err = frm.ExtractForms(f, extractOpts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error extracting forms: %v\n", err)
			os.Exit(1)
		}

		if err := frm.SaveExtractedFormsWithAssets(extracted, outDir, *rawFlag, *assetsFlag, *assetsDirFlag, textEnc); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving forms to %s: %v\n", outDir, err)
			os.Exit(1)
		}

		fmt.Printf("Extracted Forms (%s):\n", outDir)
		fmt.Printf("%-8s %-10s %-8s %-10s %-12s %-18s\n", "Form", "File", "Res ID", "Controls", "FRX Size", "Standalone Assets")
		fmt.Println("-------------------------------------------------------------------------")

		totalControls := 0
		totalAssets := 0
		for _, ef := range extracted {
			ctrlCount := len(ef.Form.Controls)
			totalControls += ctrlCount
			totalAssets += len(ef.Assets)

			frxSizeStr := "-"
			if len(ef.RawFRX) > 0 {
				frxSizeStr = fmt.Sprintf("%d bytes", len(ef.RawFRX))
			}

			assetsStr := "-"
			if len(ef.Assets) > 0 {
				assetsStr = summarizeAssets(ef.Assets)
			}

			fmt.Printf("%-8s %-10s %-8d %-10d %-12s %-18s\n",
				ef.Form.Name,
				ef.Ref.FileName,
				ef.Ref.ResourceID,
				ctrlCount,
				frxSizeStr,
				assetsStr,
			)
		}
		fmt.Println("-------------------------------------------------------------------------")
		fmt.Printf("Total: %d forms, %d controls decompiled.\n", len(extracted), totalControls)
		if *assetsFlag && totalAssets > 0 {
			targetAssetsDir := *assetsDirFlag
			if targetAssetsDir == "" {
				targetAssetsDir = filepath.Join(outDir, "assets")
			}
			fmt.Printf("Extracted %d standalone media asset files into: %s\n", totalAssets, targetAssetsDir)
		}

		var warnings []string
		if extractedProj != nil {
			warnings = append(warnings, extractedProj.Warnings...)
		}
		for _, ef := range extracted {
			for _, w := range ef.Form.Warnings {
				warnings = append(warnings, ef.Ref.FileName+": "+w)
			}
		}
		if len(warnings) > 0 {
			fmt.Printf("\nForm decoding warnings (%d):\n", len(warnings))
			for _, w := range warnings {
				fmt.Printf("  %s\n", w)
			}
		}
	}

	if *codeFlag {
		pcodeProj, err := pcode.ParseProject(f, extractOpts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing P-code structures: %v\n", err)
			os.Exit(1)
		} else {
			d := pcode.NewDisassembler(pcodeProj)
			if err := os.MkdirAll(outDir, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "Error creating output directory %s: %v\n", outDir, err)
				os.Exit(1)
			}

			// 1. Emit Globals.bas if global variables exist
			if len(pcodeProj.GlobalVars) > 0 {
				var sb strings.Builder
				sb.WriteString("' Globals.bas - Project Global Definitions\n")
				sb.WriteString("Option Explicit\n\n")
				for _, gv := range pcodeProj.GlobalVars {
					sb.WriteString(gv)
					sb.WriteString("\n")
				}
				globalsPath := filepath.Join(outDir, "Globals.bas")
				if err := frm.WriteTextFile(globalsPath, sb.String(), textEnc); err != nil {
					fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", globalsPath, err)
					hadErrors = true
				}
			}

			fmt.Printf("\nDecompiled Modules (%s):\n", outDir)
			fmt.Printf("%-10s %-8s %-12s %-12s %-15s\n", "Module", "Type", "Local Procs", "API Decls", "Output File")
			fmt.Println("-------------------------------------------------------------")

			totalLocal := 0
			totalDecl := 0
			// Unhandled tokens of each module's .bas; the copy of a form's
			// code appended to its .FRM repeats them and is not counted.
			var unhandled []pcode.UnhandledOpcodeWarning
			for _, mod := range pcodeProj.Modules {
				before := len(d.Warnings)
				code, err := d.DisassembleModule(mod)
				unhandled = append(unhandled, d.Warnings[before:]...)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error decompiling module %s: %v\n", mod.Name, err)
					hadErrors = true
					continue
				}

				fileName := mod.Name + ".bas"
				outPath := filepath.Join(outDir, fileName)
				if err := frm.WriteTextFile(outPath, code, textEnc); err != nil {
					fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", outPath, err)
					hadErrors = true
					continue
				}

				// If this is a form, also append code to the .FRM file (below End)
				if mod.IsForm && mod.FileName != "" {
					frmPath := filepath.Join(outDir, mod.FileName)
					if data, err := os.ReadFile(frmPath); err == nil {
						if !frm.HasCode(string(data)) {
							// The .FRM was written in textEnc; append the code in the same encoding.
							formCode, err := d.DisassembleFormCode(mod)
							if err != nil {
								fmt.Fprintf(os.Stderr, "Error decompiling form code %s: %v\n", mod.Name, err)
								hadErrors = true
							} else if encoded, err := frm.EncodeText(formCode, textEnc); err != nil {
								fmt.Fprintf(os.Stderr, "Error encoding form code for %s as %s: %v\n", frmPath, textEnc, err)
								hadErrors = true
							} else if err := os.WriteFile(frmPath, append(data, encoded...), 0644); err != nil {
								fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", frmPath, err)
								hadErrors = true
							}
						}
					} else if !os.IsNotExist(err) {
						fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", frmPath, err)
						hadErrors = true
					}
				}

				localCount := 0
				declCount := 0
				for _, p := range mod.Procedures {
					if p.IsLocal {
						localCount++
					} else {
						declCount++
					}
				}
				totalLocal += localCount
				totalDecl += declCount

				modType := "Form"
				if !mod.IsForm {
					modType = "Code"
				}

				fmt.Printf("%-10s %-8s %-12d %-12d %-15s\n",
					mod.Name,
					modType,
					localCount,
					declCount,
					fileName,
				)
			}
			fmt.Println("-------------------------------------------------------------")
			fmt.Printf("Total: %d modules, %d procedures (%d local bytecode, %d API declarations).\n\n",
				len(pcodeProj.Modules), totalLocal+totalDecl, totalLocal, totalDecl)
			if len(unhandled) > 0 {
				fmt.Print(summarizeUnhandled(unhandled))
			}

			// Generate Project .MAK file
			baseExe := filepath.Base(targetExe)
			projName := strings.TrimSuffix(baseExe, filepath.Ext(baseExe))
			makFileName := projName + ".MAK"
			makPath := filepath.Join(outDir, makFileName)

			var makLines []string
			if len(extracted) > 0 {
				for _, ef := range extracted {
					makLines = append(makLines, ef.Ref.FileName)
				}
			} else {
				for _, fRef := range proj.Forms {
					makLines = append(makLines, fRef.FileName)
				}
			}
			if len(pcodeProj.GlobalVars) > 0 {
				makLines = append(makLines, "Globals.bas")
			}
			for _, mod := range pcodeProj.Modules {
				if !mod.IsForm {
					makLines = append(makLines, mod.Name+".bas")
				}
			}
			for _, vbx := range proj.CustomVBXs {
				makLines = append(makLines, filepath.Base(vbx))
			}
			makLines = append(makLines,
				"ProjWinSize=152,402,248,215",
				"ProjWinShow=1",
			)
			if proj.StartupIndex >= 0 && proj.StartupIndex < len(proj.Forms) {
				makLines = append(makLines, "IconForm="+win1252.QuoteVBString(proj.Forms[proj.StartupIndex].FormName))
			} else if len(proj.Forms) > 0 {
				makLines = append(makLines, "IconForm="+win1252.QuoteVBString(proj.Forms[0].FormName))
			}
			if proj.Title != "" {
				makLines = append(makLines, "Title="+win1252.QuoteVBString(proj.Title))
			} else {
				makLines = append(makLines, "Title="+win1252.QuoteVBString(projName))
			}
			makLines = append(makLines, "ExeName="+win1252.QuoteVBString(baseExe))

			makContent := strings.Join(makLines, "\r\n") + "\r\n"
			if err := frm.WriteTextFile(makPath, makContent, textEnc); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", makPath, err)
				hadErrors = true
			} else {
				fmt.Printf("Generated Visual Basic 3 project file: %s\n\n", makPath)
			}
		}
	}

	// Copy companion dependencies (.dll, .vbx) from the target EXE directory to outDir
	exeDir := filepath.Dir(targetExe)
	absExeDir, err1 := filepath.Abs(exeDir)
	absOutDir, err2 := filepath.Abs(outDir)
	if err1 == nil && err2 == nil && !strings.EqualFold(absExeDir, absOutDir) {
		if entries, err := os.ReadDir(exeDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				name := entry.Name()
				ext := strings.ToLower(filepath.Ext(name))
				if ext == ".dll" || ext == ".vbx" {
					srcPath := filepath.Join(exeDir, name)
					dstPath := filepath.Join(outDir, name)
					if data, err := os.ReadFile(srcPath); err == nil {
						if err := os.WriteFile(dstPath, data, 0644); err == nil {
							fmt.Printf("Copied companion dependency: %s -> %s\n", name, dstPath)
						} else {
							fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", dstPath, err)
							hadErrors = true
						}
					} else {
						fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", srcPath, err)
						hadErrors = true
					}
				}
			}
		} else if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading companion dependencies from %s: %v\n", exeDir, err)
			hadErrors = true
		}
	}
	if hadErrors {
		os.Exit(1)
	}
}

// summarizeUnhandled describes the P-code tokens the decompiler could not
// decode: how many, in how many procedures, and the most frequent ones.
func summarizeUnhandled(ws []pcode.UnhandledOpcodeWarning) string {
	type tokenCount struct {
		label string
		n     int
	}
	procs := make(map[string]bool)
	byToken := make(map[string]*tokenCount)
	var counts []*tokenCount
	for _, w := range ws {
		procs[w.ModuleName+"."+w.ProcName] = true
		label := fmt.Sprintf("%q (token %d)", w.Keyword, w.TokenID)
		tc := byToken[label]
		if tc == nil {
			tc = &tokenCount{label: label}
			byToken[label] = tc
			counts = append(counts, tc)
		}
		tc.n++
	}
	sort.SliceStable(counts, func(i, j int) bool { return counts[i].n > counts[j].n })

	const shown = 8
	var sb strings.Builder
	fmt.Fprintf(&sb, "Unhandled P-code: %d tokens in %d procedures, marked in the code with %q.\n",
		len(ws), len(procs), strings.TrimSpace(pcode.UnhandledMarker))
	for i, tc := range counts {
		if i == shown {
			fmt.Fprintf(&sb, "  ... and %d other tokens\n", len(counts)-shown)
			break
		}
		fmt.Fprintf(&sb, "  %5d  %s\n", tc.n, tc.label)
	}
	sb.WriteString("\n")
	return sb.String()
}

func summarizeAssets(assets []*frm.ExtractedAsset) string {
	counts := make(map[string]int)
	for _, a := range assets {
		counts[a.Format]++
	}
	var parts []string
	for ext, count := range counts {
		parts = append(parts, fmt.Sprintf("%d .%s", count, ext))
	}
	return fmt.Sprintf("%d (%s)", len(assets), joinStrings(parts, ", "))
}

func joinStrings(strs []string, sep string) string {
	res := ""
	for i, s := range strs {
		if i > 0 {
			res += sep
		}
		res += s
	}
	return res
}

func formatVBGuardStatus(vbGuard bool) string {
	if vbGuard {
		return "Protected (Control & form names stripped at compile/link time)"
	}
	return "Unprotected (Standard form names preserved)"
}
