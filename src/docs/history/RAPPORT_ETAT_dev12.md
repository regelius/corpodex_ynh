# Corpodex — consolidation de recette dev.12

**Version technique 0.1.0-dev.12. 2 décembre 2026.** Reprise exacte de `Corpodex_Consolidation_chantier_autonome.zip` (SHA-256 `b47fd5578caa6c5c448e8e150fb2d94f1def62a73bf0832c90abc3339eaf812d`). Toutes les empreintes du chantier de départ ont été contrôlées avant modification. Schéma SQLite 5 conservé ; format portable 6, lecture des anciens formats 1–5. Aucun déploiement, publication, ni donnée réelle. Le cahier des charges et les 211 décisions restent inchangés.

## Réalisations nouvelles

| Domaine | Résultat et limites |
|---|---|
| Authentification | Le plafond de sessions est contrôlé avant consommation du TOTP ou code de récupération. Un remplacement échoué ne supprime pas la session courante. Désactivation du TOTP et consommation de la preuve dans une même transaction. Test Go avec 32 sessions et échec SQL injecté. |
| Apparence | Fond d'écran local : conversion JPEG, synchronisation entre sessions, retrait, sauvegarde et restauration. PNG/JPEG/WebP acceptés à l'entrée, 8 Mio maximum, 36 millions de pixels après décodage ; sortie JPEG de 96 Kio maximum, 1600 px par côté, serveur vérifie et décode. Pas d'URL externe ni SVG. |
| Recherche | Tolérance bornée sur plusieurs mots : 4 mots alphabétiques, distance d'édition 1, jusqu'à 2 pour les termes longs, au plus 8 variantes par mot, vocabulaire limité et délai 2 s. Uniquement lorsque les résultats exacts sont absents ; phrases et filtres inchangés. Pertinence sur tous les corpus non qualifiée. |
| Acquisition | Extraction indicative des libellés explicites FR/EN et d'une URL lors d'un collage, rapprochement exact d'entreprise si unique, champs non vides et texte d'origine conservés. Pas d'inférence de date/rémunération ; validation manuelle. Réception de pages publiques réelles non vérifiée. |
| Édition concurrente | Comparaison entre fiche initiale, valeurs saisies et dernière révision serveur. Champs indépendants réunis, choix explicite des valeurs incompatibles, contrôle de révision avant reprise du formulaire et second enregistrement explicite. Cas de liens composites, brouillons périmés et préférences complexes non tous qualifiés. |
| Portabilité | Format 6 : refus de l'absence ou de la divergence de la révision courante, même avec manifeste recalculé. Formats 1–5 conservés ; la régression a révélé une absence historique de révision après certains imports de la dev.1. Le nouvel export reconstitue seulement la révision actuelle à partir des données présentes si elle manquait, sans écrire dans la base ni inventer d'anciens états. La révision présente mais divergente bloque le nouvel export. Ce contrôle n'authentifie pas l'archive en clair. |
| Sécurité | Deux tests de fuzzing ciblé (décodeur JSON et validation syntaxique/locale des URL), tests Go et revue ciblée documentée. Pas d'audit exhaustif. |

## Vérifications réellement effectuées

- Build initial propre hors connexion, Go 1.27.4 et onze archives de modules vérifiées. Rebuild final AMD64 et ARM64 depuis le même jeu de sources vérifié. Go test et vet réussis, `CGO_ENABLED=0` ; AMD64 exécuté, ARM64 compilé seulement. Les sommes de deux modules directs ne sont pas indépendamment confirmées ; la reproductibilité octet par octet est historique, non remesurée sur la dernière version.
- 201 contrôles antérieurs (dont 8 proxy/syntaxe) rejoués : 165 réussis jusqu'à l'échec d'un essai PDF, reprise isolée des 7 contrôles PDF (un contrôle commun compté une seule fois) puis les 30 derniers contrôles réussis. L'échec initial est conservé dans `regression.log` ; cause non formellement démontrée, non reproduite en reprise isolée. Aucun assouplissement du confinement.
- 14 contrôles dev.11 rejoués : 8 visionneuse PDF, 4 langue et plafond de sessions, 2 reprise réelle dev.10 et ZIP v5.
- 6 nouveaux contrôles API/reprise : 4 intégrité et profil, 2 reprise réelle dev.11 et ZIP v5. Les contrôles Go nouveaux incluent le test du second facteur, image et recherche.
- 12 contrôles du banc des hooks YunoHost réussis sur les assets finaux : installation, backup, restauration, mise à jour et rollback, URL, récupération et suppression. Helpers et systemd émulés, processus applicatif réel non-root.
- 17 parcours Chromium réels par pont HTTP : 10 dev.10, 4 dev.11, 3 nouveaux. Un test préliminaire a révélé une erreur de portée JS, corrigée avant les derniers essais. L'authentification/proxy et les parcours métier sont testés séparément ; le pont n'est pas une navigation de bout en bout derrière le proxy.
- Fuzzing : 124 121 exécutions sur la validation locale des URL, 26 059 sur le décodeur JSON, huit secondes par cible, aucun crash observé. Ce n'est pas une preuve d'absence de vulnérabilité.
- Preuves dans `docs/evidence/dev12/`, manifeste `../BUILD_MANIFEST.json`, rapport de revue `SECURITY_REVIEW_dev12.md`, format `FORMAT_ARCHIVE.md`. Les essais antérieurs et leurs réserves sont conservés dans le recueil et les anciens rapports.

## Écarts non soldés

| CDC | Ce qui reste réellement ouvert |
|---|---|
| 01–03 | Recette de l'ensemble des interactions V5, ergonomie multi-appareils, champs et fusions relationnelles complexes. |
| 04–06 | Acquisition publique réelle et exhaustivité des formats de collage, transitions et champs de candidature, fidélité complète de l'éditeur et parcours contextuels. |
| 07–08 | Certaines interactions Chronos et Constellation, gestion de graphes denses et recette exhaustive des exports. |
| 09–11 | Envoi SMTP réel, scénarios complets de notifications et campagnes, PDF sous systemd Debian 12 et fidélité des aperçus Office. |
| 12–13 | Pertinence de la recherche sur tous les corpus, exhaustivité des indicateurs statistiques et commandes, tableaux multi-appareils. |
| 14–16 | Cas de conflits/repairs complexes, historique des opérations, paramètres et traduction FR/EN complète (dont messages dynamiques), stockage détaillé. |
| 17–18 | ARM64 natif, performances de bout en bout, audit de toutes les protections, dépendances et vulnérabilités actuelles, pannes physiques et confinement natif. |
| 19–20 | Cycle natif YunoHost 12.1.43/Debian 12, restauration interarchitecture, publication GitHub, webadmin, recette intégrale des 211 exigences et acceptation utilisateur. |

La matrice contient **161 décisions avec des preuves partielles sur 211**. Aucune recette intégrale n'est déclarée. Les tests de développement ne constituent pas une acceptation, ni un taux de conformité. D197 et D211 restent ouverts. La dernière mesure de performance demeure celle de dev.7.

## Blocages réels et état de livraison

L'environnement est Debian 13 AMD64 sans core YunoHost, sans systemd en PID 1 ni exécution ARM64 native. L'accès GitHub a renvoyé 404 pour les dépôts prévus `regelius/corpodex` et `regelius/corpodex_ynh` lors des vérifications antérieures ; aucune création de dépôt exposée par le connecteur. Aucune modification du serveur utilisateur ni d'Orrery. D188 reste ouvert : le core YunoHost examiné historiquement renvoie `url_required` hors catalogue ; URL explicite supportée côté core, webadmin non démontré. Aucun catalogue personnalisé introduit.

Le chantier est conservé intégralement, avec les deux binaires et le paquet technique. **Il ne s'agit pas de la version candidate intégrale demandée ni d'un paquet qualifié pour production.** Des écarts fonctionnels et une qualification de sécurité subsistent, en plus des obstacles externes. Le propriétaire n'a pas à compiler, récupérer de dépendances, créer une base de développement ni valider une étape intermédiaire. Ne pas utiliser de données personnelles dans cette version de développement.
