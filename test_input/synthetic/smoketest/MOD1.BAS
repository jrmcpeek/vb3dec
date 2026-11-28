Option Explicit

Function ComputeSum (ByVal a As Integer, ByVal b As Integer) As Integer
    Dim i As Integer
    Dim total As Integer
    total = a + b
    For i = 1 To 5
        total = total + i
    Next i
    ComputeSum = total
End Function
