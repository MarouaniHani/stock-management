# Gestion de stock d'un dépôt

Application de gestion de stock d'un dépôt, cross-platform (iOS, Android et web à partir d'une seule base de code). Elle a été construite par des agents IA Claude Code que j'ai conçus et pilotés : chaque agent a un rôle et un périmètre précis, et une commande `/feature` les enchaîne en TDD.

## Fonctionnalités

- **Produits** : création, modification, suppression. Le SKU est unique (sans tenir compte de la casse) et ne peut pas être modifié.
- **Entrées et sorties** : mouvements de stock immuables, avec quantité, date et commentaire.
- **Stock calculé** : le stock n'est jamais stocké, il est calculé à partir des mouvements (entrées moins sorties).
- **Alertes de seuil** : un seuil par produit ; la liste des produits sous le seuil est affichée dans un onglet dédié.
- **Stock jamais négatif** : une sortie qui rendrait le stock négatif est refusée (409), y compris quand plusieurs sorties arrivent en même temps (verrouillage `SELECT … FOR UPDATE` dans une transaction).
- **Assistant IA en langage naturel** (français) : consulter le stock, les alertes et l'historique d'un produit, et proposer des entrées ou des sorties. Chaque proposition doit être confirmée par l'utilisateur avant d'être enregistrée. Une sortie impossible (stock insuffisant) est refusée dès la proposition.

Côté application : onglets Stock, Alertes, Produits et Assistant, fiche produit avec boutons Entrée / Sortie et historique des mouvements, mode sombre automatique.

## Stack

| Couche | Technologies |
|---|---|
| Back | Go (`net/http`), PostgreSQL 16 (`pgx/v5`), migrations SQL |
| Front | Expo (React Native + TypeScript), Expo Router, TanStack Query, NativeWind (Tailwind), Reanimated, lucide |
| IA | Claude Haiku 5.5 (`claude-haiku-5-5`) via le SDK Go officiel d'Anthropic (`anthropic-sdk-go`), avec tool calling |
| Contrat | OpenAPI 3 (`api/openapi.yaml`), types TypeScript générés avec `openapi-typescript` |
| Tests | `testing` (Go), jest-expo, Testing Library React Native, MSW |

## Assistant IA

L'onglet **Assistant** permet de poser des questions en français (« Quels produits sont en alerte ? », « Sors 12 cartons pour le client Dupont ») et de recevoir des réponses fondées sur les données réelles du stock.

**Architecture.** L'app n'appelle jamais Claude directement : elle envoie la conversation à l'API Go (`POST /assistant/chat`), et seule l'API Go appelle Claude. La clé API reste sur le serveur ; elle n'est jamais envoyée à l'app, jamais loguée et n'apparaît dans aucun message d'erreur. Sans clé, l'assistant répond 503 avec un message clair ; si Claude est indisponible, 502. Dans les deux cas, l'app reste utilisable.

**Les 5 outils**, branchés sur la couche service (jamais directement sur la base) :

| Outil | Rôle |
|---|---|
| `lister_stock` | Stock actuel de tous les produits |
| `voir_alertes` | Produits sous leur seuil d'alerte |
| `chercher_produit` | Recherche par nom ou SKU |
| `historique_produit` | Derniers mouvements d'un produit |
| `proposer_mouvement` | Prépare une entrée ou une sortie, **sans rien enregistrer** |

**Confirmation humaine obligatoire.** L'assistant ne crée jamais de mouvement. `proposer_mouvement` vérifie le produit, la quantité et le stock disponible, puis renvoie une proposition que l'app affiche dans une carte **Confirmer / Annuler**. Seul **Confirmer** appelle le `POST /movements` existant, avec tous ses contrôles (dont le refus d'un stock négatif).

```mermaid
flowchart LR
    U["Utilisateur"] -->|question| APP["App Expo<br/>onglet Assistant"]
    APP -->|POST /assistant/chat| API["API Go"]
    API -->|messages + outils| C["Claude Haiku 5.5"]
    C -->|appels d'outils| T["Outils<br/>couche service"]
    T -->|résultats| C
    C -->|réponse| API
    API -->|réponse + propositions| APP
    APP -->|carte Confirmer / Annuler| U
    U -->|Confirmer| M["POST /movements"]
```

**Pourquoi Haiku.** Une question de dépôt demande surtout de choisir le bon outil et de résumer le résultat. Haiku 5.5 le fait vite et pour un coût faible. Les réponses sont courtes (`max_tokens` 1024, effort `low`, quelques phrases demandées dans le prompt système).

**Protection de la clé.**
- `backend/.env` est ignoré par git (`.gitignore`). Seul le modèle `backend/.env.example`, vide, est commité.
- `.claude/settings.json` contient une règle `deny` sur `Read(./backend/.env)` : les agents Claude Code ne peuvent pas lire la clé.
- Les tests n'appellent jamais l'API réelle : le client Claude est derrière une interface Go, simulée par un faux modèle et par un serveur `httptest`.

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

- **Back** : 154 tests Go (65 pour les produits, 36 pour les mouvements, 49 pour l'assistant, 4 pour la configuration), soit 777 cas avec les sous-tests, tous lancés (aucun ignoré), dont les tests d'intégration PostgreSQL sur la base `app_test`.
- **Front** : 65 tests Jest répartis en 6 suites (les 5 écrans et la navigation), avec l'API simulée par MSW selon le contrat.
- **Concurrence** : `TestPostgresService_ConcurrentOutflows` lance 20 sorties simultanées sur un même produit (3 scénarios, 3 tours chacun) et vérifie le nombre exact de sorties acceptées, le refus des autres et que le stock n'est jamais négatif pendant la rafale ; `TestPostgresService_ConcurrentInsAndOuts` mélange 10 entrées et 20 sorties simultanées.

```powershell
.\init-test-db.ps1   # crée la base app_test si elle manque (aussi fait par start-demo.ps1)
$env:TEST_DATABASE_URL = 'postgres://app:app@localhost:5432/app_test?sslmode=disable'
cd backend;  go vet ./...; go test ./...
cd frontend; npx tsc --noEmit; npx jest; npx expo export --platform web
```

**Base de test séparée.** Les tests d'intégration PostgreSQL vident les tables ; ils utilisent donc leur propre base, `app_test`, dans le même conteneur que la base `app` de l'application.
- Ils lisent uniquement `TEST_DATABASE_URL`, jamais `DATABASE_URL`. Sans cette variable, ils sont ignorés.
- Le paquet `backend/internal/dbtest` refuse toute base dont le nom ne se termine pas par `_test`.
- Résultat : `go test` ne touche jamais la base de l'application ni les données de démo.

## Lancer le projet sur Windows

**Prérequis** : Docker Desktop, Go 1.22+, Node 20+, Git. Pour un iPhone ou un téléphone Android : l'app Expo Go. Pour l'assistant IA : un compte sur la Claude Console.

**Premier clonage : les fichiers `.env`** (aucun n'est commité) :
1. **Clé de l'assistant IA** : crée une clé API dans la Claude Console (https://platform.claude.com, section API Keys). Copie ensuite le modèle et colle la clé après `ANTHROPIC_API_KEY=` :
   ```powershell
   Copy-Item backend\.env.example backend\.env
   ```
   Sans clé, l'application fonctionne normalement ; seul l'onglet Assistant affiche « L'assistant n'est pas configuré ».
2. **URL de l'API côté app** : copie `frontend/.env.example` en `frontend/.env` et règle `EXPO_PUBLIC_API_URL` :
   - web et émulateur iOS : `http://localhost:8080` ;
   - téléphone (Expo Go) : l'IP locale du PC, jamais `localhost` (voir plus bas).

   Cette IP change avec le réseau : mets `EXPO_PUBLIC_API_URL` à jour quand tu changes de Wi-Fi, puis relance Expo.

```powershell
.\start-demo.ps1 -Seed
```

`start-demo.ps1` démarre PostgreSQL (`docker compose up -d`), attend qu'il soit prêt, crée la base de test `app_test` si elle manque, puis ouvre deux fenêtres : l'API Go sur http://localhost:8080 et Expo. Avec `-Seed`, il charge aussi les données de démo. `.\seed-demo.ps1` seul recharge les 5 produits de démo (palettes, film étirable, cartons, gants, ruban adhésif) et leurs mouvements, sans créer de doublons.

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
│       ├── movement/         Mouvements et stock : handler, service, dépôt PostgreSQL, tests
│       ├── assistant/        Assistant IA : boucle de tool calling, outils, adaptateur Claude, tests
│       ├── config/           Chargement de backend/.env
│       └── dbtest/           Accès à la base de test app_test (TEST_DATABASE_URL)
├── frontend/                 App Expo (iOS, Android, web)
│   ├── app/                  Routes Expo Router (onglets, fiche produit)
│   ├── src/api/              Client HTTP, types générés, hooks React Query
│   ├── src/screens/          Écrans et leurs tests
│   ├── src/components/       Composants d'interface
│   ├── src/mocks/            API simulée (MSW) pour les tests
│   └── tailwind.config.js    Couleurs, polices, espacements
├── .claude/
│   ├── settings.json         Règle deny : lecture de backend/.env interdite
│   ├── agents/               Les 4 agents (test-writer, backend-go, frontend-react, code-reviewer)
│   └── commands/feature.md   Le pipeline /feature
├── docs/apprentissage.md     Plan d'apprentissage de Claude Code avec ce kit
├── docker-compose.yml        PostgreSQL
├── start-demo.ps1            Lance toute la démo
├── init-test-db.ps1          Crée la base de test app_test (idempotent)
├── seed-demo.ps1             Données de démo
└── CLAUDE.md                 Instructions du projet pour Claude Code
```
