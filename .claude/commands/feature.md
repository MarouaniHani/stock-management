---
description: Pipeline complet pour une fonctionnalité (contrat, tests, back Go, front Expo, vérification, relecture)
argument-hint: <description de la fonctionnalité>
---
Fonctionnalité à construire : $ARGUMENTS

Déroule ce pipeline dans l'ordre. Ne passe pas à une étape tant que la précédente n'est pas terminée.

1. **Contrat** : mets à jour api/openapi.yaml toi-même pour couvrir cette fonctionnalité. Montre-moi les changements et attends ma validation.
2. **Tests (rouge)** : délègue à l'agent `test-writer` l'écriture des tests back et front pour cette fonctionnalité.
3. **Back-end (vert)** : délègue à l'agent `backend-go` l'implémentation, jusqu'à ce que `go test ./...` passe.
4. **Front-end (vert)** : délègue à l'agent `frontend-react` l'implémentation, jusqu'à ce que `npx tsc --noEmit`, `npx jest` et `npx expo export --platform web` passent.
   Les étapes 3 et 4 sont indépendantes : tu peux lancer les deux agents en parallèle.
5. **Vérification** : redemande à `test-writer`, en mode vérification, de lancer toute la suite.
6. **Relecture avant commit** : délègue à l'agent `code-reviewer` la relecture de tous les changements non commités.
   Chaque correction est renvoyée à l'agent concerné : `test-writer` pour les tests (et en premier si le contrat change),
   `backend-go` pour le Go, `frontend-react` pour le front Expo ; une modification du contrat passe par toi et par ma validation.
   Après les corrections, refais l'étape 5 puis l'étape 6, jusqu'à ce que `code-reviewer` réponde « OK pour commit ».
   Ne commite jamais avant ce feu vert.

Pour finir, donne-moi un résumé court : ce qui a été fait, les résultats des tests, et ce qui reste éventuellement à faire.
