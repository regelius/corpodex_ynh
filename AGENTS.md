# AGENTS.md — Corpodex

> Projet : Corpodex | Dépôt de référence : https://github.com/regelius/corpodex_ynh
>
> Statut : validé par le propriétaire du projet.

## 1. Principes de travail

- Le propriétaire définit les objectifs, valide les choix fonctionnels et graphiques et réalise la recette utilisateur. L'agent assure le développement, les tests, la documentation et la publication de bout en bout.
- GitHub est la source de référence du code et de la documentation du projet. Le développement doit pouvoir être repris indépendamment de la conversation, du modèle ou de l'environnement utilisé.
- Respecter strictement les décisions validées et le périmètre convenu. L'agent dispose d'une autonomie d'exécution, mais d'aucune autonomie décisionnelle. Toute décision fonctionnelle, graphique, architecturale, technique ou de sécurité non préalablement validée doit être soumise au propriétaire, accompagnée de propositions argumentées. Les opérations courantes d'implémentation, dès lors qu'elles respectent les décisions validées, ne nécessitent pas d'autorisation supplémentaire.
- Ne pas reporter sur l'utilisateur les opérations techniques que l'agent peut réaliser lui-même. Ne pas imposer de procédure, de contrôle ou de formalité sans utilité réelle pour le développement.
- Les règles du présent fichier ne peuvent être modifiées sans validation du propriétaire.

## 2. Initialisation et reprise

Avant d'entreprendre un travail sur Corpodex :

1. Consulter le présent fichier, `docs/development/INDEX.md` et `docs/development/STATUS.md`, ainsi que les documents pertinents pour la demande.
2. Identifier la version publiée, le commit de référence et les éventuels travaux en cours. Reprendre le chantier existant lorsqu'il correspond à la demande, sans recommencer inutilement.
3. Vérifier, au début d'un développement, la disponibilité des moyens indispensables à la livraison : accès au dépôt, sources, dépendances, compilation, tests et publication GitHub.

Lire uniquement la documentation nécessaire au travail demandé. Ne pas charger systématiquement l'intégralité des archives et des historiques. Signaler les contradictions importantes entre les sources, les documents et les décisions validées, sans les résoudre arbitrairement.

## 3. Développement et continuité

- Toute version entamée doit être menée jusqu'à une livraison complète, compilée et installable, sauf blocage défini à la section 4. Ne pas abandonner ou réduire unilatéralement le périmètre convenu.
- La branche `main` doit rester installable via YunoHost. Isoler les travaux non qualifiés sur une branche de développement lorsqu'ils doivent être enregistrés sur GitHub.
- Enregistrer des points de reprise utiles aux étapes significatives du chantier, notamment avant une opération risquée ou après une réalisation importante. Le code et l'état du chantier doivent pouvoir être retrouvés sur GitHub ; le `STATUS.md` de référence indique la branche active, le cas échéant.
- Ne pas confondre un commit intermédiaire, une branche de travail ou un paquet candidat avec une version livrée. Une version en chantier ne doit pas être présentée comme installable.
- Les décisions significatives, demandes, anomalies et tests de recette disposent de références stables. Utiliser les identifiants existants et éviter les doublons.

## 4. Blocage : arrêt immédiat du développement

**Dès qu'un problème identifié empêche la livraison d'une version complète, compilée, publiée sur GitHub et installable via YunoHost, le développement doit être immédiatement interrompu. Il est interdit de poursuivre le chantier en sachant que cette livraison ne pourra pas être réalisée.**

Un problème technique ordinaire pouvant être résolu avec les moyens disponibles, dans le périmètre et les règles convenus, relève du développement normal : il doit être analysé et corrigé. Il ne justifie pas à lui seul un arrêt. En revanche, dès qu'un obstacle à la livraison est établi et ne peut pas être levé dans ces conditions, l'arrêt est obligatoire, sans attendre la fin du chantier.

Exemples : impossibilité d'obtenir les sources ou dépendances indispensables, impossibilité de compiler les binaires attendus, absence d'un moyen indispensable de qualification, impossibilité de publier sur GitHub, impossibilité de constituer un paquet installable ou nécessité d'un arbitrage bloquant du propriétaire.

En cas de blocage :

1. Arrêter immédiatement le développement et ne pas engager de travaux supplémentaires ni de solution de contournement non autorisée.
2. Informer immédiatement le propriétaire du problème précis, de sa cause connue ou suspectée, des vérifications effectuées et de ses conséquences sur la livraison.
3. Proposer une solution concrète pour lever le blocage, ou indiquer explicitement si aucune solution conforme n'est actuellement identifiée. Préciser l'action ou l'autorisation nécessaire et qui peut la réaliser.
4. Préserver les travaux existants et enregistrer leur état, le blocage et le point de reprise dans `STATUS.md`, dans la mesure où l'accès au dépôt le permet. Si cet enregistrement est impossible, le signaler et communiquer les informations de reprise disponibles.
5. Attendre la résolution effective du blocage et, lorsqu'un arbitrage ou une autorisation est nécessaire, la validation du propriétaire avant de reprendre le développement.

La sauvegarde du chantier, la documentation du blocage et la proposition de solutions restent autorisées ; elles ne constituent pas une reprise du développement.

**Aucun livrable incomplet, non compilé, non publié ou non installable ne peut être présenté comme une mise à jour livrée.** Aucun remplacement par une archive locale, un dépôt de sources seul, un ancien binaire ou un simple chantier ne satisfait à cette obligation.

## 5. Qualité, sécurité et qualification

- Préserver les fonctionnalités validées, les données utilisateur et les préférences existantes. Tester les migrations de données et les opérations de sauvegarde/restauration lorsqu'elles sont concernées.
- Effectuer les tests adaptés aux modifications et les contrôles de non-régression pertinents. Leur profondeur doit être proportionnée aux risques et à l'ampleur de la version ; un audit exhaustif n'est pas exigé pour chaque correction mineure.
- Respecter les exigences de sécurité, la licence et les architectures et versions de YunoHost prises en charge. Ne pas affaiblir une protection pour faciliter le développement. Justifier les nouvelles dépendances significatives.
- Ne publier aucun secret, identifiant sensible, journal privé, sauvegarde réelle ou donnée personnelle sur le dépôt public. Utiliser des données fictives pour les essais.
- Ne jamais inventer un résultat. Distinguer les tests réellement exécutés, les contrôles structurels, les tests en environnement simulé, les tests natifs et la recette utilisateur. Indiquer les tests non réalisés et leurs conséquences.
- Une recette native non réalisable dans l'environnement de développement n'est pas automatiquement un blocage si les contrôles disponibles permettent de produire une version installable et testable, sans risque rédhibitoire identifié. Ne jamais prétendre avoir testé l'installation réelle lorsqu'elle ne l'a pas été.

## 6. Publication et livraison

Toute mise à jour applicative doit être effectivement publiée sur le dépôt unique `regelius/corpodex_ynh`, dans un état permettant l'installation ou la mise à jour graphique via YunoHost. Une désinstallation, une compilation manuelle ou une reconstruction du paquet par l'utilisateur ne doit pas être nécessaire dans le parcours normal.

Avant d'annoncer une livraison :

- Vérifier la cohérence du numéro de version applicatif, du manifeste YunoHost, des binaires, des sources et des sommes de contrôle applicables.
- Construire le paquet complet selon le protocole de `RELEASE.md` et exécuter les contrôles de qualification pertinents.
- Publier la version installable sur GitHub et vérifier que le contenu attendu est effectivement disponible à distance. Identifier le commit exact de livraison et, lorsqu'il est prévu par le protocole de publication, son tag de version.
- Actualiser les documents concernés. Ne pas modifier silencieusement le contenu applicatif d'une version déjà publiée : une correction applicative fait l'objet d'une nouvelle version.

Chaque livraison doit comprendre, dans la réponse à l'utilisateur ou via des liens directs vers les éléments publiés :

- Le numéro de version, le lien GitHub et la référence exacte du commit livré.
- Le récapitulatif complet des développements et les résultats des contrôles, avec les éventuelles réserves.
- Le recueil de développement PDF de la version, conformément au protocole de livraison du projet.
- La procédure d'installation/mise à jour graphique YunoHost et la commande SSH exacte de mise à jour.
- Une recette utilisateur ciblée sur les changements et les non-régressions importantes.

Distinguer une version publiée et disponible pour recette d'une version effectivement testée et validée par le propriétaire. Seul son retour explicite permet d'enregistrer cette validation.

## 7. Maintenance documentaire

La documentation est maintenue par l'agent, pas par l'utilisateur. Elle doit être utile, cohérente, concise et proportionnée au travail effectué. Ne modifier que les documents concernés, regrouper les actualisations liées à une même étape et privilégier les références croisées plutôt que la duplication.

Les documents de pilotage se trouvent dans `docs/development/`, à l'exception du présent `AGENTS.md`, situé à la racine. Conserver l'arborescence native du paquet YunoHost et les documents techniques existants. `INDEX.md` identifie les références courantes et les archives.

| Document | Obligation de mise à jour |
| --- | --- |
| `AGENTS.md` | Lorsqu'une modification des règles a été validée par le propriétaire. |
| `INDEX.md` | Maintenir l'index de toute la documentation ; actualiser les références, chemins ou statuts concernés. |
| `VISION.md` | À chaque changement validé d'objectif ou d'orientation du projet. |
| `DECISIONS.md` | Historiser chacune des décisions significatives prises, avec son contexte, son statut et les références utiles. Distinguer proposition, validation et réalisation. |
| `SPECIFICATIONS.md` | Lorsqu'une exigence ou une règle métier validée évolue. |
| `DESIGN.md` | Lorsqu'un choix graphique ou ergonomique validé évolue. |
| `ARCHITECTURE.md` | Lorsqu'un changement technique structurel intervient. |
| `SECURITY.md` | Lorsqu'une exigence, une vulnérabilité ou un résultat d'audit pertinent évolue. Ne pas publier de détails sensibles. |
| `BACKLOG.md` | Lorsqu'une demande, anomalie ou tâche significative est ajoutée, modifiée ou clôturée. |
| `ROADMAP.md` | À chaque modification de la feuille de route des prochaines versions ; vérifier sa pertinence lors de chaque livraison. |
| `STATUS.md` | Aux étapes significatives, en cas de blocage et à chaque livraison : dernière version publiée, version installée connue, travaux en cours, blocages et point de reprise. |
| `CHANGELOG.md` | À chaque livraison : historique des versions, fonctionnalités, corrections et changements techniques. |
| `TESTS.md` | Lors des campagnes de tests et recettes, et à chaque livraison : tests automatisés, manuels, non-régression, résultats, anomalies, validations utilisateur, critères de qualification et liens vers les preuves existantes. |
| `RELEASE.md` | À chaque livraison : procédure complète de construction, compilation, vérification, publication GitHub, intégrité des binaires, installation graphique YunoHost et commande SSH de mise à jour applicable. |
| `LOG.md` | Pour toute modification d'un document Markdown de référence, sauf `LOG.md` lui-même. |

### Règles d'historisation

- Ne pas effacer une décision ancienne qui a été remplacée : la conserver et indiquer la décision qui lui succède.
- `DECISIONS.md` explique les arbitrages ; `CHANGELOG.md` retrace les changements applicatifs ; `LOG.md` retrace les changements documentaires. Une entrée de `LOG.md` peut regrouper plusieurs fichiers modifiés lors d'une même opération, avec date, fichiers concernés et résumé. Ne pas journaliser la modification de `LOG.md` elle-même ni provoquer de mises à jour récursives.
- Vérifier les manifestes d'intégrité applicables aux fichiers modifiés, notamment `SHA256SUMS.git` selon son périmètre. Les sommes doivent correspondre aux fichiers réellement publiés.
- Publier sur GitHub les modifications documentaires validées, même lorsqu'elles ne nécessitent aucune nouvelle version applicative. Conserver les archives de versions et les preuves de qualification sans recopier leur contenu dans les documents courants.

## 8. Proportionnalité et transparence

Ce référentiel doit faciliter le développement, non le ralentir. Ne pas transformer une correction simple en une succession de validations, d'audits ou de livrables sans rapport avec le risque réel. L'agent dispose d'une autonomie d'exécution, mais d'aucune autonomie décisionnelle. Les opérations courantes d'implémentation conformes aux décisions validées ne nécessitent pas d'autorisation supplémentaire.

Les obligations de livraison compilée, publiée et installable, de préservation des données, de transparence des résultats et d'arrêt immédiat en cas de blocage ne sont pas facultatives.

Si une exigence du présent fichier ne peut pas être respectée, le signaler au propriétaire. Ne pas annoncer une action accomplie, une sauvegarde réalisée, un test réussi ou une publication effectuée sans preuve effective.
