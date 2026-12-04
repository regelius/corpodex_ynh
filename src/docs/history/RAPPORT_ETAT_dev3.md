# Corpodex — état du développement 0.1.0-dev.3

**Statut : troisième tranche de développement, non qualifiée, non déployable sur YunoHost.** Le périmètre cible reste l'intégralité des vingt CDC et 211 décisions. Aucun arbitrage fonctionnel n'est modifié. Les tests partiels ne constituent pas une recette utilisateur complète.

## Base de reprise et compilation

- Archive dev.2 reprise sans changement initial : SHA-256 `253bd06c8b814c401f2a3d35a1dd0569d43239aa9c45a7ec8192fcd6eb4444d4` ; les empreintes des fichiers initiaux ont été contrôlées. Rapports précédents conservés sous `docs/history/`.
- V5 originale inchangée : SHA-256 `193ea52006b1e9ed50df9a197d06be00b075e42690ed9a23f1f29b8adc878a43`. L'interface est dérivée de cette source par `scripts/adapt_v5.py` et `web/integration.ts`.
- Compilation avec Go 1.27.4 et TypeScript, binaire de laboratoire AMD64 CGO lié à libsqlite3 et libargon2, journal SQLite DELETE. DNS de `proxy.golang.org` toujours indisponible. Pas de compilation cible modernc.org/sqlite sans CGO ni d'ARM64, pas de go.sum cible, pas de qualification Debian 12. Le contrôle TypeScript complet reste désactivé (`@ts-nocheck`). Aucune publication GitHub, aucun déploiement, aucun paquet YunoHost installable.

## Développements nouveaux

| Domaine | Réalisé en dev.3 | Limites et suites |
|---|---|---|
| Schéma SQL 3 | Trois tables relationnelles supplémentaires : company_relations, transmissions, merges. Migration additive depuis schémas 1 et 2, clés étrangères et contraintes d'unicité. | Pas de rollback natif YunoHost qualifié. Dev.1/dev.2 refusent un schéma 3 ; ne pas revenir à un ancien binaire sans restauration cohérente. |
| Relations interentreprises | Déclaration d'un lien dirigé avec intitulé libre, consultation et retrait explicites, refus des boucles, unicité du triplet source/destination/type. | Édition par retrait/création, pas encore référentiel complet ni historique temporel autonome des relations retirées. |
| Historique des contacts | Rattachement actuel unique maintenu, événements déjà enregistrés inchangés lors d'un changement d'entreprise. Le graphe historique s'appuie uniquement sur les événements comportant explicitement une entreprise et un contact. | Pas d'inférence de lien si l'entreprise n'a pas été renseignée ; pas de carrière du contact. |
| Doublons | Rapprochements indicatifs entreprises (nom/SIREN/site) et contacts (nom complet, coordonnées). Dialogues de comparaison. | Normalisation élémentaire, pas de fuzzy matching ni contrôle transversal des autres types d'entités. Limite de 5 000 paires, pas de pagination ni de notification automatique à la création. |
| Fusion | Entreprises et contacts uniquement. Choix explicites des champs en conflit et du rattachement actuel ; complétion des champs vides, réunion des notes et listes, déduplication. Transaction unique, transfert des références et des relations interentreprises, conservation des identifiants/versions, journal des fusions et fiche absorbée archivée et protégée. | Comparaison élémentaire et confirmation ; pas de prévisualisation serveur complète des dépendances ni de réconciliation détaillée. Fusions en chaîne non autorisées pour cette tranche. L'ancien identifiant conserve sa fiche historique ; l'UI propose l'accès à la fiche conservée (pas de redirection HTTP automatique). |
| Annulation | Reconstitution ciblée à partir des révisions historiques, nouvelles révisions de restitution, restauration des liens interentreprises originaux. Refus si révisions, dépendances entrantes ou relations interentreprises ont changé. | Politique conservatrice : pas de résolution manuelle des conflits après fusion ; pas d'annulation forcée. Les fusions historiques sont protégées contre suppression. |
| Candidatures et documents | Déclaration explicite d'une transmission datée d'une version de fichier existante, clé étrangère composite document/version, événement automatique créé dans la même transaction, téléchargement de la version exacte depuis candidature/document. Aucun envoi effectif. Refus de supprimer (corbeille) un document, candidature ou événement protégé. | Pas de dialogue de correction d'une transmission erronée ; pas de gestion complète des documents liés à plusieurs candidatures hors transmission. Les événements de transmission sont immuables dans l'API ordinaire. |
| Chronos | Liste, frise proportionnelle selon les dates et pistes comparatives par entreprise, filtres date/type/entreprise/origine manuelle ou automatique, regroupements des points proches et accès aux événements. Vues contextuelles entreprise/contact/annonce/candidature. | Zoom et échelles temporelles complets, minimap, vues sauvegardées, exports PDF/XLSX et recette sur grand volume encore manquants. Frise proportionnelle sur la plage observée, regroupement en 16 intervalles approximatifs et axe horizontal défilable sur petit écran. |
| Constellation | Trois catégories de liens (actuels, historiques pointillés, interentreprises déclarés libellés) et filtres de couche ; profondeur 1/2/3 en contexte entreprise ou contact, fiche/Chronos accessibles. | Placement radial déterministe ; pas encore déplacement individuel, disposition libre/organique/structurée complète, profondeur illimitée, filtres complets, sauvegarde des positions ou exports. Limite de 160 nœuds affichés, annoncée dans l'interface. |
| Portabilité | Format ZIP 3 si présence de données relationnelles nouvelles, format 2 maintenu sinon ; réimport v1/v2/v3 dans instance vide. Conserve les fusions et possibilités d'annulation, relations déclarées et versions transmises. | Règles d'archives et limites du laboratoire maintenues ; format expérimental, non audité. Les contrôles de cohérence ont été renforcés mais ne prouvent pas la sécurité contre toute archive malveillante. Pas d'export ZIP d'une fiche complète. |
| Intégrité | Contrôles supplémentaires du type des cibles, cardinalités singleton, rattachement entreprise des offres/candidatures, liens vers fiches absorbées et cohérence des transmissions. Anomalies sémantiques critiques déclenchent le mode de protection. | Diagnostic complet planifiable et réparation guidée des conflits encore manquants. Les contrôles ne sont pas un audit exhaustif. |
| Interface | Dialogues relation, doublons, fusion, transmission ; liens dans fiches ; vues Chronos et Constellation. Correction de la lisibilité des contrôles natifs. | Bilinguisme, éditeur riche, personnalisation et accessibilité complète encore manquants. Les essais UI réels utilisent un pont de test, non le transport réseau natif du navigateur. |

## État des vingt CDC

| CDC | État après dev.3 / principaux écarts |
|---|---|
| 01 | Bureau V5 repris, fenêtres/Orbital et persistance ; recette ergonomique complète, raccourcis, conflits fins encore nécessaires. |
| 02 | Entreprises CRUD, relations et fusion conservatrice ; doublons plus fins, recherche/filtres et référentiels à compléter. |
| 03 | Contacts, coordonnées et rattachement unique ; fusion, historique explicite et constellation contextuelle ; libellés des coordonnées et vues riches à compléter. |
| 04 | Saisie, versions, JSON-LD/URL et collage élémentaire ; comparaison des versions, extraction avancée et tests sur sites publics réels à faire. |
| 05 | Candidatures, Kanban, révisions et versions de documents transmis ; événements de statut et historique métier complet, filtres avancés à faire. |
| 06 | Événements et relations de base, événement automatique de transmission ; éditeur riche, brouillons, autres événements automatiques et conversion agenda à faire. |
| 07 | Trois vues Chronos et filtres élémentaires ; échelles, zoom, minimap, exports et performance à faire. |
| 08 | Graphe avec liens historiques et déclarés, filtres de couche, profondeur contextuelle 1–3 ; dispositions, déplacements et exports à faire. |
| 09 | Rappels internes persistants ; calendrier complet, récurrences, e-mail, notifications navigateur, plages silencieuses à faire. |
| 10 | Campagnes de base ; contexte, tableaux de bord, objectifs et associations complètes à faire. |
| 11 | Fichiers/versions et transmission exacte ; import multiple, visionneuses, extraction isolée/indexation et associations complètes à faire. |
| 12 | FTS5 et reconstruction ; recherche avancée, fautes, historiques, commandes et performance à faire. |
| 13 | Compteurs et distributions simples ; statistiques détaillées, indicateurs historiques fiables et tableaux de bord personnalisables à faire. Pas d'exports statistiques. |
| 14 | Archives/corbeille, export et réimport intégral v1/v2/v3, chiffrement et contrôle ; ZIP par fiche et suppression définitive protégée à faire. |
| 15 | Contraintes, révisions, intégrité sémantique, fusions et annulation conservatrice ; résolution manuelle des conflits, contrôles périodiques et journal exhaustif à faire. |
| 16 | Préférences serveur, thèmes, sécurité et stockage de base ; paramètres orbitaux, référentiels, personnalisation, bilinguisme complets à faire. |
| 17 | Monolithe Go/SQLite/TS, REST/SSE, tâches ; compilation cible sans CGO, WAL corrigé, ARM64 et performance à qualifier. |
| 18 | TOTP, sessions, récupération, validations URL/document/archive, chiffrement, journal sécurité ; audit complet, verrouillage inactivité, isolation OS/réseau et sécurité de production à faire. |
| 19 | Brouillons de paquet inchangés, non installables ; installation, HTTPS/proxy, rollback, backup/restore natifs et mise à jour webadmin hors catalogue non démontrés. |
| 20 | Contrôles partiels de non-régression, nouvelles suites métier et pont UI vers API réelle ; recettes complètes, tests multi-environnements et audit final à faire. |

## Résultats effectivement obtenus

Essais réalisés exclusivement sur des bases temporaires et données fictives. Les preuves historiques sont conservées ; les nouvelles preuves se trouvent sous `docs/evidence/dev3/`.

| Suite | Résultat |
|---|---:|
| Fonctions Go de test existantes (avec variante locale) | 9/9 réussies |
| go vet local | Réussi |
| API dev.1 | 22/22 |
| API dev.2 | 26/26 |
| Incidents, migration dev.1, rappels | 9/9 |
| API et migration dev.3 | 19/19 |
| UI Chromium V5 sur API simulée | 7/7 |
| UI Chromium dev.2 sur API simulée | 7/7 |
| UI Chromium dev.3 via pont de test vers backend réel | 6/6 |

Total : 76 contrôles HTTP/migration/incidents (57 de non-régression +19 nouveaux), 9 fonctions de test Go, 14 contrôles UI sur réponses simulées et 6 contrôles UI reliés à de vraies réponses HTTP/SQLite. Ces nombres ne doivent pas être additionnés comme un pourcentage d'achèvement des 211 recettes. R001–R211 restent **Non testé** en tant que recettes complètes ; la matrice indique des preuves partielles.

Les tests dev.3 portent notamment sur la migration depuis le binaire exact dev.2, la réaffectation d'un contact, la fusion des entreprises et contacts avec transfert des relations, la version de document transmise, la protection des fiches absorbées, le ZIP 3 et son refus si un fichier/version est falsifié, l'annulation après restauration dans une autre instance et les conflits qui bloquent l'annulation. Le dernier test d'incident démontre la détection d'une cible de mauvais type alors que les clés étrangères SQLite restent valides.

### Précision sur le pont de test navigateur

La politique du navigateur de l'environnement bloque toujours la navigation HTTP locale directe. `tests/browser_dev3.py` charge l'HTML/CSS/JS dans Chromium et remplace `fetch` par un pont Python vers l'API HTTP réelle, avec session du client de test. L'interface n'utilise pas de réponses métier simulées dans cette suite : les créations, fusions, annulations et transmissions sont constatées dans la base par API. `EventSource` est neutralisé pour ces essais. Il ne s'agit pas d'une qualification du transport navigateur, des cookies natifs, de la CSP, du SSE ou de Nginx. Captures issues de ces essais, données fictives. Aucun test de production.

## Choix provisoires et limites

- Fusions en chaîne refusées ; annulation uniquement si l'ensemble des révisions touchées, dépendances entrantes et liens interentreprises vérifiés sont inchangés. Cette stratégie évite d'effacer des changements mais ne couvre pas toute la résolution de conflits prévue au CDC15. La comparaison n'est pas un devis de fusion transactionnel signé de toutes les dépendances ; le backend transfère les dépendances existant au moment de la validation.
- Maximum 5 000 paires de doublons et 160 nœuds affichés dans le graphe (vues contextuelles recommandées), profondeur contextuelle maximale 3 ; seuils non définitifs. Déduplication indicative limitée. Tous les événements ne sont pas visibles simultanément si regroupés dans la frise ; chaque groupe est consultable.
- Le ZIP 3 reste une archive de portabilité, pas un backup technique. Les limites dev.2 demeurent : fichier 32 Mio, ZIP 128 Mio compressé/512 Mio décompressé, format chiffré CDXENC01 expérimental, rappels à 9 h si absence d'heure. Les journaux techniques et secrets ne sont pas inclus dans la portabilité.
- Le moteur cible, ses dépendances et leurs licences, le SBOM, l'audit sécurité, les objectifs de performance, le packaging, les tests AMD64/ARM64 et webadmin GitHub seul restent à qualifier. D188 A demeure inchangé ; aucun catalogue personnalisé n'est créé. Les exigences de sécurité et de déploiement sont des prérequis, pas des promesses de conformité du binaire actuel.
- La chaîne cible n'a pas été réalisée ; le binaire laboratoire refuse les origines autres que loopback. Ne pas exposer cette version, la déployer sur YunoHost ou l'utiliser avec de vraies données. Les décisions validées ne sont pas réduites par ces écarts.

Priorités proposées pour la suite : cycle de candidature et événements automatiques de statut, agenda (récurrences, calendrier, e-mail), statistiques fiables, documents et exports, bilinguisme et paramètres, packaging natif et qualification. La prochaine tranche doit reprendre ce code sans repartir de zéro.
