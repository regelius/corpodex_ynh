# Corpodex 0.1.1 — Bureau épuré / recueil de développement

**4 décembre 2026 — chantier source testé, pas de paquet installable.** Reprise des deux ZIP vérifiés, commits `2a25074b03426028e03ddec3e2e1e068a397999b` et `fa154a3097592fd2b255ec652556e23fa7ea9a35`. Numéro applicatif 0.1.1, manifeste 0.1.1~ynh1. Le schéma SQLite 5 et ZIP portable 6 sont inchangés. Aucun accès au serveur utilisateur ni modification distante lors de cette reprise.

## R01–R11

| Réf. | Réalisation | Vérification |
|---|---|---|
| R01/R02 | Huit formulaires métier, création/édition : grille commune 1–6 colonnes, presque toute largeur, éditeurs longs dans une sous-grille, champs courts regroupés, zone de défilement propre et commandes hors zone de scroll. | Chromium : 27 cas de formulaire (6 résolutions pour entreprise et 3 pour chaque autre type), création/édition entreprise et notes sur API réelle dev.14. |
| R03–R05 | Suppression des deux variantes de barre basse du rendu, Orbital et Fenêtres dans le haut ; bandeau 44 px desktop, 48 px mobile ; points pleins/creux, halo du premier plan, nombre d'ouvertures dans titre/aria. | Ouverture, réduction, retour individuel par vue d'ensemble et menu contextuel. |
| R06/R07 | Suppression du slogan, sur-titre, descriptif, aide centrale et filigrane. Emblème, deux boutons centraux, ambiance Verre et favoris préservés. | Captures réelles. |
| R08/R09 | Calque sans marges (ancien 28/18/20 px desktop), bornes sur espace utile, maximisation exacte, redimensionnement à la bordure, coordonnées sauvegardées bornées après dimensions. | Drag aux quatre bords, resize à droite/bas, max/restauration, préférences serveur. |
| R10 | Workflow CI monorepo : Go/TS épinglés, vérification des modules, régression, migration, assets, paquet candidat. Correction du format d'archive binaire à un seul fichier. | Écriture et vérifications syntaxiques, pas d'exécution de compilation Go. |
| R11 | Fusion locale dans `corpodex_ynh`, application sous `src`, historique, tests, licence, packaging natif racine ; ancien binaire AMD64 conservé comme fixture de migration. | Arbre source et références ZIP vérifiés ; pas de publication ou suppression distante. |

## Résultats techniques

- TypeScript 5.8.3 : génération de `web/app.js` réussie ; `node --check` réussi. Le projet historique emploie `@ts-nocheck` ; il ne s'agit pas d'une qualification de typage intégral.
- **36/36 contrôles ciblés** sous Chromium, avec nouveau JS/CSS et API réelle du binaire AMD64 dev.14 historique, via pont de test. **13/13 contrôles de régression** de Chronos et du Bureau, paramètres, archives, journal et diagnostic. **2/2 vérifications de syntaxe Nginx/systemd** (racine et sous-chemin). Aucun test sur données personnelles.
- Tests du refus du checkout source, syntaxe shell et Python, parsing YAML/TOML. Les preuves et captures sont dans `docs/evidence/v011`. La vérification visuelle de l'entreprise 1080p a conduit à une deuxième itération : toutes les entrées visibles, plus de barre sticky masquant les champs. 2160p testé en viewport CSS 3840 x 2160 ; mobile 390 x 844, non appareil physique.
- Les 211 décisions restent conservées avec leurs statuts historiques ; aucune recette intégrale D197/D211 acquise. Les contrôles actuels sont distincts des résultats dev.14, sans addition trompeuse.

## Limites / choix

Le réseau local ne résout pas GitHub ni proxy.golang.org ; les 11 archives amont ne sont pas présentes dans les deux ZIP. L'archive Go fournie a le SHA-256 attendu `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`, et le compilateur démarre. La résolution hors ligne des modules échoue. La tentative de récupération externe n'a pas fourni d'archives. Aucun binaire 0.1.1 construit, aucun paquet YunoHost installable, aucun workflow exécuté, aucun test de migration réellement rejoué vers 0.1.1. L'API du binaire de recette indique encore dev.14 par construction. Pas d'ARM64 natif, pas de YunoHost 12.1.43/Debian 12 natif, pas d'audit exhaustif. D188, mises à jour webadmin hors catalogue, reste ouvert.

Décisions de conception : 44/48 px pour préserver les cibles cliquables, largeur quasi totale avec marge modale de 15/8 px, une colonne sous 701 px et jusqu'à six colonnes en 4K. Le bouton Fenêtres sert de répertoire des fenêtres et remplace les boutons individuels de la barre basse. Les raccourcis de module gardent leur rôle de navigation ; un point signale les fenêtres de leur famille et le bouton Fenêtres couvre l'ensemble. Le Bureau conserve l'emblème et les commandes que l'utilisateur n'avait pas entourés. Les fenêtres restent intégralement dans la surface visible ; aucune aimantation automatique et minimum de taille raisonnable. Les dialogues auxiliaires longs sans mot de passe peuvent s'élargir ; confirmations courtes et sécurité restent compactes. Le code backend est inchangé hors version et date, mais cette modification doit être recompilée. Aucun ancien binaire renommé.

La prochaine porte de qualification est la construction effective avec les onze modules vérifiés et l'exécution CI ; le paquet produit sera candidat uniquement jusqu'à la recette native et l'audit. Ne pas installer les sources sur le serveur.
