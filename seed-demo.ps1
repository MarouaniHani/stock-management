<#
.SYNOPSIS
  Charge un jeu de données de démo (5 produits de dépôt et leurs mouvements) via l'API Go.

.DESCRIPTION
  Passe par l'API (POST /products, POST /movements) : les données respectent donc les
  mêmes règles que l'application. Le script peut être relancé sans créer de doublons :
  un produit dont le SKU existe déjà est ignoré, ainsi que ses mouvements.
  L'API doit tourner (voir start-demo.ps1) ; le script attend qu'elle réponde.

  Stock obtenu :
    PAL-EUR-1208   Palette Europe EPAL 1200 x 800       82 pièces   (seuil 20)
    FIL-ETR-23     Film étirable manuel 23 µm           18 rouleaux (seuil 10)
    CAR-DC-604040  Carton double cannelure 60x40x40    140 pièces   (seuil 100)
    GAN-NIT-L      Gants nitrile jetables taille L       8 boîtes   (seuil 15)  -> alerte
    ADH-PP-5066    Ruban adhésif PP brun 50 mm x 66 m   24 rouleaux (seuil 24)  -> alerte

.EXAMPLE
  .\seed-demo.ps1
  .\seed-demo.ps1 -ApiUrl http://192.168.1.20:8080
#>
[CmdletBinding()]
param(
    [string]$ApiUrl = 'http://localhost:8080',
    [int]$TimeoutSeconds = 60
)

$ErrorActionPreference = 'Stop'
$ApiUrl = $ApiUrl.TrimEnd('/')

# Envoie du JSON en UTF-8 (Windows PowerShell 5.1 n'encode pas les accents correctement sinon).
function Invoke-Api([string]$Method, [string]$Path, $Body) {
    $params = @{ Method = $Method; Uri = "$ApiUrl$Path"; ContentType = 'application/json; charset=utf-8' }
    if ($null -ne $Body) {
        $params.Body = [System.Text.Encoding]::UTF8.GetBytes(($Body | ConvertTo-Json -Compress))
    }
    return Invoke-RestMethod @params
}

# Date RFC 3339 avec fuseau, N jours et H heures avant maintenant.
function Get-PastDate([int]$Days, [int]$Hours = 0) {
    return (Get-Date).AddDays(-$Days).AddHours(-$Hours).ToString("yyyy-MM-dd'T'HH:mm:ssK")
}

$products = @(
    @{
        sku = 'PAL-EUR-1208'; name = 'Palette Europe EPAL 1200 x 800'; unit = 'pièce'; minThreshold = 20
        movements = @(
            @{ type = 'in';  quantity = 120; days = 28; comment = 'Réception fournisseur, BL 24-1187' }
            @{ type = 'out'; quantity = 30;  days = 21; comment = 'Expédition client Leroy Bricolage' }
            @{ type = 'in';  quantity = 40;  days = 12; comment = 'Retour palettes consignées' }
            @{ type = 'out'; quantity = 48;  days = 3;  comment = 'Commande CMD-5521' }
        )
    }
    @{
        sku = 'FIL-ETR-23'; name = 'Film étirable manuel 23 µm 500 mm'; unit = 'rouleau'; minThreshold = 10
        movements = @(
            @{ type = 'in';  quantity = 36; days = 25; comment = 'Réception fournisseur, BL 24-1203' }
            @{ type = 'out'; quantity = 12; days = 14; comment = 'Consommation quai de préparation' }
            @{ type = 'out'; quantity = 6;  days = 2;  comment = 'Consommation quai de préparation' }
        )
    }
    @{
        sku = 'CAR-DC-604040'; name = 'Carton double cannelure 60 x 40 x 40 cm'; unit = 'pièce'; minThreshold = 100
        movements = @(
            @{ type = 'in';  quantity = 500; days = 30; comment = 'Réception fournisseur, BL 24-1150' }
            @{ type = 'out'; quantity = 200; days = 18; comment = 'Préparation commandes semaine 46' }
            @{ type = 'out'; quantity = 160; days = 4;  comment = 'Préparation commandes semaine 48' }
        )
    }
    @{
        sku = 'GAN-NIT-L'; name = 'Gants nitrile jetables taille L'; unit = 'boîte'; minThreshold = 15
        movements = @(
            @{ type = 'in';  quantity = 40; days = 27; comment = 'Réception fournisseur, BL 24-1192' }
            @{ type = 'out'; quantity = 20; days = 15; comment = 'Dotation équipe de nuit' }
            @{ type = 'out'; quantity = 12; days = 1;  comment = 'Dotation équipe de jour' }
        )
    }
    @{
        sku = 'ADH-PP-5066'; name = 'Ruban adhésif PP brun 50 mm x 66 m'; unit = 'rouleau'; minThreshold = 24
        movements = @(
            @{ type = 'in';  quantity = 72; days = 20; comment = 'Réception fournisseur, BL 24-1221' }
            @{ type = 'out'; quantity = 36; days = 9;  comment = 'Consommation quai de préparation' }
            @{ type = 'out'; quantity = 12; days = 0; hours = 3 }
        )
    }
)

# Attente de l'API
Write-Host "==> Attente de l'API sur $ApiUrl..." -ForegroundColor Cyan
$deadline = (Get-Date).AddSeconds($TimeoutSeconds)
while ($true) {
    try { $existing = @(Invoke-Api GET '/products' $null); break }
    catch {
        if ((Get-Date) -gt $deadline) { throw "L'API ne répond pas sur $ApiUrl après $TimeoutSeconds s. Lance d'abord start-demo.ps1." }
        Start-Sleep -Seconds 2
    }
}

# PowerShell 5.1 renvoie un tableau vide imbriqué pour "[]" : on déroule et on garde les objets avec un SKU.
$existingSkus = @($existing | ForEach-Object { $_ } | Where-Object { $_.sku } | ForEach-Object { $_.sku.ToLowerInvariant() })
$created = 0

foreach ($p in $products) {
    if ($existingSkus -contains $p.sku.ToLowerInvariant()) {
        Write-Host "    $($p.sku) existe déjà : ignoré." -ForegroundColor Yellow
        continue
    }
    $product = Invoke-Api POST '/products' @{ sku = $p.sku; name = $p.name; unit = $p.unit; minThreshold = $p.minThreshold }
    foreach ($m in $p.movements) {
        $hours = 0
        if ($m.ContainsKey('hours')) { $hours = $m.hours }
        $body = @{ productId = $product.id; type = $m.type; quantity = $m.quantity; date = (Get-PastDate $m.days $hours) }
        if ($m.ContainsKey('comment')) { $body.comment = $m.comment }
        Invoke-Api POST '/movements' $body | Out-Null
    }
    $created++
    Write-Host "    $($p.sku) créé avec $($p.movements.Count) mouvements." -ForegroundColor Green
}

Write-Host ''
Write-Host "Données de démo : $created produit(s) créé(s)." -ForegroundColor Green
Invoke-Api GET '/stock' $null |
    Format-Table sku, name, quantity, unit, minThreshold, @{ Label = 'alerte'; Expression = { if ($_.belowThreshold) { 'oui' } else { '' } } } -AutoSize
