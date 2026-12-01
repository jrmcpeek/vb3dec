VERSION 2.00
Begin Form frmAlgo 
   Caption         =   "Synthetic Algorithms"
   ClientHeight    =   2040
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   4080
   Height          =   2445
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   2040
   ScaleWidth      =   4080
   Top             =   1140
   Width           =   4200
   Begin CommandButton cmdBench 
      Caption         =   "Run Algorithms"
      Height          =   375
      Left            =   1080
      TabIndex        =   1
      Top             =   1320
      Width           =   1935
   End
   Begin Label lblStatus 
      Caption         =   "Idle"
      Height          =   615
      Left            =   240
      TabIndex        =   0
      Top             =   360
      Width           =   3615
   End
End
Option Explicit

Sub cmdBench_Click ()
    Dim r1 As Long, r2 As Long, r3 As Long
    r1 = RunSortSuite(40)
    r2 = ShortestPathDemo(6)
    r3 = KnapsackSolve(10, 25)
    lblStatus.Caption = "S=" & Str$(r1) & " G=" & Str$(r2) & " DP=" & Str$(r3)
End Sub
