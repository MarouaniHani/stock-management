---
description: Pipeline complet pour une fonctionnalité (contrat, tests, back Go, front React, vérification)
argument-hint: <description de la fonctionnalité>
---
Fonctionnalité à construire : $ARGUMENTS

Déroule ce pipeline dans l'ordre. Ne passe pas à une étape tant que la précédente n'est pas terminée.

1. **Contrat** : mets à jour api/openapi.yaml toi-même pour couvrir cette fonctionnalité. Montre-moi les changements et attends ma validation.
2. **Tests (rouge)** : délègue à l'agent `test-writer` l'écriture des tests back et front pour cette fonctionnalité.
3. **Back-end (vert)** : délègue à l'agent `backend-go` l'implémentation, jusqu'à ce que `go test ./...` passe.
4. **Front-end (vert)** : délègue à l'agent `frontend-react` l'implémentation, jusqu'à ce que `npx vitest run` et `npm run build` passent.
   Les étapes 3 et 4 sont indépendantes : tu peux lancer les deux agents en parallèle.
5. **Vérification** : redemande à `test-writer`, en mode vérification, de lancer toute la suite.

Pour finir, donne-moi un résumé court : ce qui a été fait, les résultats des tests, et ce qui reste éventuellement à faire.
