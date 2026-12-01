Option Explicit

Function CalcDamage (ByVal baseAtk As Integer, ByVal defense As Integer, ByVal seed As Integer) As Integer
    Dim raw As Integer
    raw = baseAtk + (seed Mod 7) - (defense \ 2)
    If raw < 1 Then raw = 1
    CalcDamage = raw
End Function

Function ResolveTurn (ByVal action As Integer) As String
    Dim dmg As Integer
    gTurnCount = gTurnCount + 1
    If action = 1 Then
        dmg = CalcDamage(14, 6, gTurnCount * 13)
        gFoeHp = gFoeHp - dmg
        If gFoeHp < 0 Then gFoeHp = 0
        ResolveTurn = "Turn " & Str$(gTurnCount) & ": Strike for " & Str$(dmg) & " dmg!"
    Else
        gHeroHp = gHeroHp + 20
        If gHeroHp > 100 Then gHeroHp = 100
        ResolveTurn = "Turn " & Str$(gTurnCount) & ": Restored 20 HP."
    End If
End Function
