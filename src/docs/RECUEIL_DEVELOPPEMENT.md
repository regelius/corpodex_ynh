# Corpodex — Recueil de développement (chantier v0.1.0)

## 0.1.0-dev.1 — socle initial

Reprise V5, Go/SQLite, API, CRUD et stockage documentaire initial, sessions, préférences serveur et interface. 22 contrôles API et 7 contrôles UI simulés. Compilation de laboratoire CGO ; packaging non installable. Voir `history/RAPPORT_ETAT_dev1.md` pour l'état détaillé et les preuves historiques.

## 0.1.0-dev.2 — sécurité, portabilité et reprise

Reprise de l'archive dev.1 intacte. Schéma 2, authentification TOTP et codes de récupération, sessions, récupération hors ligne, vérification de destinations et JobPosting, contrôles documentaires, export/réimport ZIP v1/v2 et chiffrement CDX, intégrité, protection, rappels persistants, dialogues correspondants. Tests de migration depuis le binaire antérieur et restauration des archives antérieures. Voir `history/RAPPORT_ETAT_dev2.md`, `FORMAT_ARCHIVE.md` et `evidence/dev2/` pour limites et résultats mesurés. Version toujours partielle, non qualifiée et non installable sur YunoHost.

## 0.1.0-dev.3 — relations, fusions et traçabilité

Reprise de dev.2 intacte. Schéma 3, relations interentreprises dirigées, rapprochements indicatifs, fusion transactionnelle d'entreprises/contacts et annulation conservatrice, version exacte des documents transmis, événements de transmission, diagnostics sémantiques, ZIP 3, Chronos à trois vues et graphe à trois couches. 76 contrôles HTTP/reprise (19 nouveaux), 9 fonctions Go, 14 contrôles UI simulés et 6 contrôles UI via pont de test vers API HTTP réelle. Voir `history/RAPPORT_ETAT_dev3.md` et `evidence/dev3/`. Toujours laboratoire partiel, sans build cible, sans paquet YunoHost et sans audit final.

## 0.1.0-dev.4 — cycle métier, statistiques, agenda et recherche documentaire

Reprise de dev.3 intacte. Schéma 4, jalons explicites et événements de gestion, récurrences fixes ou après achèvement, calendrier quatre vues, statistiques par cohorte et accès aux sources, notifications et préparation du transport local, extraction/indexation des versions documentaires, ZIP 4 et garde WAL. 106 contrôles HTTP/reprise (76 de non-régression +30 nouveaux), 15 fonctions Go, 9 nouveaux parcours Chromium via pont HTTP. Preuves historiques conservées, recette intégrale non réalisée. Scripts de récupération de modules et de construction cible, non exécutés jusqu'au bout faute de réseau. Voir `history/RAPPORT_ETAT_dev4.md` et `evidence/dev4/`. Laboratoire seulement, aucun paquet installable.

## 0.1.0-dev.5 — sauvegarde technique, exports et transport cible

Reprise exacte de dev.4. Snapshot SQLite et fichiers avec manifeste, restauration technique vers destination neuve, socket Unix privé et validation HTTPS, PRAGMA par connexion. Exports Chronos PDF/XLSX, Constellation SVG/PNG/PDF, ZIP de fiche autonome avec versions et chiffrement facultatif. 126 contrôles HTTP/CLI/reprise, 21 fonctions Go, 4 parcours Chromium via pont HTTP ; 2 vérifications de syntaxe Nginx/systemd. Workflow connecté préparé, non exécuté : réseau de modules inaccessible et dépôts GitHub prévus non accessibles. Aucune publication, aucune qualification cible. Voir `RAPPORT_ETAT.md` et `evidence/dev5/`. Toujours chantier non installable ; périmètre intégral inchangé.

## 0.1.0-dev.5 — qualification de construction cible hors ligne

Archive dev.5 exacte, 11 archives amont préservées, Go 1.27.4 fourni, binaire statique modernc/Argon2id Linux AMD64 et ARM64. SQLite embarqué 3.54.1 en WAL, deuxième connexion vérifiée. Deux constructions identiques ; 126 contrôles HTTP/CLI/reprise précédents rejoués sur la cible, contrôle Unix HTTPS, 22 fonctions Go, 6 contrôles groupés Nginx TLS, 2 validations de syntaxe. Pas de changement fonctionnel ou de schéma ; pas de qualification native ARM64, YunoHost, navigateur ou audit intégral. Les modules sont conservés avec manifeste de provenance, sommes locales et concordance inter-archives 9/11, pas de validation sumdb indépendante. Voir rapport actuel et logs `evidence/target/`.

## 0.1.0-dev.6 — cycle de vie du paquet et recherche avancée

Reprise exacte de l'archive cible autonome dev.5. Schéma métier 4 conservé, index FTS5 de révisions dérivé et reconstructible. Recherche avancée par facettes, textes exacts, relations directes, archives et versions documentaires ; critères mémorisés dans le profil serveur et favoris de Bureau. Manifeste packaging v2, hooks natifs install/upgrade/backup/restore/remove/change_url, panneau technique, assets statiques vérifiés, sauvegardes cohérentes et rollback final. 135 contrôles HTTP/CLI/reprise (127 précédents +8 nouveaux), 23 tests Go, 12 contrôles du banc de hooks (helpers et systemd émulés, processus réel non-root), 4 parcours Chromium via pont HTTP, 6 contrôles Nginx TLS réels, 2 validations de syntaxe. Les captures et preuves anciennes sont historiques. Les derniers binaires diffèrent du build de régression uniquement par la feuille de style de recherche ; UI et Nginx ont été rejoués après ce changement. Voir `RAPPORT_ETAT.md` et `evidence/dev6/`. Pas de qualification native YunoHost ou ARM64, pas de publication, pas de recette intégrale. D188 reste ouvert : le core examiné exige une URL explicite hors catalogue ; aucun catalogue ajouté.

## dev.7 — 2 décembre 2026

Reprise de dev.6 SHA-256 `15a1abf55b2e8d4bfd2de18f22bc4eb18d2d8c10baf323864cab8b2d189c4666`. Référentiels, brouillons persistants avec concurrence, notes enrichies bornées, répertoires filtrables, version explicite d'annonce, restauration documentaire, purge avec confirmation liée à la révision, recherche indicative à une faute, échelles et navigation Chronos, dispositions et positions Constellation. Lectures groupées et comparaison ensembliste pour le diagnostic FTS. Quatre corpus de charge reproductibles. Schéma et format portable 4 conservés. Construction cible hors connexion et tests de régression. Voir rapport et preuves dev.7 ; aucune recette intégrale ni publication déclarée. Le paquet reste non qualifié sur YunoHost natif.

## dev.8 — 2 décembre 2026

Reprise de dev.7 SHA-256 `e4c17bba1f8a3c0a0378d3ad8859bef78fbb2e3876fc9e787e8f8607474daf86`. Extraction PDF isolée avec sonde de refus, SMTP local optionnel, décodage JSON et contrôles métier renforcés, révocation de session, bornes SSE et synchronisation profil, vues nommées Chronos et Constellation, mini-frise et intervalles historiques, libellés de coordonnées et conservation dans les archives. Schéma et format portable 4 conservés, pas de garantie de rétrogradation. Reconstruction hors connexion AMD64/ARM64, 147 contrôles historiques + 9 sécurité + 7 PDF, 8 proxy/syntaxe, 12 packaging émulé, 5 nouveaux parcours Chromium via pont HTTP, suite Go et vet. Voir `RAPPORT_ETAT.md`, `SECURITY_REVIEW_dev8.md` et `evidence/dev8/`. Recette native YunoHost/ARM64, audit exhaustif et fonctionnalité intégrale non terminés. Aucun déploiement ni publication.

## dev.9 — 2 décembre 2026

Reprise de dev.8 SHA-256 `555c02aff866eab3322fe47523d43be9fcc632c1b37c471160a7a3092e71b145`. Schéma 5, ZIP portable 5, documents multi-associations avec validation historique, historiques privés distincts, repli des contacts, éditeur visuel facultatif et traduction FR/EN partielle. Revue ciblée de validation et de purge, délai des réponses HTTP hors SSE. Construction autonome des cibles statiques, régression et nouveaux essais documentés dans le rapport actuel et `evidence/dev9/`. Aucun changement des 211 décisions ni déploiement/publication ; la recette complète et les écarts non soldés restent explicitement ouverts.

## Dev.10 — espace de travail et durcissement

Contexte de campagne persisté, tableau de campagne, widgets de synthèse configurables, import multi-fichier atomique par fichier, catégories virtuelles, préférences orbitales et stockage. Validation serveur des structures de profil, synchronisation durable de publication des blobs et compensation sur échec SQL, révisions de fusion et durées de report entières, statuts exacts. Schéma 5 et ZIP v5 inchangés. Reprise dev.9 testée. Voir `RAPPORT_ETAT.md` et `SECURITY_REVIEW_dev10.md`. Le statut reste développement : D197/D211 non qualifiées, bilinguisme et autres écarts fonctionnels ouverts ; aucun serveur ou dépôt modifié.

## Consolidation dev.11 — 2 décembre 2026

Reprise exacte de dev.10 SHA-256 `9cdbfadcf81f32db2d732f6dd768ed101ca1395076951c7a624535867bc2ff38`. Schéma 5 et ZIP v5 conservés. Visionneuse PDF isolée page par page, catégories globales, localisation étendue et langue initiale, sauvegardes de profil sérialisées, plafond de sessions corrigé. 201 contrôles antérieurs (dont 8 proxy/syntaxe), 14 nouveaux API/PDF/migration, 12 packaging émulé, 14 Chromium dont 10 rejoués, Go test/vet et race sur suites Go. Reconstruction hors connexion AMD64/ARM64. Pas de qualification native ni audit exhaustif ; D197/D211 restent ouverts.

## Consolidation dev.12 — 2 décembre 2026

Reprise exacte de dev.11 SHA-256 `b47fd5578caa6c5c448e8e150fb2d94f1def62a73bf0832c90abc3339eaf812d`. Corrections du second facteur, image de fond locale et bornée, recherche approximative multi-mots, extraction locale indicative par libellés et rapprochement explicite de modifications concurrentes. Format portable 6 : cohérence de la révision courante, anciens formats lisibles, reconstruction de la seule révision actuelle si absente des historiques anciens lors de l’export. Schéma 5 conservé. Fuzzing ciblé JSON et URL, non exhaustif. Voir rapport et preuves dev.12. Aucun déploiement, publication ou recette native.

## Consolidation dev.13 — 2 décembre 2026

Reprise exacte dev.12 SHA-256 `cf32a5561a4d674e870105911598621612102ecd080a3edae0aee2a1a03cbcbe`. Schéma 5, format 6 inchangés. Aperçus Office structurés locaux et bornés, édition enrichie et rétablissement, navigation paginée des graphes denses, statistiques cumulées et détail des sources, répartition de stockage SQLite. Compilation autonome AMD64/ARM64 et tests Go ; preuves détaillées dans RAPPORT_ETAT.md et evidence/dev13/. Tentative de parcours navigateur HTTPS bloquée par la politique de l’environnement. Aucun déploiement/publication ni recette intégrale.

## Consolidation dev.14 — 2 décembre 2026

Reprise exacte de dev.13 SHA-256 `dde03eae6e66c920c64c49049456fd64c289f34edfcbcfd35fc4df712b8637ff`. Schéma 5, ZIP v6. Interactions Chronos, sélection multi-familles et mini-frise ; archives/restauration groupée ; journal paginé ; diagnostic planifié sur lecture SQLite et protection contre résultat obsolète ; préférences modules, menu barre des tâches et traduction étendue. Preuves détaillées et réserves dans RAPPORT_ETAT.md, SECURITY_REVIEW_dev14.md et docs/evidence/dev14/. D197/D211 restent ouverts. Pas de publication ni déploiement.


## 0.1.1 — Bureau épuré (4 décembre 2026)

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

### 0.1.1 — clôture de la construction locale

Archive autonome dev.14 récupérée et vérifiée ; onze dépendances et Go 1.27.4 inclus pour éviter une nouvelle rupture de construction. Deux binaires 0.1.1 statiques compilés hors ligne et empaquetés. Go test/vet, 36 contrôles UI, 13 régressions UI, 218 contrôles API et techniques, 12 contrôles hooks émulés et 2 migrations dev.14 réussis. Le navigateur TLS direct a été bloqué par la politique d’environnement ; HTTP/TLS/socket/SSE vérifiés séparément. Pas de qualification native YunoHost ni production. Voir rapport d’état et preuves `docs/qualification-v011/`.
