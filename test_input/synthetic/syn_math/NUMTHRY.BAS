Option Explicit

Function GcdEuclid (ByVal a As Long, ByVal b As Long) As Long
    Dim t As Long
    a = Abs(a)
    b = Abs(b)
    Do While b <> 0
        t = a Mod b
        a = b
        b = t
    Loop
    GcdEuclid = a
End Function

Function FibonacciRec (ByVal n As Integer) As Long
    If n <= 1 Then
        FibonacciRec = n
    Else
        FibonacciRec = FibonacciRec(n - 1) + FibonacciRec(n - 2)
    End If
End Function

Function FibonacciIter (ByVal n As Integer) As Long
    Dim a As Long, b As Long, c As Long
    Dim i As Integer
    If n <= 1 Then
        FibonacciIter = n
        Exit Function
    End If
    a = 0
    b = 1
    For i = 2 To n
        c = a + b
        a = b
        b = c
    Next i
    FibonacciIter = b
End Function

Function IsPrime (ByVal n As Long) As Integer
    Dim d As Long
    If n < 2 Then
        IsPrime = 0
        Exit Function
    End If
    If n = 2 Then
        IsPrime = -1
        Exit Function
    End If
    If (n Mod 2) = 0 Then
        IsPrime = 0
        Exit Function
    End If
    d = 3
    Do While d * d <= n
        If (n Mod d) = 0 Then
            IsPrime = 0
            Exit Function
        End If
        d = d + 2
    Loop
    IsPrime = -1
End Function

Function CountPrimes (ByVal limitN As Long) As Long
    Dim k As Long
    Dim cnt As Long
    cnt = 0
    For k = 2 To limitN
        If IsPrime(k) <> 0 Then cnt = cnt + 1
    Next k
    CountPrimes = cnt
End Function

Function ModPow (ByVal baseVal As Long, ByVal expVal As Long, ByVal modVal As Long) As Long
    Dim res As Long
    res = 1
    baseVal = baseVal Mod modVal
    Do While expVal > 0
        If (expVal Mod 2) = 1 Then
            res = (res * baseVal) Mod modVal
        End If
        expVal = expVal \ 2
        baseVal = (baseVal * baseVal) Mod modVal
    Loop
    ModPow = res
End Function
