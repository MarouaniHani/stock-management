# Projet : gestion de stock d'un dépôt (Go + React)

Réponds toujours en français.

## Organisation
- `api/openapi.yaml` : le contrat de l'API, source de vérité entre le back et le front.
- `backend/` : API Go (agent `backend-go`).
- `frontend/` : interface React + TypeScript (agent `frontend-react`).
- Les tests sont écrits en premier par l'agent `test-writer` (TDD).

## Lancer le projet (Windows / PowerShell)
```powershell
docker compose up -d                 # PostgreSQL sur le port 5432
cd backend;  go run ./cmd/api        # API sur http://localhost:8080
cd frontend; npm install; npm run dev  # Front sur http://localhost:5173
```
`DATABASE_URL=postgres://app:app@localhost:5432/app?sslmode=disable`

## Tests
- Back : `cd backend; go vet ./...; go test ./...`
- Front : `cd frontend; npx vitest run; npm run build`

## Règles communes
- Toute modification de l'API passe d'abord par api/openapi.yaml.
- Un agent qui implémente ne modifie jamais les tests. Si un test semble faux, il le signale.
- Petits changements, testés à chaque étape.
- Pour une nouvelle fonctionnalité, utiliser la commande `/feature`.
