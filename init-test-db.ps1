<#
.SYNOPSIS
  Crée la base de test app_test dans le conteneur PostgreSQL, si elle n'existe pas.

.DESCRIPTION
  Les tests d'intégration Go vident les tables : ils utilisent la base app_test
  (variable TEST_DATABASE_URL), jamais la base app de l'application.
  Le script est idempotent : il ne supprime rien et ne touche pas à la base app.
  PostgreSQL doit être démarré (docker compose up -d).

.EXAMPLE
  .\init-test-db.ps1
  $env:TEST_DATABASE_URL = 'postgres://app:app@localhost:5432/app_test?sslmode=disable'
  cd backend; go test ./...
#>
[CmdletBinding()]
param(
    [string]$Database = 'app_test'
)

$ErrorActionPreference = 'Stop'

if ($Database -notmatch '^[a-z0-9_]+_test$') {
    throw "Nom de base refusé : $Database (lettres minuscules, chiffres, _ ; doit se terminer par _test)."
}

Push-Location $PSScriptRoot
try {
    $exists = docker compose exec -T db psql -U app -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname = '$Database'"
    if ($LASTEXITCODE -ne 0) { throw 'PostgreSQL injoignable. Lance d''abord : docker compose up -d' }

    if ("$exists".Trim() -eq '1') {
        Write-Host "    Base de test $Database : déjà présente." -ForegroundColor Green
    }
    else {
        docker compose exec -T db psql -U app -d postgres -v ON_ERROR_STOP=1 -c "CREATE DATABASE $Database OWNER app"
        if ($LASTEXITCODE -ne 0) { throw "Création de la base $Database impossible." }
        Write-Host "    Base de test $Database créée." -ForegroundColor Green
    }
}
finally {
    Pop-Location
}
