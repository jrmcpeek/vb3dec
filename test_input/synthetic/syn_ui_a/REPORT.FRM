VERSION 2.00
Begin Form frmReport 
   Caption         =   "Report Preview"
   ClientHeight    =   3120
   ClientLeft      =   1680
   ClientTop       =   1920
   ClientWidth     =   5160
   Height          =   3525
   Left            =   1620
   LinkTopic       =   "Form3"
   ScaleHeight     =   3120
   ScaleWidth      =   5160
   Top             =   1575
   Width           =   5280
   Begin TextBox txtBody 
      Height          =   2175
      Left            =   120
      MultiLine       =   -1  'True
      ScrollBars      =   3  'Both
      TabIndex        =   0
      Text            =   "Report ready."
      Top             =   120
      Width           =   4935
   End
   Begin CommandButton cmdDone 
      Caption         =   "Done"
      Height          =   375
      Left            =   3840
      TabIndex        =   1
      Top             =   2520
      Width           =   1215
   End
End
Option Explicit

Sub cmdDone_Click ()
    Unload Me
End Sub
