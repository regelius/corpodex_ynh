# Corpodex 0.1.0-dev.8 — Développement et qualification partielle

2 décembre 2026. **Chantier de développement, non qualifié pour production.** Ni candidat fonctionnel intégral ni version stable. Aucune intervention sur le serveur du propriétaire, aucune publication ni nouvelle manipulation technique demandée.

## 1. Reprise et construction

Reprise de `Corpodex_v0.1.0-dev.7_chantier_autonome.zip`, SHA-256 `e4c17bba1f8a3c0a0378d3ad8859bef78fbb2e3876fc9e787e8f8607474daf86`, contrôle de toutes les entrées du manifeste. Référentiels originaux et maquette V5 conservés. Les 211 décisions, le périmètre et les résultats attendus ne changent pas. Schéma métier et format de portabilité 4 conservés ; nouveaux champs facultatifs dans les métadonnées et le profil. Ne pas rétrograder vers une ancienne version susceptible d'ignorer ces champs.

Construction hors connexion avec Go 1.27.4 et les 11 archives amont, extraction neuve des sources et cache de modules neuf, TypeScript recompilé et comparé, tests Go et vet réussis. Binaires statiques CGO_ENABLED=0 AMD64/ARM64, modernc.org/sqlite v1.63.0 (SQLite 3.54.1 WAL), golang.org/x/crypto v0.59.0. AMD64 exécuté ; ARM64 compilé seulement. Le contrôle de reproductibilité octet par octet de dev.6 n'a pas été répété ici. Les 11 archives restent hachées, 9 sommes Go sur 11 recoupées entre modules ; les 2 principales restent à confirmer indépendamment auprès de sumdb. `BUILD_MANIFEST.json` lie les binaires effectivement construits aux composants ; `COMPONENTS.cdx.json` est un inventaire CycloneDX de sources, non un audit exhaustif. Assets locaux déterministes et paquet `0.1.0-dev.8~ynh1`. Aucune URL de release inexistante déclarée.

## 2. Développements

| Domaine | Réalisation | Réserve |
|---|---|---|
| PDF | Worker séparé avec namespaces Linux, racine isolée, privilèges retirés et limites de ressources ; sonde bloquante | Poppler système requis ; isolation réelle testée sous utilisateur non privilégié, pas sous unité native Debian 12 ; filtre seccomp de refus, non audit exhaustif |
| Rappels | SMTP local uniquement 127.0.0.1:25, option activable dans le profil, contenu générique | Désactivé par défaut ; réponse DATA 250 = acceptation par MTA, pas preuve de livraison ; aucun envoi réel |
| Sessions | Reconnexion révocatoire, séparation des compteurs login/réauthentification | Limitation anonyme globale par instance ; résistance à la saturation non exhaustive |
| API | Décodage JSON strict, révision entière, types et statuts exacts | Compatibilité maintenue pour certains champs inconnus ; validation sémantique complète à étendre |
| SSE et profil | Abonnement avant ready, délais et limites de flux, notification des modifications du profil, adoption si profil propre et résolution explicite de conflit | Charge et concurrence native multi-device à qualifier |
| Chronos | Vues nommées indépendantes, mini-frise, filtres, seuils et intervalles historiques | Pas de recommandations ; navigation complète et interaction mini-frise à qualifier |
| Constellation | Vues nommées, contexte, filtres, positions, disposition et cadrage distincts, labels adaptatifs | Plafond de 160 nœuds, regroupement/repli non réalisé |
| Coordonnées | Libellés optionnels par valeur exacte ; historique et brouillons ; anciens clients compatibles | Fusion des libellés conflictuels privilégie la fiche conservée ; ancien code susceptible d'ignorer les champs |
| Portabilité | Vues, libellés et positions conservés lors de la restauration ; validation des descripteurs | Pas de garantie de rétrogradation, contrôle de toutes les associations encore à achever |
| Packaging | Activer les capacités PDF et SMTP local dans l'unité, dépendance poppler-utils | Le banc simule helpers/systemd ; ne valide pas les contraintes réelles des nouvelles capacités |

Choix provisoires : 40 vues nommées maximum par profil, nom 80 caractères ; libellé de coordonnée 80 caractères ; 3 flux SSE par session et 64 pour le serveur ; densité graphique adaptée au-delà de 24 nœuds ; mini-frise 12 groupes ; seuils 30/90/180/365 jours, 100 intervalles récents maximum. Les intervalles ne mesurent que l'écart entre des interactions enregistrées, pas une absence d'activité réelle. Les libellés sont encodés dans les valeurs multiples sous forme valeur + tabulation + libellé, sans nouvelle table. Le parser PDF accepte 32 Mio, conserve 128 Kio de texte, limite enfant 12 s, CPU 8 s, espace adressable 384 Mio, tmpfs 24 Mio, fichier 256 Kio, 64 descripteurs et aucun core dump. Pas d'OCR ; reprise explicite de l'indexation des anciens PDF auparavant non pris en charge. Ces choix techniques ne modifient pas les décisions métier. Voir `SECURITY_REVIEW_dev8.md` pour les mécanismes et réserves.

## 3. Contrôles de la version finale construite

| Suite | Résultat |
|---|---:|
| Régression HTTP, CLI, reprises, migrations | 147/147 |
| Nouveaux contrôles API et sécurité | 9/9 |
| Extraction PDF et isolation | 7/7 |
| Total contrôles HTTP, CLI, reprise et PDF | 163/163 |
| Proxy Nginx réel TLS/socket | 6/6 |
| Syntaxe Nginx et systemd | 2/2 |
| Banc de packaging émulé | 12/12 |
| Nouveaux parcours Chromium via pont HTTP | 5/5 |
| Suite Go ordinaire et go vet | Réussis |
| SMTP, fixture protocolaire Go | Acceptation/refus, sans envoi externe |

Preuves `docs/evidence/dev8/{rebuild,regression-final,security-final,pdf-final,package-final,browser-final}.log`. La suite de régression inclut les binaires historiques dev.1/2/3. Les 155 lignes OK du log de régression comprennent 147 contrôles historiques et les 8 contrôles proxy/configuration, sans double comptage. Le banc exécute les hooks et le binaire réel avec helpers et systemd émulés ; la sonde PDF non-root est testée séparément de ce banc. Le test Chromium utilise la vraie API via pont HTTP Python et ne qualifie pas le transport natif du navigateur ni l'ensemble des cookies/SSE/CSP. L'exécution du parser PDF comme root et l'invocation directe hors namespaces sont refusées. La sonde non-root, l'extraction d'un PDF valide, la recherche de son texte, la conservation de l'original, le rejet du fichier invalide et la reconstruction sont exercés. Les nouvelles vues et les coordonnées sont vérifiées dans les archives restaurées. Aucun mail externe transmis. Le plafond SSE global de 64 n'est pas saturé expérimentalement ; la limite par session est testée.

Les 211 cas de recette R001–R211 restent « Non testé » au sens de la recette intégrale. Les preuves partielles ne remplacent ni les parcours complets ni la validation utilisateur. Aucun taux de conformité déduit du nombre de tests. La revue de sécurité est ciblée, non exhaustive.

## 4. Performances

Les quatre corpus dev.7 (127, 9 510, 10 000, 95 050 objets) et leurs preuves historiques sont conservés. À 10 000 objets, médiane de recherche fréquente 212,790 ms, maximum 262,350 ms ; à 95 050 objets, médiane 2 162,184 ms. Mesures directes du stockage sur Debian 13, non HTTP ou rendu navigateur. Ces mesures n'ont pas été rejouées en dev.8, et ne constituent pas une qualification du nouveau binaire. Voir `history/RAPPORT_ETAT_dev7.md` et `evidence/dev7/performance.log`. Les objectifs HTTP, multi-device, RAM et autres usages restent à qualifier.

## 5. Couverture des 20 CDC

| CDC | Socle existant (dev.1 à dev.8) | Écarts non soldés, exemples significatifs |
|---|---|---|
| 01 Bureau | V5, fenêtres, composition et favoris serveur, notifications profil | Recette stricte V5 et concurrence multi-device |
| 02 Entreprises | Fiches, liens, tags, fusion, filtres | Exhaustivité des champs/actions et fusions complexes |
| 03 Contacts | Fiches, coordonnées multiples libellées, liens actuels/historiques | Recette de tous les champs et arbitrage fin des fusions |
| 04 Annonces | Texte, versions, acquisition contrôlée, statuts | Acquisition publique réelle et import intelligent exhaustif |
| 05 Candidatures | Liens de versions, jalons, Kanban, transmissions | Recette de tous les champs et transitions |
| 06 Événements | Liens, notes, versions, brouillons, gestion | Éditeur WYSIWYG intégral, parcours contextuels et catégories |
| 07 Chronos | 3 vues, échelles, filtres, mini-frise, vues nommées, intervalles, exports | Navigation et interactions exhaustives, recette des exports |
| 08 Constellation | Liens, filtres, disposition, profondeur, vues nommées, exports | Regroupement/repli et interactions exhaustives |
| 09 Agenda | Calendrier, récurrences, rappels internes, SMTP local optionnel | MTA et envoi réel, canaux et notifications natives |
| 10 Campagnes | Liens, objectifs, comparaisons | Recette de tous les contextes et tableaux de bord |
| 11 Documents | Originaux, versions, restauration, transmissions, index local dont PDF isolé | Visualiseurs/extraction exhaustifs, associations multiples de même type, isolation Debian 12 |
| 12 Recherche | Palette, FTS, filtres, historique des versions, faute simple, PDF | Historiques facultatifs, pertinence et tolérance étendues |
| 13 Statistiques | Jalons explicites, délais et comparaisons | Exhaustivité des indicateurs et tableaux personnalisés |
| 14 Portabilité | ZIP fiche/intégral, chiffrement, archives, purge, vues | Pannes complexes et couverture de toutes dépendances |
| 15 Intégrité | FK, révisions, contrôles, fusion/annulation | Résolution assistée de conflits, incidents physiques, réparations exhaustives |
| 16 Paramètres | Préférences serveur, thèmes, référentiels, sécurité | Bilinguisme intégral, réinitialisations et réglages complets |
| 17 Architecture | Go statique, SQLite WAL, TypeScript, REST/SSE, builds autonomes | Performances de bout en bout, audit et ARM64 natif |
| 18 Sécurité | Propriétaire, TOTP, sessions, API/SSRF/archives, chiffrement, isolation PDF | Audit exhaustif, charge hostile, confinement systemd natif et dépendances |
| 19 YunoHost | Manifeste v2, hooks, assets, panneau | Cycle natif, rollback, migration interarchitecture, GitHub et D188 |
| 20 Recette | Matrice, tests et fixtures, historique, guides, inventaire | 211 recettes complètes, environnements, audit, qualification finale |

Ce tableau est un état partiel, non une nouvelle définition du contrat. `recette-etat.json` conserve les exigences originales, actions et attendus ; les rapports antérieurs sont dans `history/`.

## 6. Blocages et décision de livraison

- Pas de système YunoHost 12.1.43/Debian 12 natif, de systemd opérationnel pour ces unités, ni de machine ARM64 pour exécuter le binaire. Les tests emulés ne qualifient pas l'installation ou le cycle de vie réel. En particulier, la disponibilité des namespaces non privilégiés et les restrictions systemd pour le parser PDF, le MTA et la distribution du courriel restent à vérifier.
- Les dépôts `regelius/corpodex` et `regelius/corpodex_ynh` étaient inaccessibles lors des vérifications antérieures (404), non revérifiés dans cette étape. Le connecteur ne permet pas de les créer ; aucun dépôt tiers n'a été utilisé comme substitut. D188 demeure en suspens : le code YunoHost examiné en dev.6 (commit 57eb73fac3a865a7d6b666ee0e067b7e6d3b1496, non certifié identique à 12.1.43) renvoie `url_required` hors catalogue ; détection automatique via GitHub seul non démontrée. Aucun catalogue personnalisé ajouté.
- Audit exhaustif, confirmation indépendante sumdb des deux modules principaux, essais natifs multi-navigateurs/appareils, acquisition d'annonce publique réelle, charge et pannes complexes restent ouverts.
- Les écarts fonctionnels ci-dessus ne sont pas tous imputables à l'environnement. Ils restent du développement à effectuer. La présente étape ne satisfait donc pas intégralement D197/D211 ; ne pas déclarer la v0.1.0 achevée ou déployer cette archive sur le serveur réel. Aucune décision contractuelle supplémentaire, récupération de dépendances, manipulation de développement ou validation intermédiaire demandée au propriétaire.

Livraison de conservation : sources, binaires, dépendances exactes, compilateur, références, scripts, preuves, inventaire et paquet technique.
