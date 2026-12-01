VERSION 2.00
Begin Form frmStrs 
   Caption         =   "String & Constant Pool"
   ClientHeight    =   2520
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   4800
   Height          =   2925
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   2520
   ScaleWidth      =   4800
   Top             =   1140
   Width           =   4920
   Begin TextBox txtOut 
      Height          =   1575
      Left            =   120
      MultiLine       =   -1  'True
      ScrollBars      =   2  'Vertical
      TabIndex        =   0
      Top             =   120
      Width           =   4575
   End
   Begin CommandButton cmdLoad 
      Caption         =   "Load Messages"
      Height          =   375
      Left            =   1560
      TabIndex        =   1
      Top             =   1920
      Width           =   1695
   End
End
Option Explicit

Sub cmdLoad_Click ()
    txtOut.Text = LookupErrorMsg(3) & Chr$(13) & Chr$(10) & GetHelpParagraph(2)
End Sub
