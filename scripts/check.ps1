param(
    [switch]$Package,
    [string]$Output = 'bin/ComputeHub.exe'
)
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    $go = if (Test-Path .tools/go/bin/go.exe) { '.\.tools\go\bin\go.exe' } else { 'go' }
    function Invoke-GoCheck {
        & $go @args
        if ($LASTEXITCODE -ne 0) { throw "go $args failed" }
    }
    Invoke-GoCheck test ./...
    Invoke-GoCheck vet ./...
    Invoke-GoCheck build ./...
    if ($Package) {
        $ldflags = '-s -w'
        $targetOS = Invoke-GoCheck env GOOS
        if ($targetOS -eq 'windows') { $ldflags += ' -H=windowsgui' }
        Invoke-GoCheck build -trimpath -ldflags $ldflags -o $Output ./cmd/computehub
    }
} finally {
    Pop-Location
}
