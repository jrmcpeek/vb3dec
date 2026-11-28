VERSION 2.00
Begin Form frmArena 
   Caption         =   "Combat Arena"
   ClientHeight    =   3480
   ClientLeft      =   1320
   ClientTop       =   1560
   ClientWidth     =   5520
   Height          =   3885
   Left            =   1260
   LinkTopic       =   "Form2"
   ScaleHeight     =   3480
   ScaleWidth      =   5520
   Top             =   1215
   Width           =   5640
   Begin Label lblHeroHp 
      Caption         =   "Hero HP: 100"
      Height          =   255
      Left            =   240
      TabIndex        =   0
      Top             =   240
      Width           =   1935
   End
   Begin Label lblFoeHp 
      Caption         =   "Foe HP: 80"
      Height          =   255
      Left            =   3120
      TabIndex        =   1
      Top             =   240
      Width           =   1935
   End
   Begin ListBox lstCombat 
      Height          =   1815
      Left            =   240
      TabIndex        =   2
      Top             =   600
      Width           =   5055
   End
   Begin CommandButton cmdAttack 
      Caption         =   "Attack"
      Height          =   375
      Left            =   240
      TabIndex        =   3
      Top             =   2760
      Width           =   1215
   End
   Begin CommandButton cmdHeal 
      Caption         =   "Heal"
      Height          =   375
      Left            =   1560
      TabIndex        =   4
      Top             =   2760
      Width           =   1215
   End
   Begin CommandButton cmdBag 
      Caption         =   "Inventory"
      Height          =   375
      Left            =   2880
      TabIndex        =   5
      Top             =   2760
      Width           =   1215
   End
   Begin CommandButton cmdFlee 
      Caption         =   "Retreat"
      Height          =   375
      Left            =   4200
      TabIndex        =   6
      Top             =   2760
      Width           =   1095
   End
End
Option Explicit

Sub cmdAttack_Click ()
    Dim msg As String
    msg = ResolveTurn(1)
    lstCombat.AddItem msg
    lblHeroHp.Caption = "Hero HP: " & Str$(gHeroHp)
    lblFoeHp.Caption = "Foe HP: " & Str$(gFoeHp)
End Sub

Sub cmdBag_Click ()
    frmInvent.Show
End Sub

Sub cmdFlee_Click ()
    Unload Me
End Sub

Sub cmdHeal_Click ()
    Dim msg As String
    msg = ResolveTurn(2)
    lstCombat.AddItem msg
    lblHeroHp.Caption = "Hero HP: " & Str$(gHeroHp)
End Sub
