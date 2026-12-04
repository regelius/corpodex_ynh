# Corpodex 0.1.1 — sources de l'application

Répertoire `src` du dépôt YunoHost unifié. Se reporter au README de la racine pour la distribution. Documentation complète et historique dans `docs`, tests dans `tests`, scripts de construction dans `scripts`. Le fichier `docs/history/README_dev14.md` conserve la notice dev.14 originale. Le fichier `docs/RAPPORT_ETAT.md` est le rapport actuel.

`web/app.ts` est la source active ; `web/app.js` est le fichier embarqué généré par TypeScript 5.8.3. Les références V5 et les outils d'adaptation initiaux sont historiques et ne doivent pas être utilisés pour régénérer le projet actuel. `web/integration.ts` n'est pas un point d'entrée de compilation.

Go 1.27.4, modernc.org/sqlite v1.63.0, x/crypto v0.59.0, licence AGPL-3.0. Les tests de migration du binaire exact dev.14 utilisent `fixtures/dev14`, jamais `assets/`. Voir `../docs/CONSTRUCTION.md` pour les étapes et limites.
