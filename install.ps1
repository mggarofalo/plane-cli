<#
.SYNOPSIS
    Installs plane-cli on Windows.

.DESCRIPTION
    Downloads the latest plane-cli release from GitHub, verifies the checksum,
    extracts the binary, adds it to PATH, and optionally configures the MCP
    server for Claude Code.

    This script is idempotent and safe to re-run for upgrades.

.EXAMPLE
    # Basic install
    irm https://raw.githubusercontent.com/mggarofalo/plane-cli/main/install.ps1 | iex

    # Install with MCP setup
    $env:PLANE_WITH_MCP = '1'; irm https://raw.githubusercontent.com/mggarofalo/plane-cli/main/install.ps1 | iex

    # Install to custom directory
    $env:PLANE_INSTALL_DIR = 'C:\tools\plane'; irm https://raw.githubusercontent.com/mggarofalo/plane-cli/main/install.ps1 | iex

.LINK
    https://github.com/mggarofalo/plane-cli
#>

# Wrap in a function to avoid irm | iex pipeline issues with param() blocks.
function Install-PlaneCli {

$ErrorActionPreference = 'Stop'

$WithMcp = $env:PLANE_WITH_MCP -eq '1'
$McpConfigured = $false
$InstallDir = $env:PLANE_INSTALL_DIR

$Repo = 'mggarofalo/plane-cli'
$BinaryName = 'plane.exe'

# ── Helpers ──────────────────────────────────────────────────────────────────

function Write-Info {
    param([string]$Message)
    Write-Host "[plane-cli] $Message" -ForegroundColor Cyan
}

function Write-Err {
    param([string]$Message)
    Write-Host "[plane-cli] ERROR: $Message" -ForegroundColor Red
    exit 1
}

# ── Detect architecture ─────────────────────────────────────────────────────

$RawArch = $env:PROCESSOR_ARCHITECTURE
switch ($RawArch) {
    'AMD64'  { $Arch = 'amd64' }
    'ARM64'  { $Arch = 'arm64' }
    default  { Write-Err "Unsupported architecture: $RawArch" }
}

Write-Info "Detected platform: windows/$Arch"

# ── Resolve install directory ────────────────────────────────────────────────

if (-not $InstallDir) {
    $InstallDir = Join-Path $env:LOCALAPPDATA 'plane-cli'
}

Write-Info "Install directory: $InstallDir"

# ── Fetch latest version ─────────────────────────────────────────────────────

Write-Info 'Querying GitHub for latest release...'
$ReleaseUrl = if ($env:PLANE_RELEASE_API_URL) { $env:PLANE_RELEASE_API_URL } else { "https://api.github.com/repos/$Repo/releases/latest" }
try {
    $Release = Invoke-RestMethod -Uri $ReleaseUrl -UseBasicParsing
} catch {
    Write-Err "Failed to fetch latest release from GitHub: $_"
}

$Version = $Release.tag_name
if (-not $Version) {
    Write-Err 'Could not determine latest version from GitHub API'
}

# Strip leading 'v' for archive naming
$VersionNum = $Version.TrimStart('v')
Write-Info "Latest version: $Version ($VersionNum)"

# ── Download archive and checksums ────────────────────────────────────────────

$ArchiveName = "plane_${VersionNum}_windows_${Arch}.zip"
$DownloadBase = if ($env:PLANE_DOWNLOAD_BASE_URL) { $env:PLANE_DOWNLOAD_BASE_URL } else { "https://github.com/$Repo/releases/download/$Version" }
$ArchiveUrl = "$DownloadBase/$ArchiveName"
$ChecksumsUrl = "$DownloadBase/checksums.txt"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ([System.IO.Path]::GetRandomFileName())
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
    Write-Info "Downloading $ArchiveName..."
    $ArchivePath = Join-Path $TmpDir $ArchiveName
    Invoke-WebRequest -Uri $ArchiveUrl -OutFile $ArchivePath -UseBasicParsing

    Write-Info 'Downloading checksums.txt...'
    $ChecksumsPath = Join-Path $TmpDir 'checksums.txt'
    Invoke-WebRequest -Uri $ChecksumsUrl -OutFile $ChecksumsPath -UseBasicParsing

    # ── Verify checksum ──────────────────────────────────────────────────────

    Write-Info 'Verifying checksum...'
    $ChecksumLines = Get-Content $ChecksumsPath
    $ExpectedLine = $ChecksumLines | Where-Object { $_ -match [regex]::Escape($ArchiveName) } | Select-Object -First 1
    if (-not $ExpectedLine) {
        Write-Err "Archive $ArchiveName not found in checksums.txt"
    }

    $ExpectedSum = ($ExpectedLine -split '\s+')[0]
    $ActualSum = (Get-FileHash -Path $ArchivePath -Algorithm SHA256).Hash.ToLower()

    if ($ExpectedSum -ne $ActualSum) {
        Write-Err "Checksum mismatch!`n  Expected: $ExpectedSum`n  Got:      $ActualSum"
    }
    Write-Info 'Checksum verified.'

    # ── Extract and install ──────────────────────────────────────────────────

    Write-Info "Extracting $BinaryName..."
    $ExtractDir = Join-Path $TmpDir 'extract'
    Expand-Archive -Path $ArchivePath -DestinationPath $ExtractDir -Force

    $BinaryPath = Get-ChildItem -Path $ExtractDir -Filter $BinaryName -Recurse | Select-Object -First 1
    if (-not $BinaryPath) {
        Write-Err "Binary '$BinaryName' not found in archive"
    }

    if (-not (Test-Path $InstallDir)) {
        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    }

    $DestPath = Join-Path $InstallDir $BinaryName
    Copy-Item -Path $BinaryPath.FullName -Destination $DestPath -Force
    Write-Info "Installed $BinaryName to $DestPath"

    # ── Update PATH ──────────────────────────────────────────────────────────

    $UserPath = [Environment]::GetEnvironmentVariable('PATH', 'User')
    if ($UserPath -split ';' | Where-Object { $_ -eq $InstallDir }) {
        Write-Info "$InstallDir is already in your PATH."
    } else {
        Write-Info "Adding $InstallDir to your user PATH..."
        $NewPath = if ($UserPath) { "$UserPath;$InstallDir" } else { $InstallDir }
        [Environment]::SetEnvironmentVariable('PATH', $NewPath, 'User')
        # Also update the current session so plane is available immediately
        $env:PATH = "$env:PATH;$InstallDir"
        Write-Info 'PATH updated. You may need to restart your terminal for it to take effect.'
    }

    # ── MCP setup (optional) ─────────────────────────────────────────────────

    if ($WithMcp) {
        $ClaudeDir = Join-Path $HOME '.claude'
        $SettingsFile = Join-Path $ClaudeDir 'settings.json'

        Write-Info "Configuring MCP server in $SettingsFile..."

        if (-not (Test-Path $ClaudeDir)) {
            New-Item -ItemType Directory -Path $ClaudeDir -Force | Out-Null
        }

        $PlaneServer = [ordered]@{
            command = 'plane'
            args    = @('mcp', '--quiet')
        }

        $ManualSnippet = '  "mcpServers": { "plane": { "command": "plane", "args": ["mcp", "--quiet"] } }'

        if (Test-Path $SettingsFile) {
            # Read and merge. A file that is not a JSON object is never
            # rewritten: the user's other settings would be lost.
            $Raw = [System.IO.File]::ReadAllText($SettingsFile)
            $Settings = $null
            $Readable = $true
            if ($Raw -and $Raw.Trim()) {
                try {
                    $Settings = $Raw | ConvertFrom-Json
                } catch {
                    $Readable = $false
                }
                if (-not ($Settings -is [System.Management.Automation.PSCustomObject])) {
                    $Readable = $false
                }
            } else {
                # Empty file: no settings to keep
                $Settings = [PSCustomObject]@{}
            }

            if (-not $Readable) {
                Write-Info "WARNING: $SettingsFile is not a valid JSON object; leaving it unchanged."
                Write-Info 'Fix the file, then add the Plane MCP server to it.'
                Write-Info "Please manually add the following to ${SettingsFile}:"
                Write-Info $ManualSnippet
            } else {
                # Ensure mcpServers is an object (missing, null or another type is replaced)
                if (-not ($Settings.mcpServers -is [System.Management.Automation.PSCustomObject])) {
                    $Settings | Add-Member -NotePropertyName 'mcpServers' -NotePropertyValue ([PSCustomObject]@{}) -Force
                }

                # Add or update the plane server
                $McpServers = $Settings.mcpServers
                if ($McpServers.PSObject.Properties.Name -contains 'plane') {
                    $McpServers.plane = [PSCustomObject]$PlaneServer
                } else {
                    $McpServers | Add-Member -NotePropertyName 'plane' -NotePropertyValue ([PSCustomObject]$PlaneServer)
                }

                # Write UTF-8 without BOM (PS 5.x's -Encoding UTF8 emits a BOM which breaks JSON parsers)
                $Utf8NoBom = [System.Text.UTF8Encoding]::new($false)
                [System.IO.File]::WriteAllText($SettingsFile, (($Settings | ConvertTo-Json -Depth 10) + "`n"), $Utf8NoBom)
                $McpConfigured = $true
                Write-Info "Merged Plane MCP configuration into $SettingsFile."
            }
        } else {
            # Create new file
            $Settings = [PSCustomObject]@{
                mcpServers = [PSCustomObject]@{
                    plane = [PSCustomObject]$PlaneServer
                }
            }
            # Write UTF-8 without BOM (PS 5.x's -Encoding UTF8 emits a BOM which breaks JSON parsers)
            $Utf8NoBom = [System.Text.UTF8Encoding]::new($false)
            [System.IO.File]::WriteAllText($SettingsFile, (($Settings | ConvertTo-Json -Depth 10) + "`n"), $Utf8NoBom)
            $McpConfigured = $true
            Write-Info "Created $SettingsFile with Plane MCP configuration."
        }
    }

    # ── Initialize spec cache ────────────────────────────────────────────────

    if (Get-Command plane -ErrorAction SilentlyContinue) {
        # Lower ErrorActionPreference for native commands — PS 5.1 creates
        # terminating errors from stderr before *>$null takes effect when
        # ErrorActionPreference is Stop, which breaks irm | iex.
        $savedEAP = $ErrorActionPreference
        $ErrorActionPreference = 'SilentlyContinue'

        Write-Info 'Initializing API spec cache...'
        # try/catch: a binary that cannot start at all throws instead of
        # setting $LASTEXITCODE; the install must still finish.
        try {
            & plane docs update-specs *>$null
            $SpecsOk = ($LASTEXITCODE -eq 0)
        } catch {
            $SpecsOk = $false
        }
        if (-not $SpecsOk) {
            Write-Info 'Spec cache initialization skipped (authentication may be required).'
        }

        # Generate Claude Code skill from cached specs
        $SkillDir = Join-Path $HOME '.claude' 'skills' 'plane'
        Write-Info "Generating Claude Code skill in $SkillDir..."
        New-Item -ItemType Directory -Path $SkillDir -Force | Out-Null
        try {
            & plane skills generate --output $SkillDir *>$null
            $SkillsOk = ($LASTEXITCODE -eq 0)
        } catch {
            $SkillsOk = $false
        }
        if (-not $SkillsOk) {
            Write-Info 'Skill generation skipped.'
        }

        $ErrorActionPreference = $savedEAP
    } else {
        Write-Info 'Skipping spec cache initialization (restart your terminal and run: plane docs update-specs).'
    }

    # ── Done ──────────────────────────────────────────────────────────────────

    Write-Info ''
    Write-Info "plane-cli $Version installed successfully!"
    if ($McpConfigured) {
        Write-Info 'MCP server configured. Restart Claude Code to activate.'
    } elseif ($WithMcp) {
        Write-Info 'MCP server NOT configured; see the warning above.'
    }
    Write-Info ''
    Write-Info 'Get started:'
    Write-Info '  plane auth login'
    Write-Info '  plane --help'

} finally {
    # Clean up temp directory
    if (Test-Path $TmpDir) {
        Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}

} # end Install-PlaneCli

Install-PlaneCli
