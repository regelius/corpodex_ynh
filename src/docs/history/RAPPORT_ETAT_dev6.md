# Corpodex 0.1.0-dev.6 — Recherche avancée et packaging natif

**Statut : chantier de développement, pas une version candidate complète ni un paquet qualifié pour un serveur réel.** Les 211 décisions restent le périmètre contractuel. Aucune intervention de construction ou validation intermédiaire n'est demandée au propriétaire. Aucun accès au serveur utilisateur, aucune publication ni utilisation de données personnelles.

## Continuité

Reprise de `Corpodex_v0.1.0-dev.5_cible_hors_ligne.zip`, SHA-256 `c52e467829d8c53a2b45204678c160ec28215a9516c336aad5fab09a93bc8771` ; 213 fichiers du manifeste vérifiés. Les sources de dépendances, le compilateur Go 1.27.4 et le dossier de référence V5 sont conservés. Le schéma métier et le format portable restent 4. La cible utilise modernc.org/sqlite v1.63.0, SQLite 3.54.1 WAL, x/crypto v0.59.0, sans CGO. Un index de recherche dérivé est ajouté transactionnellement ; aucune réinitialisation d'instance.

## 1. Packaging natif

Le dossier `corpodex_ynh` contient un manifeste packaging v2 / helpers 2.1, les six scripts natifs, un script/panneau de configuration, des unités systemd et une configuration Nginx utilisables pour les tests, les assets AMD64/ARM64 vérifiés et les avertissements de développement. Les anciens modèles `.draft` sont conservés dans l'historique. Les deux binaires sont statiques ; le serveur n'a pas besoin de Go, Node ou d'un serveur SQL externe. La sélection des assets vérifie l'empreinte, la taille et la machine ELF. Les répertoires parents et binaires sont contrôlés par root ; seule l'instance est accessible en écriture au service non privilégié.

| Hook | Réalisation | Limite |
|---|---|---|
| install | Création du propriétaire indépendant via stdin, préservation de l'instance retenue, vérification des assets et du démarrage, socket privé | Formulaire webadmin et échec natif non qualifiés ; langue à raccorder |
| backup | Arrêt socket/service, snapshot vérifié base/fichiers, reprise de l'état antérieur, sessions exclues | Cycle d'archive YunoHost réel et pannes de stockage non testés |
| upgrade | Snapshot final après arrêt, remplacement atomique du binaire, contrôle de l'instance et redémarrage | Core rollback et migrations futures incompatibles à qualifier, fenêtre de démarrage avant fin upgrade à éprouver |
| restore | Vérification staging, sélection binaire hôte, préservation ancienne instance non vide, restauration du dernier snapshot arrêté en cas d'échec | Restauration réelle sur un autre hôte/ARM64 et nettoyage des anciennes copies à qualifier |
| change_url | Régénération origine HTTPS, chemin, service et proxy | Helper réel et rollback natif en cas d'échec non testés |
| remove | Arrêt/suppression des seules unités/configuration de l'app, données conservées | Purge et re-provisionnement des ressources réels non testés |
| config | État, version/architecture, limites, redémarrage, intégrité hors ligne, récupération compte/TOTP avec révocation des sessions | Confirmation statique provisoire RECOVER, rendu/actions et journaux webadmin non qualifiés |

Le code de sauvegarde crée l'instantané dans le répertoire de travail de sauvegarde YunoHost, à la manière d'un dump SQL, et ne dépend donc pas de la déclaration `ynh_backup $data_dir` qui est exclue en mode sécurité avant mise à jour. L'instantané final conservé lors de l'upgrade évite de perdre une écriture entre le backup de sécurité et l'arrêt final. Le mécanisme de rollback YunoHost est émulé dans le banc ; cela ne prouve pas l'exécution effective du core. Une restauration ordinaire conserve l'ancienne instance en répertoire `.previous-*` administrateur seul ; aucune politique de purge silencieuse. Les snapshots administratifs contiennent les secrets nécessaires au compte local, sans chiffrement applicatif automatique au repos, conformément à D176 A. L'index FTS intégré est conservé dans la base. Les chemins sont limités aux répertoires propres à corpodex.

### D188 : constat de faisabilité des mises à jour

Le code public YunoHost examiné à la révision `57eb73fac3a865a7d6b666ee0e067b7e6d3b1496` renvoie un statut `url_required` et une URL/version/révision nulles pour une application hors catalogue ou sans entrée git. L'upgrade accepte une URL explicite ou un fichier avant de traiter ce statut. Le comportement ne démontre donc pas une détection automatique de mise à jour via GitHub seul. Le tag exact 12.1.43 n'était pas accessible par le connecteur : ne pas assimiler cette revue à une recette de cette version. Il reste à qualifier une procédure native explicite dans webadmin ou à arbitrer cet écart avant la stabilité. Aucun catalogue personnalisé ni publication officielle n'a été introduit.

Références :
- [YunoHost example_ynh, manifeste et scripts de référence](https://github.com/YunoHost/example_ynh)
- [Helpers 2.1 : sauvegarde](https://github.com/YunoHost/yunohost/blob/57eb73fac3a865a7d6b666ee0e067b7e6d3b1496/helpers/helpers.v2.1.d/backup)
- [YunoHost : fichiers générés par hook backup](https://github.com/YunoHost/yunohost/blob/57eb73fac3a865a7d6b666ee0e067b7e6d3b1496/src/backup.py#L685-L810)
- [YunoHost : statut url_required](https://github.com/YunoHost/yunohost/blob/57eb73fac3a865a7d6b666ee0e067b7e6d3b1496/src/app.py#L327-L336)
- [YunoHost : sélection URL/file](https://github.com/YunoHost/yunohost/blob/57eb73fac3a865a7d6b666ee0e067b7e6d3b1496/src/app.py#L795-L807)
- [YunoHost : sauvegarde avant upgrade et retour arrière](https://github.com/YunoHost/yunohost/blob/57eb73fac3a865a7d6b666ee0e067b7e6d3b1496/src/app.py#L930-L945) et [échec de mise à jour](https://github.com/YunoHost/yunohost/blob/57eb73fac3a865a7d6b666ee0e067b7e6d3b1496/src/app.py#L1021-L1035).

## 2. Recherche avancée

Nouvelle API propriétaire `GET /api/v1/search/advanced`, fenêtre indépendante du Bureau, accès depuis la palette et mode `>` limité à l'ouverture des modules prédéfinis. L'index FTS5 des révisions est dérivé, alimenté dans la transaction de création des versions et reconstruit automatiquement depuis les anciennes bases. Reconstruction explicite via le centre d'intégrité, restauration de portabilité sans nouvelle version d'archive. Les filtres OU intra-facette, ET entre facettes sont appliqués à la version concernée avant le plafonnement. Filtres type, entreprise, contact, campagne, tags, statut, date, archives, historique, texte documentaire et liens directs. Regroupement par fiche et distinction correspondance actuelle/historique/relation/document ; extrait contextuel avec surbrillance et accès à la révision exacte. Exclusion de la corbeille. Recherche littérale, phrases entre guillemets, accents/casse, préfixes, normalisation de la ponctuation du téléphone. Tris pertinence, nom, date, modification, type. Critères mémorisés côté serveur et épinglables dans le Bureau ; réévaluation à l'ouverture. Aucun historique de recherche imposé ni donnée locale persistante ajoutée.

Choix provisoires : 100 fiches et jusqu'à six correspondances par fiche, 40 recherches enregistrées, 512 octets par texte, 16 termes, 32 valeurs par facette, délai SQL de 5 secondes. La date de filtrage est la date métier, à défaut collecte ou création. Relations explicites à un saut, pas de déduction transitive. Les priorités de classement sont catégorielles ; classement linguistique et tolérance aux fautes mineures, normalisation internationale avancée, historiques optionnels de recherche/consultation, passage précis dans PDF, charge de 10 000 entités et ergonomie mobile exhaustive restent à faire. La palette rapide conserve son mécanisme historique ; les facettes et la phrase exacte sont fournies par la nouvelle fenêtre. Le résultat historique est présenté en lecture seule sous forme de données structurées. La persistance des critères est testée, pas la recette multi-device intégrale.

## 3. Contrôles

| Suite | Résultat mesuré |
|---|---:|
| Régression HTTP, CLI, reprises, migrations et transport | 127/127 |
| Nouveaux contrôles API recherche | 8/8 |
| Total HTTP/CLI/reprise, hors banc de packaging | 135/135 |
| Tests Go cible | 23/23 |
| go vet | Réussi |
| Banc de packaging | 12/12 |
| Chromium recherche, pont HTTP vers backend réel | 4/4 |
| Nginx TLS/socket Unix | 6/6 |
| Syntaxe Nginx/systemd racine et sous-chemin | 2/2 |

Les 127 contrôles comprennent la régression précédente, les migrations depuis les anciens binaires de laboratoire et le contrat de transport. Les 8 nouveaux essais vérifient accès privé, facettes, phrases, version historique, téléphone, document, entrée malformée, reconstruction et restauration ZIP. Le banc de packaging exécute les hooks dans une arborescence temporaire, avec helpers YunoHost et systemctl émulés, vrai binaire statique AMD64, vrai socket et vrai SQLite WAL, permissions DAC d'un utilisateur non privilégié. Il vérifie notamment la réinstallation conservatrice, une archive corrompue, la reprise après injection d'échec Nginx, une écriture tardive avant upgrade, les deux assets ELF, la récupération du compte et l'absence de mot de passe dans la trace testée. Les tests de syntaxe sont réels mais ne démarrent pas systemd. Les tests HTTPS utilisent Nginx réel et un certificat de test approuvé par le client ; pas de trafic externe. Les quatre contrôles Chromium utilisent un pont HTTP de test vers la vraie API, pas le transport navigateur natif. Tous les contrôles utilisent des données fictives. Les tests Go/HTTP/CLI et le banc complet ont été exécutés avant la dernière correction CSS ; seul le CSS embarqué a ensuite changé. Les binaires et assets ont été régénérés, les quatre tests d'interface et les six tests Nginx rejoués avec succès. Les logs sont dans `docs/evidence/dev6/`. Les preuves historiques ne sont pas déclarées nouvelles. **Les 211 cas R001–R211 restent Non testé au sens de la recette intégrale.**

## 4. Artefacts et limites restantes

`BUILD_MANIFEST.json` recense les modules effectivement compilés et les empreintes des binaires ; `release-assets/assets.json` et `SHA256SUMS` lient les assets à leurs exécutables. Les 11 archives amont et le compilateur restent inclus. Ce manifeste est un inventaire de construction, pas un SBOM final audité. Les sommes Go des deux modules principaux n'ont toujours pas de confirmation indépendante sumdb. La version AMD64 est exécutée, ARM64 compilée seulement. Aucune URL de release inexistante n'est déclarée. Les dépôts de destination n'ont pas été créés ni publiés. Le workflow connecté n'a pas été exécuté. 

Le périmètre reste incomplet : éditeur riche et brouillons, bilinguisme et langue, référentiels personnalisables, historiques avancés, personnalisation et navigation complète Chronos/Constellation, détails et intégrité des documents, extraction PDF isolée, transport e-mail local effectif, recherche avancée (écarts ci-dessus), performances/charge, toutes les matrices appareils/navigateurs, cycle natif YunoHost sur Debian 12 AMD64/ARM64, publication et D188, SBOM et audit de sécurité exhaustifs, recette des 211 décisions. Les autres limitations des rapports historiques restent valables sauf évolution explicitement indiquée dans la matrice. L'archive est une base de reprise, pas une version installable recommandée. Aucun changement de pilote, d'architecture applicative, de licence ou de mode de distribution n'est adopté pour contourner ces écarts.

La reconstruction finale depuis le compilateur inclus et des archives de modules extraites dans un répertoire neuf (cache de modules vide, réseau désactivé) a réussi ; les deux exécutables reconstruits sont identiques octet pour octet aux binaires livrés. Voir `docs/evidence/dev6/rebuild.log` et `final-binaries.sha256`. Les tests Go et go vet sont également rejoués par cette chaîne.
