VERSION 2.00
Begin Form frmMain 
   Caption         =   "VB3 Open Access/Lock Test"
   ClientHeight    =   4740
   ClientLeft      =   1095
   ClientTop       =   1485
   ClientWidth     =   7320
   Height          =   5145
   Left            =   1035
   LinkTopic       =   "Form1"
   ScaleHeight     =   4740
   ScaleWidth      =   7320
   Top             =   1140
   Width           =   7440
   Begin CommandButton cmdRun 
      Caption         =   "Run Open variants"
      Height          =   375
      Left            =   240
      TabIndex        =   0
      Top             =   240
      Width           =   2055
   End
   Begin ListBox lstResults 
      Height          =   3765
      Left            =   240
      TabIndex        =   1
      Top             =   780
      Width           =   6855
   End
End
Option Explicit

Sub cmdRun_Click ()
    Dim testFile As String
    Dim fileNo As Integer
    Dim variantNo As Integer
    Dim errorCode As Integer
    Dim setupError As Integer
    Dim createdFile As Integer
    Dim outputText As String

    On Error GoTo SetupFailed
    lstResults.Clear
    testFile = CurDir$ & "\VB3OPEN.TMP"

    ' Never overwrite a file that already exists.
    If Dir$(testFile) <> "" Then
        lstResults.AddItem "VB3OPEN.TMP already exists. Nothing changed."
        Exit Sub
    End If

    fileNo = FreeFile
    Open testFile For Binary Access Read Write Shared As #fileNo
    createdFile = -1
    Close #fileNo

    For variantNo = 1 To 20
        errorCode = TryOpenVariant(testFile, variantNo)
        outputText = CStr(variantNo) & ": " & OpenVariantName(variantNo)
        If errorCode = 0 Then
            outputText = outputText & " -> OK"
        Else
            outputText = outputText & " -> runtime error " & CStr(errorCode)
        End If
        lstResults.AddItem outputText
    Next variantNo

    Kill testFile
    lstResults.AddItem "Completed. Temporary file removed."
    Exit Sub

SetupFailed:
    setupError = Err
    On Error Resume Next
    If fileNo <> 0 Then Close #fileNo
    If createdFile <> 0 Then Kill testFile
    lstResults.AddItem "Setup/cleanup error: " & CStr(setupError)
End Sub
