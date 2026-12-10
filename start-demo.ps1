<#
.SYNOPSIS
  Lance la démo : PostgreSQL (Docker), API Go et front Expo, chacun dans sa fenêtre.

.DESCRIPTION
  1. docker compose up -d, attend que PostgreSQL accepte les connexions, puis crée
     la base de test app_test si elle manque (init-test-db.ps1) ;
  2. ouvre une fenêtre PowerShell qui lance l'API Go (go run ./cmd/api) avec DATABASE_URL ;
  3. ouvre une autre fenêtre PowerShell qui lance npx.cmd expo start dans frontend/.
  Avec -Seed, charge aussi le jeu de données de démo (seed-demo.ps1) une fois l'API prête.

.EXAMPLE
  .\start-demo.ps1
  .\start-demo.ps1 -Seed
#>
[CmdletBinding()]
param(
    [switch]$Seed,
    [int]$TimeoutSeconds = 60
)

$ErrorActionPreference = 'Stop'

$root        = $PSScriptRoot
$backendDir  = Join-Path $root 'backend'
$frontendDir = Join-Path $root 'frontend'
$databaseUrl = 'postgres://app:app@localhost:5432/app?sslmode=disable'
$apiUrl      = 'http://localhost:8080'

# Met une valeur entre apostrophes pour la passer sans risque à -Command.
function ConvertTo-PsLiteral([string]$Value) {
    return "'" + $Value.Replace("'", "''") + "'"
}

foreach ($cmd in 'docker', 'go', 'npx.cmd') {
    if (-not (Get-Command $cmd -ErrorAction SilentlyContinue)) {
        throw "Commande introuvable : $cmd. Installe-la (voir README) puis relance le script."
    }
}

# 1. PostgreSQL
Write-Host '==> Démarrage de PostgreSQL (docker compose up -d)...' -ForegroundColor Cyan
Push-Location $root
try {
    docker compose up -d
    if ($LASTEXITCODE -ne 0) { throw 'docker compose up -d a échoué. Docker Desktop est-il lancé ?' }

    Write-Host '==> Attente de PostgreSQL...' -ForegroundColor Cyan
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ($true) {
        docker compose exec -T db pg_isready -U app -d app *> $null
        if ($LASTEXITCODE -eq 0) { break }
        if ((Get-Date) -gt $deadline) { throw "PostgreSQL n'est pas prêt après $TimeoutSeconds s." }
        Start-Sleep -Seconds 1
    }
    Write-Host '    PostgreSQL est prêt.' -ForegroundColor Green

    # Base séparée pour les tests d'intégration (idempotent, ne touche pas à la base app).
    & (Join-Path $root 'init-test-db.ps1')
}
finally {
    Pop-Location
}

# 2. API Go, dans une nouvelle fenêtre
Write-Host "==> Lancement de l'API Go dans une nouvelle fenêtre ($apiUrl)..." -ForegroundColor Cyan
$apiCommand = @(
    "`$Host.UI.RawUI.WindowTitle = 'Stock - API Go'"
    "`$env:DATABASE_URL = $(ConvertTo-PsLiteral $databaseUrl)"
    "Set-Location -LiteralPath $(ConvertTo-PsLiteral $backendDir)"
    'go run ./cmd/api'
) -join '; '
Start-Process powershell.exe -ArgumentList '-NoExit', '-NoProfile', '-Command', $apiCommand

# 3. Front Expo, dans une autre fenêtre
$envFile = Join-Path $frontendDir '.env'
if (-not (Test-Path $envFile)) {
    Copy-Item (Join-Path $frontendDir '.env.example') $envFile
    Write-Host '    frontend/.env créé depuis .env.example (API sur http://localhost:8080).' -ForegroundColor Yellow
}

Write-Host '==> Lancement de Expo dans une nouvelle fenêtre (w = web, a = Android, QR code = Expo Go)...' -ForegroundColor Cyan
$frontCommand = @(
    "`$Host.UI.RawUI.WindowTitle = 'Stock - Expo'"
    "Set-Location -LiteralPath $(ConvertTo-PsLiteral $frontendDir)"
    "if (-not (Test-Path node_modules)) { npm.cmd install }"
    'npx.cmd expo start'
) -join '; '
Start-Process powershell.exe -ArgumentList '-NoExit', '-NoProfile', '-Command', $frontCommand

# 4. Données de démo (optionnel)
if ($Seed) {
    & (Join-Path $root 'seed-demo.ps1') -ApiUrl $apiUrl -TimeoutSeconds 180
}

Write-Host ''
Write-Host 'Démo lancée :' -ForegroundColor Green
Write-Host "  API  : $apiUrl/stock"
Write-Host '  Web  : http://localhost:8081 (touche w dans la fenêtre Expo)'
if (-not $Seed) {
    Write-Host '  Données de démo : .\seed-demo.ps1 (une fois l''API démarrée)'
}
Write-Host '  Arrêt : Ctrl+C dans chaque fenêtre, puis docker compose stop'
