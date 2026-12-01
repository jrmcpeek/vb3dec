VERSION 2.00
Begin Form frmSettings 
   Caption         =   "Settings"
   ClientHeight    =   3000
   ClientLeft      =   1440
   ClientTop       =   1680
   ClientWidth     =   4560
   Height          =   3405
   Left            =   1380
   LinkTopic       =   "Form2"
   ScaleHeight     =   3000
   ScaleWidth      =   4560
   Top             =   1335
   Width           =   4680
   Begin CheckBox chkOpt1 
      Caption         =   "Auto-refresh"
      Height          =   255
      Left            =   240
      TabIndex        =   0
      Top             =   240
      Width           =   1935
   End
   Begin CheckBox chkOpt2 
      Caption         =   "Compact view"
      Height          =   255
      Left            =   240
      TabIndex        =   1
      Top             =   600
      Width           =   1935
   End
   Begin CheckBox chkOpt3 
      Caption         =   "Show tooltips"
      Height          =   255
      Left            =   240
      TabIndex        =   2
      Top             =   960
      Width           =   1935
   End
   Begin TextBox txtPath 
      Height          =   285
      Left            =   240
      TabIndex        =   3
      Text            =   "C:\TEMP"
      Top             =   1440
      Width           =   3975
   End
   Begin CommandButton cmdOk 
      Caption         =   "OK"
      Height          =   375
      Left            =   1920
      TabIndex        =   4
      Top             =   2280
      Width           =   1095
   End
   Begin CommandButton cmdCancel 
      Caption         =   "Cancel"
      Height          =   375
      Left            =   3240
      TabIndex        =   5
      Top             =   2280
      Width           =   1095
   End
End
Option Explicit

Sub cmdCancel_Click ()
    Unload Me
End Sub

Sub cmdOk_Click ()
    Unload Me
End Sub
