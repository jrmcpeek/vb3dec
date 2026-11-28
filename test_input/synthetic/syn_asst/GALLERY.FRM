VERSION 2.00
Begin Form frmGallery 
   Caption         =   "Asset Gallery"
   ClientHeight    =   3000
   ClientLeft      =   1440
   ClientTop       =   1680
   ClientWidth     =   4800
   Height          =   3405
   Left            =   1380
   LinkTopic       =   "Form2"
   ScaleHeight     =   3000
   ScaleWidth      =   4800
   Top             =   1335
   Width           =   4920
   Begin Image imgTile1 
      Height          =   855
      Left            =   240
      Picture         =   GALLERY.FRX:0000
      Top             =   240
      Width           =   855
   End
   Begin Image imgTile2 
      Height          =   855
      Left            =   1320
      Picture         =   GALLERY.FRX:12FA
      Top             =   240
      Width           =   855
   End
   Begin PictureBox picLarge 
      Height          =   1215
      Left            =   2400
      Picture         =   GALLERY.FRX:25F4
      ScaleHeight     =   1185
      ScaleWidth      =   1905
      TabIndex        =   0
      Top             =   240
      Width           =   1935
   End
   Begin PictureBox picTall 
      Height          =   1215
      Left            =   240
      Picture         =   GALLERY.FRX:562E
      ScaleHeight     =   1185
      ScaleWidth      =   945
      TabIndex        =   1
      Top             =   1440
      Width           =   975
   End
   Begin CommandButton cmdBack 
      Caption         =   "Close"
      Height          =   375
      Left            =   3360
      TabIndex        =   2
      Top             =   2400
      Width           =   1215
   End
End
Option Explicit

Sub cmdBack_Click ()
    Unload Me
End Sub
