VERSION 2.00
Begin Form frmAsst 
   Caption         =   "Embedded Assets"
   ClientHeight    =   3240
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   5400
   Height          =   3645
   Icon            =   MAIN.FRX:0000
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   3240
   ScaleWidth      =   5400
   Top             =   1140
   Width           =   5520
   Begin PictureBox picA 
      Height          =   975
      Left            =   240
      Picture         =   MAIN.FRX:0142
      ScaleHeight     =   945
      ScaleWidth      =   1245
      TabIndex        =   0
      Top             =   240
      Width           =   1275
   End
   Begin PictureBox picB 
      Height          =   975
      Left            =   1800
      Picture         =   MAIN.FRX:0D7C
      ScaleHeight     =   945
      ScaleWidth      =   1245
      TabIndex        =   1
      Top             =   240
      Width           =   1275
   End
   Begin Image imgBanner 
      Height          =   975
      Left            =   3360
      Picture         =   MAIN.FRX:28B6
      Top             =   240
      Width           =   1695
   End
   Begin CommandButton cmdGallery 
      Caption         =   "Open Gallery"
      Height          =   375
      Left            =   1800
      TabIndex        =   2
      Top             =   2520
      Width           =   1695
   End
End
Option Explicit

Sub cmdGallery_Click ()
    frmGallery.Show
End Sub
