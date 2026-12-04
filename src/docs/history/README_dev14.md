# Corpodex 0.1.0-dev.14 — consolidation de recette

**Chantier de développement non qualifié pour production.** Reprise exacte de dev.12, schéma SQLite 5 et ZIP portable 6 inchangés. Aperçus Office structurés, éditeur enrichi, navigation des graphes denses, statistiques cumulées et stockage détaillé. Go 1.27.4, modernc.org/sqlite v1.63.0 (SQLite 3.54.1 WAL), Argon2id x/crypto v0.59.0, cibles statiques AMD64 et ARM64. Ne pas rétrograder ni utiliser de données réelles avant recette et audit.

## Reprise autonome de la construction (développeur)

L'archive conserve les 11 sources amont exactes dans `../dependencies/archives/` avec manifeste et SHA-256, ainsi que l'archive Go Linux AMD64 dans `../toolchain/`. `scripts/build-offline-bundled.sh` reconstruit localement les deux architectures sans réseau. Si un Go 1.27.4 compatible est déjà installé, utiliser `scripts/build-offline.sh`. Python 3 et outils shell usuels nécessaires sur l'hôte de développement. TypeScript 5.8.3, si présent, permet de vérifier le JS embarqué. Aucun accès au serveur de l'utilisateur. La reconstruction dev.14 a utilisé les mêmes archives et le compilateur inclus ; premier build hors ligne propre, puis rebuild des binaires finaux depuis les sources vérifiées. Le contrôle de reproductibilité octet par octet reste celui de dev.6. Le `go.mod` connecté est conservé ; `offline.mod` fixe les remplacements locaux. Pas de vérification sumdb indépendante. Le script connecté reste une voie future de qualification des dépendances et d'audit, non nécessaire au build hors ligne courant.

## Tests de développement

`bin/corpodex-linux-amd64` et `bin/corpodex-linux-arm64` sont les binaires cibles. `bin/corpodex-local` est l'ancien binaire de laboratoire CGO, conservé pour comparaison et preuves historiques. Ne pas confondre. `scripts/test-target.sh [binaire-dev1] [binaire-dev2] [binaire-dev3]` utilise la vraie cible AMD64 avec bases temporaires ; Nginx, OpenSSL, Python, Poppler et outils de test existants nécessaires à certaines suites. Les arguments historiques permettent de rejouer les migrations réelles. L'ARM64 n'a pas été exécuté. Les contrôles de développement, détaillés dans le rapport actuel, ne remplacent pas la recette des 211 exigences. Voir `docs/RAPPORT_ETAT.md`, `docs/recette-etat.json`, les preuves et les rapports historiques. Tous les cas R001–R211 restent Non testé au sens de la recette intégrale.

Licence AGPL-3.0 ; inventaire des composants et licences originaux inclus, SBOM/audit final restant à faire.

## Nouveautés dev.2

TOTP et récupération, vérification des sessions, annonces JSON-LD, contrôles des fichiers, restauration de portabilité (ZIP v1/v2), enveloppe chiffrée `.cdx`, diagnostic et mode de protection, rappels internes persistants. Voir `docs/FORMAT_ARCHIVE.md` pour le format et les limites, et `docs/RECUEIL_DEVELOPPEMENT.md` pour l'historique.

Le schéma passe de 1 à 2. Avant tout essai de migration, arrêter le service et conserver une copie cohérente du dossier de laboratoire. Ne jamais tester sur la seule copie d'une base réelle. La récupération administrative hors ligne est `bin/corpodex-local -data <repertoire-prive> -reset-owner-password` (mot de passe stdin), avec `-reset-totp` seulement si la réinitialisation du second facteur est souhaitée. Le verrou d'instance empêche cette opération pendant l'exécution du service.

Tests supplémentaires : `scripts/test-dev2.sh [chemin-vers-le-binaire-dev1]`. Le paramètre facultatif permet de rejouer le test réel de migration et de restauration ZIP v1. Les tests navigateur restent simulés et ne remplacent pas la recette de bout en bout.

## Nouveautés dev.3

Schéma 3 : relations interentreprises, fusions conservatrices entreprises/contacts et annulation ciblée, traçabilité des versions de documents transmis, graphes à couches, Chronos proportionnel/comparatif, intégrité sémantique et ZIP de portabilité 3. Les limites sont détaillées dans le rapport. Sauvegarder la base de laboratoire arrêtée avant toute migration ; ne pas utiliser l'ancien binaire sur le schéma 3.

Tests nouveaux : `python3 tests/dev3_relations.py [binaire-dev2]` et `python3 tests/browser_dev3.py` (Playwright et Chromium requis pour le second ; pont de test HTTP, pas de SSE ni transport natif). `scripts/test-dev3.sh` rassemble les suites ; arguments facultatifs : binaires dev.1 et dev.2 vérifiés.

## Nouveautés dev.4

Schéma 4 : jalons de recrutement explicites, événements de gestion, récurrences et calendrier, statistiques détaillées, préférences de notification, extraction et indexation locales des versions documentaires. ZIP de portabilité v4, restauration v1 à v4. PDF non extrait faute d'isolation ; e-mail local optionnel non testé en envoi réel. Voir `docs/RAPPORT_ETAT.md`.

Tests : `scripts/test-dev4.sh [binaire-dev1] [binaire-dev2] [binaire-dev3]` ; `CORPODEX_TEST_BROWSER=1` ajoute le nouveau test Chromium par pont. Les anciens binaires sont facultatifs mais nécessaires pour vérifier leurs migrations réelles. Préserver une copie arrêtée de la base de laboratoire avant migration.

## Nouveautés dev.5

Sauvegarde technique hors ligne avec manifeste, restauration sans écrasement, transport cible sur socket Unix et contrôle HTTPS, export Chronos PDF/XLSX, export Constellation SVG/PNG/PDF, archive autonome de fiche entreprise/contact avec versions et documents originaux et chiffrement facultatif. Modèles Nginx et systemd vérifiés syntaxiquement. CI de construction cible préparée (`.github/workflows/qualification.yml`, `scripts/ci-build.sh`), non exécutée. Les rapports et tests distinguent les preuves réelles du laboratoire de la qualification cible. Les anciennes demandes de téléchargement de modules par le propriétaire sont retirées ; la récupération de dépendances relève de la chaîne de construction, pas de l'utilisateur.

Voir le rapport actuel et le recueil. Les anciens modèles `.draft` sont conservés dans l’historique ; les nouveaux hooks natifs se trouvent dans `../corpodex_ynh/`. Le paquet natif n’est pas encore qualifié. Ne pas utiliser de données réelles dans le laboratoire.

## Nouveautés dev.6

Six hooks YunoHost et panneau technique ; assets par architecture, compte indépendant, snapshot vérifié, reprise de mise à jour et restauration, changement d’URL, données conservées après suppression. Banc de test isolé avec émulation des helpers : aucun core YunoHost réel. Recherche avancée privée, facettes cumulatives, texte littéral/phrases exactes, relations directes, archives, versions de fiches et documents, critères enregistrés et favoris de Bureau. Voir le rapport actuel pour les tests et limites.

Tests nouveaux : `tests/dev6_search.py`, `tests/browser_dev6.py` (pont API réel) et `tests/dev6_package.py` (uniquement conteneur root isolé, ne modifie aucun fichier système). La tolérance de fautes, l’historique optionnel des recherches et consultations, l’indexation PDF isolée et la recette de charge restent à réaliser. Le code de qualification hors ligne et toutes les sources des dépendances restent inclus.

## Nouveautés dev.7

Référentiels, brouillons serveur, aperçu de notes enrichies, répertoires filtrables, sélection de version d’annonce, restauration documentaire, purge protégée, navigation Chronos/Constellation, recherche à faute simple, requêtes groupées et fixtures de charge. Voir `docs/RAPPORT_ETAT.md`, `docs/GUIDE_ESSAIS.md`, `docs/recette-etat.json`. Aucun changement du périmètre contractuel.

## Nouveautés dev.8

PDF : option `-enable-pdf-extraction`, avec processus Linux non-root isolé, sonde obligatoire, Poppler du système, refus par défaut si isolation indisponible. Pour les anciennes versions déjà marquées non prises en charge, reconstruire l’index depuis le centre d’intégrité ; les originaux ne sont jamais modifiés. Les e-mails de rappel utilisent SMTP IPv4 loopback port 25, jamais d’envoi direct à un relais Internet ; autorisation explicite du propriétaire nécessaire. Les deux options de capacité figurent dans le service YunoHost.

Vues Chronos/Constellation nommées, favoris, mini-frise, intervalles historiques d’inactivité, libellés de coordonnées et contrôles d’entrées/sessions renforcés. La dev.8 reste une version de développement et n’est pas à installer sur un serveur réel. Les tests `tests/dev8_security.py`, `tests/dev8_pdf.py` (conteneur Linux isolé root pour le test de DAC), `tests/browser_dev8.py` complètent la régression. Le test PDF ne doit pas être exécuté sur des données réelles. Voir `docs/SECURITY_REVIEW_dev8.md`.

## Nouveautés dev.9

Schéma 5, ZIP v5 (lecture des formats 1 à 5), associations multiples de documents avec les anciens champs conservés, protection des références historiques. Historiques privés distincts des recherches et consultations, désactivés initialement, optionnels et effaçables ; persistance serveur sans conflit avec les préférences générales. Repli des contacts par société dans Constellation ; aucune mutation des liens métier. Éditeur visuel facultatif, source texte conservée sans modification si aucune édition, collage texte uniquement ; conversion du contenu vers Markdown borné et non HTML actif. Bilinguisme partiel, pas de traduction automatique des données personnelles.

Tests : `tests/dev9_completion.py [binaire-dev8]` (migration et restauration v4 réelles avec le binaire précédent) et `tests/browser_dev9.py` (Chromium et pont HTTP vers l'API réelle). Utiliser `CORPODEX_TEST_BIN` pointant sur le binaire cible AMD64. Voir rapport et preuves `docs/evidence/dev9/`. Ne pas utiliser sur le serveur réel.

## Nouveautés dev.10

Les préférences de travail sont conservées côté serveur. Les imports de fichiers par l’interface utilisent la transaction fiche + version documentaire ; l’ancienne route reste compatible. Les contrôles `tests/dev10_workspace.py`, `tests/dev10_migration.py [binaire-dev9]`, `tests/dev10_validation.py` et `tests/browser_dev10.py` utilisent des instances fictives. Voir `docs/SECURITY_REVIEW_dev10.md` et le rapport. Pas de qualification exhaustive de D197/D211 ; aucun déploiement.

## Consolidation de recette dev.11

La visionneuse PDF demande une page de la version documentaire sélectionnée, sous confinement Linux. En cas d’indisponibilité, aperçu texte ou téléchargement de l’original ; annotations masquées, résolution bornée, pas de nombre total de pages. Localisation étendue et connexion FR/EN avec langue initiale à l’installation, sans traduire les contenus utilisateur. Les sauvegardes de profil d’un même navigateur sont sérialisées. Voir le rapport, `tests/pdf_visual.py`, `tests/dev11_language.py`, `tests/dev11_migration.py [binaire-dev10]` et `tests/browser_dev11.py`.

## Consolidation dev.12

Second facteur non consommé au plafond de sessions ou sur rollback de désactivation, fond d’écran JPEG local synchronisé, recherche approximative multi-mots bornée, préremplissage des annonces par libellés, comparaison explicite des révisions concurrentes. ZIP portable 6 et compatibilité de lecture 1–5 ; voir `docs/FORMAT_ARCHIVE.md`. Les preuves nouvelles sont dans `docs/evidence/dev12/`. Le paquet demeure non qualifié sur YunoHost natif.

## Consolidation dev.13

Les aperçus Office locaux sont structurés et simplifiés, sans contenu actif. Navigation des graphes par pages bornées, statistiques cumulées et détail paginé, éditeur avec imbrication des formats et rétablissement. Voir les nouveaux tests `tests/dev13_office.py`, `tests/dev13_statistics.py`, `tests/dev13_migration.py [binaire-dev12]`, `tests/browser_dev13.py` et la tentative native `tests/browser_https.py` (bloquée par la politique de l’environnement).

## Consolidation dev.14

Chronos : sélections cumulables, aperçus et Orbital événementiel, groupes de densité, mini-frise glissable et zoom/panoramique centrés. Archives : restauration transactionnelle groupée et filtres. Journal paginé et conservation facultative distincte des versions métier. Diagnostic planifié sur connexion SQLite de lecture, protection mise à jour seulement pour un résultat non obsolète. Réglages des quatre modules avancés, menu de barre des tâches et traduction étendue. Voir le rapport et les tests dev14. Schéma 5 et ZIP portable 6 inchangés. Cette version demeure une construction de développement, non qualifiée pour production.
