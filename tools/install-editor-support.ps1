# Install the repository's editor files into detected per-user configurations.
# Only Magnolia-owned files are overwritten; no editor settings are changed.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$source = Join-Path $root 'tools\oak-vscode'
$profileDir = $env:USERPROFILE
if (-not $profileDir) { throw 'USERPROFILE is not set.' }

function Exists([string] $path) {
    return $path -and (Test-Path -LiteralPath $path)
}
function HasCommand([string] $name) {
    return [bool](Get-Command $name -ErrorAction SilentlyContinue)
}
function Under([string] $base, [string] $child) {
    if ($base) { return Join-Path $base $child }
    return ''
}

$vsRoots = @()
$stable = Join-Path $profileDir '.vscode'
$insiders = Join-Path $profileDir '.vscode-insiders'
if ((Exists $stable) -or (Exists (Under $env:APPDATA 'Code')) -or
    (Exists (Under $env:LOCALAPPDATA 'Programs\Microsoft VS Code\Code.exe')) -or
    (Exists (Under $env:ProgramFiles 'Microsoft VS Code\Code.exe')) -or (HasCommand 'code')) {
    $vsRoots += (Join-Path $stable 'extensions')
}
if ((Exists $insiders) -or (Exists (Under $env:APPDATA 'Code - Insiders')) -or
    (Exists (Under $env:LOCALAPPDATA 'Programs\Microsoft VS Code Insiders\Code - Insiders.exe')) -or
    (HasCommand 'code-insiders')) {
    $vsRoots += (Join-Path $insiders 'extensions')
}
if ($env:VSCODE_EXTENSIONS) { $vsRoots += $env:VSCODE_EXTENSIONS }

foreach ($extensions in ($vsRoots | Select-Object -Unique)) {
    $dest = Join-Path $extensions 'oak-vscode'
    New-Item -ItemType Directory -Force -Path (Join-Path $dest 'syntaxes') | Out-Null
    foreach ($file in @('package.json', 'language-configuration.json', 'README.md', 'CHANGELOG.md', 'syntaxes\oak.tmLanguage.json')) {
        Copy-Item -LiteralPath (Join-Path $source $file) -Destination (Join-Path $dest $file) -Force
    }
    foreach ($file in @('LICENSE', 'OAK-LICENSE')) {
        Copy-Item -LiteralPath (Join-Path $root $file) -Destination (Join-Path $dest $file) -Force
    }
    Write-Host "Installed VS Code highlighting: $dest"
}

# Vim on Windows uses $HOME\vimfiles (falling back to USERPROFILE).
$vimHome = if ($env:HOME) { $env:HOME } else { $profileDir }
$vimDir = Join-Path $vimHome 'vimfiles'
$vimDetected = (Exists $vimDir) -or (Exists (Join-Path $vimHome '_vimrc')) -or
    (HasCommand 'vim') -or (HasCommand 'gvim') -or (Exists (Under $env:ProgramFiles 'Vim')) -or
    (Exists (Under ${env:ProgramFiles(x86)} 'Vim'))
$vimRoots = @()
if ($vimDetected) { $vimRoots += $vimDir }
$nvimDir = Under $env:LOCALAPPDATA 'nvim'
if ($nvimDir -and ((Exists $nvimDir) -or (HasCommand 'nvim'))) { $vimRoots += $nvimDir }
foreach ($dest in ($vimRoots | Select-Object -Unique)) {
    foreach ($subdir in @('syntax', 'ftdetect')) {
        New-Item -ItemType Directory -Force -Path (Join-Path $dest $subdir) | Out-Null
    }
    Copy-Item -LiteralPath (Join-Path $root 'tools\oak.vim') -Destination (Join-Path $dest 'syntax\oak.vim') -Force
    Copy-Item -LiteralPath (Join-Path $root 'tools\oak-filetype.vim') -Destination (Join-Path $dest 'ftdetect\magnolia.vim') -Force
    Write-Host "Installed Vim highlighting: $dest"
}
if (-not $vsRoots.Count -and -not $vimRoots.Count) {
    Write-Host 'No supported editor configuration detected; no files installed.'
} else {
    Write-Host 'Reload the editor (and enable Vim filetype detection and syntax if disabled).'
}
