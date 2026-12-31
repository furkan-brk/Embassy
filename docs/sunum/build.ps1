# Prints poster.html to embassy-poster.pdf (A2) with the installed Chrome.
$here = $PSScriptRoot
$profileDir = Join-Path $env:TEMP "embassy-poster-chrome"
$page = "file:///" + ((Join-Path $here "poster.html") -replace "\\", "/")
Start-Process -Wait -FilePath "$env:ProgramFiles\Google\Chrome\Application\chrome.exe" -ArgumentList "--headless=new", "--disable-gpu", "--no-pdf-header-footer", "--user-data-dir=`"$profileDir`"", "--allow-file-access-from-files", "--virtual-time-budget=5000", "--print-to-pdf=`"$here\embassy-poster.pdf`"", "`"$page`""
