# Corpodex — consolidation de recette dev.14

**Version technique 0.1.0-dev.14 — 2 décembre 2026.** Reprise exacte du chantier dev.13, SHA-256 `dde03eae6e66c920c64c49049456fd64c289f34edfcbcfd35fc4df712b8637ff`. Le manifeste de départ a été vérifié avant toute modification. Go 1.27.4 et les onze archives de modules exactes inclus dans le chantier. Schéma SQLite 5 et ZIP portable 6 inchangés. Aucun changement de périmètre des 211 décisions, aucune donnée personnelle, aucune opération sur le serveur du propriétaire, aucun dépôt GitHub modifié. Construction de développement ; pas de qualification intégrale.

## Réalisations nouvelles

| Domaine | Résultat et réserves |
|---|---|
| Chronos (D47–D55) | Sélection de plusieurs entités par famille (entreprises, contacts, annonces, candidatures), combinaison des familles, même population dans les trois représentations, groupes de densité avec compteur/détail/cadrage, aperçu clic et fiche double-clic, Orbital événementiel au clic droit, navigation par zoom ancré et panoramique du fond, mini-frise glissable et masquable, semaine suivant profil, filtres et exports enrichis. L'export reflète les révisions exactes du résultat filtré. La gestion de toutes les densités, de tous les exports et des interactions multi-appareils n'est pas intégralement qualifiée. |
| Archives (D125/D126) | Entrée Orbital, filtres par recherche/type/état, 50 lignes par page, sélection conservée entre filtres/pages, restauration groupée dans une transaction. Révision périmée ou sélection invalide annule l'ensemble. Les identités absorbées restent protégées. Corbeille sans vidange automatique. |
| Journal (D127/D148) | Requête paginée de 100 entrées, filtres par action, dates et identifiant, navigation par curseur. Rétention optionnelle du journal technique seulement, désactivée initialement ; confirmation dans l'interface. |
| Intégrité (D132/D133/D148) | Planification quotidienne/hebdomadaire/mensuelle (hebdomadaire initialement), scan de lecture SQLite séparé et vérification des fichiers hors verrou métier. Résultat obsolète écarté ; erreur d'exécution distincte d'une corruption avérée. Centre de diagnostic avec compteurs de fiches, versions, index, liens, archives, corbeille et anomalies documentaires. Les doublons restent dans leur outil dédié. Le contrôle au démarrage reste synchrone. |
| Préférences (D140/D143/D149/D150) | Réglages des quatre modules avancés, mémorisation de la présentation globale depuis ces modules, contexte et positions non copiés, réinitialisations sélectives. Affichage compte propriétaire, date/version/licence. Traduction élargie des libellés, panneaux et erreurs fixes. Traduction des messages dynamiques et écrans résiduels encore incomplète. |
| Bureau (D06) | Menu contextuel de barre des tâches et distinction active/réduite ; parcours de réduction/restauration testé. |

## Construction et vérifications

Construction des deux architectures statiques avec CGO désactivé, depuis les archives vérifiées et un cache de modules neuf, Go test et vet réussis. Vérification du JavaScript embarqué par TypeScript 5.8.3. AMD64 exécuté ; ARM64 cross-compilé uniquement. Pas de nouvelle confirmation indépendante des sommes des deux modules directs, pas de mesure nouvelle de reproductibilité octet par octet. Le binaire CGO historique de laboratoire n'est pas le binaire cible.

| Suite rejouée | Résultat |
|---|---:|
| Régression hors proxy/syntaxe | 182/182 |
| Proxy HTTPS/socket/SSE et syntaxe | 8/8 |
| Nouveaux contrôles API archives, journal, réglages et diagnostic | 8/8 |
| Office, statistiques/stockage rejoués | 12/12 |
| Migrations dev.12 et dev.13, reprise et ZIP v6 | 4/4 |
| Extraction/rendu PDF isolés | 15/15 |
| Total technique hors UI et packaging | **229/229** |
| Hooks YunoHost émulés | 12/12 |
| Nouveaux parcours Chromium | 13/13 |
| Parcours Chromium dev.10 et dev.13 rejoués | 16/16 |
| Go test et vet, deux tests Go de diagnostic et rétention inclus | Réussis |
| Mesure directe du stockage sur 10 000 fiches | Réussie |
| Construction statique AMD64 et ARM64 | Réussie |

Le corpus fictif de 10 000 fiches a été rejoué sur le même code de stockage, pendant les autres suites de recette : médiane recherche fréquente 252,520 ms, maximum 286,938 ms ; recherche exacte médiane 0,916 ms ; snapshot médian 122,193 ms. Mesure directe du stockage, non latence HTTP, non benchmark exclusif ni qualification de bout en bout. Le corpus de 95 050 fiches n'a pas été rejoué. Les résultats dev.7 restent historiques, les conditions de charge ne sont pas strictement comparables.

Les essais Chromium utilisent un pont HTTP vers l'API réelle, non un navigateur natif complet derrière le proxy. Nginx/TLS/socket/SSE vérifiés séparément. La tentative native dev.13 bloquée par la politique de l'environnement est conservée ; elle n'a pas été renouvelée. Le banc de packaging exécute les hooks et le binaire réel avec helpers et systemd émulés. Les tests PDF d'extraction et rendu sont séparés. Les migrations très anciennes dev.1/2/3/8 et dev.9/10 ne sont pas rejouées faute des anciens binaires exacts, leurs preuves historiques sont conservées. Reprises réelles dev.12 et dev.13 et archives v6 exécutées. Les logs intermédiaires ne sont pas additionnés aux résultats finaux. Voir `docs/evidence/dev14/` et `SECURITY_REVIEW_dev14.md`. Les preuves ne constituent ni un audit exhaustif ni une qualification de l'absence de vulnérabilité critique.

## Choix techniques et limites

- 40 identifiants par famille de filtre Chronos, 16 groupes temporels sur la frise dense, détail 40 événements par page ; les groupes ne retirent pas les événements de la sélection. Zoom au pas du jour ; ancrage contrôlé à un jour près. Les limites de Constellation de dev.13 demeurent.
- Restauration groupée limitée à 100 fiches par transaction, pagination 50. Une sélection reste liée à la révision choisie, même après actualisation d'une fiche ; une nouvelle sélection est nécessaire après conflit.
- Journal : conservation indéfinie par défaut, options 30/90/365/730 jours, contrôle au plus quotidien sauf changement de préférence, jour de coupure conservé. Ne touche jamais les versions métier, les autres historiques ni les sauvegardes. Aucun nouveau nettoyage automatique de données métier.
- Diagnostic : délai deux minutes, une tâche en vol, ordonnanceur à la minute et nouvel essai en cas de résultat périmé/erreur. Un profil modifié pendant le scan suffit à l'invalider par prudence. Le scan n'accapare pas le verrou d'écriture métier ; une contention SQLite/CPU/disque reste possible. L'inventaire des versions courantes manquantes est descriptif et ne crée aucune version. Le dernier résultat est conservé en mémoire ; un redémarrage refait un contrôle complet. Les éventuels fichiers altérés restent détectés, aucun fichier n'est automatiquement réparé ou effacé.
- Réglages des modules avancés : présentation, échelles et options principales ; pas de copie des filtres/positions spécifiques comme défaut global. Localisation des libellés fixes et des messages connus, pas de traduction automatique des données saisies.

## Écarts non soldés

| CDC | Reste ouvert |
|---|---|
| 01–03 | Recette de toutes les interactions V5, ergonomie multi-appareils, champs et fusions relationnelles complexes. |
| 04–06 | Acquisition publique réelle et exhaustivité des formats de collage, transitions et champs de candidature, fidélité complète de l'éditeur et parcours contextuels. |
| 07–08 | Chronos : toutes combinaisons de filtres/échelles, densité et actualisation sur appareils ; Constellation : graphes denses, persistance multi-appareils et recette exhaustive des exports. |
| 09–11 | Envoi SMTP réel, scénarios complets de notifications et campagnes, PDF sous systemd Debian 12 ; aperçus Office simplifiés. |
| 12–13 | Pertinence sur tous les corpus, exhaustivité des indicateurs et commandes, tableaux multi-appareils. |
| 14–16 | Cas de conflits/réparations complexes, couverture de tous les événements techniques, exhaustivité des paramètres et traduction FR/EN intégrale. |
| 17–18 | ARM64 natif, performances de bout en bout, audit exhaustif du code/dépendances, vulnérabilités actuelles, pannes physiques et confinement natif. |
| 19–20 | Cycle natif YunoHost 12.1.43/Debian 12, restauration interarchitecture, publication GitHub, webadmin, recette intégrale des 211 exigences et acceptation utilisateur. |

Matrice : **166 exigences sur 211 comportent des traces partielles cumulées**. Les 211 résultats de recette intégrale demeurent « Non testé ». D197/D211 ne sont pas satisfaites. Il ne faut pas transformer les traces partielles en taux de conformité. Les preuves historiques et l'ensemble des décisions sont conservés sans changement.

## Blocages et décision de livraison

L'environnement est Debian 13 AMD64 sans core YunoHost, sans systemd en PID 1 ni exécution ARM64 native. Les dernières vérifications GitHub antérieures renvoyaient 404 pour `regelius/corpodex` et `regelius/corpodex_ynh` ; elles n'ont pas été renouvelées ici. Aucun moyen de création des dépôts n'était exposé. D188 reste ouvert : le core YunoHost étudié historiquement renvoie `url_required` hors catalogue ; URL explicite supportée côté core, webadmin non démontré. Aucun catalogue personnalisé introduit, aucun dépôt tiers modifié. Pas de nouvelle dépendance à récupérer par le propriétaire.

La livraison conserve le chantier intégralement, avec sources, compilateur, modules, deux binaires, paquet technique, preuves et historiques. **Ce n'est pas une version candidate intégrale ni un paquet qualifié pour production.** Ne pas installer sur un serveur réel ni entrer de données personnelles. Des écarts fonctionnels et d'audit subsistent en plus des obstacles externes. Aucune validation intermédiaire supplémentaire n'est demandée au propriétaire.
