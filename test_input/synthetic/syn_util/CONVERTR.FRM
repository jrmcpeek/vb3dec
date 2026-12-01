VERSION 2.00
Begin Form frmConvert 
   Caption         =   "Base Converter"
   ClientHeight    =   2160
   ClientLeft      =   1440
   ClientTop       =   1680
   ClientWidth     =   4200
   Height          =   2565
   Left            =   1380
   LinkTopic       =   "Form2"
   ScaleHeight     =   2160
   ScaleWidth      =   4200
   Top             =   1335
   Width           =   4320
   Begin TextBox txtDec 
      Height          =   285
      Left            =   240
      TabIndex        =   0
      Text            =   "255"
      Top             =   360
      Width           =   1695
   End
   Begin Label lblHex 
      Caption         =   "000000FF"
      Height          =   285
      Left            =   2160
      TabIndex        =   1
      Top             =   360
      Width           =   1815
   End
   Begin CommandButton cmdToHex 
      Caption         =   "To Hex"
      Height          =   375
      Left            =   240
      TabIndex        =   2
      Top             =   1320
      Width           =   1455
   End
   Begin CommandButton cmdCloseConv 
      Caption         =   "Close"
      Height          =   375
      Left            =   2520
      TabIndex        =   3
      Top             =   1320
      Width           =   1455
   End
End
Option Explicit

Sub cmdCloseConv_Click ()
    Unload Me
End Sub

Sub cmdToHex_Click ()
    lblHex.Caption = PadHex8(CLng(Val(txtDec.Text)))
End Sub
