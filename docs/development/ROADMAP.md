# ROADMAP.md — Corpodex

## 1. Objectif

Atteindre une version 1.0.0 stable, sécurisée, cohérente et pleinement utilisable au quotidien.

La feuille de route s'inscrit dans les orientations définies dans VISION.md et les décisions validées dans DECISIONS.md.

## 2. Principes de planification

- Privilégier les besoins identifiés lors de l'utilisation réelle.
- Favoriser les versions de taille raisonnable et rapidement testables.
- Ne pas multiplier les fonctionnalités sans nécessité.
- Préserver les données et fonctionnalités validées.
- Soumettre au propriétaire le périmètre de chaque nouvelle version.

Toute version planifiée doit aboutir à une livraison conforme à AGENTS.md.

## 3. Trajectoire vers la v1.0.0

### Phase 1 — Simplification

- Retrait de Chronos.
- Retrait de Constellation.
- Retrait de l'Agenda.
- Retrait des Campagnes.
- Conservation des Statistiques.
- Préservation des données historiques et des fonctionnalités transversales utiles au Répertoire.

Références : FCT-001 à FCT-005, D229 et D230.

### Phase 2 — Consolidation fonctionnelle

- Correction des anomalies constatées en utilisation réelle.
- Amélioration des parcours de saisie et de consultation.
- Harmonisation des fonctionnalités existantes.
- Vérification de la cohérence des données et des préférences.
- Stabilisation du périmètre fonctionnel.

### Phase 3 — Qualification

- Tests fonctionnels et de non-régression.
- Audit technique et de sécurité exhaustif.
- Vérification des dépendances.
- Qualification des installations et mises à jour YunoHost.
- Qualification AMD64 et ARM64.
- Vérification des sauvegardes, restaurations et migrations.
- Corrections des anomalies identifiées.

### Phase 4 — Version 1.0.0

Publication de la première version stable après qualification et validation explicite du propriétaire.

La v1.0.0 doit constituer une base pérenne pour les évolutions futures.

## 4. Après la v1.0.0

Les évolutions sont guidées par les retours d'utilisation, les besoins validés, les corrections d'anomalies et les exigences de maintenance et de sécurité.

Aucune extension fonctionnelle majeure n'est considérée comme acquise par défaut.

## 5. Gestion des versions

Chaque version planifiée précise :

- Son numéro.
- Son objectif.
- Son périmètre.
- Les références du backlog concernées.
- Les critères de qualification.

La planification ne constitue pas une preuve de réalisation.

## 6. Maintenance

La feuille de route est actualisée à chaque évolution validée de la planification et vérifiée lors de chaque livraison.

L'état réel des travaux relève de STATUS.md, les tâches détaillées de BACKLOG.md et les versions livrées de CHANGELOG.md.

Toute modification est historisée dans LOG.md.
