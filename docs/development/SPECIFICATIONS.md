# SPECIFICATIONS.md — Corpodex

## SPEC01 — Organisation

Cinq espaces : Accueil, Annonces, Sociétés, Recruteurs, Chronologie.

Accueil : synthèse de l'activité, candidatures, dernières annonces, derniers échanges et prochaines échéances.

Entités liées et accessibles contextuellement.

## SPEC02 — Annonces

Création :

- Obligatoire : titre du poste, société, texte intégral.
- Facultatif : dates de publication et de candidature, source.

Sources : Internet, téléphone-recruteur, téléphone-entreprise.

Création ou réutilisation automatique de la société. Association d'une candidature si sa date est renseignée.

Fiche : contenu original, candidature, échanges, interlocuteurs et documents.

## SPEC03 — Sociétés

Répertoire alimenté automatiquement par les annonces.

Informations complémentaires : Pappers, secteur, SIRET, site Internet, adresse, code postal, ville et étiquettes.

Quatre rubriques : annonces, interlocuteurs, échanges et notes.

Coordonnées individuelles exclusivement dans les contacts.

Ergonomie : voir DESIGN.md.

## SPEC04 — Contacts

Identité, téléphones, adresses électroniques, LinkedIn et informations associées.

Création ou sélection d'un contact depuis un échange. Préservation de l'historique des rattachements et relations.

## SPEC05 — Recruteurs

Répertoire dédié utilisant le modèle commun sociétés/contacts.

Informations : cabinet, site Internet, nom, prénom, téléphone, courriel, notes et notation facultative de 1 à 5.

Création depuis une annonce. Consultation des annonces transmises. Distinction entre cabinet et employeur.

## SPEC06 — Candidatures

Candidature facultative, associable dès la création de l'annonce ou ultérieurement.

Statuts : À étudier, Envoyée, En cours d'étude, Entretien, Proposition, Acceptée, Refusée par entreprise, Refusée par candidat, Retirée, Sans réponse.

Historisation des changements avec note facultative.

## SPEC07 — Échanges et chronologie

Échanges prévus ou réalisés.

Types : entretien téléphonique, visioconférence, entretien physique, courriel, relance, autre.

Date obligatoire ; heure, interlocuteur et compte rendu facultatifs.

Transformation d'un échange prévu en échange réalisé sans duplication.

Chronologie distinguant passé et avenir, avec accès aux dossiers associés.

## SPEC08 — Notes et documents

Notes enrichies dans les fiches sociétés.

Documents associés aux annonces : CV transmis, lettres de motivation, documents reçus.

## SPEC09 — Étiquettes

Création libre, sans plafond prédéfini. Plusieurs étiquettes par société, réutilisables et visibles sur ses annonces.

Recherche et organisation par étiquettes.

## SPEC10 — Recherche, tri et filtres

- Annonces : recherche par titre, société, étiquettes, texte et échanges ; filtre par statut ; tri par activité récente, publication ou titre.
- Sociétés : recherche et classement alphabétique.
- Chronologie : filtres par événement.

## SPEC11 — Préférences

Préférences conservées côté serveur et disponibles sur tous les appareils.

Créer une page de paramètres regroupant les préférences graphiques (voir DESIGN.md) et le réglage de déconnexion pour inactivité (voir SECURITY.md — SEC03).

## SPEC12 — Données

Protection contre les doublons.

Aucune donnée de démonstration lors d'une nouvelle installation.

Intégrité, sauvegarde, restauration et préservation des données : voir SECURITY.md et ARCHITECTURE.md.

## SPEC13 — Périmètre historique

Chronos, Constellation, Agenda et Campagnes sont exclus du périmètre cible.

Les Statistiques avancées sont conservées.

Supprimer entièrement l'ancienne interface du Bureau, y compris son accès depuis les outils avancés. Les autres fonctionnalités historiques restent conservées jusqu'à arbitrage contraire et doivent rester accessibles dans l'interface actuelle lorsqu'elles sont concernées. Le retrait de l'ancienne interface ne constitue pas une autorisation de supprimer des données.
