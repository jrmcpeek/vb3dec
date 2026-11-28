Option Explicit

Function CountCsvFields (ByVal s As String) As Integer
    Dim i As Integer
    Dim cnt As Integer
    If Len(Trim$(s)) = 0 Then
        CountCsvFields = 0
        Exit Function
    End If
    cnt = 1
    For i = 1 To Len(s)
        If Mid$(s, i, 1) = "," Then cnt = cnt + 1
    Next i
    CountCsvFields = cnt
End Function

Function ChecksumText (ByVal s As String) As Long
    Dim i As Integer
    Dim acc As Long
    acc = 0
    For i = 1 To Len(s)
        acc = (acc * 31 + Asc(Mid$(s, i, 1))) Mod 65536
    Next i
    ChecksumText = acc
End Function
