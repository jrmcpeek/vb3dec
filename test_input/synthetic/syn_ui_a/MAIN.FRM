VERSION 2.00
Begin Form frmMain 
   Caption         =   "UI Workbench A"
   ClientHeight    =   4800
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   7200
   Height          =   5490
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   4800
   ScaleWidth      =   7200
   Top             =   1140
   Width           =   7320
   Begin Timer tmrTick 
      Interval        =   1000
      Left            =   6600
      Top             =   120
   End
   Begin Frame fraInput 
      Caption         =   "Profile Inputs"
      Height          =   2175
      Left            =   120
      TabIndex        =   0
      Top             =   120
      Width           =   3495
      Begin Label lblName 
         Caption         =   "Name:"
         Height          =   255
         Left            =   120
         TabIndex        =   1
         Top             =   360
         Width           =   855
      End
      Begin TextBox txtName 
         Height          =   285
         Left            =   1080
         TabIndex        =   2
         Text            =   "Default User"
         Top             =   360
         Width           =   2175
      End
      Begin Label lblRole 
         Caption         =   "Role:"
         Height          =   255
         Left            =   120
         TabIndex        =   3
         Top             =   840
         Width           =   855
      End
      Begin ComboBox cboRole 
         Height          =   300
         Left            =   1080
         Style           =   2  'Dropdown List
         TabIndex        =   4
         Top             =   840
         Width           =   2175
      End
      Begin CheckBox chkActive 
         Caption         =   "Account Active"
         Height          =   255
         Left            =   120
         TabIndex        =   5
         Top             =   1320
         Value           =   1  'Checked
         Width           =   1815
      End
      Begin CheckBox chkAudit 
         Caption         =   "Enable Audit Log"
         Height          =   255
         Left            =   120
         TabIndex        =   6
         Top             =   1680
         Width           =   1815
      End
   End
   Begin Frame fraModes 
      Caption         =   "Operating Mode"
      Height          =   2175
      Left            =   3720
      TabIndex        =   7
      Top             =   120
      Width           =   3375
      Begin OptionButton optModeA 
         Caption         =   "Standard Mode"
         Height          =   255
         Left            =   180
         TabIndex        =   8
         Top             =   360
         Value           =   -1  'True
         Width           =   2175
      End
      Begin OptionButton optModeB 
         Caption         =   "Verbose Mode"
         Height          =   255
         Left            =   180
         TabIndex        =   9
         Top             =   720
         Width           =   2175
      End
      Begin OptionButton optModeC 
         Caption         =   "Batch Mode"
         Height          =   255
         Left            =   180
         TabIndex        =   10
         Top             =   1080
         Width           =   2175
      End
      Begin HScrollBar hsbLevel 
         Height          =   255
         Left            =   180
         Max             =   100
         TabIndex        =   11
         Top             =   1560
         Width           =   2535
      End
      Begin VScrollBar vsbGain 
         Height          =   1455
         Left            =   2880
         Max             =   50
         TabIndex        =   12
         Top             =   360
         Width           =   255
      End
   End
   Begin ListBox lstQueue 
      Height          =   1785
      Left            =   120
      TabIndex        =   13
      Top             =   2400
      Width           =   3495
   End
   Begin DriveListBox drvPick 
      Height          =   315
      Left            =   3720
      TabIndex        =   14
      Top             =   2400
      Width           =   1695
   End
   Begin DirListBox dirPick 
      Height          =   1380
      Left            =   3720
      TabIndex        =   15
      Top             =   2760
      Width           =   1695
   End
   Begin FileListBox filPick 
      Height          =   1785
      Left            =   5520
      TabIndex        =   16
      Top             =   2400
      Width           =   1575
   End
   Begin CommandButton cmdSettings 
      Caption         =   "Settings..."
      Height          =   375
      Left            =   120
      TabIndex        =   17
      Top             =   4320
      Width           =   1455
   End
   Begin CommandButton cmdReport 
      Caption         =   "Report..."
      Height          =   375
      Left            =   1680
      TabIndex        =   18
      Top             =   4320
      Width           =   1455
   End
   Begin CommandButton cmdApply 
      Caption         =   "Apply"
      Height          =   375
      Left            =   4440
      TabIndex        =   19
      Top             =   4320
      Width           =   1215
   End
   Begin CommandButton cmdClose 
      Caption         =   "Close"
      Height          =   375
      Left            =   5880
      TabIndex        =   20
      Top             =   4320
      Width           =   1215
   End
   Begin Label lblSummary 
      Caption         =   "Status: Ready"
      Height          =   255
      Left            =   3240
      TabIndex        =   21
      Top             =   4380
      Width           =   1095
   End
   Begin Shape shpLed 
      FillStyle       =   0  'Solid
      Height          =   255
      Left            =   6600
      Shape           =   3  'Circle
      Top             =   480
      Width           =   255
   End
   Begin Menu mnuFile 
      Caption         =   "&File"
      Begin Menu mnuFileNew 
         Caption         =   "&New"
      End
      Begin Menu mnuFileExit 
         Caption         =   "E&xit"
      End
   End
   Begin Menu mnuView 
      Caption         =   "&View"
      Begin Menu mnuViewSettings 
         Caption         =   "&Settings"
      End
      Begin Menu mnuViewReport 
         Caption         =   "&Report"
      End
   End
End
Option Explicit

Sub cmdApply_Click ()
    lstQueue.AddItem FormatSummary(txtName.Text, hsbLevel.Value)
End Sub

Sub cmdClose_Click ()
    Unload Me
End Sub

Sub cmdReport_Click ()
    frmReport.Show
End Sub

Sub cmdSettings_Click ()
    frmSettings.Show
End Sub

Sub Form_Load ()
    cboRole.AddItem "Analyst"
    cboRole.AddItem "Operator"
    cboRole.AddItem "Admin"
    cboRole.ListIndex = 0
End Sub

Sub mnuFileExit_Click ()
    Unload Me
End Sub

Sub mnuViewReport_Click ()
    frmReport.Show
End Sub

Sub mnuViewSettings_Click ()
    frmSettings.Show
End Sub
