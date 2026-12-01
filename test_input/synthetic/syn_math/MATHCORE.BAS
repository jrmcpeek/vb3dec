Option Explicit

Function EvalPoly (ByVal x As Double, ByVal mode As Integer) As Double
    Dim y As Double
    Select Case mode
        Case 0
            y = x * x * x - 2# * x * x + 3# * x - 7#
        Case 1
            y = Sin(x) * Cos(x) + 0.5 * x
        Case 2
            y = Sqr(Abs(x) + 1#) - 1# / (1# + x * x)
        Case 3
            y = Exp(-0.1 * x * x) * Cos(2# * x)
        Case Else
            y = x * 0.25 + 1#
    End Select
    EvalPoly = y
End Function

Function IntegrateSimpson (ByVal a As Double, ByVal b As Double, ByVal n As Integer) As Double
    Dim h As Double
    Dim i As Integer
    Dim x As Double
    Dim sum As Double
    If n < 2 Then n = 2
    If (n Mod 2) <> 0 Then n = n + 1
    h = (b - a) / CDbl(n)
    sum = EvalPoly(a, 1) + EvalPoly(b, 1)
    For i = 1 To n - 1
        x = a + CDbl(i) * h
        If (i Mod 2) = 0 Then
            sum = sum + 2# * EvalPoly(x, 1)
        Else
            sum = sum + 4# * EvalPoly(x, 1)
        End If
    Next i
    IntegrateSimpson = (h / 3#) * sum
End Function

Function SolveBisection (ByVal lo As Double, ByVal hi As Double, ByVal tol As Double) As Double
    Dim midVal As Double
    Dim flo As Double
    Dim fmid As Double
    Dim iter As Integer
    flo = EvalPoly(lo, 0)
    For iter = 1 To 60
        midVal = 0.5 * (lo + hi)
        fmid = EvalPoly(midVal, 0)
        If Abs(fmid) < tol Or (hi - lo) * 0.5 < tol Then
            SolveBisection = midVal
            Exit Function
        End If
        If (flo * fmid) < 0# Then
            hi = midVal
        Else
            lo = midVal
            flo = fmid
        End If
    Next iter
    SolveBisection = 0.5 * (lo + hi)
End Function
