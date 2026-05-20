$ErrorActionPreference = "Stop"

Add-Type -AssemblyName System.Drawing

function New-RoundedRectPath {
    param(
        [float]$X,
        [float]$Y,
        [float]$Width,
        [float]$Height,
        [float]$Radius
    )

    $path = New-Object System.Drawing.Drawing2D.GraphicsPath
    $diameter = $Radius * 2
    $path.AddArc($X, $Y, $diameter, $diameter, 180, 90)
    $path.AddArc($X + $Width - $diameter, $Y, $diameter, $diameter, 270, 90)
    $path.AddArc($X + $Width - $diameter, $Y + $Height - $diameter, $diameter, $diameter, 0, 90)
    $path.AddArc($X, $Y + $Height - $diameter, $diameter, $diameter, 90, 90)
    $path.CloseFigure()
    return $path
}

function Draw-SoftShadow {
    param(
        [System.Drawing.Graphics]$Graphics,
        [System.Drawing.Drawing2D.GraphicsPath]$Path,
        [int]$Alpha,
        [float]$OffsetX,
        [float]$OffsetY
    )

    $state = $Graphics.Save()
    $matrix = New-Object System.Drawing.Drawing2D.Matrix
    $matrix.Translate($OffsetX, $OffsetY)
    $shadowPath = $Path.Clone()
    $shadowPath.Transform($matrix)
    $brush = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::FromArgb($Alpha, 0, 0, 0))
    $Graphics.FillPath($brush, $shadowPath)
    $brush.Dispose()
    $shadowPath.Dispose()
    $matrix.Dispose()
    $Graphics.Restore($state)
}

function Draw-Card {
    param(
        [System.Drawing.Graphics]$Graphics,
        [System.Drawing.Bitmap]$SuitBitmap,
        [string]$RankText,
        [System.Drawing.Color]$RankColor,
        [System.Drawing.Color]$FillColor,
        [System.Drawing.Color]$BorderColor,
        [float]$CenterX,
        [float]$CenterY,
        [float]$Width,
        [float]$Height,
        [float]$AngleDegrees,
        [float]$CenterSuitScale
    )

    $state = $Graphics.Save()
    $Graphics.TranslateTransform($CenterX, $CenterY)
    $Graphics.RotateTransform($AngleDegrees)

    $x = -$Width / 2
    $y = -$Height / 2
    $radius = $Width * 0.08
    $cardPath = New-RoundedRectPath -X $x -Y $y -Width $Width -Height $Height -Radius $radius

    Draw-SoftShadow -Graphics $Graphics -Path $cardPath -Alpha 50 -OffsetX 10 -OffsetY 16

    $fillBrush = New-Object System.Drawing.SolidBrush($FillColor)
    $borderPen = New-Object System.Drawing.Pen($BorderColor, [Math]::Max(4, $Width * 0.018))
    $Graphics.FillPath($fillBrush, $cardPath)
    $Graphics.DrawPath($borderPen, $cardPath)

    $rankFont = [System.Drawing.Font]::new("Segoe UI", [float]($Width * 0.18), [System.Drawing.FontStyle]::Bold, [System.Drawing.GraphicsUnit]::Pixel)
    $cornerFormat = New-Object System.Drawing.StringFormat
    $cornerFormat.Alignment = [System.Drawing.StringAlignment]::Near
    $cornerFormat.LineAlignment = [System.Drawing.StringAlignment]::Near
    $rankBrush = New-Object System.Drawing.SolidBrush($RankColor)

    $rankRect = [System.Drawing.RectangleF]::new($x + $Width * 0.09, $y + $Height * 0.05, $Width * 0.22, $Height * 0.2)
    $Graphics.DrawString($RankText, $rankFont, $rankBrush, $rankRect, $cornerFormat)

    $cornerSuit = [System.Drawing.RectangleF]::new($x + $Width * 0.1, $y + $Height * 0.22, $Width * 0.14, $Width * 0.14)
    $Graphics.DrawImage($SuitBitmap, $cornerSuit)

    $cornerState = $Graphics.Save()
    $Graphics.RotateTransform(180)
    $Graphics.DrawString($RankText, $rankFont, $rankBrush, $rankRect, $cornerFormat)
    $Graphics.DrawImage($SuitBitmap, $cornerSuit)
    $Graphics.Restore($cornerState)

    $centerW = $Width * $CenterSuitScale
    $centerH = $centerW * ($SuitBitmap.Height / [double]$SuitBitmap.Width)
    $centerRect = [System.Drawing.RectangleF]::new(-$centerW / 2, -$centerH * 0.42, $centerW, $centerH)
    $Graphics.DrawImage($SuitBitmap, $centerRect)

    $edgeBrush = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::FromArgb(24, 255, 255, 255))
    $Graphics.FillEllipse($edgeBrush, $x + $Width * 0.07, $y + $Height * 0.05, $Width * 0.16, $Height * 0.75)

    $edgeBrush.Dispose()
    $rankBrush.Dispose()
    $cornerFormat.Dispose()
    $rankFont.Dispose()
    $borderPen.Dispose()
    $fillBrush.Dispose()
    $cardPath.Dispose()
    $Graphics.Restore($state)
}

function Draw-UpgradeMark {
    param(
        [System.Drawing.Graphics]$Graphics,
        [float]$CenterX,
        [float]$CenterY,
        [float]$Scale
    )

    $shadowBrush = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::FromArgb(70, 0, 0, 0))
    foreach ($offset in @(10, 0)) {
        $points = [System.Drawing.PointF[]]@(
            [System.Drawing.PointF]::new($CenterX - 74 * $Scale + $offset, $CenterY + 12 * $Scale + $offset),
            [System.Drawing.PointF]::new($CenterX + $offset, $CenterY - 56 * $Scale + $offset),
            [System.Drawing.PointF]::new($CenterX + 74 * $Scale + $offset, $CenterY + 12 * $Scale + $offset),
            [System.Drawing.PointF]::new($CenterX + 34 * $Scale + $offset, $CenterY + 12 * $Scale + $offset),
            [System.Drawing.PointF]::new($CenterX + 34 * $Scale + $offset, $CenterY + 68 * $Scale + $offset),
            [System.Drawing.PointF]::new($CenterX - 34 * $Scale + $offset, $CenterY + 68 * $Scale + $offset),
            [System.Drawing.PointF]::new($CenterX - 34 * $Scale + $offset, $CenterY + 12 * $Scale + $offset)
        )
        if ($offset -ne 0) {
            $Graphics.FillPolygon($shadowBrush, $points)
            continue
        }

        $fillBrush = [System.Drawing.Drawing2D.LinearGradientBrush]::new(
            [System.Drawing.PointF]::new($CenterX, $CenterY - 56 * $Scale),
            [System.Drawing.PointF]::new($CenterX, $CenterY + 68 * $Scale),
            [System.Drawing.Color]::FromArgb(255, 251, 207, 91),
            [System.Drawing.Color]::FromArgb(255, 214, 126, 32)
        )
        $pen = [System.Drawing.Pen]::new([System.Drawing.Color]::FromArgb(255, 120, 62, 12), [float][Math]::Max(4, 8 * $Scale))
        $Graphics.FillPolygon($fillBrush, $points)
        $Graphics.DrawPolygon($pen, $points)
        $pen.Dispose()
        $fillBrush.Dispose()
    }
    $shadowBrush.Dispose()
}

function Write-IcoFile {
    param(
        [string]$Path,
        [System.Collections.Generic.List[byte[]]]$PngBlobs,
        [int[]]$Sizes
    )

    $file = [System.IO.File]::Open($Path, [System.IO.FileMode]::Create, [System.IO.FileAccess]::Write)
    try {
        $writer = New-Object System.IO.BinaryWriter($file)
        $writer.Write([UInt16]0)
        $writer.Write([UInt16]1)
        $writer.Write([UInt16]$PngBlobs.Count)

        $offset = 6 + 16 * $PngBlobs.Count
        for ($i = 0; $i -lt $PngBlobs.Count; $i++) {
            $size = $Sizes[$i]
            $writer.Write([byte]($(if ($size -ge 256) { 0 } else { $size })))
            $writer.Write([byte]($(if ($size -ge 256) { 0 } else { $size })))
            $writer.Write([byte]0)
            $writer.Write([byte]0)
            $writer.Write([UInt16]1)
            $writer.Write([UInt16]32)
            $writer.Write([UInt32]$PngBlobs[$i].Length)
            $writer.Write([UInt32]$offset)
            $offset += $PngBlobs[$i].Length
        }

        foreach ($png in $PngBlobs) {
            $writer.Write($png)
        }
        $writer.Flush()
    }
    finally {
        $file.Dispose()
    }
}

$repoRoot = Split-Path -Parent $PSScriptRoot
$iconsDir = Join-Path $repoRoot "assets\icons"
$masterPath = Join-Path $iconsDir "app_icon_master.png"
$icoPath = Join-Path $iconsDir "app_icon.ico"
$sysoPath = Join-Path $repoRoot "rsrc_windows_amd64.syso"

$spadePath = Join-Path $iconsDir "spade.png"
$heartPath = Join-Path $iconsDir "heart.png"

$spade = [System.Drawing.Bitmap]::FromFile($spadePath)
$heart = [System.Drawing.Bitmap]::FromFile($heartPath)

$size = 1024
$bitmap = New-Object System.Drawing.Bitmap($size, $size)
$graphics = [System.Drawing.Graphics]::FromImage($bitmap)
$graphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
$graphics.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
$graphics.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
$graphics.CompositingQuality = [System.Drawing.Drawing2D.CompositingQuality]::HighQuality
$graphics.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit
$graphics.Clear([System.Drawing.Color]::Transparent)

$outerPath = New-RoundedRectPath -X 32 -Y 32 -Width 960 -Height 960 -Radius 220
$bgBrush = [System.Drawing.Drawing2D.LinearGradientBrush]::new(
    [System.Drawing.PointF]::new(120, 40),
    [System.Drawing.PointF]::new(900, 980),
    [System.Drawing.Color]::FromArgb(255, 24, 75, 54),
    [System.Drawing.Color]::FromArgb(255, 7, 28, 23)
)
$graphics.FillPath($bgBrush, $outerPath)

$haloBrush = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::FromArgb(34, 255, 244, 212))
$graphics.FillEllipse($haloBrush, 140, 110, 520, 520)
$graphics.FillEllipse($haloBrush, 440, 260, 380, 380)

$borderPen = New-Object System.Drawing.Pen([System.Drawing.Color]::FromArgb(255, 221, 175, 73), 24)
$graphics.DrawPath($borderPen, $outerPath)

Draw-Card -Graphics $graphics -SuitBitmap $heart -RankText "A" -RankColor ([System.Drawing.Color]::FromArgb(255, 187, 32, 34)) -FillColor ([System.Drawing.Color]::FromArgb(255, 250, 246, 241)) -BorderColor ([System.Drawing.Color]::FromArgb(255, 170, 154, 138)) -CenterX 392 -CenterY 452 -Width 322 -Height 468 -AngleDegrees -12 -CenterSuitScale 0.45
Draw-Card -Graphics $graphics -SuitBitmap $spade -RankText "A" -RankColor ([System.Drawing.Color]::FromArgb(255, 33, 33, 33)) -FillColor ([System.Drawing.Color]::FromArgb(255, 255, 252, 246)) -BorderColor ([System.Drawing.Color]::FromArgb(255, 185, 168, 148)) -CenterX 620 -CenterY 548 -Width 360 -Height 522 -AngleDegrees 8 -CenterSuitScale 0.48

Draw-UpgradeMark -Graphics $graphics -CenterX 530 -CenterY 780 -Scale 1.18

$dotBrushRed = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::FromArgb(220, 187, 32, 34))
$dotBrushBlack = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::FromArgb(210, 20, 20, 20))
$graphics.FillEllipse($dotBrushRed, 820, 170, 54, 54)
$graphics.FillEllipse($dotBrushBlack, 890, 228, 38, 38)
$graphics.FillEllipse($dotBrushRed, 866, 292, 28, 28)

$bitmap.Save($masterPath, [System.Drawing.Imaging.ImageFormat]::Png)

$sizes = @(16, 32, 48, 64, 128, 256)
$pngBlobs = New-Object 'System.Collections.Generic.List[byte[]]'

foreach ($target in $sizes) {
    $resized = New-Object System.Drawing.Bitmap($target, $target)
    $g = [System.Drawing.Graphics]::FromImage($resized)
    $g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
    $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
    $g.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
    $g.CompositingQuality = [System.Drawing.Drawing2D.CompositingQuality]::HighQuality
    $g.Clear([System.Drawing.Color]::Transparent)
    $g.DrawImage($bitmap, 0, 0, $target, $target)

    $pngPath = Join-Path $iconsDir ("app_icon_{0}.png" -f $target)
    $resized.Save($pngPath, [System.Drawing.Imaging.ImageFormat]::Png)

    $ms = New-Object System.IO.MemoryStream
    $resized.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
    $pngBlobs.Add($ms.ToArray())
    $ms.Dispose()
    $g.Dispose()
    $resized.Dispose()
}

Write-IcoFile -Path $icoPath -PngBlobs $pngBlobs -Sizes $sizes

$goPath = (& go env GOPATH).Trim()
if ($goPath) {
    $rsrcPath = Join-Path $goPath "bin\rsrc.exe"
    if (Test-Path $rsrcPath) {
        & $rsrcPath -arch amd64 -ico $icoPath -o $sysoPath
    }
}

$dotBrushRed.Dispose()
$dotBrushBlack.Dispose()
$borderPen.Dispose()
$haloBrush.Dispose()
$bgBrush.Dispose()
$outerPath.Dispose()
$graphics.Dispose()
$bitmap.Dispose()
$spade.Dispose()
$heart.Dispose()
