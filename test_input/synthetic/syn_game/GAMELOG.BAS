Option Explicit
Global gHeroHp As Integer
Global gFoeHp As Integer
Global gTurnCount As Integer

Sub InitPlayer ()
    gHeroHp = 100
    gFoeHp = 80
    gTurnCount = 0
End Sub

Function GetItemDesc (ByVal itemId As Integer) As String
    Select Case itemId
        Case 1
            GetItemDesc = "Iron Broadsword (+8 ATK)"
        Case 2
            GetItemDesc = "Healing Potion (+25 HP)"
        Case 3
            GetItemDesc = "Oak Buckler (+4 DEF)"
        Case Else
            GetItemDesc = "Empty Slot"
    End Select
End Function
