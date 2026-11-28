VERSION 2.00
Begin Form frmDialog 
   BorderStyle     =   3  'Fixed Double
   Caption         =   "About Dashboard"
   ClientHeight    =   1680
   ClientLeft      =   1920
   ClientTop       =   2040
   ClientWidth     =   3600
   Height          =   2085
   Left            =   1860
   LinkTopic       =   "Form3"
   MaxButton       =   0   'False
   MinButton       =   0   'False
   ScaleHeight     =   1680
   ScaleWidth      =   3600
   Top             =   1695
   Width           =   3720
   Begin Label lblInfo 
      Caption         =   "Synthetic UI Benchmark B v1.0"
      Height          =   495
      Left            =   240
      TabIndex        =   0
      Top             =   240
      Width           =   3135
   End
   Begin CommandButton cmdCloseDlg 
      Caption         =   "OK"
      Height          =   375
      Left            =   1200
      TabIndex        =   1
      Top             =   1080
      Width           =   1215
   End
End
Option Explicit

Sub cmdCloseDlg_Click ()
    Unload Me
End Sub
