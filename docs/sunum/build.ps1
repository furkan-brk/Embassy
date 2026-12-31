# Prints a poster page to an A2 PDF with the installed Chrome.
#   build.ps1                                        poster.html -> embassy-poster.pdf
#   build.ps1 poster-v3.html embassy-poster-v3.pdf   the illustrated one
param([string]$Source = "poster.html", [string]$Target = "embassy-poster.pdf")
$here = $PSScriptRoot
$profileDir = Join-Path $env:TEMP "embassy-poster-chrome"
$page = "file:///" + ((Join-Path $here $Source) -replace "\\", "/")
Start-Process -Wait -FilePath "$env:ProgramFiles\Google\Chrome\Application\chrome.exe" -ArgumentList "--headless=new", "--disable-gpu", "--no-pdf-header-footer", "--user-data-dir=`"$profileDir`"", "--allow-file-access-from-files", "--virtual-time-budget=5000", "--print-to-pdf=`"$here\$Target`"", "`"$page`""
