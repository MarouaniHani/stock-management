# Projet : gestion de stock d'un dépôt (Go + Expo)

Réponds toujours en français.

## Organisation
- `api/openapi.yaml` : le contrat de l'API, source de vérité entre le back et le front.
- `backend/` : API Go (agent `backend-go`).
- `frontend/` : application Expo (React Native + TypeScript) pour iOS, Android et web (agent `frontend-react`).
- Les tests sont écrits en premier par l'agent `test-writer` (TDD).

## Lancer le projet (Windows / PowerShell)
Raccourci démo : `.\start-demo.ps1 -Seed` (PostgreSQL, API et Expo dans des fenêtres séparées, plus les données de démo) ; `.\seed-demo.ps1` seul recharge les 5 produits de démo (sans doublon).
```powershell
docker compose up -d                 # PostgreSQL sur le port 5432
cd backend;  go run ./cmd/api        # API sur http://localhost:8080
cd frontend; npm install; npx expo start  # Metro : w = web (http://localhost:8081), a = Android, i = iOS, QR code = Expo Go
cd frontend; npx expo start --web         # web uniquement
```
`DATABASE_URL=postgres://app:app@localhost:5432/app?sslmode=disable`

URL de l'API côté front : `EXPO_PUBLIC_API_URL` dans `frontend/.env` (modèle : `frontend/.env.example`).
- web et émulateur iOS : `http://localhost:8080` ; émulateur Android : `http://10.0.2.2:8080` ;
- téléphone physique : l'IP locale du PC (voir `ipconfig`, ex. `http://192.168.1.20:8080`), jamais `localhost`. PC et téléphone sur le même Wi-Fi, et le pare-feu Windows doit autoriser le port 8080.

## Tests
- Back : `cd backend; go vet ./...; go test ./...`
- Tests d'intégration PostgreSQL : base séparée `app_test` (créée par `.\init-test-db.ps1`, appelé aussi par `start-demo.ps1`), désignée par
  `TEST_DATABASE_URL=postgres://app:app@localhost:5432/app_test?sslmode=disable`. Sans cette variable, ils sont ignorés.
  Ils ne lisent jamais `DATABASE_URL` et passent par `dbtest.URL(t)` (`backend/internal/dbtest`), qui refuse toute base dont le nom ne finit pas par `_test` : `go test` ne touche jamais la base `app` de l'application ni les données de démo.
- Front : `cd frontend; npx tsc --noEmit; npx jest; npx expo export --platform web`

## Règles communes
- Toute modification de l'API passe d'abord par api/openapi.yaml.
- Un agent qui implémente ne modifie jamais les tests. Si un test semble faux, il le signale.
- Petits changements, testés à chaque étape.
- Pour une nouvelle fonctionnalité, utiliser la commande `/feature`.
