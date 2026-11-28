VERSION 2.00
Begin Form frmInvent 
   Caption         =   "Inventory"
   ClientHeight    =   2520
   ClientLeft      =   1680
   ClientTop       =   1920
   ClientWidth     =   3840
   Height          =   2925
   Left            =   1620
   LinkTopic       =   "Form3"
   ScaleHeight     =   2520
   ScaleWidth      =   3840
   Top             =   1575
   Width           =   3960
   Begin ListBox lstBag 
      Height          =   1620
      Left            =   120
      TabIndex        =   0
      Top             =   120
      Width           =   3615
   End
   Begin CommandButton cmdCloseBag 
      Caption         =   "Close"
      Height          =   375
      Left            =   2520
      TabIndex        =   1
      Top             =   1920
      Width           =   1215
   End
End
Option Explicit

Sub cmdCloseBag_Click ()
    Unload Me
End Sub

Sub Form_Load ()
    lstBag.AddItem GetItemDesc(1)
    lstBag.AddItem GetItemDesc(2)
    lstBag.AddItem GetItemDesc(3)
End Sub
