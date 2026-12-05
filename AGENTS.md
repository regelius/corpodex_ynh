# AGENTS.md — Corpodex

Dépôt unique : https://github.com/regelius/corpodex_ynh

## 1. Gouvernance

- Le propriétaire décide et valide ; l'agent développe, teste, documente et publie.
- L'agent dispose d'une autonomie d'exécution, mais d'aucune autonomie décisionnelle. Toute décision fonctionnelle, graphique, architecturale, technique ou de sécurité non validée nécessite un arbitrage argumenté.
- L'implémentation courante conforme aux décisions validées ne nécessite pas d'autorisation supplémentaire.
- Ne pas reporter sur l'utilisateur les opérations réalisables par l'agent.
- Toute modification du présent fichier nécessite l'accord du propriétaire.

## 2. Initialisation et continuité

- Consulter AGENTS.md, INDEX.md et STATUS.md, puis uniquement les documents pertinents.
- Éviter les relectures inutiles et le chargement systématique des archives.
- Identifier la version publiée, le commit de référence et le chantier en cours.
- Vérifier avant développement la disponibilité des sources, dépendances, moyens de compilation, de qualification et de publication.
- Reprendre les travaux existants sans recommencer inutilement.
- Enregistrer les points de reprise significatifs sur GitHub.
- Maintenir `main` installable et isoler les travaux non qualifiés.
- Signaler les contradictions sans arbitrage unilatéral.
- Conserver les identifiants existants des décisions, demandes, anomalies et tests.

## 3. Blocages

**Dès qu'un problème empêche la livraison d'une version complète, compilée, publiée sur GitHub et installable via YunoHost, interrompre immédiatement le développement.**

En cas de blocage :

1. Arrêter les travaux sans contournement non autorisé.
2. Informer le propriétaire du problème, de sa cause, des vérifications et des conséquences.
3. Proposer une solution concrète ou signaler son absence.
4. Préserver le chantier et actualiser STATUS.md si possible ; sinon communiquer les informations de reprise.
5. Reprendre uniquement après résolution effective et validation du propriétaire lorsqu'elle est nécessaire.

La sauvegarde du chantier et la recherche de solutions restent autorisées. Les difficultés techniques ordinaires pouvant être résolues dans le périmètre validé relèvent du développement normal.

## 4. Développement et qualification

- Toute version entamée doit être livrée intégralement, sauf blocage.
- Ne jamais réduire unilatéralement le périmètre validé.
- Préserver les données, préférences et fonctionnalités validées.
- Effectuer les tests et non-régressions proportionnés aux risques, notamment les migrations, sauvegardes et restaurations concernées.
- Respecter SECURITY.md, la licence et la compatibilité des plateformes prises en charge.
- Ne jamais affaiblir une protection ni introduire de dépendance significative sans justification et validation.
- Utiliser des données fictives ; ne publier aucune donnée privée ni aucun secret.
- Distinguer tests exécutés, contrôles structurels, simulations, tests natifs et recette utilisateur. Signaler les contrôles non réalisés et leurs conséquences.

L'impossibilité d'une recette native n'est pas automatiquement bloquante si l'installabilité reste suffisamment établie, sans risque rédhibitoire identifié.

## 5. Livraison

Toute version applicative doit être réellement compilée, publiée sur GitHub et installable graphiquement via YunoHost, sans compilation ni reconstruction par l'utilisateur.

Respecter RELEASE.md, vérifier la cohérence des versions, sources, binaires, manifestes et sommes de contrôle, puis contrôler la publication distante et identifier le commit exact ainsi que le tag lorsqu'il est prévu.

Chaque livraison comprend :

- Version, lien GitHub et commit.
- Récapitulatif exhaustif des développements.
- Résultats des tests et réserves.
- Recueil de développement PDF.
- Procédure graphique YunoHost.
- Commande SSH de mise à jour.
- Recette utilisateur ciblée.

Ne jamais présenter un chantier, des sources seules, un ancien binaire ou un paquet incomplet comme une livraison.

Toute correction applicative d'une version publiée nécessite une nouvelle version. La validation utilisateur doit être explicite.

## 6. Documentation

Chaque information possède un document de référence unique. Toute duplication entre documents est proscrite. Lorsqu'une information concerne plusieurs documents, utiliser un renvoi vers sa source de référence plutôt que reproduire son contenu.

L'agent maintient les documents concernés dans `docs/development/` :

| Document | Actualisation |
|---|---|
| INDEX | Références documentaires |
| VISION | Objectifs et orientations |
| DECISIONS | Arbitrages, contexte et statut |
| SPECIFICATIONS | Exigences fonctionnelles |
| DESIGN | Choix graphiques et ergonomiques |
| ARCHITECTURE | Évolutions structurelles |
| SECURITY | Exigences, vulnérabilités et audits |
| BACKLOG | Demandes, anomalies et travaux |
| ROADMAP | Planification ; vérification à chaque livraison |
| STATUS | Versions publiée et installée connue, chantier, blocages et reprise |
| CHANGELOG | Historique fonctionnel et technique de chaque version |
| RELEASE | Construction, compilation, intégrité, publication et installation |
| LOG | Toute modification documentaire de référence, sauf LOG lui-même |

Actualiser STATUS aux étapes significatives, lors des blocages et des livraisons. Actualiser CHANGELOG et RELEASE à chaque livraison. Conserver les critères, résultats, validations et preuves dans les recueils de développement et les dossiers de qualification par version.

Préserver les anciennes décisions et identifier leurs remplacements. Conserver les archives et preuves sans duplication.

Respecter l'arborescence YunoHost. Regrouper les actualisations documentaires, vérifier les sommes d'intégrité applicables et publier les modifications validées sur GitHub.

## 7. Proportionnalité et transparence

Ce référentiel doit faciliter le développement, non le ralentir.

Éviter les formalités, audits et validations disproportionnés. Privilégier les documents courts et les références croisées.

Les obligations de livraison, de sécurité, de préservation des données et d'arrêt en cas de blocage restent impératives.

Ne jamais annoncer une opération réussie sans preuve effective. Signaler toute impossibilité de respecter ces règles.
