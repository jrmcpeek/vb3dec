Option Explicit

Sub QuickSortInt (arr() As Integer, ByVal lo As Integer, ByVal hi As Integer)
    Dim i As Integer, j As Integer
    Dim pivot As Integer, tmp As Integer
    i = lo
    j = hi
    pivot = arr((lo + hi) \ 2)
    Do While i <= j
        Do While arr(i) < pivot
            i = i + 1
        Loop
        Do While arr(j) > pivot
            j = j - 1
        Loop
        If i <= j Then
            tmp = arr(i)
            arr(i) = arr(j)
            arr(j) = tmp
            i = i + 1
            j = j - 1
        End If
    Loop
    If lo < j Then QuickSortInt arr(), lo, j
    If i < hi Then QuickSortInt arr(), i, hi
End Sub

Function BinarySearchInt (arr() As Integer, ByVal lo As Integer, ByVal hi As Integer, ByVal target As Integer) As Integer
    Dim midIdx As Integer
    Do While lo <= hi
        midIdx = lo + (hi - lo) \ 2
        If arr(midIdx) = target Then
            BinarySearchInt = midIdx
            Exit Function
        ElseIf arr(midIdx) < target Then
            lo = midIdx + 1
        Else
            hi = midIdx - 1
        End If
    Loop
    BinarySearchInt = -1
End Function

Function RunSortSuite (ByVal n As Integer) As Long
    ReDim a(1 To 64) As Integer
    Dim i As Integer
    Dim acc As Long
    If n > 64 Then n = 64
    For i = 1 To n
        a(i) = ((i * 37 + 13) Mod 97) - 48
    Next i
    QuickSortInt a(), 1, n
    acc = 0
    For i = 1 To n
        acc = acc + CLng(a(i)) * CLng(i)
    Next i
    If BinarySearchInt(a(), 1, n, a(n \ 2)) >= 1 Then
        acc = acc + 100
    End If
    RunSortSuite = acc
End Function
