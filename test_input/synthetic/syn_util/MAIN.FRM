VERSION 2.00
Begin Form frmUtil 
   Caption         =   "Text & Hex Utility"
   ClientHeight    =   3000
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   5160
   Height          =   3405
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   3000
   ScaleWidth      =   5160
   Top             =   1140
   Width           =   5280
   Begin TextBox txtInput 
      Height          =   1455
      Left            =   120
      MultiLine       =   -1  'True
      TabIndex        =   0
      Text            =   "Sample,42,7F,Alpha"
      Top             =   120
      Width           =   4935
   End
   Begin Label lblStats 
      Caption         =   "Ready"
      Height          =   375
      Left            =   120
      TabIndex        =   1
      Top             =   1680
      Width           =   4935
   End
   Begin CommandButton cmdAnalyze 
      Caption         =   "Analyze"
      Height          =   375
      Left            =   120
      TabIndex        =   2
      Top             =   2280
      Width           =   1455
   End
   Begin CommandButton cmdConv 
      Caption         =   "Converter..."
      Height          =   375
      Left            =   1800
      TabIndex        =   3
      Top             =   2280
      Width           =   1455
   End
   Begin CommandButton cmdLogs 
      Caption         =   "Log Viewer..."
      Height          =   375
      Left            =   3480
      TabIndex        =   4
      Top             =   2280
      Width           =   1575
   End
End
Option Explicit

Sub cmdAnalyze_Click ()
    Dim wCount As Integer
    Dim hSum As Long
    wCount = CountCsvFields(txtInput.Text)
    hSum = ChecksumText(txtInput.Text)
    lblStats.Caption = "Fields=" & Str$(wCount) & " Checksum=" & PadHex8(hSum)
End Sub

Sub cmdConv_Click ()
    frmConvert.Show
End Sub

Sub cmdLogs_Click ()
    frmLogView.Show
End Sub
