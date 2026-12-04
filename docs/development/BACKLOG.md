# BACKLOG.md — Corpodex

## 1. Objet

Le backlog centralise les demandes d'évolution, anomalies, améliorations et travaux techniques identifiés.

Il constitue la référence des travaux restant à réaliser.

L'inscription d'une proposition dans le backlog ne vaut pas autorisation de développement.

## 2. Identification

Chaque élément possède un identifiant unique et permanent.

| Préfixe | Nature |
|---|---|
| FCT | Nouvelle fonctionnalité |
| IMP | Amélioration |
| BUG | Anomalie |
| SEC | Vulnérabilité |
| TECH | Travail technique |
| DOC | Documentation |
| QUAL | Qualification et recette |

## 3. Informations de suivi

Chaque élément comporte les informations utiles parmi les suivantes :

- Identifiant et description.
- Date d'inscription.
- Origine de la demande.
- Priorité.
- Statut.
- Décision associée, le cas échéant.
- Version cible, si définie.
- Version de réalisation.
- Résultat de la validation.

## 4. Statuts

| Statut | Signification |
|---|---|
| À arbitrer | Proposition nécessitant une décision |
| Validé | Travail autorisé |
| Planifié | Affecté à une version |
| En cours | Développement engagé |
| Bloqué | Obstacle empêchant la réalisation |
| À tester | Réalisé, en attente de recette |
| Terminé | Réalisé et validé |
| Abandonné | Annulé par décision du propriétaire |
| À réaliser | Contrôle de qualification restant à exécuter |
| À vérifier | Point nécessitant une vérification |

## 5. Priorités

| Priorité | Signification |
|---|---|
| P0 | Blocage critique |
| P1 | Important |
| P2 | Normal |
| P3 | Secondaire |

Les priorités de développement et les affectations aux versions sont validées par le propriétaire.

## 6. Backlog initial

Registre initial validé le 5 décembre 2026.

### Travaux de qualification identifiés

| ID | Travail | Statut |
|---|---|---|
| QUAL-001 | Qualification native YunoHost | À réaliser |
| QUAL-002 | Qualification de l'exécution ARM64 | À réaliser |
| QUAL-003 | Audit exhaustif de sécurité avant la v1.0.0, conformément à D228 | Validé |
| QUAL-004 | Vérification de la conservation des préférences serveur entre appareils | À vérifier |
| TECH-001 | Vérification indépendante des dépendances et de leur intégrité | À vérifier |
| TECH-002 | Vérification de la cohérence du manifeste SHA256SUMS.git | À vérifier |

### Devenir des fonctionnalités historiques

| ID | Fonctionnalité | Décision validée | Statut |
|---|---|---|---|
| FCT-001 | Chronos | À supprimer (D229) | Validé |
| FCT-002 | Constellation | À supprimer (D229) | Validé |
| FCT-003 | Agenda | À supprimer (D229) | Validé |
| FCT-004 | Campagnes | À supprimer (D229) | Validé |
| FCT-005 | Statistiques avancées | À conserver (D230) | Validé |

Les quatre suppressions sont des travaux à planifier, non des travaux déjà réalisés. La conservation des Statistiques n'impose pas de refonte. Les données existantes et les fonctions transversales du Répertoire, notamment la chronologie et les échanges planifiés, doivent être préservées conformément aux exigences validées. Le périmètre technique de retrait et les versions cibles restent à définir.

## 7. Règles de gestion

Toute demande significative doit être enregistrée, y compris lorsqu'elle est reportée à une version ultérieure.

Les travaux réalisés restent dans l'historique avec leur version de réalisation.

Un travail ne peut être considéré comme terminé avant sa validation.

Les blocages sont également enregistrés dans STATUS.md.

Les travaux planifiés alimentent ROADMAP.md. Les développements livrés alimentent CHANGELOG.md.

Ne pas transformer le backlog en liste exhaustive de micro-tâches techniques.

## 8. Maintenance

Le backlog est maintenu par l'agent à chaque évolution du projet.

Toute modification est historisée dans LOG.md.
