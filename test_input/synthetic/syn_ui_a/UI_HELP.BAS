Option Explicit

Function FormatSummary (ByVal nameStr As String, ByVal lvl As Integer) As String
    FormatSummary = Trim$(nameStr) & " [L=" & Trim$(Str$(lvl)) & "]"
End Function
