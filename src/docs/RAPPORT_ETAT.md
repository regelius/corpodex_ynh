# Corpodex 0.1.1 — Bureau épuré / recueil de développement

**4 décembre 2026 — paquet compilé 0.1.1~ynh1 pour recette isolée.** Reprise des deux ZIP vérifiés, commits `2a25074b03426028e03ddec3e2e1e068a397999b` et `fa154a3097592fd2b255ec652556e23fa7ea9a35`. Numéro applicatif 0.1.1, manifeste 0.1.1~ynh1. Le schéma SQLite 5 et ZIP portable 6 sont inchangés. Aucun accès au serveur utilisateur ni modification distante lors de cette reprise.

## R01–R11

| Réf. | Réalisation | Vérification |
|---|---|---|
| R01/R02 | Huit formulaires métier, création/édition : grille commune 1–6 colonnes, presque toute largeur, éditeurs longs dans une sous-grille, champs courts regroupés, zone de défilement propre et commandes hors zone de scroll. | Chromium : 27 cas de formulaire (6 résolutions pour entreprise et 3 pour chaque autre type), création/édition entreprise et notes sur API réelle dev.14. |
| R03–R05 | Suppression des deux variantes de barre basse du rendu, Orbital et Fenêtres dans le haut ; bandeau 44 px desktop, 48 px mobile ; points pleins/creux, halo du premier plan, nombre d'ouvertures dans titre/aria. | Ouverture, réduction, retour individuel par vue d'ensemble et menu contextuel. |
| R06/R07 | Suppression du slogan, sur-titre, descriptif, aide centrale et filigrane. Emblème, deux boutons centraux, ambiance Verre et favoris préservés. | Captures réelles. |
| R08/R09 | Calque sans marges (ancien 28/18/20 px desktop), bornes sur espace utile, maximisation exacte, redimensionnement à la bordure, coordonnées sauvegardées bornées après dimensions. | Drag aux quatre bords, resize à droite/bas, max/restauration, préférences serveur. |
| R10 | Workflow CI monorepo : Go/TS épinglés, vérification des modules, régression, migration, assets, paquet candidat. Correction du format d'archive binaire à un seul fichier. | Écriture et vérifications syntaxiques, compilation locale hors ligne réussie. |
| R11 | Fusion locale dans `corpodex_ynh`, application sous `src`, historique, tests, licence, packaging natif racine ; ancien binaire AMD64 conservé comme fixture de migration. | Arbre source et références ZIP vérifiés ; pas de publication ou suppression distante. |

## Résultats techniques

- TypeScript 5.8.3 : génération de `web/app.js` réussie ; `node --check` réussi. Le projet historique emploie `@ts-nocheck` ; il ne s'agit pas d'une qualification de typage intégral.
- **36/36 contrôles ciblés** sous Chromium, avec nouveau JS/CSS et API réelle du binaire AMD64 dev.14 historique, via pont de test. **13/13 contrôles de régression** de Chronos et du Bureau, paramètres, archives, journal et diagnostic. **2/2 vérifications de syntaxe Nginx/systemd** (racine et sous-chemin). Aucun test sur données personnelles.
- Tests du refus du checkout source, syntaxe shell et Python, parsing YAML/TOML. Les preuves et captures sont dans `docs/evidence/v011`. La vérification visuelle de l'entreprise 1080p a conduit à une deuxième itération : toutes les entrées visibles, plus de barre sticky masquant les champs. 2160p testé en viewport CSS 3840 x 2160 ; mobile 390 x 844, non appareil physique.
- Les 211 décisions restent conservées avec leurs statuts historiques ; aucune recette intégrale D197/D211 acquise. Les contrôles actuels sont distincts des résultats dev.14, sans addition trompeuse.

## Qualification finale après récupération des dépendances

- Archive autonome dev.14 : SHA-256 exact, 438 entrées du manifeste contrôlées, 11 modules et toolchain vérifiés ; sources conservées dans `dependencies/`, compilateur dans `toolchain/` pour les prochaines versions. Construction sans réseau avec remplacements locaux et sommes des archives, pas de validation indépendante sumdb.
- Go test (8 paquets testés) et vet réussis, JavaScript identique à la reconstruction TypeScript 5.8.3, AMD64 et ARM64 statiques sans interpréteur ELF. AMD64 annonce 0.1.1.
- 36/36 nouveaux contrôles Chromium avec l’API du vrai binaire 0.1.1, 13/13 régressions Chronos/Bureau, 138 contrôles OK dans test-target, 80 OK dans les suites supplémentaires, 12/12 hooks émulés, 2/2 migrations réelles dev.14 (ouverture de la base et ZIP v6). Les logs sont distincts et ne représentent pas 281 exigences contractuelles. 
- HTTP réel via Nginx TLS, socket Unix, CSP, cookies, CSRF, SSE et déconnexion vérifiés. Chromium directement derrière ce proxy a été bloqué à la navigation par ERR_BLOCKED_BY_ADMINISTRATOR ; test non validé, sans contournement de la politique. 
- Le banc de hooks a vérifié la sauvegarde, restauration, désinstallation/réinstallation sans perte, mise à jour, échec injecté et retour arrière conservant les dernières écritures. Il utilise le vrai binaire et des helpers YunoHost/systemd émulés ; pas un core YunoHost réel.

## Limites / choix

Pas de recette native Debian 12/YunoHost 12.1.43, pas d’exécution ARM64, pas de contrôle indépendant sumdb des deux modules directs, pas de CI GitHub distante, pas d’audit exhaustif ni de recette intégrale des 211 exigences. D188 hors catalogue reste ouvert. Utilisation sur instance de recette isolée seulement, données fictives. Le package inclut les sources correspondantes, les dépendances et la toolchain de reconstruction, sans les installer sur YunoHost. Les deux dépôts distants n’ont pas été modifiés. Les choix graphiques initiaux sont conservés (voir rapport historique de chantier). Aucune migration de schéma ni modification du transport ou de l’authentification.
