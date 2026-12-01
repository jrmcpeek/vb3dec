Option Explicit

Function KnapsackSolve (ByVal nItems As Integer, ByVal cap As Integer) As Long
    ReDim wt(1 To 16) As Integer
    ReDim valArr(1 To 16) As Integer
    ReDim dp(0 To 64) As Long
    Dim i As Integer, w As Integer
    If nItems > 16 Then nItems = 16
    If cap > 64 Then cap = 64
    For i = 1 To nItems
        wt(i) = (i Mod 7) + 2
        valArr(i) = i * 5 + 3
    Next i
    For w = 0 To cap
        dp(w) = 0
    Next w
    For i = 1 To nItems
        For w = cap To wt(i) Step -1
            If dp(w - wt(i)) + CLng(valArr(i)) > dp(w) Then
                dp(w) = dp(w - wt(i)) + CLng(valArr(i))
            End If
        Next w
    Next i
    KnapsackSolve = dp(cap)
End Function

Function EditDistanceGrid (ByVal n As Integer, ByVal m As Integer) As Integer
    ReDim d(0 To 16, 0 To 16) As Integer
    Dim i As Integer, j As Integer, cost As Integer, mVal As Integer
    If n > 16 Then n = 16
    If m > 16 Then m = 16
    For i = 0 To n
        d(i, 0) = i
    Next i
    For j = 0 To m
        d(0, j) = j
    Next j
    For i = 1 To n
        For j = 1 To m
            If ((i + j) Mod 3) = 0 Then cost = 0 Else cost = 1
            mVal = d(i - 1, j) + 1
            If d(i, j - 1) + 1 < mVal Then mVal = d(i, j - 1) + 1
            If d(i - 1, j - 1) + cost < mVal Then mVal = d(i - 1, j - 1) + cost
            d(i, j) = mVal
        Next j
    Next i
    EditDistanceGrid = d(n, m)
End Function
