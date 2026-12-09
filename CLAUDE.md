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
- Front : `cd frontend; npx tsc --noEmit; npx jest; npx expo export --platform web`

## Règles communes
- Toute modification de l'API passe d'abord par api/openapi.yaml.
- Un agent qui implémente ne modifie jamais les tests. Si un test semble faux, il le signale.
- Petits changements, testés à chaque étape.
- Pour une nouvelle fonctionnalité, utiliser la commande `/feature`.
