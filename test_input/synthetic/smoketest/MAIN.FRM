VERSION 2.00
Begin Form frmMain 
   Caption         =   "VB3 Smoke Test"
   ClientHeight    =   2100
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   3840
   Height          =   2505
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   2100
   ScaleWidth      =   3840
   Top             =   1140
   Width           =   3960
   Begin CommandButton cmdRun 
      Caption         =   "Run Test"
      Height          =   375
      Left            =   1200
      TabIndex        =   1
      Top             =   1320
      Width           =   1455
   End
   Begin Label lblResult 
      Caption         =   "Ready"
      Height          =   375
      Left            =   360
      TabIndex        =   0
      Top             =   480
      Width           =   3135
   End
End
Option Explicit

Sub cmdRun_Click ()
    Dim result As Integer
    result = ComputeSum(10, 20)
    lblResult.Caption = "Sum = " & CStr(result)
End Sub
