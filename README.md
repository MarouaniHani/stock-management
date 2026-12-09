# Kit : pipeline d'agents Claude Code (Go + Expo / React Native)

Trois agents travaillent en TDD, et la commande `/feature` les enchaîne :

```
/feature "..."
   1. Contrat     → api/openapi.yaml (Claude principal, tu valides)
   2. Tests       → test-writer      (tests rouges)
   3. Back-end    → backend-go       (go test au vert)    ┐ en parallèle
   4. Front-end   → frontend-react   (tsc + jest + export) ┘
   5. Vérif       → test-writer      (toute la suite)
```

## Prérequis (Windows)
- Go 1.22+, Node 20+, Docker Desktop, Git
- Pour tester sur téléphone : l'app Expo Go (iOS / Android) ; sinon un émulateur Android ou le navigateur
- Claude Code : `npm install -g @anthropic-ai/claude-code`, puis `claude` pour te connecter

## Plan de la journée

### Matin : les bases de Claude Code (environ 1 h 30)
1. Dézippe ce kit, fais `git init`, puis lance `claude` dans le dossier.
2. Demande-lui : « Explique-moi ce projet ». Il lit CLAUDE.md tout seul.
3. Essaie les commandes `/help`, `/agents` (tu dois voir les 3 agents), `/clear` et `/cost`.
4. Apprends **Shift+Tab** (mode plan, puis acceptation automatique) et **Échap** (interrompre).
5. Fais un commit avant chaque gros changement : c'est ton bouton « annuler ».

### Fin de matinée : un agent à la fois (environ 1 h 30)
1. « Utilise l'agent test-writer pour écrire les tests back du endpoint GET /products. »
   Lis les tests : sont-ils bons ? Lance `go test` pour les voir échouer.
2. « Utilise l'agent backend-go pour faire passer ces tests. »
3. Ouvre `.claude/agents/backend-go.md` et change une règle (par exemple, passer à chi), puis recommence. C'est en modifiant le prompt d'un agent que tu comprends comment il fonctionne.

### Après-midi : le pipeline complet (environ 2 h)
1. `/feature Gestion du stock : produits, entrées et sorties, stock actuel et alertes de seuil (voir openapi.yaml)`
2. Observe les délégations aux agents, puis lance l'app (voir CLAUDE.md) et teste-la dans le navigateur (`w`) ou sur ton téléphone avec Expo Go (QR code).
3. Ajoute une 2e fonctionnalité de ton choix, par exemple : `/feature Filtrer l'historique des mouvements par période (dates de début et de fin)`

### Fin de journée : crée ton propre agent (environ 1 h)
Avec `/agents` → « Create new agent », crée par exemple :
- `code-reviewer` : relit le diff (`git diff`) et signale les problèmes, sans rien modifier (outils : Read, Grep, Glob, Bash).
- Ajoute-le comme étape 6 dans `.claude/commands/feature.md`.

Si tu as fait tout ça, tu sais utiliser Claude Code, créer des agents et les orchestrer.

## Les 5 règles d'or
1. **La description de l'agent** décide quand Claude l'utilise : sois précis.
2. **Un périmètre par agent** (dossier, droits) : moins de conflits, de meilleurs résultats.
3. **Le contrat d'abord** (OpenAPI) : le back et le front ne se contredisent pas.
4. **L'agent qui code ne touche pas aux tests** : sinon, il « triche » pour les faire passer.
5. **Chaque agent vérifie lui-même** (go test ; tsc, jest, export web) avant de rendre la main.
