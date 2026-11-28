VERSION 2.00
Begin Form frmDash 
   Caption         =   "Dashboard B"
   ClientHeight    =   3480
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   6600
   Height          =   3885
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   3480
   ScaleWidth      =   6600
   Top             =   1140
   Width           =   6720
   Begin Label lblField 
      Caption         =   "Metric 1:"
      Height          =   255
      Index           =   0
      Left            =   240
      TabIndex        =   0
      Top             =   240
      Width           =   1095
   End
   Begin TextBox txtField 
      Height          =   285
      Index           =   0
      Left            =   1440
      TabIndex        =   1
      Text            =   "10"
      Top             =   240
      Width           =   1455
   End
   Begin Label lblField 
      Caption         =   "Metric 2:"
      Height          =   255
      Index           =   1
      Left            =   240
      TabIndex        =   2
      Top             =   600
      Width           =   1095
   End
   Begin TextBox txtField 
      Height          =   285
      Index           =   1
      Left            =   1440
      TabIndex        =   3
      Text            =   "20"
      Top             =   600
      Width           =   1455
   End
   Begin Label lblField 
      Caption         =   "Metric 3:"
      Height          =   255
      Index           =   2
      Left            =   240
      TabIndex        =   4
      Top             =   960
      Width           =   1095
   End
   Begin TextBox txtField 
      Height          =   285
      Index           =   2
      Left            =   1440
      TabIndex        =   5
      Text            =   "30"
      Top             =   960
      Width           =   1455
   End
   Begin Label lblField 
      Caption         =   "Metric 4:"
      Height          =   255
      Index           =   3
      Left            =   240
      TabIndex        =   6
      Top             =   1320
      Width           =   1095
   End
   Begin TextBox txtField 
      Height          =   285
      Index           =   3
      Left            =   1440
      TabIndex        =   7
      Text            =   "40"
      Top             =   1320
      Width           =   1455
   End
   Begin Label lblField 
      Caption         =   "Metric 5:"
      Height          =   255
      Index           =   4
      Left            =   240
      TabIndex        =   8
      Top             =   1680
      Width           =   1095
   End
   Begin TextBox txtField 
      Height          =   285
      Index           =   4
      Left            =   1440
      TabIndex        =   9
      Text            =   "50"
      Top             =   1680
      Width           =   1455
   End
   Begin Label lblField 
      Caption         =   "Metric 6:"
      Height          =   255
      Index           =   5
      Left            =   240
      TabIndex        =   10
      Top             =   2040
      Width           =   1095
   End
   Begin TextBox txtField 
      Height          =   285
      Index           =   5
      Left            =   1440
      TabIndex        =   11
      Text            =   "60"
      Top             =   2040
      Width           =   1455
   End
   Begin CheckBox chkFlag 
      Caption         =   "Flag 1"
      Height          =   255
      Index           =   0
      Left            =   3240
      TabIndex        =   12
      Top             =   240
      Width           =   1455
   End
   Begin OptionButton optTier 
      Caption         =   "Tier 1"
      Height          =   255
      Index           =   0
      Left            =   4920
      TabIndex        =   13
      Top             =   240
      Width           =   1455
   End
   Begin CheckBox chkFlag 
      Caption         =   "Flag 2"
      Height          =   255
      Index           =   1
      Left            =   3240
      TabIndex        =   14
      Top             =   660
      Width           =   1455
   End
   Begin OptionButton optTier 
      Caption         =   "Tier 2"
      Height          =   255
      Index           =   1
      Left            =   4920
      TabIndex        =   15
      Top             =   660
      Width           =   1455
   End
   Begin CheckBox chkFlag 
      Caption         =   "Flag 3"
      Height          =   255
      Index           =   2
      Left            =   3240
      TabIndex        =   16
      Top             =   1080
      Width           =   1455
   End
   Begin OptionButton optTier 
      Caption         =   "Tier 3"
      Height          =   255
      Index           =   2
      Left            =   4920
      TabIndex        =   17
      Top             =   1080
      Width           =   1455
   End
   Begin CheckBox chkFlag 
      Caption         =   "Flag 4"
      Height          =   255
      Index           =   3
      Left            =   3240
      TabIndex        =   18
      Top             =   1500
      Width           =   1455
   End
   Begin OptionButton optTier 
      Caption         =   "Tier 4"
      Height          =   255
      Index           =   3
      Left            =   4920
      TabIndex        =   19
      Top             =   1500
      Width           =   1455
   End
   Begin CommandButton cmdEdit 
      Caption         =   "Open Editor"
      Height          =   375
      Left            =   240
      TabIndex        =   20
      Top             =   2760
      Width           =   1575
   End
   Begin CommandButton cmdDlg 
      Caption         =   "About..."
      Height          =   375
      Left            =   1920
      TabIndex        =   21
      Top             =   2760
      Width           =   1335
   End
   Begin CommandButton cmdExit 
      Caption         =   "Exit"
      Height          =   375
      Left            =   5040
      TabIndex        =   22
      Top             =   2760
      Width           =   1335
   End
End
Option Explicit

Sub cmdDlg_Click ()
    frmDialog.Show
End Sub

Sub cmdEdit_Click ()
    frmEditor.Show
End Sub

Sub cmdExit_Click ()
    Unload Me
End Sub

Sub optTier_Click (Index As Integer)
    gSelectedTier = Index
End Sub
