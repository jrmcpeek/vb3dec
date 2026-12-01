VERSION 2.00
Begin Form frmEditor 
   Caption         =   "Record Editor"
   ClientHeight    =   3240
   ClientLeft      =   1440
   ClientTop       =   1680
   ClientWidth     =   5040
   Height          =   3645
   Left            =   1380
   LinkTopic       =   "Form2"
   ScaleHeight     =   3240
   ScaleWidth      =   5040
   Top             =   1335
   Width           =   5160
   Begin ListBox lstItems 
      Height          =   2010
      Left            =   120
      TabIndex        =   0
      Top             =   120
      Width           =   2295
   End
   Begin TextBox txtNotes 
      Height          =   2055
      Left            =   2520
      MultiLine       =   -1  'True
      TabIndex        =   1
      Top             =   120
      Width           =   2415
   End
   Begin CommandButton cmdSave 
      Caption         =   "Save"
      Height          =   375
      Left            =   2520
      TabIndex        =   2
      Top             =   2640
      Width           =   1095
   End
   Begin CommandButton cmdBack 
      Caption         =   "Back"
      Height          =   375
      Left            =   3840
      TabIndex        =   3
      Top             =   2640
      Width           =   1095
   End
End
Option Explicit

Sub cmdBack_Click ()
    Unload Me
End Sub

Sub cmdSave_Click ()
    lstItems.AddItem Left$(txtNotes.Text, 24)
End Sub
