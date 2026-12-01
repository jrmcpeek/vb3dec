VERSION 2.00
Begin Form frmLogView 
   Caption         =   "Log Viewer"
   ClientHeight    =   2400
   ClientLeft      =   1680
   ClientTop       =   1920
   ClientWidth     =   4560
   Height          =   2805
   Left            =   1620
   LinkTopic       =   "Form3"
   ScaleHeight     =   2400
   ScaleWidth      =   4560
   Top             =   1575
   Width           =   4680
   Begin ListBox lstLog 
      Height          =   1425
      Left            =   120
      TabIndex        =   0
      Top             =   120
      Width           =   4335
   End
   Begin CommandButton cmdCloseLog 
      Caption         =   "Close"
      Height          =   375
      Left            =   3240
      TabIndex        =   1
      Top             =   1800
      Width           =   1215
   End
End
Option Explicit

Sub cmdCloseLog_Click ()
    Unload Me
End Sub
