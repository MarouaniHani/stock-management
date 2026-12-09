# Frontend Expo (gestion de stock)

Voir le CLAUDE.md à la racine du dépôt pour lancer le projet.

- `npx expo start` (w = web, a = Android, i = iOS)
- Tests : `npx tsc --noEmit; npx jest; npx expo export --platform web`
- Types de l'API : `npx openapi-typescript ../api/openapi.yaml -o src/api/schema.ts`
