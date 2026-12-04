# Corpodex — état du développement 0.1.0-dev.5

**Statut : chantier de développement partiel, non qualifié, non installable sur YunoHost.** Le périmètre des 211 décisions reste inchangé. Le propriétaire du projet n'a aucun téléchargement de dépendances, script de préparation ou autre intervention de construction à effectuer. Le travail réalisé est archivé pour éviter toute perte ; ce n'est pas la livraison complète v0.1.0.

## Base, continuité et nouveautés

Reprise de l'archive dev.4, SHA-256 `585c369f6fada396e2d7cc93ec9af6ef1c75b2317a7de743564face3947e0269`, contenu contrôlé par son manifeste. Les quatre rapports précédents sont conservés dans `docs/history/`. Les preuves historiques sont conservées et ne sont pas déclarées rejouées lorsqu'elles ne l'ont pas été. V5 originale et référentiel des 211 décisions intacts. Schéma SQLite 4 inchangé. Go 1.27.4 officiel, variante de laboratoire compilée avec CGO et bibliothèques système SQLite/Argon2 ; cible pure Go non compilée.

| Domaine | Réalisé en dev.5 | Limite restante |
|---|---|---|
| Sauvegarde technique | Snapshot SQLite par VACUUM INTO hors ligne sous verrou exclusif, originaux documentaires et versions, manifeste SHA-256, vérification, restauration dans une destination neuve. Conservation du compte propriétaire, paramètres de sécurité et journaux ; sessions actives exclues. | Appel des hooks natifs YunoHost, compatibilité WAL cible et tests d'upgrade/rollback à réaliser. Le CLI refuse une source incohérente et une destination existante. |
| Transport cible | Validation origine/chemin, socket Unix hérité de systemd (pas de TCP public ni repli automatique), HTTPS obligatoire, contrôle Host et identité indépendante. Contrat HTTP testé séparément. | Le binaire laboratoire refuse expressément le mode de production. Le test transport réel avec binaire cible est préparé, non exécuté. |
| SQLite | PRAGMA foreign_keys, busy_timeout et synchronous appliqués à chaque connexion du pilote, y compris les connexions de remplacement. | Branche modernc/WAL non exécutée, version SQLite effective à mesurer. |
| Exports Chronos | PDF et XLSX depuis la sélection exacte de la vue et les révisions d'événements vérifiées côté serveur ; filtres et date de génération. | Les futures échelles, vues enregistrées et filtres supplémentaires doivent alimenter la même sélection. Qualification de gros volumes à faire. |
| Exports Constellation | SVG autonome, PNG et PDF raster générés localement depuis le graphe affiché, légende, couche, profondeur, cadrage et nombre affiché/total. | Limite historique de 160 nœuds, disposition actuelle et navigation encore partielles. Pas de rendu vectoriel PDF ni qualification de grands graphes. |
| Archive de fiche | Entreprise ou contact : ZIP autonome avec Index.html neutralisé, Fiche.pdf, Chronos.pdf et .xlsx, Donnees.json, versions, relations directes, fichiers originaux, transmissions et Manifest.json. Chiffrement facultatif via enveloppe CDX existante. | Sélection selon rattachements actuels et dépendances explicites, historique des éléments sélectionnés ; pas de reconstitution de tous les rattachements anciens à partir des révisions de toute la base. Les autres fiches ne sont pas développées intégralement. Portée à qualifier exhaustivement. Pas de réimportation de fiche isolée. |
| Construction connectée | Workflow GitHub Actions et script CI : Go 1.27.4 vérifié, TypeScript épinglé, modules vérifiés via proxy/sumdb, build sans CGO AMD64/ARM64, tests cible AMD64, inventaire et artefacts avec SHA-256. Aucune publication automatique. | Workflow non exécuté. Aucune somme transitive définitive, aucun binaire cible, aucun test ARM64 natif. |
| Modèles YunoHost | Nginx et service/socket systemd préparés avec isolation, support chemin/racine et socket privé. TOML et syntaxe vérifiés localement. | Modèles `.draft`, scripts d'installation/mise à jour/sauvegarde/restauration natifs et panneau de configuration encore à réaliser et qualifier. GitHub seul et mise à jour webadmin restent à démontrer. |

## Contrôles effectués

Tous les tests utilisent des données fictives en répertoires temporaires. Pas d'accès ni de modification du serveur utilisateur.

| Suite | Résultat |
|---|---:|
| Régression HTTP et incidents/migrations dev.1 à dev.4 | 106/106 |
| Sauvegarde technique et restauration | 11/11 |
| Exports réels API | 9/9 |
| Total HTTP, CLI et reprise | 126/126 |
| Tests Go, branche laboratoire (exécution finale) | 21/21 |
| go vet laboratoire | réussi |
| Nouveaux parcours Chromium par pont HTTP | 4/4 |
| Nginx/systemd modèles racine et sous-chemin | 2/2 vérifications syntaxiques |

La régression de 106 contrôles a été exécutée après l'ajout du transport et de la sauvegarde, avant la finalisation des exports. Une limite d'exécution a interrompu la dernière suite documentaire, rejouée intégralement séparément (9/9). Les tests Go, les 11 contrôles de sauvegarde, les 9 contrôles d'exports et les 4 nouveaux contrôles Chromium ont été rejoués après la dernière compilation. Les anciens parcours UI ne sont pas comptés comme nouvelles exécutions. Logs : `docs/evidence/dev5/`. Les tests des exports vérifient notamment lecture PDF Poppler, lecture XLSX (openpyxl en laboratoire), texte de formule non exécuté, manifeste, versions exactes, non-inclusion des données sans rapport, téléchargement depuis l'interface et lecture SVG/PNG/PDF. Le pont Chromium ne qualifie pas le réseau navigateur natif, les cookies, CSP ou SSE derrière Nginx. Aucun hook YunoHost n'a été exécuté. **Tous les cas R001–R211 restent Non testé au sens de la recette intégrale** ; les preuves partielles ne remplacent pas la qualification.

## Points techniques provisoires

- Les PDF textuels utilisent une police standard PDF WinAnsi. Les caractères non représentables sont explicitement transcrits en codes U+XXXX, jamais supprimés ; le JSON, le HTML et XLSX conservent Unicode. Le rendu typographique intégral reste à améliorer. Les XLSX utilisent des chaînes littérales, non des formules ; les très longs champs sont répartis en lignes de continuation. Les exports Chronos sont limités à 5 000 événements et à une taille bornée ; les rapports trop volumineux sont refusés, pas tronqués. Les archives de fiches utilisent les limites de volume et le format chiffré CDX déjà provisoires. Les fichiers d'une fiche sont vérifiés avant transmission. Le manifeste ne contient pas sa propre empreinte.
- Le graphe exporté est le cadrage effectivement affiché, avec son plafond provisoire de nœuds. L'export SVG est reconstruit avec un ensemble restreint de balises et d'attributs et sans contenu actif ou référence distante. Le PDF graphique est une image JPEG de 1 200 × 960 pixels. Aucun export autonome du répertoire ni export statistique n'a été ajouté.
- Les sauvegardes techniques contiennent les secrets nécessaires au compte local et sont destinées uniquement au stockage administratif protégé. Elles ne sont pas l'archive de portabilité. Aucun écrasement automatique d'une instance existante. Il faudra traiter l'activation sûre du propriétaire, les snapshots de mise à jour en dehors des exclusions YunoHost, le retour arrière et la restauration des permissions. Voir les helpers documentés : https://doc.yunohost.org/dev/packaging/scripts/helpers_v2.1/ .
- L'authentification reste indépendante de YunoHost. Les cookies sont vérifiés dans le contrat HTTP local et l'origine HTTPS cible simulée ; la protection du socket et les ACL système effectives doivent être vérifiées sur le serveur de test. Le mail local derrière le durcissement systemd et l'extraction PDF isolée ne sont pas qualifiés. Pas d'audit complet, de SBOM final ou de qualification sécurité.

## État de la cible intégrale

Le rapport dev.4 (`history/RAPPORT_ETAT_dev4.md`) recense tous les écarts des vingt CDC. Les avancées ci-dessus s'y ajoutent ; les autres écarts demeurent. En particulier : éditeur enrichi, ergonomie et bilinguisme, référentiels, personnalisation des tableaux de bord, recherche avancée, navigation/persistance complète des graphes, détails documentaires et protections système, scripts natifs YunoHost, qualification et tests à grande échelle. Le schéma reste 4 ; aucune migration destructive n'a été ajoutée. Pas de retrait de fonctionnalité validée ni de réintroduction des exclusions.

## Blocage vérifié et prise en charge

L'acquisition de modernc.org/sqlite v1.63.0 et golang.org/x/crypto v0.59.0 échoue réellement sur le proxy officiel, avant téléchargement : DNS connection refused. Voir `target-build-blocker.log`. Le réseau de compilation ne permet pas non plus de récupérer les sources par les autres adresses testées. La connexion GitHub disponible a été vérifiée : les deux dépôts prévus regelius/corpodex et regelius/corpodex_ynh retournent 404. Le seul dépôt accessible appartient à un autre projet ; il n'a pas été modifié. Les actions disponibles ne permettent pas de créer un dépôt. Le workflow préparé ne peut donc pas être lancé ici. Aucune publication, installation ou commande sur le serveur du propriétaire n'a eu lieu. Aucun changement de pilote, de licence ou de mode de distribution n'est adopté pour contourner ce blocage. Les demandes antérieures de récupération de dépendances par le propriétaire sont retirées. La compilation et le déploiement complets ne peuvent pas être présentés comme accomplis dans cet environnement.

**Aucune action de construction ni validation intermédiaire attendue du propriétaire. Ne pas installer le binaire de laboratoire.**
