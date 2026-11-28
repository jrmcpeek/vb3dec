Option Explicit

Function LookupErrorMsg (ByVal code As Integer) As String
    Select Case code
        Case 1
            LookupErrorMsg = "ERR-1001: Subsystem fault detected in module segment #1; verify configuration table and retry operation."
        Case 2
            LookupErrorMsg = "ERR-1002: Subsystem fault detected in module segment #2; verify configuration table and retry operation."
        Case 3
            LookupErrorMsg = "ERR-1003: Subsystem fault detected in module segment #3; verify configuration table and retry operation."
        Case 4
            LookupErrorMsg = "ERR-1004: Subsystem fault detected in module segment #4; verify configuration table and retry operation."
        Case 5
            LookupErrorMsg = "ERR-1005: Subsystem fault detected in module segment #5; verify configuration table and retry operation."
        Case 6
            LookupErrorMsg = "ERR-1006: Subsystem fault detected in module segment #6; verify configuration table and retry operation."
        Case 7
            LookupErrorMsg = "ERR-1007: Subsystem fault detected in module segment #7; verify configuration table and retry operation."
        Case 8
            LookupErrorMsg = "ERR-1008: Subsystem fault detected in module segment #8; verify configuration table and retry operation."
        Case 9
            LookupErrorMsg = "ERR-1009: Subsystem fault detected in module segment #9; verify configuration table and retry operation."
        Case 10
            LookupErrorMsg = "ERR-1010: Subsystem fault detected in module segment #10; verify configuration table and retry operation."
        Case 11
            LookupErrorMsg = "ERR-1011: Subsystem fault detected in module segment #11; verify configuration table and retry operation."
        Case 12
            LookupErrorMsg = "ERR-1012: Subsystem fault detected in module segment #12; verify configuration table and retry operation."
        Case 13
            LookupErrorMsg = "ERR-1013: Subsystem fault detected in module segment #13; verify configuration table and retry operation."
        Case 14
            LookupErrorMsg = "ERR-1014: Subsystem fault detected in module segment #14; verify configuration table and retry operation."
        Case 15
            LookupErrorMsg = "ERR-1015: Subsystem fault detected in module segment #15; verify configuration table and retry operation."
        Case 16
            LookupErrorMsg = "ERR-1016: Subsystem fault detected in module segment #16; verify configuration table and retry operation."
        Case 17
            LookupErrorMsg = "ERR-1017: Subsystem fault detected in module segment #17; verify configuration table and retry operation."
        Case 18
            LookupErrorMsg = "ERR-1018: Subsystem fault detected in module segment #18; verify configuration table and retry operation."
        Case 19
            LookupErrorMsg = "ERR-1019: Subsystem fault detected in module segment #19; verify configuration table and retry operation."
        Case 20
            LookupErrorMsg = "ERR-1020: Subsystem fault detected in module segment #20; verify configuration table and retry operation."
        Case 21
            LookupErrorMsg = "ERR-1021: Subsystem fault detected in module segment #21; verify configuration table and retry operation."
        Case 22
            LookupErrorMsg = "ERR-1022: Subsystem fault detected in module segment #22; verify configuration table and retry operation."
        Case 23
            LookupErrorMsg = "ERR-1023: Subsystem fault detected in module segment #23; verify configuration table and retry operation."
        Case 24
            LookupErrorMsg = "ERR-1024: Subsystem fault detected in module segment #24; verify configuration table and retry operation."
        Case 25
            LookupErrorMsg = "ERR-1025: Subsystem fault detected in module segment #25; verify configuration table and retry operation."
        Case 26
            LookupErrorMsg = "ERR-1026: Subsystem fault detected in module segment #26; verify configuration table and retry operation."
        Case 27
            LookupErrorMsg = "ERR-1027: Subsystem fault detected in module segment #27; verify configuration table and retry operation."
        Case 28
            LookupErrorMsg = "ERR-1028: Subsystem fault detected in module segment #28; verify configuration table and retry operation."
        Case 29
            LookupErrorMsg = "ERR-1029: Subsystem fault detected in module segment #29; verify configuration table and retry operation."
        Case 30
            LookupErrorMsg = "ERR-1030: Subsystem fault detected in module segment #30; verify configuration table and retry operation."
        Case 31
            LookupErrorMsg = "ERR-1031: Subsystem fault detected in module segment #31; verify configuration table and retry operation."
        Case 32
            LookupErrorMsg = "ERR-1032: Subsystem fault detected in module segment #32; verify configuration table and retry operation."
        Case 33
            LookupErrorMsg = "ERR-1033: Subsystem fault detected in module segment #33; verify configuration table and retry operation."
        Case 34
            LookupErrorMsg = "ERR-1034: Subsystem fault detected in module segment #34; verify configuration table and retry operation."
        Case Else
            LookupErrorMsg = "ERR-9999: Unrecognized status code returned by runtime dispatcher."
    End Select
End Function
