Option Explicit

Function MatrixTraceTest (ByVal n As Integer) As Double
    ReDim a(1 To 8, 1 To 8) As Double
    ReDim b(1 To 8, 1 To 8) As Double
    ReDim c(1 To 8, 1 To 8) As Double
    Dim i As Integer, j As Integer, k As Integer
    Dim acc As Double
    If n > 8 Then n = 8
    For i = 1 To n
        For j = 1 To n
            a(i, j) = CDbl(i * 3 + j) * 0.5
            b(i, j) = CDbl(i - j * 2) * 0.25
        Next j
    Next i
    For i = 1 To n
        For j = 1 To n
            acc = 0#
            For k = 1 To n
                acc = acc + a(i, k) * b(k, j)
            Next k
            c(i, j) = acc
        Next j
    Next i
    acc = 0#
    For i = 1 To n
        acc = acc + c(i, i)
    Next i
    MatrixTraceTest = acc
End Function

Function DotNorm (ByVal n As Integer) As Double
    ReDim v(1 To 32) As Double
    Dim i As Integer
    Dim s As Double
    If n > 32 Then n = 32
    For i = 1 To n
        v(i) = Sin(CDbl(i) * 0.3) + Cos(CDbl(i) * 0.7)
    Next i
    s = 0#
    For i = 1 To n
        s = s + v(i) * v(i)
    Next i
    DotNorm = Sqr(s)
End Function
