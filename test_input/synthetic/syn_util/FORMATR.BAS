Option Explicit

Function PadHex8 (ByVal v As Long) As String
    Dim h As String
    h = Hex$(v)
    Do While Len(h) < 8
        h = "0" & h
    Loop
    PadHex8 = h
End Function
