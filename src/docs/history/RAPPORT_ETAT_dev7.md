# Corpodex 0.1.0-dev.7 — Rapport de développement et qualification partielle

2 décembre 2026. **Chantier de développement : ni version candidate fonctionnellement intégrale, ni version stable, ni autorisation de déploiement réel.** Aucun travail de construction n'est demandé au propriétaire. Aucun accès à son serveur ni publication sur GitHub.

## 1. Continuité et construction

Reprise de `Corpodex_v0.1.0-dev.6_chantier.zip`, SHA-256 `15a1abf55b2e8d4bfd2de18f22bc4eb18d2d8c10baf323864cab8b2d189c4666`. Vérification de toutes les entrées du manifeste de la base. Le dossier de conception original et la maquette V5 sont conservés. Le cahier des charges et les 211 décisions restent inchangés. Schéma métier et format de portabilité 4 conservés ; nouveaux index dérivés reconstructibles et préférences. Go 1.27.4, modernc.org/sqlite v1.63.0 (SQLite 3.54.1 WAL), golang.org/x/crypto v0.59.0 ; binaires statiques CGO_ENABLED=0 AMD64 et ARM64 reconstruits depuis le compilateur inclus et des archives extraites dans un répertoire neuf avec cache vide, réseau de modules désactivé. JS embarqué vérifié par recompilation TypeScript. Le contrôle de reproductibilité octet par octet réussi en dev.6 n'a pas été répété sur dev.7. AMD64 exécuté ; ARM64 compilé seulement.

Les 11 archives amont sont conservées et vérifiées. 9 sommes Go sur 11 recoupées avec les références des modules reçus ; les 2 principales n'ont pas de confirmation indépendante sumdb. `BUILD_MANIFEST.json` lie les binaires aux composants réellement compilés. `COMPONENTS.cdx.json` est un inventaire de sources au format CycloneDX 1.5, pas un SBOM d'exécution exhaustif validé par un audit. Les licences et sources amont sont fournies. Le workflow connecté n'a pas été exécuté.

## 2. Développements dev.7

| Domaine | Réalisation | Limite notable |
|---|---|---|
| Profil serveur | Catalogues étiquettes, types, catégories et référentiels ; contrôle des couleurs ; fusion transactionnelle d'étiquettes, anciennes versions intactes | Fusion de tous les référentiels et choix de langue non répercuté dans toute l'interface |
| Notes | Éditeur à syntaxe Markdown bornée, barre d'outils, aperçu échappé, brouillons serveur, reprise/effacement avec contrôle de révision | Pas un éditeur WYSIWYG intégral ; recette tactile/clavier/accessibilité non exhaustive |
| Répertoires | Facettes, tri, pagination, étiquettes, candidatures clôturées masquées par défaut, copie et liens de coordonnées | Libellés par coordonnée, tous champs métier et toutes interactions à compléter |
| Annonces/candidatures | Sélection d'une ancienne version exacte, préservée après envoi | Tous parcours d'acquisition depuis des sites réels non qualifiés |
| Documents | Restauration d'une ancienne version comme nouvelle version ; aucun effacement de l'original | Extraction PDF isolée et visualisation exhaustive manquantes |
| Corbeille | Purge uniquement après mise à la corbeille, code serveur à usage unique lié à la session, à la fiche et à sa révision ; blocage des dépendances historiques | Confirmation de toutes les opérations critiques et politique de nettoyage à compléter |
| Chronos | Échelles jour/semaine/mois/trimestre/an/tout/personnalisé, date repère, précédent/suivant/aujourd'hui, filtres supplémentaires, zoom temporel | Mini-frise, indicateurs passifs d'inactivité, pan et vues personnalisées complètes manquants |
| Constellation | Dispositions radiale, organique et structurée ; filtrage, recherche, profondeur étendue, zoom centré curseur, déplacement des nœuds persisté, recentrage | 160 nœuds affichés au maximum, regroupement adaptatif et vues multiples à compléter |
| Recherche | Tolérance indicative à une faute sur un terme, seulement si aucun résultat exact ; requêtes ensemblistes de contrôle de l'index | Recherche phonétique/historiques facultatifs non complets ; coût des termes très fréquents à grande échelle |
| Stockage | Lecture groupée de listes et snapshots cohérents ; diagnostic FTS par comparaison ensembliste | Mesures du diagnostic et concurrence intensive non exhaustives |

Choix d'implémentation provisoires : 20 brouillons maximum, 300 ko par brouillon (champs autorisés uniquement), 500 entrées par référentiel, noms bornés à 160 caractères ; confirmation de purge valide 5 minutes et non rejouable ; tolérance d'une édition sur un seul terme de 4 à 32 lettres sans guillemets, jusqu'à 12 candidats et vocabulaire plafonné à 50 000 termes ; répertoires à pagination 25/50/100 et graphe limité à 160 nœuds. Markdown échappé au rendu, sans exécution de HTML brut ni images externes. Le stockage de la langue FR/EN ne constitue pas un bilinguisme. Les choix précédents documentés dans les rapports historiques demeurent provisoires sauf modification explicite. Aucun changement de pilote, de licence, d'architecture de déploiement ni d'exigence fonctionnelle.

## 3. Contrôles de la version construite

| Suite | Résultat |
|---|---:|
| Contrôles HTTP, CLI, reprises, migrations et recherche historiques | 135/135 |
| Nouveaux contrôles API dev.7 | 12/12 |
| Total HTTP, CLI et reprise | 147/147 |
| Proxy Nginx réel, TLS et socket Unix | 6/6 |
| Syntaxe des configurations Nginx/systemd | 2/2 |
| Banc de packaging | 12/12 |
| Nouveaux parcours Chromium via pont HTTP | 4/4 |
| Tests Go ordinaires | 23 tests de tête réussis ; fixture de charge exécutée séparément |
| Go vet | Réussi |
| Fixture de charge | 4/4 corpus |

Les logs finaux sont dans `docs/evidence/dev7/`. La suite de régression a été rejouée avec les binaires historiques dev.1/dev.2/dev.3 disponibles, pas seulement avec une base neuve. Le test Chromium utilise la véritable API via un pont Python ; il ne valide pas toute la chaîne de transport du navigateur (cookies/SSE/CSP) ni le multi-appareil. Les contrôles Nginx/TLS sont réels. Le banc de packaging exécute les vrais hooks avec helpers YunoHost/systemd émulés, vrai binaire statique AMD64, vrai socket et vrai SQLite WAL sous un compte non privilégié. Il vérifie création propriétaire, instantané, réinstallation conservatrice, restauration, archive corrompue, rollback avec écriture tardive, upgrade réussi, changement d'URL, diagnostic et récupération du compte, machine ELF des deux assets, désinstallation. Pas un test du core YunoHost. Les 211 cas R001–R211 restent Non testé au sens de la recette intégrale ; aucune validation utilisateur n'a été inscrite à sa place. L'absence d'échec dans les suites exécutées ne permet pas de déclarer l'absence de vulnérabilité ou d'anomalie bloquante.

## 4. Mesures de charge

Fixture `internal/store/performance_corpus_test.go`, activée par `CORPODEX_PERF=1` ; preuve `docs/evidence/dev7/performance.log`. Corpus fictifs reproductibles, insertions transactionnelles groupées avec tables typées, liens, révisions et index ; cardinalités D203 : 127, 9 510, 95 050 objets principaux, plus 10 000 pour D166. Le corpus comprend des relations, archives, doublons et informations incomplètes ; les tâches et la diversité des documents ne couvrent pas encore tous les scénarios. Vérifications d'intégrité et de clés étrangères réussies. 4 sous-tests, 66,13 s au total.

Mesures à chaud sur l'hôte de laboratoire Debian 13, Linux x86_64, 5 vCPU Xeon Platinum 8573C, mémoire disponible totale ~5 947 MiB. Appels directs au stockage Go, pas d'HTTP, de rendu navigateur ni d'extraction de documents. Le test a précédé la dernière optimisation du diagnostic d'intégrité (fonctions mesurées inchangées). Ne pas extrapoler à un serveur YunoHost particulier.

| Objets | Recherche exacte médiane / max (ms) | Recherche fréquente médiane / max (ms) | Fiche médiane (ms) | Snapshot complet médian (ms) | Écriture médiane (ms) |
|---:|---:|---:|---:|---:|---:|
| 127 | 1,079 / 2,303 | 5,214 / 9,089 | 0,073 | 1,619 | 1,704 |
| 9 510 | 0,865 / 1,172 | 211,818 / 241,549 | 0,101 | 93,498 | 6,603 |
| 10 000 | 0,864 / 1,888 | 212,790 / 262,350 | 0,069 | 138,599 | 10,939 |
| 95 050 | 1,056 / 1,362 | 2 162,184 / 2 356,006 | 0,069 | 846,491 | 44,645 |

9 essais par recherche et lecture, 3 snapshots, 5 écritures. Base+WAL : 1 174 208 / 43 791 768 / 44 974 872 / 421 678 472 octets selon corpus. À 10 000 objets, les deux requêtes mesurées respectent l'objectif de 300 ms au niveau stockage uniquement. À 95 050 objets, le terme fréquent atteint 2,16 s en médiane ; l'instantané complet 0,85 s. La latence HTTP, le temps d'affichage, la propagation SSE, la consommation mémoire au repos et les autres scénarios de charge restent à qualifier. Aucun taux de conformité ne peut être extrapolé de ces mesures.

## 5. État de la couverture des 20 CDC

| CDC | Socle existant (dev.1 à dev.7) | Écarts non soldés, exemples significatifs |
|---|---|---|
| 01 Bureau | V5, fenêtres, composition et favoris serveur | Recette stricte V5 et multi-device |
| 02 Entreprises | Fiches, liens, tags, fusion, filtres | Exhaustivité des champs/actions et contrôle des fusions complexes |
| 03 Contacts | Fiches, coordonnées multiples, liens courants/historiques | Libellés de coordonnées et parcours complets |
| 04 Annonces | Texte, versions, acquisition contrôlée, statuts | Acquisition publique réelle et import intelligent exhaustif |
| 05 Candidatures | Liens de versions, jalons, Kanban, transmissions | Recette de tous les champs et transitions |
| 06 Événements | Liens, notes, versions, brouillons, gestion | Éditeur complet, parcours contextuels et catégories |
| 07 Chronos | 3 vues, échelles et filtres, exports | Mini-frise, durées d'inactivité, vues mémorisées, navigation exhaustive |
| 08 Constellation | Liens, filtres, disposition, profondeur, exports | Densité adaptative, groupes, vues multiples, interactions complètes |
| 09 Agenda | Calendrier, récurrences, rappels internes | Envoi e-mail réel et recette des canaux et notifications |
| 10 Campagnes | Liens, objectifs, comparaisons | Recette de tous les contextes et tableaux de bord |
| 11 Documents | Originaux, versions, restauration, transmissions, index local | PDF isolé, visualiseurs et extraction, associations multiples de même type |
| 12 Recherche | Palette, FTS, filtres, historique des versions, faute simple | Historiques facultatifs, pertinence et tolérance étendues |
| 13 Statistiques | Jalons explicites, délais et comparaisons | Exhaustivité des indicateurs et tableaux personnalisés |
| 14 Portabilité | ZIP fiche/intégral, chiffrement, archives, purge | Pannes complexes et couverture de toutes dépendances |
| 15 Intégrité | FK, révisions, contrôles, fusion/annulation | Résolution assistée de conflits, incidents physiques, réparations exhaustives |
| 16 Paramètres | Préférences serveur, thèmes, référentiels, sécurité | Bilinguisme intégral, réinitialisations et réglages complets |
| 17 Architecture | Go statique, SQLite WAL, TypeScript, REST/SSE, builds autonomes | Performances de bout en bout, audit et ARM64 natif |
| 18 Sécurité | Propriétaire, TOTP, sessions, contrôles API/SSRF/archives, chiffrement | Audit exhaustif, isolation PDF/systemd, confirmation de toutes opérations critiques |
| 19 YunoHost | Manifeste v2, hooks, assets, panneau | Cycle natif, rollback, migration interarchitecture, GitHub et D188 |
| 20 Recette | Matrice, tests et fixtures, historique, guides, inventaire | 211 recettes complètes, environnements, audit, qualification finale |

Ce tableau est un état partiel, pas une modification contractuelle ni une liste exhaustive des écarts. La matrice `recette-etat.json` contient les exigences originales, actions et résultats attendus, avec preuves partielles ajoutées. Les rapports antérieurs sont dans `docs/history/`.

## 6. Blocages et décision de livraison

- L'environnement de travail ne contient pas de système YunoHost 12.1.43/Debian 12 natif, systemd opérationnel pour ces unités, ni émulateur/hôte ARM64. Les hooks ont été testés dans un banc, pas sur un serveur réel. L'installation, la restauration et la mise à jour natives restent non qualifiées.
- Aucun environnement d'extraction PDF suffisamment isolé : test Landlock renvoyant ENOSYS, pas de bwrap disponible. L'extraction reste désactivée plutôt que de supprimer l'exigence d'isolation. Pas d'envoi d'e-mail réel ni d'acquisition d'annonce publique réelle validés. Pas d'audit complet, de confirmation sumdb des deux modules principaux ni de qualification multi-navigateurs/appareils.
- Les dépôts prévus `regelius/corpodex` et `regelius/corpodex_ynh` n'étaient pas accessibles lors des vérifications antérieures (404) ; le connecteur ne permet pas de les créer. Aucun dépôt tiers ou existant n'a été utilisé comme substitut. Les assets sont locaux, aucune URL de release inexistante n'est déclarée. D188 demeure en suspens : le code YunoHost examiné en dev.6 (commit 57eb73fac3a865a7d6b666ee0e067b7e6d3b1496, non certifié identique à 12.1.43) renvoie `url_required` hors catalogue ; la détection automatique via GitHub seul n'est pas démontrée. Aucun catalogue personnalisé ajouté.
- Les écarts fonctionnels ci-dessus ne sont pas tous imputables à l'environnement. Ils restent du développement à effectuer ; la présente étape ne satisfait donc pas D197 ni D211. La demande d'aller jusqu'au bout n'est pas intégralement réalisée. Ne pas utiliser l'archive comme logiciel fini ou déclarer tous les contrôles d'acceptation réussis. Aucun feu vert intermédiaire ni manipulation technique supplémentaire demandé au propriétaire.

Livraison de conservation : sources, binaires, dépendances exactes, compilateur, références, scripts de tests, preuves, inventaire et paquet technique. Les SHA-256 des fichiers sont vérifiés dans les archives. Ne pas installer sur un serveur réel avant correction des écarts et qualification.
