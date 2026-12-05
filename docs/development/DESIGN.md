# DESIGN.md — Corpodex

## 1. Identité graphique

Corpodex adopte une identité visuelle moderne, sobre et professionnelle.

L'interface du Répertoire introduite en v0.2.0 constitue la référence graphique actuelle.

Le design privilégie la lisibilité, la fluidité et la hiérarchisation des informations, sans effets visuels superflus.

## 2. Thèmes et couleurs

Deux thèmes sont disponibles : clair et sombre.

L'identité graphique repose sur des nuances de vert, associées à des fonds clairs ou bleu nuit selon le thème sélectionné.

Les couleurs des statuts conservent une signification cohérente dans l'ensemble de l'application.

La palette et les composants existants doivent être réutilisés lors des développements.

## 3. Navigation

La navigation principale donne accès aux cinq espaces définis dans SPECIFICATIONS.md.

Les accès contextuels permettent de passer directement d'une annonce à une société, un interlocuteur ou un échange associé.

Les actions redondantes et les étapes de navigation inutiles doivent être évitées.

## 4. Organisation des interfaces

- Accueil : synthèse visuelle de l'activité.
- Annonces : liste et fiche détaillée.
- Sociétés : cartes intégralement cliquables, sans bouton « Consulter » redondant, et fiches organisées par onglets.
- Recruteurs : fiches synthétiques et accès aux annonces associées.
- Chronologie : événements regroupés par date.
- Formulaires : présentation simple, champs clairement identifiés et informations facultatives distinguées.

Les interfaces doivent exploiter intelligemment l'espace disponible sans sacrifier leur lisibilité.

## 5. Composants graphiques

Les boutons, cartes, onglets, formulaires, étiquettes, pictogrammes et indicateurs de statut doivent conserver une apparence et un comportement homogènes.

Les actions principales doivent être immédiatement identifiables.

Les états de chargement, de sélection, de réussite et d'erreur doivent être compréhensibles.

## 6. Adaptation aux écrans

L'application doit rester utilisable sur ordinateur, tablette et smartphone.

Les interfaces s'adaptent à l'espace disponible sans perte d'information ni de fonctionnalité essentielle.

Les préférences graphiques sont conservées côté serveur.

## 7. Références graphiques

Les références actuelles sont les fichiers :

- `src/web/repertoire.html`
- `src/web/repertoire.css`
- `src/web/repertoire.js`

Les anciennes maquettes du Bureau Verre Orbital sont conservées à titre historique et ne constituent plus la référence graphique du projet.

## 8. Évolutions

Toute évolution doit respecter l'identité graphique existante.

Aucune modification significative du design ou de l'ergonomie ne peut être engagée sans validation du propriétaire.

Les décisions graphiques sont enregistrées dans DECISIONS.md et les modifications du présent document dans LOG.md.
