# INDEX.md — Corpodex

Dépôt de référence : https://github.com/regelius/corpodex_ynh

## 1. Initialisation

Avant toute intervention sur Corpodex, consulter :

1. [AGENTS.md](../../AGENTS.md) — Règles impératives de développement.
2. [INDEX.md](INDEX.md) — Organisation documentaire.
3. `STATUS.md` — État actuel du projet (en attente de création).
4. Les documents directement concernés par la demande.

Ne pas charger systématiquement l'ensemble de la documentation et des archives. Pendant la mise en place du référentiel, les documents en attente de création ne constituent pas des sources de référence disponibles.

## 2. Documents de référence

Les documents suivants se trouvent dans `docs/development/`, à l'exception d'`AGENTS.md`, situé à la racine du dépôt.

| Document | Objet | État |
| --- | --- | --- |
| [AGENTS.md](../../AGENTS.md) | Règles de développement | Validé |
| [INDEX.md](INDEX.md) | Index documentaire | Validé |
| [VISION.md](VISION.md) | Objectifs et philosophie | Validé |
| [DECISIONS.md](DECISIONS.md) | Historique des décisions | Validé |
| [SPECIFICATIONS.md](SPECIFICATIONS.md) | Cahier des charges vivant | Validé |
| [DESIGN.md](DESIGN.md) | Identité graphique et ergonomie | Validé |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Architecture technique | Validé |
| [SECURITY.md](SECURITY.md) | Sécurité et suivi des audits | Validé |
| [BACKLOG.md](BACKLOG.md) | Demandes, anomalies et améliorations | Validé |
| [ROADMAP.md](ROADMAP.md) | Feuille de route | Validé |
| `STATUS.md` | État du chantier et point de reprise | À créer |
| `CHANGELOG.md` | Historique des versions | À créer |
| `TESTS.md` | Qualification et recette | À créer |
| `RELEASE.md` | Procédure de livraison | À créer |
| [LOG.md](LOG.md) | Historique documentaire | Initialisé, contenu de référence à valider |

## 3. Documents à consulter selon la tâche

| Nature de la tâche | Documents complémentaires |
| --- | --- |
| Nouvelle fonctionnalité | VISION, SPECIFICATIONS, DECISIONS, BACKLOG |
| Correction de bug | BACKLOG, SPECIFICATIONS, TESTS |
| Évolution graphique | DESIGN, SPECIFICATIONS, DECISIONS |
| Évolution technique | ARCHITECTURE, SECURITY, DECISIONS |
| Audit de sécurité | SECURITY, ARCHITECTURE, TESTS |
| Planification | VISION, ROADMAP, BACKLOG |
| Reprise du développement | STATUS, BACKLOG, DECISIONS |
| Livraison | RELEASE, TESTS, CHANGELOG |

Adapter la lecture au périmètre réel de la demande.

## 4. Documentation technique existante

| Chemin | Objet |
| --- | --- |
| [README.md](../../README.md) | Présentation et installation |
| [PACKAGE_SNAPSHOT.md](../../PACKAGE_SNAPSHOT.md) | Description du paquet |
| [docs/CONSTRUCTION.md](../CONSTRUCTION.md) | Construction et qualification |
| [src/README.md](../../src/README.md) | Organisation des sources |
| [src/docs/FORMAT_ARCHIVE.md](../../src/docs/FORMAT_ARCHIVE.md) | Format des archives |
| [src/docs/GUIDE_ESSAIS.md](../../src/docs/GUIDE_ESSAIS.md) | Guide historique des essais |
| [src/docs/reference/](../../src/docs/reference/) | Références graphiques historiques |
| [doc/](../../doc/) | Documentation native YunoHost |

Les documents historiques ne prévalent pas sur les décisions actuellement validées.

## 5. Archives et preuves

| Chemin | Contenu |
| --- | --- |
| [docs/](../) | Recueils de développement PDF |
| `docs/qualification-*/` | Résultats de qualification par version |
| [docs/history/](../history/) | Historique du packaging |
| [src/docs/history/](../../src/docs/history/) | Historique du développement |
| [src/docs/evidence/](../../src/docs/evidence/) | Preuves techniques historiques |

Consulter les archives uniquement lorsque la tâche le nécessite.

## 6. Maintenance

Maintenir cet index à jour lors de toute évolution de l'organisation documentaire. Historiser ses modifications dans [LOG.md](LOG.md).

Ne pas dupliquer dans cet index le contenu des documents référencés.
