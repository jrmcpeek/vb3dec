VERSION 2.00
Begin Form frmTitle 
   Caption         =   "Dungeon Arena"
   ClientHeight    =   2760
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   4440
   Height          =   3165
   Icon            =   TITLE.FRX:0000
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   2760
   ScaleWidth      =   4440
   Top             =   1140
   Width           =   4560
   Begin PictureBox picCrest 
      Height          =   855
      Left            =   240
      Picture         =   TITLE.FRX:0142
      ScaleHeight     =   825
      ScaleWidth      =   1185
      TabIndex        =   0
      Top             =   240
      Width           =   1215
   End
   Begin Label lblTitle 
      Caption         =   "DUNGEON ARENA 1994"
      Height          =   375
      Left            =   1680
      TabIndex        =   1
      Top             =   480
      Width           =   2535
   End
   Begin CommandButton cmdStart 
      Caption         =   "Enter Arena"
      Height          =   375
      Left            =   1440
      TabIndex        =   2
      Top             =   1560
      Width           =   1575
   End
   Begin CommandButton cmdQuit 
      Caption         =   "Quit"
      Height          =   375
      Left            =   1440
      TabIndex        =   3
      Top             =   2160
      Width           =   1575
   End
End
Option Explicit

Sub cmdQuit_Click ()
    Unload Me
End Sub

Sub cmdStart_Click ()
    InitPlayer
    frmArena.Show
End Sub
