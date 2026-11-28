Option Explicit

Function ShortestPathDemo (ByVal n As Integer) As Long
    ReDim w(1 To 8, 1 To 8) As Long
    ReDim dist(1 To 8) As Long
    ReDim vis(1 To 8) As Integer
    Dim i As Integer, j As Integer, u As Integer
    Dim best As Long
    If n > 8 Then n = 8
    For i = 1 To n
        dist(i) = 999999
        vis(i) = 0
        For j = 1 To n
            If i = j Then
                w(i, j) = 0
            Else
                w(i, j) = ((i * 7 + j * 11) Mod 19) + 1
            End If
        Next j
    Next i
    dist(1) = 0
    For i = 1 To n
        u = -1
        best = 999999
        For j = 1 To n
            If vis(j) = 0 And dist(j) < best Then
                best = dist(j)
                u = j
            End If
        Next j
        If u = -1 Then Exit For
        vis(u) = 1
        For j = 1 To n
            If vis(j) = 0 And dist(u) + w(u, j) < dist(j) Then
                dist(j) = dist(u) + w(u, j)
            End If
        Next j
    Next i
    ShortestPathDemo = dist(n)
End Function
