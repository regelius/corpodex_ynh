# Corpodex 0.2.0 — sources de l'application

`web/repertoire.html`, `web/repertoire.css`, `web/repertoire.js` : interface Répertoire validée (V5), sans données de démonstration ; API authentifiées et données serveur. `internal/store/repertoire.go` : opérations composées transactionnelles. L'ancienne interface reste accessible via `?legacy=1` pour les outils avancés et les données héritées. Les paragraphes historiques ci-dessous décrivent le moteur conservé de la 0.1.1.


Répertoire `src` du dépôt YunoHost unifié. Se reporter au README de la racine pour la distribution. Documentation complète et historique dans `docs`, tests dans `tests`, scripts de construction dans `scripts`. Le fichier `docs/history/README_dev14.md` conserve la notice dev.14 originale. Le fichier `docs/RAPPORT_ETAT.md` est le rapport actuel.

`web/app.ts` est la source active ; `web/app.js` est le fichier embarqué généré par TypeScript 5.8.3. Les références V5 et les outils d'adaptation initiaux sont historiques et ne doivent pas être utilisés pour régénérer le projet actuel. `web/integration.ts` n'est pas un point d'entrée de compilation.

Go 1.27.4, modernc.org/sqlite v1.63.0, x/crypto v0.59.0, licence AGPL-3.0. Les tests de migration du binaire exact dev.14 utilisent `fixtures/dev14`, jamais `assets/`. Voir `../docs/CONSTRUCTION.md` pour les étapes et limites.
