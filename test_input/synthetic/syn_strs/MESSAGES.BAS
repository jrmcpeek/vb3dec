Option Explicit

Function GetHelpParagraph (ByVal secId As Integer) As String
    Select Case secId
        Case 1
            GetHelpParagraph = "Section 1 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix A for field definitions and boundary constraints."
        Case 2
            GetHelpParagraph = "Section 2 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix B for field definitions and boundary constraints."
        Case 3
            GetHelpParagraph = "Section 3 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix C for field definitions and boundary constraints."
        Case 4
            GetHelpParagraph = "Section 4 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix D for field definitions and boundary constraints."
        Case 5
            GetHelpParagraph = "Section 5 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix E for field definitions and boundary constraints."
        Case 6
            GetHelpParagraph = "Section 6 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix F for field definitions and boundary constraints."
        Case 7
            GetHelpParagraph = "Section 7 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix G for field definitions and boundary constraints."
        Case 8
            GetHelpParagraph = "Section 8 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix H for field definitions and boundary constraints."
        Case 9
            GetHelpParagraph = "Section 9 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix I for field definitions and boundary constraints."
        Case 10
            GetHelpParagraph = "Section 10 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix J for field definitions and boundary constraints."
        Case 11
            GetHelpParagraph = "Section 11 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix K for field definitions and boundary constraints."
        Case 12
            GetHelpParagraph = "Section 12 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix L for field definitions and boundary constraints."
        Case 13
            GetHelpParagraph = "Section 13 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix M for field definitions and boundary constraints."
        Case 14
            GetHelpParagraph = "Section 14 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix N for field definitions and boundary constraints."
        Case 15
            GetHelpParagraph = "Section 15 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix O for field definitions and boundary constraints."
        Case 16
            GetHelpParagraph = "Section 16 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix P for field definitions and boundary constraints."
        Case 17
            GetHelpParagraph = "Section 17 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix Q for field definitions and boundary constraints."
        Case 18
            GetHelpParagraph = "Section 18 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix R for field definitions and boundary constraints."
        Case 19
            GetHelpParagraph = "Section 19 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix S for field definitions and boundary constraints."
        Case 20
            GetHelpParagraph = "Section 20 Documentation: This diagnostic routine inspects segment headers, validates table checksums, and records structured telemetry entries for archival review. Refer to Appendix T for field definitions and boundary constraints."
        Case Else
            GetHelpParagraph = "General Help: Select a valid section index between 1 and 20 to inspect reference text."
    End Select
End Function
