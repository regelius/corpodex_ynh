# INDEX.md — Corpodex

## Initialisation

Lire AGENTS.md et STATUS.md, puis les documents nécessaires à la demande. Éviter les relectures et le chargement systématique des archives.

## Référentiel

| Document | Objet |
|---|---|
| AGENTS | Règles impératives |
| INDEX | Orientation documentaire |
| VISION | Objectifs et philosophie |
| DECISIONS | Arbitrages validés |
| SPECIFICATIONS | Exigences fonctionnelles |
| DESIGN | Graphisme et ergonomie |
| ARCHITECTURE | Socle technique |
| SECURITY | Sécurité et audits |
| BACKLOG | Travaux à réaliser |
| ROADMAP | Planification |
| STATUS | État actuel et reprise |
| CHANGELOG | Historique applicatif |
| RELEASE | Construction et livraison |
| LOG | Historique documentaire |

AGENTS.md se trouve à la racine ; les autres fichiers dans `docs/development/`.

## Documentation technique

- `README.md` : présentation et installation.
- `PACKAGE_SNAPSHOT.md` : paquet.
- `docs/CONSTRUCTION.md` : construction.
- `src/README.md` : sources.
- `src/docs/` : documentation technique et historique.
- `doc/` : documentation YunoHost.

## Archives

- `docs/` : recueils PDF ; recueils archivés référencés dans CHANGELOG.md.
- `docs/qualification-*/` : qualifications.
- `docs/history/` et `src/docs/history/` : historiques.
- `src/docs/evidence/` : preuves techniques.

Éléments retirés de l'arborescence courante, conservés à la révision historique :
- [Registre dev.14](https://github.com/regelius/corpodex_ynh/blob/b1d479addd98b9dfd842f847b2fe936a31726b49/src/docs/history/recette-etat_dev14.json) ; registre de référence dans DECISIONS.md.
- [Maquette V5](https://github.com/regelius/corpodex_ynh/blob/b1d479addd98b9dfd842f847b2fe936a31726b49/src/docs/reference/Corpodex_Bureau_Verre_Orbital_V5.html) et outils d'adaptation historiques : [integration.ts](https://github.com/regelius/corpodex_ynh/blob/b1d479addd98b9dfd842f847b2fe936a31726b49/src/web/integration.ts), [extra.css](https://github.com/regelius/corpodex_ynh/blob/b1d479addd98b9dfd842f847b2fe936a31726b49/src/web/extra.css), [adapt_v5.py](https://github.com/regelius/corpodex_ynh/blob/b1d479addd98b9dfd842f847b2fe936a31726b49/src/scripts/adapt_v5.py).

Les chemins cités dans les documents historiques relatifs à ces éléments renvoient à cette révision. Les décisions actuelles prévalent sur les archives. Maintenir cet index à jour et journaliser ses modifications dans LOG.md.
