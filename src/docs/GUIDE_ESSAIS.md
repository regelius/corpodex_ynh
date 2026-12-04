# Guide de prise en main du chantier dev.7

**Ce guide concerne un environnement de développement isolé et des données fictives, pas le serveur personnel.** Le propriétaire n'a aucune manipulation de construction à réaliser pour cette livraison. Les 211 cas de recette complets restent à qualifier.

## Parcours de référence

- Entreprises : créer une société, ajouter ses coordonnées et étiquettes, ouvrir sa fiche et ses relations. Contacts : créer le contact, rattacher la société et ouvrir sa fiche.
- Annonces : saisir le texte intégral, conserver une révision, puis rattacher une candidature à cette révision. Les candidatures et annonces restent distinctes. Les documents transmis conservent leur version.
- Événements : consigner une interaction réelle ou une note, utiliser la barre de mise en forme et l'aperçu ; un brouillon peut être repris. Le brouillon ne remplace pas automatiquement une fiche modifiée dans une autre session.
- Chronos : choisir le mode et l'échelle, une date repère, et filtrer les événements. Constellation : changer la disposition, filtrer les liens, déplacer un nœud. Les positions graphiques ne changent pas les relations métier.
- Agenda : créer une action, définir une échéance, une récurrence et un rappel. L'achèvement n'est pas assimilé à une interaction réelle sans déclaration. Le canal e-mail est désactivé tant que non configuré et qualifié.
- Recherche : utiliser la palette ou la fenêtre avancée ; les filtres se combinent, les guillemets demandent une phrase exacte. La tolérance de faute est indicative et limitée. Les versions antérieures sont consultables sans modifier les versions actuelles.
- Documents : ajouter et versionner un fichier, puis restaurer une version comme nouvelle révision. L'original est conservé. Extraction PDF non qualifiée.
- Archives : archiver avant d'envisager la corbeille. La suppression définitive exige le code de confirmation donné par le serveur ; une dépendance historique peut la bloquer. Aucune purge de données réelles dans le banc de tests.

## Reproduction technique (mainteneur)

La compilation est documentée dans README.md : `scripts/build-offline-bundled.sh` utilise les sources et Go fournis, sans accès réseau. `scripts/test-target.sh` rejoue les contrôles historiques ; `tests/dev7_completion.py` teste les nouveaux cas et `tests/browser_dev7.py` nécessite Playwright/Chromium. `CORPODEX_PERF=1` active la fixture de charge `TestPerformanceCorpus` (Go modules résolus via la chaîne hors ligne). Les tests de packaging ne sont à lancer que dans le conteneur root isolé prévu : `tests/dev6_package.py`. Ne pas utiliser les binaires de laboratoire historiques pour un déploiement. Lire le rapport et le README du paquet avant tout test natif. Ne pas exposer l'application à Internet avant qualification.

### Dev.8 — qualification partielle

Les preuves des nouvelles suites sont dans `evidence/dev8/`. Le parser PDF n'est jamais exécuté sous root hôte ; les essais d'isolation doivent être réalisés dans un environnement de laboratoire sous compte non privilégié. La sonde bloque l'extraction si les namespaces ou le filtre sont indisponibles. L'essai SMTP est protocolaire (pas de destinataire réel). Les parcours Chromium via pont HTTP ne sont pas une qualification native du transport navigateur, et le banc de hooks émule systemd et YunoHost. Voir `RAPPORT_ETAT.md` et `SECURITY_REVIEW_dev8.md` pour les réserves. Ne pas exécuter ces scripts sur le serveur de production.

### Dev.9 — nouveaux parcours de développement

Sur données fictives : associer un document à deux sociétés, deux offres, deux candidatures, deux événements et deux tâches ; vérifier l'export de la seconde société et les protections de suppression historique. Activer les historiques de recherche/consultation séparément, effectuer une recherche et ouvrir une fiche, vérifier depuis une seconde session puis effacer un seul historique. En Constellation, replier puis déployer les contacts d'une société, vérifier que les relations restent identiques. Dans une fiche, basculer les notes en mode visuel, modifier la mise en forme, coller du texte HTML en tant que texte, enregistrer et reprendre un brouillon ; revenir en syntaxe texte pour vérifier la représentation. Passer en anglais et vérifier que les valeurs personnelles ne sont pas traduites. L'interface n'est pas entièrement localisée et la conversion visuelle n'est pas un formatage sans perte de tous les cas Markdown.

`tests/dev9_completion.py [binaire-dev8]` et `tests/browser_dev9.py` utilisent des bases temporaires ; voir README. Les tests de migration et de restauration ne doivent jamais être exécutés sur la seule copie d'une base réelle.

### Dev.10 — contexte et espace de travail

Sur données fictives, sélectionner une campagne active, créer une société, vérifier son rattachement puis vérifier l’accès global aux autres campagnes. Ouvrir le tableau de campagne et ses raccourcis. Importer plusieurs documents depuis une fiche, avec un format interdit ; vérifier les résultats individuels, les liens et les versions originales. Paramétrer la limite documentaire et tenter un remplacement trop volumineux. Dans Statistiques, réorganiser et redimensionner les widgets ; vérifier les préférences dans une seconde session. Parcourir les branches des Paramètres, modifier l’apparence puis réinitialiser sans changement des fiches. Les catégories documentaires reflètent la page filtrée courante.

Tests développeur : `tests/dev10_workspace.py`, `tests/dev10_migration.py [binaire-dev9]`, `tests/dev10_validation.py`, `tests/browser_dev10.py`. Le premier injecte un trigger SQL dans une base de laboratoire isolée ; ne jamais l’utiliser sur une base personnelle.

### Dev.14 — parcours complémentaires

Sur données fictives : ouvrir Chronos, cumuler entreprise/contact, vérifier les trois représentations, groupe dense, clic/double-clic/clic droit et export du résultat filtré. Cadrer un groupe, zoomer à la molette, déplacer le fond, glisser sur la mini-frise. Restaurer une sélection mixte archive/corbeille et vérifier les révisions. Dans Paramètres, configurer les quatre modules avancés ; ouvrir une nouvelle fenêtre, mémoriser le défaut depuis une vue globale. Ouvrir diagnostic et journal, vérifier filtres et état de scan. Le journal est conservé sans limite initialement ; activer une rétention supprime les anciennes entrées techniques uniquement. Les tests de laboratoire `dev14_completion.py`, `dev14_migration.py [binaire-dev13]`, `browser_dev14.py` et `browser_dev14_workspace.py` utilisent des instances fictives ; ne pas les lancer sur le serveur personnel.
