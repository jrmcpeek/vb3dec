VERSION 2.00
Begin Form frmMath 
   Caption         =   "Synthetic Math"
   ClientHeight    =   2205
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   4200
   Height          =   2610
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   2205
   ScaleWidth      =   4200
   Top             =   1140
   Width           =   4320
   Begin CommandButton cmdRun 
      Caption         =   "Run Math Suite"
      Height          =   375
      Left            =   1200
      TabIndex        =   1
      Top             =   1440
      Width           =   1815
   End
   Begin Label lblOut 
      Caption         =   "Ready"
      Height          =   735
      Left            =   240
      TabIndex        =   0
      Top             =   360
      Width           =   3735
   End
End
Option Explicit

Sub cmdRun_Click ()
    Dim s1 As Double
    Dim s2 As Long
    Dim s3 As Double
    s1 = IntegrateSimpson(0#, 3.14159265, 100)
    s2 = CountPrimes(200) + FibonacciIter(20) + GcdEuclid(1071, 462)
    s3 = MatrixTraceTest(4)
    lblOut.Caption = "I=" & Str$(s1) & " P=" & Str$(s2) & " M=" & Str$(s3)
End Sub
