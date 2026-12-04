# Corpodex v0.1.0-dev.10 — consolidation de l'espace de travail

Date : 2 décembre 2026. **Statut : développement avancé, qualification partielle.** Pas de v0.1.0 intégrale ni d'autorisation de production. Aucun changement de périmètre des 211 décisions et aucun accès au serveur du propriétaire.

## 1. Base et construction

Reprise exacte de `Corpodex_v0.1.0-dev.9_chantier_autonome.zip`, SHA-256 `1c40204d1a7041f1b40fa4653a62e4e92a14bcfdaecfe5efe9301ff9ab269b5d`, 307 fichiers vérifiés avant modifications. Schéma SQLite 5 et ZIP portable v5 inchangés. Référentiels originaux et preuves antérieures conservés. Construction autonome à partir des 11 archives amont, Go 1.27.4, modernc.org/sqlite v1.63.0 (SQLite 3.54.1 WAL), Argon2id x/crypto v0.59.0, TypeScript 5.8.3. Les binaires statiques AMD64 et ARM64 ont été reconstruits à partir d'un cache de modules neuf, sans réseau ni CGO. AMD64 exécuté ; ARM64 uniquement compilé. Les onze ZIP et l'archive du compilateur sont inclus. Neuf sommes Go recoupées entre modules ; aucune confirmation indépendante du registre des sommes pour les deux modules directs. La reproductibilité octet par octet a été démontrée historiquement en dev.6, non mesurée à nouveau ici. Manifestes et assets locaux hachés ; pas de fausse URL de release. Manifeste YunoHost `0.1.0-dev.10~ynh1`.

## 2. Développements réalisés et réserves

| Domaine | Réalisation | Réserve |
|---|---|---|
| Campagnes | Sélecteur de contexte facultatif dans header ; préremplissage des nouvelles entrées compatibles ; tableau de compteurs/graphique de candidatures et raccourcis vers vues contextualisées | Calcul des liens directs et inférés limités ; pas qualification exhaustive de tous les raccourcis et cas relationnels |
| Widgets | Ajout, retrait, déplacement par ordre ou glisser-déposer, tailles en cellules, profil serveur, adaptation viewport | Dix widgets possibles, deux tailles par axe, tableau de synthèse ; personnalisation au pixel et toutes les statistiques non couvertes |
| Documents | Import simple, multifichier et dépôt, validation côté serveur et limite réglable ; transaction commune fiche/version/original par fichier, résultats individuels et reprise des refus | 20 fichiers par lot UI, 1–32 Mio par fichier, pas d'atomicité du lot entier ; métadonnées communes et titre initial dérivé du nom ; ancienne route conservée |
| Bibliothèque | Arborescence virtuelle de catégories, liste/cartes/tableau, filtre et pagination persistants | Catégories de la page filtrée courante, non arbre exhaustif de toute la base ; visionneuse PDF textuelle et aperçu Office simplifié |
| Paramètres | Noyau Système et huit branches ; stockage, référentiels, sécurité, maintenance, archives, accès aux réglages métier | Composition initiale personnalisable, tous les réglages de modules et de notifications non épuisés |
| Apparence et formats | Clair/sombre/auto, accent, fond uni/dégradé, transparence, flou, densité, texte et durée d'animation ; date locale/ISO, fuseau, semaine, devise par défaut | Pas d'image de fond ; bilinguisme et formatage de tous les écrans non exhaustifs |
| Stockage | Taille logique SQLite, taille des fichiers DB/WAL/SHM, volume logique des originaux dédupliqués, espace disponible, nombres de versions/index/journal | Pas de taille exacte et séparée des index et du journal ; métriques de lecture non figées dans un instantané |
| Réinitialisations | Apparence, composition du Bureau, préférences par répertoire et réglages usuels globaux | La remise à zéro globale vide la composition, widgets personnalisés, vues nommées et désactive les historiques/notifications ; elle ne supprime pas les fiches, brouillons, originaux, référentiels ni les historiques stockés |
| Intégrité et sécurité | Validation du profil, compensation d'échec SQL pour les deux routes de fichiers, synchronisation des parents ; révisions fusion et reports entiers, statuts actions exacts | Revue ciblée, pas d'audit complet ni résistance garantie à toute panne physique |

Choix techniques provisoires : plafond de 20 fichiers par lot UI, 1–32 Mio par fichier (32 par défaut), métadonnées communes ; conservation individuelle des réussites, pas de transaction couvrant tous les fichiers. Tableau de bord en grille de deux colonnes, tailles 1 ou 2 cellules par axe ; sur mobile, une colonne. La campagne active est un défaut de création et non une restriction globale. Les liens indirects d'une campagne ne sont pas assimilés automatiquement à toutes les interactions historiques d'une entreprise. Apparence bornée (opacité 40–100 %, flou 0–20 px, texte 85–125 %, animation 100–600 ms). Écrans principaux traduits en partie ; contenus personnels non traduits. Sur petit écran, aide et déconnexion déplacées dans les paramètres pour maintenir les actions principales visibles. Un libellé long du noyau peut se replier en fenêtre étroite ; pas de qualification visuelle exhaustive.

## 3. Contrôles de livraison

| Suite | Résultat |
|---|---:|
| Régression HTTP, CLI, reprises, migrations et PDF dev.9 et antérieures | 175/175 |
| Proxy Nginx réel TLS/socket | 6/6 |
| Syntaxe Nginx et systemd | 2/2 |
| Nouveaux contrôles espace de travail et imports | 13/13 |
| Durcissement des révisions, statuts et reports | 3/3 |
| Reprise réelle dev.9 et restauration ZIP v5 | 2/2 |
| Sous-total HTTP, CLI, reprise et PDF (sans proxy/syntaxe) | 193/193 |
| Total avec proxy et syntaxe | 201/201 |
| Banc de packaging émulé | 12/12 |
| Nouveaux parcours Chromium via pont HTTP | 10/10 |
| Suite Go ordinaire et go vet | Réussis |
| Construction Go statique hors connexion | AMD64 et ARM64 réussies |

Rejouées sur les binaires effectivement livrés, après les derniers durcissements. Les tests intermédiaires `api-first.log` et `browser-first.log` sont conservés sans double comptage. Le binaire final AMD64 a été exécuté ; ARM64 cross-compilé uniquement. 159 lignes de la matrice comportent une trace partielle cumulée, les 211 résultats de recette intégrale restent « Non testé ».

Les suites Go et vet sont exécutées par la reconstruction hors connexion. Les binaires ne sont pas le pilote CGO de laboratoire. Les contrôles précédents restent archivés ; les nouvelles preuves ne sont pas des validations complètes des 211 exigences. Chromium utilise un pont HTTP vers l'API réelle, non un navigateur natif derrière le proxy. Nginx/TLS/socket Unix sont réellement testés séparément. Le banc de packaging exécute les hooks avec helpers et systemd émulés et le vrai backend non-root. Aucun environnement YunoHost natif, ARM64 natif, envoi réel SMTP, ni qualification du confinement PDF sous l'unité Bookworm n'est revendiqué. Voir `docs/evidence/dev10/`. Le trigger de refus SQL est créé exclusivement par le test sur une base temporaire.

## 4. Revue de sécurité

`SECURITY_REVIEW_dev10.md` consigne les constats réellement examinés, les corrections et leurs preuves, ainsi que les limites. Sont notamment couverts : validation des nouveaux réglages, vérification des révisions, compensation d'échecs SQL et conservation des blobs référencés. Les protections antérieures de transport, auth, chiffrement et extraction PDF sont conservées et testées par leurs suites. Les délais et plafonds applicatifs ne garantissent pas la résistance aux charges hostiles. La revue est ciblée, non un audit intégral des 12 000 lignes Go, de l'interface, de tous les parseurs, des dépendances et des hooks privilégiés. La vérification externe des vulnérabilités, fuzzing, courses, incidents physiques, charge et qualification multi-navigateurs restent nécessaires. Impossible de déclarer l'absence de P0/P1 ou de vulnérabilité critique.

## 5. État des vingt CDC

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
| 11 Documents | Originaux, versions, restauration, transmissions, index PDF isolé, liens multiples, import atomique multi et catégories | Visionneuses complètes, arbre global, scénarios complets et isolation Debian 12 |
| 12 Recherche | Palette, FTS, filtres, historique versions, faute simple, PDF et historiques privés | Pertinence et tolérance étendues, exhaustivité des commandes et filtres |
| 13 Statistiques | Jalons explicites, délais, comparaisons et widgets configurables | Exhaustivité des indicateurs, qualification tableau de bord multi-device |
| 14 Portabilité | ZIP fiche/intégral, chiffrement, archives, purge, vues | Pannes complexes et couverture de toutes dépendances |
| 15 Intégrité | FK, révisions, contrôles, fusion/annulation, import atomique | Résolution assistée de conflits, incidents physiques, réparations exhaustives |
| 16 Paramètres | Noyau orbital, apparence, formats, réglages répertoires, stockage, référentiels, sécurité, réinitialisations | FR/EN intégral, image de fond, raccourcis/composition, centralisation exhaustive par module, tailles détaillées |
| 17 Architecture | Go statique, SQLite WAL, TypeScript, REST/SSE, builds autonomes | Performances de bout en bout, audit et ARM64 natif |
| 18 Sécurité | Propriétaire, TOTP, sessions, API/SSRF/archives, chiffrement, PDF isolé | Audit exhaustif, charge hostile, confinement systemd natif et dépendances |
| 19 YunoHost | Manifeste v2, hooks, assets, panneau | Cycle natif, rollback, migration interarchitecture, GitHub et D188 |
| 20 Recette | Matrice, tests et fixtures, historique, guides, inventaire | 211 recettes complètes, environnements, audit, qualification finale |

Les 211 exigences exactes sont conservées dans `recette-etat.json`. Aucun verdict complet n'a été changé. Les traces partielles ne constituent pas un taux d'achèvement. Les mesures de performance de dev.7 sont conservées, non rejouées : recherche fréquente médiane 212,790 ms à 10 000 objets, max 262,350 ms ; à 95 050 objets, médiane 2 162,184 ms (stockage uniquement, non latence HTTP ou rendu).

## 6. Écarts de livraison et blocages externes

- **Fonctionnel** : la campagne, les widgets, les imports et le noyau orbital ont substantiellement avancé mais les réserves ci-dessus ne sont pas uniquement imputables à l'environnement. D197 et D211 restent ouvertes ; ce n'est pas la candidate fonctionnellement intégrale. Le bilinguisme intégral, la fidélité des éditeurs et visionneuses et la personnalisation exhaustive ne sont pas déclarés finis.
- **Qualification** : l'environnement est Linux AMD64, Debian 13, sans core YunoHost ni PID 1 systemd cible ni exécution ARM64. Le banc ne remplace pas la recette native de YunoHost 12.1.43/Debian 12. Restent qualification navigateur/appareils réels, isolation PDF dans le service, SMTP local, incidents physiques et audit intégral.
- **Distribution** : les deux dépôts `regelius/corpodex` et `regelius/corpodex_ynh` ont été revérifiés dans cette étape et renvoient 404. Aucune création de dépôt exposée par le connecteur. Pas de publication, pas de détournement d'un autre dépôt. D188 reste ouvert : le core YunoHost examiné historiquement (commit `57eb73fac3a865a7d6b666ee0e067b7e6d3b1496`, non certifié identique à 12.1.43) renvoie `url_required` hors catalogue ; URL explicite supportée côté core, détection et déclenchement webadmin non démontrés. Aucun catalogue personnalisé introduit sans accord.
- **Dépendances** : les onze sources et le compilateur sont inclus ; aucun téléchargement demandé au propriétaire. Vérification indépendante des sommes des deux modules directs et audit de vulnérabilités encore ouverts.

La livraison comprend un chantier complet et un paquet technique réservé au banc isolé, avec les deux binaires et leurs assets, la documentation et les preuves. Elle ne constitue pas un paquet à installer sur un serveur réel. Les exigences n'ont pas été réduites pour donner artificiellement un verdict de fin de développement.
