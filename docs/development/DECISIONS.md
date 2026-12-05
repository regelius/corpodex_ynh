# DECISIONS.md — Corpodex

## 1. Gestion des décisions

Ce document conserve la mémoire des arbitrages fonctionnels, graphiques, techniques et organisationnels validés par le propriétaire du projet.

Chaque décision possède un identifiant unique et permanent. Une décision remplacée ou abandonnée reste conservée dans l'historique.

| Statut | Signification |
| --- | --- |
| Active | Décision validée et applicable |
| Remplacée | Décision supplantée par une nouvelle |
| Abandonnée | Décision explicitement annulée |
| À réexaminer | Décision nécessitant un arbitrage |

Une décision validée ne constitue pas une preuve de réalisation ou de réussite des tests.

## 2. Décisions historiques

Les décisions D01 à D211 sont conservées dans [src/docs/recette-etat.json](../../src/docs/recette-etat.json).

La nouvelle orientation définie depuis la v0.2.0 nécessite de réexaminer certaines exigences historiques. Aucune suppression de fonctionnalité ou annulation de décision ne peut être engagée sans validation du propriétaire.

## 3. Décisions depuis la v0.2.0

Registre consolidé et validé par le propriétaire le 5 décembre 2026. Cette date correspond à la formalisation du registre, et non nécessairement à la date initiale de chaque décision.

| ID | Décision | Statut |
| --- | --- | --- |
| D212 | Adoption du Répertoire comme interface principale. | Active |
| D213 | Abandon du Bureau virtuel, des fenêtres flottantes, du lanceur Orbital et du Kanban comme orientations de développement. | Active |
| D214 | L'annonce devient le point d'entrée principal du suivi des opportunités professionnelles. | Active |
| D215 | Simplification de la création d'une annonce et enrichissement progressif de sa fiche. | Active |
| D216 | Création minimale des sociétés, complétées ensuite selon les besoins. | Active |
| D217 | Organisation des fiches sociétés autour des annonces, interlocuteurs, échanges et notes. | Active |
| D218 | Création libre d'étiquettes, sans limite fonctionnelle prédéfinie. | Active |
| D219 | Identification facultative de la source d'une annonce : Internet, téléphone-recruteur ou téléphone-entreprise. | Active |
| D220 | Création d'un répertoire des recruteurs et possibilité de les noter. | Active |
| D221 | Priorité à la simplicité d'utilisation et aux besoins réels. | Active |
| D222 | Objectif prioritaire : atteindre rapidement une v1.0.0 stable. | Active |
| D223 | Dépôt GitHub unique : regelius/corpodex_ynh. | Active |
| D224 | Livraison obligatoire de versions compilées, publiées et installables via YunoHost. | Active |
| D225 | Autonomie d'exécution de l'agent, sans autonomie décisionnelle. | Active |
| D226 | Arrêt immédiat du développement en cas de blocage empêchant la livraison. | Active |
| D227 | Maintenance du référentiel documentaire par l'agent conformément à AGENTS.md. | Active |
| D228 | Audit exhaustif avant la qualification finale de la v1.0.0 et en cas d'évolution majeure affectant la sécurité ; contrôles proportionnés aux modifications pour les versions intermédiaires (SEC07). | Active |
| D229 | Suppression des modules historiques Chronos, Constellation, Agenda et Campagnes (FCT-001 à FCT-004), validée le 5 décembre 2026. | Active |
| D230 | Conservation des Statistiques avancées (FCT-005), validée le 5 décembre 2026. | Active |
| D231 | [AGENTS.md, §6 — règle documentaire](../../AGENTS.md#6-documentation), validée le 5 décembre 2026. | Active |

Les spécifications détaillées sont conservées dans les documents de référence correspondants. Voir également [VISION.md](VISION.md), [AGENTS.md](../../AGENTS.md) et [README.md](../../README.md).

## 4. Réexamen des décisions historiques

Les décisions historiques doivent être confrontées à [VISION.md](VISION.md) et aux décisions postérieures.

Les exigences incompatibles doivent être soumises au propriétaire pour arbitrage. Leur réexamen ne constitue ni une suppression automatique des fonctionnalités existantes ni une obligation de les réintégrer dans la nouvelle interface.

| Décision historique | Statut | Décision de remplacement |
| --- | --- | --- |
| D185 — Dépôts GitHub séparés | Remplacée | D223 — Dépôt GitHub unique |

Le réexamen des autres décisions historiques sera réalisé lors de la définition des spécifications concernées. Les arbitrages D229 et D230 fixent désormais le devenir de Chronos, Constellation, Agenda, Campagnes et Statistiques. Les exigences historiques propres aux quatre modules à retirer ne constituent plus des objectifs de développement ; leurs exigences transversales et les données existantes restent à préserver selon les spécifications en vigueur. Les autres fonctionnalités historiques restent à réexaminer.

## 5. Maintenance

Toute nouvelle décision validée doit être ajoutée au registre avec sa date, son contexte, son statut et, si nécessaire, les références des décisions qu'elle remplace.

Actualiser les documents concernés et [LOG.md](LOG.md). Ne jamais modifier rétroactivement le contenu d'une décision historique.
