# SPECIFICATIONS.md — Corpodex

## SPEC01 — Organisation générale

L'interface principale de Corpodex repose sur cinq espaces :

- Accueil.
- Annonces.
- Sociétés.
- Recruteurs.
- Chronologie.

L'accueil présente une synthèse de l'activité, des candidatures, des dernières annonces, des derniers échanges et des prochaines échéances.

Les différentes entités sont liées entre elles et accessibles depuis leur contexte d'utilisation.

## SPEC02 — Annonces

L'annonce constitue le point d'entrée principal du suivi des opportunités professionnelles.

Sa création repose sur les informations suivantes :

- Titre du poste.
- Société.
- Texte intégral de l'annonce.
- Date de publication facultative.
- Date de candidature facultative.
- Source facultative.

La société est créée ou réutilisée automatiquement. Une candidature est associée lorsqu'une date de candidature est renseignée.

La provenance peut être Internet, un appel téléphonique d'un recruteur ou un appel téléphonique d'une entreprise.

La fiche d'annonce rassemble son contenu original, les informations de candidature, les échanges, les interlocuteurs et les documents associés.

## SPEC03 — Sociétés

Le répertoire des sociétés s'enrichit automatiquement lors de la saisie des annonces.

Chaque carte société est intégralement cliquable, sans bouton de consultation redondant.

La fiche peut être complétée avec les informations suivantes :

- Lien Pappers.
- Secteur d'activité.
- SIRET.
- Site Internet.
- Adresse, code postal et ville.
- Étiquettes.

Elle centralise quatre ensembles : annonces, interlocuteurs, échanges et notes.

Les coordonnées individuelles sont gérées dans les fiches contacts et non dans le formulaire de complément de la société.

## SPEC04 — Contacts

Les contacts représentent les interlocuteurs professionnels.

Ils peuvent être créés directement lors de l'enregistrement d'un échange ou sélectionnés parmi les contacts existants.

Leur fiche conserve leur identité, leurs coordonnées téléphoniques et électroniques, leur profil LinkedIn et les informations associées.

Le rattachement des contacts doit préserver l'historique des relations et des échanges.

## SPEC05 — Recruteurs

Les recruteurs disposent d'un répertoire dédié, reposant sur le modèle commun des sociétés et des contacts.

Les informations disponibles sont :

- Entreprise ou cabinet de recrutement.
- Site Internet.
- Nom et prénom.
- Téléphone et adresse électronique.
- Notes.
- Notation facultative de 1 à 5.

Un recruteur peut être créé directement depuis une annonce.

Les annonces transmises par chaque recruteur sont accessibles depuis sa fiche. Le cabinet de recrutement reste distinct de l'employeur concerné par l'annonce.

## SPEC06 — Candidatures

Une annonce peut être conservée sans candidature.

Le suivi d'une candidature peut être engagé lors de la création de l'annonce ou ultérieurement.

Les états de suivi sont :

- À étudier.
- Envoyée.
- En cours d'étude.
- Entretien.
- Proposition.
- Acceptée.
- Refusée par entreprise.
- Refusée par candidat.
- Retirée.
- Sans réponse.

Les changements de statut alimentent l'historique. Une note facultative permet de préciser leur contexte.

## SPEC07 — Échanges et chronologie

Les échanges peuvent être prévus ou réalisés.

Les types actuellement disponibles sont :

- Entretien téléphonique.
- Visioconférence.
- Entretien physique.
- Courriel.
- Relance.
- Autre échange.

Chaque échange possède une date, une heure facultative, un interlocuteur facultatif et un compte rendu facultatif.

Un échange prévu peut être transformé en échange réalisé sans duplication.

La chronologie distingue les événements à venir des événements passés et permet de retrouver les dossiers concernés.

## SPEC08 — Notes et documents

Les fiches sociétés disposent d'un espace de notes avec mise en forme enrichie.

Des documents peuvent être associés aux annonces, notamment les CV transmis, lettres de motivation et documents reçus.

Les données et documents existants doivent être préservés lors des évolutions du logiciel.

## SPEC09 — Étiquettes

Les étiquettes sont librement créées par l'utilisateur, sans plafond numérique prédéfini.

Une société peut posséder plusieurs étiquettes.

Les étiquettes existantes sont réutilisables et apparaissent également sur les annonces de la société concernée.

Elles contribuent à la recherche et à l'organisation des informations.

## SPEC10 — Recherche, tri et filtres

La recherche doit faciliter l'accès rapide aux informations.

Le répertoire des annonces permet notamment de rechercher dans les intitulés, sociétés, étiquettes, textes et échanges.

Les annonces peuvent être filtrées selon leur état de suivi et triées par activité récente, date de publication ou titre.

Les sociétés sont recherchables et présentées par ordre alphabétique.

La chronologie dispose de filtres adaptés aux événements.

## SPEC11 — Paramètres

Corpodex propose un thème clair et un thème sombre.

Les préférences utilisateur doivent être conservées côté serveur afin d'assurer leur disponibilité sur les différents appareils.

L'évolution des paramètres doit rester proportionnée aux besoins réels.

## SPEC12 — Gestion des données

Les données sont enregistrées sur le serveur et restent sous le contrôle de l'utilisateur.

Les mises à jour doivent préserver les informations, documents, associations et historiques existants.

Les mécanismes de sauvegarde, restauration, contrôle d'intégrité et protection contre les doublons doivent être maintenus.

Les nouvelles installations ne doivent contenir aucune donnée de démonstration.

## SPEC13 — Fonctionnalités historiques

Les fonctionnalités de l'ancienne interface restent accessibles par les outils avancés tant qu'aucune décision contraire n'a été validée.

La suppression de Chronos, Constellation, Agenda et Campagnes est validée (D229). Les Statistiques avancées sont à conserver (D230).

Ces décisions définissent les objectifs des travaux à venir et ne signifient pas que les suppressions ont déjà été réalisées. Les données existantes ainsi que la chronologie et les échanges planifiés du Répertoire doivent être préservés.

Les autres fonctionnalités historiques doivent être réexaminées selon leur utilité dans le Répertoire. Leur suppression ou leur réintégration ne peut être décidée unilatéralement.

## Maintenance

Ce document évolue avec les décisions validées par le propriétaire.

Les arbitrages sont historisés dans DECISIONS.md, les travaux à réaliser dans BACKLOG.md et les contrôles de conformité dans TESTS.md.

Toute modification est enregistrée dans LOG.md.
