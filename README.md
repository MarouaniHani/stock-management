# Gestion de stock d'un dépôt

Application de gestion de stock d'un dépôt, cross-platform (iOS, Android et web à partir d'une seule base de code). Elle a été construite par des agents IA Claude Code que j'ai conçus et pilotés : chaque agent a un rôle et un périmètre précis, et une commande `/feature` les enchaîne en TDD.

## Fonctionnalités

- **Produits** : création, modification, suppression. Le SKU est unique (sans tenir compte de la casse) et ne peut pas être modifié.
- **Entrées et sorties** : mouvements de stock immuables, avec quantité, date et commentaire.
- **Stock calculé** : le stock n'est jamais stocké, il est calculé à partir des mouvements (entrées moins sorties).
- **Alertes de seuil** : un seuil par produit ; la liste des produits sous le seuil est affichée dans un onglet dédié.
- **Stock jamais négatif** : une sortie qui rendrait le stock négatif est refusée (409), y compris quand plusieurs sorties arrivent en même temps (verrouillage `SELECT … FOR UPDATE` dans une transaction).

Côté application : onglets Stock, Alertes et Produits, fiche produit avec boutons Entrée / Sortie et historique des mouvements, mode sombre automatique.

## Stack

| Couche | Technologies |
|---|---|
| Back | Go (`net/http`), PostgreSQL 16 (`pgx/v5`), migrations SQL |
| Front | Expo (React Native + TypeScript), Expo Router, TanStack Query, NativeWind (Tailwind), Reanimated, lucide |
| Contrat | OpenAPI 3 (`api/openapi.yaml`), types TypeScript générés avec `openapi-typescript` |
| Tests | `testing` (Go), jest-expo, Testing Library React Native, MSW |

## Comment l'app a été construite

Le contrat `api/openapi.yaml` est la source de vérité entre le back et le front. Quatre agents Claude Code (définis dans `.claude/agents/`) travaillent chacun dans leur périmètre :

| Agent | Rôle | Périmètre |
|---|---|---|
| `test-writer` | Écrit les tests **avant** le code, puis vérifie toute la suite | Fichiers de test, mocks MSW et configuration de test ; jamais de code de production |
| `backend-go` | Implémente l'API Go jusqu'à ce que `go test` passe | `backend/` uniquement ; ne modifie jamais un test |
| `frontend-react` | Implémente l'app Expo jusqu'à ce que `tsc`, `jest` et l'export web passent | `frontend/` uniquement ; ne modifie jamais un test |
| `code-reviewer` | Relit tous les changements non commités et donne (ou non) le feu vert | Lecture seule |

La commande `/feature` (`.claude/commands/feature.md`) enchaîne le pipeline :

```mermaid
flowchart LR
    A["1. Contrat<br/>api/openapi.yaml"] -->|validation| B["2. Tests rouges<br/>test-writer"]
    B --> C["3. Back-end vert<br/>backend-go"]
    B --> D["4. Front-end vert<br/>frontend-react"]
    C --> E["5. Vérification<br/>test-writer"]
    D --> E
    E --> F["6. Relecture<br/>code-reviewer"]
    F -->|corrections| G["Agent concerné"]
    G --> E
    F -->|OK pour commit| H["Commit"]
```

Les étapes 3 et 4 tournent en parallèle. Chaque correction demandée par la relecture est renvoyée à l'agent responsable, puis la vérification et la relecture sont refaites jusqu'au « OK pour commit ».

## Mon rôle

- Définir le contrat OpenAPI et les règles métier (SKU unique, stock calculé, refus des sorties qui rendraient le stock négatif, seuils).
- Concevoir les agents : rôles, périmètres, outils, règles (un agent qui code ne touche pas aux tests).
- Valider chaque étape du pipeline, en particulier le contrat avant tout code.
- Corriger les agents : faire évoluer leurs consignes quand ils se trompent ou qu'un piège apparaît (par exemple l'ordre d'import du CSS sur le web).

## Qualité

Chiffres obtenus en lançant les suites de tests :

- **Back** : 101 tests Go (65 pour les produits, 36 pour les mouvements), soit 611 cas avec les sous-tests, dont les tests d'intégration PostgreSQL.
- **Front** : 50 tests Jest répartis en 5 suites (les 4 écrans et la navigation), avec l'API simulée par MSW selon le contrat.
- **Concurrence** : `TestPostgresService_ConcurrentOutflows` lance 20 sorties simultanées sur un même produit (3 scénarios, 3 tours chacun) et vérifie le nombre exact de sorties acceptées, le refus des autres et que le stock n'est jamais négatif pendant la rafale ; `TestPostgresService_ConcurrentInsAndOuts` mélange 10 entrées et 20 sorties simultanées.

```powershell
cd backend;  go vet ./...; go test ./...
cd frontend; npx tsc --noEmit; npx jest; npx expo export --platform web
```

Les tests d'intégration PostgreSQL ne tournent que si `DATABASE_URL` est défini. Ils vident les tables : utilise une base dédiée, pas celle de la démo.

## Lancer le projet sur Windows

**Prérequis** : Docker Desktop, Go 1.22+, Node 20+, Git. Pour un iPhone ou un téléphone Android : l'app Expo Go.

```powershell
.\start-demo.ps1 -Seed
```

`start-demo.ps1` démarre PostgreSQL (`docker compose up -d`), attend qu'il soit prêt, puis ouvre deux fenêtres : l'API Go sur http://localhost:8080 et Expo. Avec `-Seed`, il charge aussi les données de démo. `.\seed-demo.ps1` seul recharge les 5 produits de démo (palettes, film étirable, cartons, gants, ruban adhésif) et leurs mouvements, sans créer de doublons.

**Web** : touche `w` dans la fenêtre Expo, ou http://localhost:8081.

**iPhone avec Expo Go** :
1. Le PC et le téléphone sont sur le même Wi-Fi.
2. Dans `frontend/.env` (copie de `frontend/.env.example`), mets l'IP locale du PC (voir `ipconfig`), jamais `localhost` :
   ```
   EXPO_PUBLIC_API_URL=http://192.168.1.20:8080
   ```
3. Autorise le port 8080 dans le pare-feu Windows (PowerShell administrateur) :
   ```powershell
   New-NetFirewallRule -DisplayName "API stock 8080" -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow
   ```
4. Relance Expo, puis scanne le QR code avec l'appareil photo de l'iPhone.

Arrêt : Ctrl+C dans chaque fenêtre, puis `docker compose stop`.

## Structure du dépôt

```
.
├── api/openapi.yaml          Contrat de l'API (source de vérité)
├── backend/                  API Go
│   ├── cmd/api/              Point d'entrée (HTTP, CORS, migrations au démarrage)
│   └── internal/
│       ├── db/               Migrations SQL
│       ├── product/          Produits : handler, service, dépôt PostgreSQL, tests
│       └── movement/         Mouvements et stock : handler, service, dépôt PostgreSQL, tests
├── frontend/                 App Expo (iOS, Android, web)
│   ├── app/                  Routes Expo Router (onglets, fiche produit)
│   ├── src/api/              Client HTTP, types générés, hooks React Query
│   ├── src/screens/          Écrans et leurs tests
│   ├── src/components/       Composants d'interface
│   ├── src/mocks/            API simulée (MSW) pour les tests
│   └── tailwind.config.js    Couleurs, polices, espacements
├── .claude/
│   ├── agents/               Les 4 agents (test-writer, backend-go, frontend-react, code-reviewer)
│   └── commands/feature.md   Le pipeline /feature
├── docs/apprentissage.md     Plan d'apprentissage de Claude Code avec ce kit
├── docker-compose.yml        PostgreSQL
├── start-demo.ps1            Lance toute la démo
├── seed-demo.ps1             Données de démo
└── CLAUDE.md                 Instructions du projet pour Claude Code
```
