# Corpodex — consolidation de recette dev.13

**Version technique 0.1.0-dev.13. 2 décembre 2026.** Reprise exacte du chantier dev.12 fourni par le propriétaire, SHA-256 `cf32a5561a4d674e870105911598621612102ecd080a3edae0aee2a1a03cbcbe`. Les 379 fichiers référencés dans son manifeste SHA-256 ont été vérifiés avant modification. Le compilateur Go 1.27.4 et les onze archives de modules exactes étaient inclus : aucune nouvelle dépendance n'a été demandée. Schéma SQLite 5 et ZIP portable 6 inchangés. Les 211 décisions et leurs résultats de recette intégrale restent inchangés. Aucun accès au serveur utilisateur, publication, ni donnée réelle.

## Réalisations nouvelles

| Domaine | Résultat et réserves |
|---|---|
| Visionneuses Office (D89) | Aperçus locaux structurés DOCX, XLSX et PPTX, associés à une version immuable. Titres, paragraphes, mise en forme simple et tableaux Word ; feuilles nommées, cellules espacées, chaînes partagées et valeurs de formules déjà mises en cache pour Excel ; diapositives ordonnées pour PowerPoint. Aucun moteur Office, contenu actif, recalcul ou accès externe. Les aperçus ne reproduisent pas exactement la disposition, les graphiques, les polices ni les objets intégrés ; l'original reste disponible. |
| Notes et comptes rendus (D41) | Imbrication gras/italique/souligné, caractères littéraux et séparateurs de tableaux conservés dans les cas testés. Annulation/rétablissement des frappes et actions de mise en forme en mode texte ; édition visuelle, aperçu et sauvegarde des notes. Le rendu HTML reste filtré. Tous les cas de mise en forme imbriquée ou de fidélité visuelle ne sont pas qualifiés. |
| Constellation (D64/D65) | Pages de 160 nœuds maximum, ancre contextuelle conservée, accès à tous les nœuds filtrés, détail des relations par pages de 40 et navigation vers un nœud hors page. Repli et positions manuelles conservés. Rendu limité à 1 200 arêtes par page, 512 positions personnalisées ; l'export représente la page courante. Il ne s'agit pas d'une représentation simultanée de tout le réseau. Les performances très denses et tous les exports mobiles restent à qualifier. |
| Statistiques (D106/D107/D114) | Évolution mensuelle et cumulée des fiches sélectionnées, source exacte par mois et cumul, détail paginé (50 fiches). Étiquettes multiples comptées une seule fois par groupe ; relations déclarées, premier/dernier échange réel, absence de données explicite. Le cumul porte sur les fiches présentes et filtrées, pas sur la reconstitution de l'état historique à chaque date. |
| Stockage (D146) | Répartition des pages SQLite entre index/FTS, journal, autres objets et pages non attribuées via dbstat. Totaux contrôlés par test ; si dbstat est indisponible, aucune ventilation fictive. Les fichiers originaux, l'espace libre et les autres métriques préexistantes sont conservés. |

## Construction et vérification

Compilateur et modules exacts fournis dans le chantier : construction hors ligne de la base dev.12 depuis cache neuf, puis des binaires dev.13 AMD64 et ARM64, CGO désactivé. Go test et go vet réussis ; AMD64 exécuté, ARM64 compilé seulement. Les sommes de deux modules directs ne sont toujours pas indépendamment confirmées. La reproductibilité octet par octet de la dernière construction n'a pas été remesurée. Le binaire de laboratoire CGO historique reste distinct des deux binaires cibles. Les assets locaux sont reconstruits sans fausse URL de publication.

| Suite rejouée sur la construction finale | Résultat |
|---|---:|
| Régression hors proxy/syntaxe (migrations historiques sans anciens binaires omises) | 182/182 |
| Proxy HTTPS/socket/SSE et syntaxe des modèles | 8/8 |
| Extraction PDF et rendu visuel PDF | 15/15 |
| Nouveaux contrôles Office | 8/8 |
| Nouveaux contrôles statistiques et stockage | 4/4 |
| Reprise réelle dev.12 et ZIP v6 | 2/2 |
| Total contrôles techniques hors packaging/UI | 219/219 |
| Hooks YunoHost émulés | 12/12 |
| Nouveaux parcours Chromium via pont HTTP | 6/6 |
| Go test, go vet et construction statique hors connexion | Réussis |
| Chromium natif via HTTPS | Non abouti : politique de l’environnement |

Les essais Chromium fonctionnels utilisent le pont HTTP de recette existant vers l'API réelle. Un test natif distinct a tenté le parcours Chromium derrière le proxy HTTPS ; les contrôles HTTP/TLS/socket/SSE ont répondu, mais la navigation Chromium a été bloquée par `ERR_BLOCKED_BY_ADMINISTRATOR`. Le log `https-first.log` est conservé comme tentative non aboutie ; aucune qualification native navigateur n'est revendiquée. Les tests de migration très anciennes dev.1/2/3/8 n'ont pas été rejoués, leurs binaires exacts n'étant pas présents dans le chantier fourni ; les preuves précédentes sont conservées. La reprise de la vraie dev.12 et de son ZIP format 6 a réussi. Le banc de packaging exécute les hooks et le binaire réel avec helpers et systemd émulés, non le core YunoHost. Les essais PDF d'extraction et de rendu ont réussi séparément sous UID non privilégié avec les protections requises. Les journaux de tentatives intermédiaires ne sont pas comptés deux fois. Pas de nouvelle mesure globale de performances, pas de qualification multi-appareils, ni audit intégral. Voir les logs `docs/evidence/dev13/`, `BUILD_MANIFEST.json` et `SECURITY_REVIEW_dev13.md`.

## Choix techniques provisoires

Aperçus Office simplifiés et bornés (4 Mio par partie XML, 12 Mio cumulés, 192 Kio de texte, 12 000 objets, 200 blocs, 100 lignes et 32 colonnes, 32 feuilles/100 diapositives) ; dépassements limités ou refusés. Pagination graphique et seuils décrits ci-dessus ; pas de suppression de données ou de liens. Cumul statistique à partir des dates métier/de création des fiches sélectionnées ; valeurs non datées séparées. La ventilation SQLite distingue les pages logiquement allouées, pas la taille de chaque objet métier sur disque. Ces décisions de réalisation bornent la consommation de ressources ; elles ne constituent pas une modification du cahier des charges. Les plafonds et la compatibilité avec tous les contenus restent à qualifier.

## Reste à qualifier et réaliser

| CDC | Écarts non soldés |
|---|---|
| 01–03 | Recette de toutes les interactions V5, ergonomie multi-appareils, champs et fusions relationnelles complexes. |
| 04–06 | Acquisition publique réelle et exhaustivité des formats de collage, transitions et champs de candidature, fidélité complète de l'éditeur et parcours contextuels. |
| 07–08 | Certaines interactions avancées de Chronos/Constellation, performances de graphes denses, persistance multi-appareils et recette exhaustive des exports. |
| 09–11 | Envoi SMTP réel, scénarios complets de notifications et campagnes, PDF sous systemd Debian 12 ; aperçus Office simplifiés, non équivalents à une restitution intégrale. |
| 12–13 | Pertinence de la recherche sur tous les corpus, exhaustivité des indicateurs et commandes, tableaux multi-appareils. |
| 14–16 | Cas de conflits/repairs complexes, historique des opérations, paramètres et traduction FR/EN intégrale, dont les messages dynamiques. |
| 17–18 | ARM64 natif, performances de bout en bout, audit exhaustif du code et des dépendances, vulnérabilités actuelles, pannes physiques et confinement natif. |
| 19–20 | Cycle natif YunoHost 12.1.43/Debian 12, restauration interarchitecture, publication GitHub, webadmin, recette intégrale des 211 exigences et acceptation utilisateur. |

La matrice contient toujours 211 exigences sans recette intégrale déclarée. Les preuves partielles documentent les parcours réellement testés ; elles ne constituent pas un taux de conformité. D197 et D211 restent ouverts.

## Blocages réels et état de livraison

L'environnement est Debian 13 AMD64 sans core YunoHost, sans systemd en PID 1 ni exécution ARM64 native. Les vérifications GitHub précédentes renvoyaient 404 pour `regelius/corpodex` et `regelius/corpodex_ynh` ; elles n'ont pas été renouvelées dans cette étape. Aucune publication ou modification d'Orrery. D188 reste ouvert : le core YunoHost examiné historiquement renvoie `url_required` hors catalogue ; URL explicite supportée côté core, webadmin non démontré. Aucun catalogue personnalisé introduit.

Le chantier est conservé avec sources, compilateur, modules, deux binaires, paquet technique, preuves et historiques. **Il ne s'agit pas de la version candidate intégrale demandée ni d'un paquet qualifié pour production.** Ne pas utiliser de données personnelles dans cette version de développement. Aucune nouvelle récupération de dépendances, compilation ou validation intermédiaire n'est demandée au propriétaire.
