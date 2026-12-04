# Corpodex 0.1.0-dev.9 — Consolidation et qualification partielle

2 décembre 2026. **Chantier de développement, non qualifié pour production.** Cette étape n'est pas une v0.1.0 intégrale. Le périmètre des 211 décisions n'a pas été modifié. Aucune intervention sur le serveur du propriétaire, aucun téléchargement supplémentaire demandé, aucune publication GitHub.

## 1. Base exacte et construction

Reprise de `Corpodex_v0.1.0-dev.8_chantier_autonome.zip`, SHA-256 `555c02aff866eab3322fe47523d43be9fcc632c1b37c471160a7a3092e71b145`, toutes les empreintes internes vérifiées avant modification. Référentiels de conception, V5, rapports et preuves antérieurs conservés. Le schéma métier passe de 4 à 5. Le format ZIP portable passe de 4 à 5, avec lecture des formats 1 à 5. Ne pas rétrograder.

Construction autonome avec Go 1.27.4 et les 11 archives amont exactes, sans réseau, sans CGO. TypeScript 5.8.3, comparaison du JS embarqué, Go test et vet réussis. Binaires statiques AMD64 et ARM64, modernc.org/sqlite v1.63.0 (SQLite 3.54.1 WAL), golang.org/x/crypto v0.59.0. AMD64 exécuté ; ARM64 compilé seulement. Reconstruction à partir des sources réextraites et d'un cache de modules neuf, sans répétition du contrôle octet par octet déjà réalisé en dev.6. Les 11 archives sont hachées ; les sommes Go de 9 modules sont recoupées entre modules. Les deux modules principaux restent sans confirmation indépendante du registre de sommes Go (nouvelle tentative indisponible). L'inventaire CycloneDX ne constitue pas un SBOM de sécurité exhaustif. Assets locaux déterministes et manifeste `0.1.0-dev.9~ynh1`, sans URL de release inexistante.

## 2. Développements réalisés

| Domaine | Réalisation | Réserve |
|---|---|---|
| Documents | Associations multiples à entreprises, offres, candidatures, événements et actions, en plus des contacts et campagnes ; anciens champs simples conservés | Import multifichier, arborescence virtuelle et visualiseurs exhaustifs non soldés |
| Relations et intégrité | Validation des types et cibles des liens actuels ; historique protégé avant purge ; contrôle supplémentaire à la restauration ZIP v5 | Ne remplace pas l'audit de toutes les opérations de fusion, d'annulation et de corruption |
| Export et recherche | Les documents associés à plusieurs entreprises sont retrouvés par le filtre société et dans l'archive de fiche correspondante ; originaux inchangés | Qualification exhaustive de toutes les facettes et relations indirectes non réalisée |
| Confidentialité | Historiques privés de recherches et consultations distincts, opt-in, dédoublonnés et effaçables ; protection contre l'écrasement par un autre écran | Inclus dans un export portable complet si présents ; l'utilisateur peut les effacer séparément |
| Constellation | Repli/déploiement des contacts actuels par société, préservation du contexte/selection, mémorisation des options de vue | Plafond de 160 nœuds maintenu ; interactions complètes et mobile à qualifier |
| Notes | Mode visuel facultatif, source texte préservée si aucune modification, toolbar, brouillon et collage texte ; stockage sous forme Markdown bornée | Conversion non garantie sans perte pour tous les cas de mise en forme imbriqués ; éditeur complet D41 non soldé |
| FR/EN | Sélecteur fonctionnel et persistant, localisation des principaux libellés, noms et contenus personnels non traduits | Localisation incomplète : messages, certains écrans, dates et formats régionaux restent à traiter |
| HTTP | Délai de réponse normal de 90 s, SSE avec délais explicites | Exports lourds et comportement sous charge hostile non qualifiés |
| Packaging | Binaires et assets synchronisés avec schéma 5 ; tests des hooks historiques rejoués | Native YunoHost/systemd et ARM64 non qualifiés |

Choix techniques provisoires non explicitement arbitrés : 50 entrées distinctes par historique, requêtes enregistrées limitées à 500 octets, historique privé inclus dans le ZIP complet ; le repli cible les contacts actuellement rattachés, non toutes les arêtes historiques. Le mode visuel repose sur une conversion bornée et les commandes d'édition du navigateur ; le mode texte reste disponible. Délai de réponse HTTP de 90 s (les flux SSE ont une gestion séparée). L'anglais concerne les libellés applicatifs explicitement localisés et non les données personnelles. Le test Chromium couvre des cas précis, pas une preuve de compatibilité inter-navigateurs ou de fidélité de tout contenu enrichi.

## 3. Contrôles de la version finale

| Suite | Résultat |
|---|---:|
| Régression HTTP, CLI, reprises, migrations (dev.7 et antérieurs) | 147/147 |
| Contrôles API et sécurité dev.8 | 9/9 |
| Extraction PDF et isolation dev.8 | 7/7 |
| Nouveaux contrôles API, migration et portabilité dev.9 | 12/12 |
| Sous-total HTTP, CLI, reprises, migrations et PDF | 175/175 |
| Proxy Nginx réel TLS/socket | 6/6 |
| Syntaxe Nginx et systemd | 2/2 |
| Total régression incluant proxy et syntaxe | 183/183 |
| Banc de packaging émulé | 12/12 |
| Nouveaux parcours Chromium via pont HTTP | 6/6 |
| Suite Go ordinaire et go vet | Réussis |
| Construction Go statique hors connexion | AMD64 et ARM64 réussies |

Les preuves historiques des versions précédentes sont conservées séparément. Les tests Go incluent les suites acquisition, auth, deployment, document, portablecrypt, report, server, store. Le fichier `rebuild.log` contient la construction et le résultat des suites. Les contrôles API et migrations ont utilisé le binaire statique AMD64 de la livraison, avec les anciens binaires historiques dev.1/2/3/8 quand nécessaires. Les tests Chromium utilisent un pont HTTP vers l'API réelle, non un navigateur natif derrière le proxy. Les essais Nginx utilisent un vrai socket Unix et TLS ; les hooks sont exécutés avec helpers et systemd émulés, dans un environnement isolé. Le PDF est testé sous compte non privilégié avec sonde obligatoire ; le transport SMTP n'est pas un envoi réel sur YunoHost. Aucun test de production ou accès au serveur du propriétaire. La revue de sécurité est ciblée, non un audit intégral.

Preuves : `docs/evidence/dev9/{rebuild,regression-final,package-final,browser-final,assets-final}.log`. Le log `regression.log` et `completion-first.log` sont des essais intermédiaires, non comptés deux fois. Les 211 cas R001–R211 restent « Non testé » au sens de la recette intégrale ; 146 lignes ont une trace de preuve partielle (toutes versions confondues), ce qui n'est pas un pourcentage d'achèvement. Le référentiel original reste inchangé ; les champs d'implémentation et de preuve décrivent les éléments effectivement couverts, pas un verdict de recette complète.

## 4. Performances

Les mesures de dev.7 sont conservées, non rejouées en dev.9 : 10 000 objets, recherche fréquente médiane 212,790 ms, maximum 262,350 ms ; 95 050 objets, médiane 2 162,184 ms. Mesure directe du stockage, non latence HTTP ou rendu navigateur. Il reste à qualifier les objectifs de performance de bout en bout, RAM, charge concurrente et conditions réelles. Voir `history/RAPPORT_ETAT_dev7.md`.

## 5. Couverture des 20 CDC : bilan et reste à faire

| CDC | Socle existant (dev.1 à dev.9) | Écarts non soldés (exemples) |
|---|---|---|
| 01 Bureau | V5, fenêtres, composition et favoris serveur, notifications profil | Recette stricte V5 et concurrence multi-device ; réglages exhaustifs de composition |
| 02 Entreprises | Fiches, liens, tags, fusion, filtres | Exhaustivité des champs/actions et fusions complexes |
| 03 Contacts | Fiches, coordonnées multiples libellées, liens actuels/historiques | Recette de tous les champs et arbitrage fin des fusions |
| 04 Annonces | Texte, versions, acquisition contrôlée, statuts | Acquisition publique réelle et import intelligent exhaustif |
| 05 Candidatures | Liens de versions, jalons, Kanban, transmissions | Recette de tous les champs et transitions |
| 06 Événements | Liens, notes visuelles et texte, versions, brouillons | Éditeur enrichi intégral, catégories et parcours contextuels |
| 07 Chronos | 3 vues, échelles, filtres, mini-frise, vues nommées, intervalles, exports | Navigation et interactions exhaustives, recette des exports |
| 08 Constellation | Liens, filtres, disposition, profondeur, vues nommées, repli contacts, exports | Groupements et interactions exhaustifs, recette mobile et graphes denses |
| 09 Agenda | Calendrier, récurrences, rappels internes, SMTP local optionnel | MTA et envoi réel, canaux et notifications natives |
| 10 Campagnes | Liens, objectifs, comparaisons | D79 tableau de bord complet, D80 campagne active et préremplissage dans le header |
| 11 Documents | Originaux, versions, restauration, transmissions, index PDF isolé, associations multiples | D87 import multiple/glisser-déposer et limites configurables, D89 visualiseurs complets, D91 arborescence virtuelle, isolation Debian 12 |
| 12 Recherche | Palette, FTS, filtres, historique versions, faute simple, PDF et historiques privés | Pertinence et tolérance étendues, exhaustivité des commandes et filtres |
| 13 Statistiques | Jalons explicites, délais et comparaisons | Exhaustivité des indicateurs, D115 tableaux de bord personnalisables (widgets, déplacements, dimensions) |
| 14 Portabilité | ZIP fiche/intégral, chiffrement, archives, purge, vues | Pannes complexes et couverture de toutes dépendances |
| 15 Intégrité | FK, révisions, contrôles, fusion/annulation | Résolution assistée de conflits, incidents physiques, réparations exhaustives |
| 16 Paramètres | Préférences serveur, thèmes, référentiels, sécurité, langue partielle | D139 noyau orbital complet, D140 localisation et formats régionaux, D141 apparence, D142–D143 préférences exhaustives, D146 stockage, D150 réinitialisations sélectives |
| 17 Architecture | Go statique, SQLite WAL, TypeScript, REST/SSE, builds autonomes | Performances de bout en bout, audit et ARM64 natif |
| 18 Sécurité | Propriétaire, TOTP, sessions, API/SSRF/archives, chiffrement, PDF isolé | Audit exhaustif, charge hostile, confinement systemd natif et dépendances |
| 19 YunoHost | Manifeste v2, hooks, assets, panneau | Cycle natif, rollback, migration interarchitecture, GitHub et D188 |
| 20 Recette | Matrice, tests et fixtures, historique, guides, inventaire | 211 recettes complètes, environnements, audit, qualification finale |

Ce tableau ne remplace pas les 211 décisions exactes de `recette-etat.json`. Les exemples ne constituent pas une liste exhaustive des écarts. Aucun cas de recette intégrale n'est déclaré validé sans preuve complète.

## 6. Blocages et décision de livraison

- **Travail fonctionnel encore incomplet :** les écarts cités en section 5, notamment les tableaux de bord, les campagnes actives, les réglages, l'import documentaire et le bilinguisme complet, ne sont pas uniquement imputables à l'environnement. Les développements sont partiels ; D197/D211 ne sont donc pas satisfaites.
- **Qualification externe :** l'environnement est Debian 13 AMD64 sans core YunoHost natif, PID 1 systemd, émulateur ARM64 ou conteneur YunoHost opérationnel. Les hooks émulés ne prouvent pas le cycle natif Debian 12/YunoHost 12.1.43 ; le confinement du PDF dans l'unité systemd, SMTP réel et ARM64 natif restent ouverts. La qualification des navigateurs/appareils, les incidents physiques et l'audit de sécurité complet ne sont pas achevés.
- **Distribution :** les deux dépôts prévus `regelius/corpodex` et `regelius/corpodex_ynh` étaient inaccessibles lors des vérifications antérieures (404), non revérifiés dans cette étape. Le connecteur ne permettait pas leur création. Aucun dépôt tiers utilisé, aucune publication. D188 reste en suspens : le core YunoHost examiné (commit `57eb73fac3a865a7d6b666ee0e067b7e6d3b1496`, non certifié identique à 12.1.43) renvoie `url_required` hors catalogue ; GitHub seul ne donne pas une preuve de détection automatique. Aucun catalogue personnalisé ajouté.
- **Dépendances :** construction hors connexion levée ; confirmation indépendante sumdb des deux modules principaux et audit des dépendances restent requis. Aucun nouveau téléchargement n'est demandé au propriétaire.

La livraison est une base autonome de développement et de conservation, pas un paquet à installer sur le serveur personnel. Le paquet technique est fourni pour banc isolé, avec les assets statiques, les scripts et le manifeste ; le chantier complet comprend également le compilateur, les sources et dépendances exactes, les référentiels, les tests, les rapports historiques et la matrice. Aucune exigence n'a été retirée pour rendre la livraison artificiellement « complète ».
