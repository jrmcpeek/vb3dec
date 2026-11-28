Option Explicit

Function GetAssetTag (ByVal idx As Integer) As String
    Select Case idx
        Case 1
            GetAssetTag = "BMP_TILE_ALPHA_32X32"
        Case 2
            GetAssetTag = "BMP_TILE_BETA_48X48"
        Case 3
            GetAssetTag = "BMP_BANNER_GAMMA_64X32"
        Case 4
            GetAssetTag = "BMP_GALLERY_LARGE_64X64"
        Case Else
            GetAssetTag = "ASSET_UNKNOWN"
    End Select
End Function
