Option Explicit

' All OPEN statements use Binary to isolate the Access/Lock flags.
' Each case is referenced from the UI, making it part of the compiled P-code.

Function TryOpenVariant (ByVal fileName As String, ByVal variantNo As Integer) As Integer
    Dim handle As Integer

    On Error GoTo OpenFailed
    handle = FreeFile

    Select Case variantNo
        Case 1
            Open fileName For Binary Access Read Shared As #handle
        Case 2
            Open fileName For Binary Access Read Lock Read As #handle
        Case 3
            Open fileName For Binary Access Read Lock Write As #handle
        Case 4
            Open fileName For Binary Access Read Lock Read Write As #handle
        Case 5
            Open fileName For Binary Access Write Shared As #handle
        Case 6
            Open fileName For Binary Access Write Lock Read As #handle
        Case 7
            Open fileName For Binary Access Write Lock Write As #handle
        Case 8
            Open fileName For Binary Access Write Lock Read Write As #handle
        Case 9
            Open fileName For Binary Access Read Write Shared As #handle
        Case 10
            Open fileName For Binary Access Read Write Lock Read As #handle
        Case 11
            Open fileName For Binary Access Read Write Lock Write As #handle
        Case 12
            Open fileName For Binary Access Read Write Lock Read Write As #handle
        Case 13
            Open fileName For Binary Access Read As #handle
        Case 14
            Open fileName For Binary Access Write As #handle
        Case 15
            Open fileName For Binary Access Read Write As #handle
        Case 16
            Open fileName For Binary Shared As #handle
        Case 17
            Open fileName For Binary Lock Read As #handle
        Case 18
            Open fileName For Binary Lock Write As #handle
        Case 19
            Open fileName For Binary Lock Read Write As #handle
        Case 20
            Open fileName For Binary As #handle
        Case Else
            TryOpenVariant = 5
            Exit Function
    End Select

    Close #handle
    TryOpenVariant = 0
    Exit Function

OpenFailed:
    TryOpenVariant = Err
    On Error Resume Next
    If handle <> 0 Then Close #handle
End Function

Function OpenVariantName (ByVal variantNo As Integer) As String
    Select Case variantNo
        Case 1
            OpenVariantName = "Access Read / Shared"
        Case 2
            OpenVariantName = "Access Read / Lock Read"
        Case 3
            OpenVariantName = "Access Read / Lock Write"
        Case 4
            OpenVariantName = "Access Read / Lock Read Write"
        Case 5
            OpenVariantName = "Access Write / Shared"
        Case 6
            OpenVariantName = "Access Write / Lock Read"
        Case 7
            OpenVariantName = "Access Write / Lock Write"
        Case 8
            OpenVariantName = "Access Write / Lock Read Write"
        Case 9
            OpenVariantName = "Access Read Write / Shared"
        Case 10
            OpenVariantName = "Access Read Write / Lock Read"
        Case 11
            OpenVariantName = "Access Read Write / Lock Write"
        Case 12
            OpenVariantName = "Access Read Write / Lock Read Write"
        Case 13
            OpenVariantName = "Access Read only"
        Case 14
            OpenVariantName = "Access Write only"
        Case 15
            OpenVariantName = "Access Read Write only"
        Case 16
            OpenVariantName = "Shared only"
        Case 17
            OpenVariantName = "Lock Read only"
        Case 18
            OpenVariantName = "Lock Write only"
        Case 19
            OpenVariantName = "Lock Read Write only"
        Case 20
            OpenVariantName = "No access or lock clause"
        Case Else
            OpenVariantName = "Unknown variant"
    End Select
End Function
