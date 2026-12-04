# Corpodex — dossier de consolidation de recette

**Version technique : 0.1.0-dev.11. Date : 2 décembre 2026.** Développement avancé ; qualification partielle. Ni release candidate intégrale conforme à D197, ni version stable D211. Aucun accès au serveur du propriétaire, aucune publication. Les 211 décisions restent inchangées.

## Construction

Reprise exacte de `Corpodex_v0.1.0-dev.10_chantier_autonome.zip`, SHA-256 `9cdbfadcf81f32db2d732f6dd768ed101ca1395076951c7a624535867bc2ff38` ; 328 fichiers vérifiés avant modification. Schéma SQLite 5 et ZIP portable 5 inchangés. Construction autonome à partir des 11 archives amont et du compilateur Go 1.27.4 inclus : modernc.org/sqlite v1.63.0 (SQLite 3.54.1 WAL), Argon2id x/crypto v0.59.0, interface TypeScript. Compilation statique sans CGO AMD64 et ARM64, cache de modules neuf, sans réseau. AMD64 exécuté ; ARM64 cross-compilé uniquement. Inventaire des modules et SHA-256 locaux ; deux sommes Go directes non confirmées indépendamment. Reproductibilité octet par octet prouvée historiquement en dev.6, non mesurée à nouveau. Manifeste packaging `0.1.0-dev.11~ynh1`. Assets locaux inclus sans fausses URL de release.

## Fonctions et corrections de cette consolidation

| Domaine | Résultat et réserve |
|---|---|
| Visionneuse PDF | Rendu réel par page de la version choisie, navigation, zoom, aperçu texte, téléchargement original. Exécution de pdftoppm dans le worker isolé Linux, sortie PNG bornée et réencodée, accès authentifié. Résolution maximale de 1600 px, 12 Mio, pages 1 à 10 000, annotations masquées, pas de nombre total de pages. Refus si confinement indisponible. |
| Bibliothèque | Arborescence virtuelle sur toutes les catégories du résultat filtré, pas uniquement la page courante ; sélection et pagination indépendantes. |
| Langue | Dictionnaire de 656 libellés, localisation étendue, page de connexion FR/EN, choix initial dans le manifeste YunoHost ; initialisation atomique du propriétaire et de la langue. Les textes personnels ne sont jamais traduits. Les messages dynamiques et autres écrans ne sont pas tous localisés. |
| Profil serveur | Sérialisation des sauvegardes locales ; conservation d'une modification pendant une réponse retardée. Les conflits entre appareils gardent le contrôle par révision ; recette des fusions complexes ouverte. |
| Sessions | La reconnexion peut remplacer le cookie de session courante même au plafond de 32 sessions. Le code de second facteur peut encore être consommé avant un refus au plafond ; à consolider. |
| Reprise | Instance dev.10 réelle et ZIP v5 restaurés : données, versions, original documentaire, historique et réglages vérifiés. |

## Résultats effectivement rejoués

| Suite | Résultat |
|---|---:|
| Régression HTTP, CLI, PDF, migrations et reprises | 193/193 |
| Proxy Nginx réel TLS/socket | 6/6 |
| Syntaxe Nginx et systemd | 2/2 |
| Nouveaux contrôles de rendu PDF | 8/8 |
| Langue et plafond de sessions | 4/4 |
| Reprise réelle dev.10 et ZIP v5 | 2/2 |
| Total HTTP, CLI, PDF et reprise hors proxy/syntaxe | 207/207 |
| Total avec proxy et syntaxe | 215/215 |
| Banc de packaging émulé | 12/12 |
| Parcours Chromium dev.10 rejoués | 10/10 |
| Nouveaux parcours Chromium | 4/4 |
| Suite Go et go vet | Réussis |
| Suite Go avec détecteur de courses | Réussie |
| Construction statique hors connexion | AMD64 et ARM64 réussies |

Les résultats figurent dans `docs/evidence/dev11/` : `regression.log`, `visual.log`, `language.log`, `migration.log`, `package.log`, `ui10.log`, `browser.log`, `build.log`, `race.log` et `bin-check.log`. Les deux captures PDF sont issues de données de test. L'interface est vérifiée par Chromium via pont HTTP vers l'API réelle, non en navigation native complète derrière le proxy. Le proxy est réellement testé séparément. Le banc de packaging exécute les hooks et le binaire réel avec helpers et systemd émulés, et ne constitue pas un test de YunoHost natif. Le test race porte sur les suites Go existantes, non sur la totalité des chemins de concurrence. La dernière mesure de performance reste celle de dev.7 ; elle n'a pas été rejouée. Les preuves historiques sont conservées dans le recueil et les anciens rapports.

## Couverture des vingt CDC et limites non soldées

| CDC | Socle cumulé | Écarts non soldés (exemples) |
|---|---|---|
| 01 Bureau | V5, fenêtres, composition, favoris et profil | Recette stricte V5 et concurrence multi-appareils, raccourcis exhaustifs |
| 02 Entreprises | Fiches, liens, tags, fusion, filtres | Exhaustivité des champs/actions et fusions complexes |
| 03 Contacts | Fiches, coordonnées multiples libellées, liens actuels/historiques | Recette de tous les champs et arbitrages fins |
| 04 Annonces | Texte, versions, acquisition contrôlée et statuts | Acquisition publique réelle et import intelligent exhaustif |
| 05 Candidatures | Liens de versions, jalons, Kanban, transmissions | Recette de tous les champs et transitions |
| 06 Événements | Liens, notes visuelles et texte, versions, brouillons | Éditeur enrichi intégral, conversion sans perte de tous les cas, parcours contextuels |
| 07 Chronos | 3 vues, échelles, filtres, mini-frise, vues nommées, intervalles, exports | Navigation et interactions exhaustives, recette des exports |
| 08 Constellation | Liens, filtres, disposition, profondeur, vues nommées, repli contacts, exports | Graphes denses et interactions exhaustives, recette mobile |
| 09 Agenda | Calendrier, récurrences, rappels internes, SMTP local optionnel | MTA et envoi réel, canaux et notifications natives |
| 10 Campagnes | Liens, objectifs, comparaisons, contexte et tableau | Recette de chaque lien direct/indirect et raccourci de contexte |
| 11 Documents | Originaux, versions, restauration, transmissions, index PDF isolé, liens multiples, import atomique multi et catégories | Rendu PDF natif sous Debian 12, fidélité des autres aperçus et scénarios complets |
| 12 Recherche | Palette, FTS, filtres, historique versions, faute simple, PDF et historiques privés | Pertinence et tolérance étendues, exhaustivité des commandes et filtres |
| 13 Statistiques | Jalons explicites, délais, comparaisons et widgets configurables | Exhaustivité des indicateurs, qualification tableau de bord multi-device |
| 14 Portabilité | ZIP fiche/intégral, chiffrement, archives, purge, vues | Pannes complexes et couverture de toutes dépendances |
| 15 Intégrité | FK, révisions, contrôles, fusion/annulation, import atomique | Résolution assistée de conflits, incidents physiques, réparations exhaustives |
| 16 Paramètres | Noyau orbital, apparence, formats, réglages répertoires, stockage, référentiels, sécurité, réinitialisations | FR/EN intégral (localisation étendue), image de fond, raccourcis/composition, centralisation exhaustive par module, tailles détaillées |
| 17 Architecture | Go statique, SQLite WAL, TypeScript, REST/SSE, builds autonomes | Performances de bout en bout, audit et ARM64 natif |
| 18 Sécurité | Propriétaire, TOTP, sessions, API/SSRF/archives, chiffrement, PDF isolé | Audit exhaustif, charge hostile, confinement systemd natif et dépendances |
| 19 YunoHost | Manifeste v2, hooks, assets, panneau | Cycle natif, rollback, migration interarchitecture, GitHub et D188 |
| 20 Recette | Matrice, tests et fixtures, historique, guides, inventaire | 211 recettes complètes, environnements, audit, qualification finale |

La matrice `recette-etat.json` contient les 211 décisions exactes, 160 lignes avec preuves partielles cumulées. Aucune recette intégrale ni acceptation utilisateur n'est déclarée. Le nombre de contrôles n'est pas un taux de conformité. La revue ciblée est consignée dans `SECURITY_REVIEW_dev11.md` ; elle ne permet pas de déclarer l'absence de P0/P1 ou de vulnérabilité critique.

## Décision de livraison et obstacles

Le chantier est archivé dans son intégralité. Le paquet technique contient les binaires statiques et les hooks, mais est réservé aux essais isolés de développement : ne pas installer sur un serveur réel ni entrer de données personnelles. Il reste des écarts de réalisation, pas seulement des vérifications externes : localisation intégrale, fidélité de l'éditeur et des autres visionneuses, exhaustivité des réglages, interactions et cas relationnels, entre autres dans le tableau. D197 ne peut donc pas être déclaré satisfait.

L'environnement est Debian 13 AMD64 sans core YunoHost, sans systemd en PID 1 ni moteur disponible d'exécution ARM64. Les essais natifs sur YunoHost 12.1.43/Debian 12, l'isolation réelle du service Poppler, la restauration interarchitecture, l'envoi SMTP réel, les navigateurs et appareils réels, la recette des 211 exigences, le fuzzing et l'audit exhaustif restent ouverts. La précédente vérification GitHub des dépôts `regelius/corpodex` et `regelius/corpodex_ynh` renvoyait 404 ; aucune création de dépôt n'est exposée par le connecteur. Aucune publication ni modification d'Orrery. D188 reste ouvert : le core YunoHost examiné historiquement (commit `57eb73fac3a865a7d6b666ee0e067b7e6d3b1496`, non certifié identique à 12.1.43) renvoie `url_required` hors catalogue ; mise à jour par URL explicite supportée côté core, détection et déclenchement webadmin non démontrés. Aucun catalogue personnalisé introduit.

Le propriétaire n'a pas à compiler, récupérer de dépendances ou approuver une étape de développement. La livraison ne doit toutefois pas être interprétée comme l'achèvement de la version intégrale demandée ni comme une autorisation de production.
