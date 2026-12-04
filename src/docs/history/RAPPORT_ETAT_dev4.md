# Corpodex — état du développement 0.1.0-dev.4

**Statut : quatrième tranche de développement, partielle, non qualifiée et non installable sur YunoHost.** Les vingt CDC et 211 décisions restent la cible intégrale de la v0.1.0. Aucun changement de périmètre, aucune publication GitHub et aucun déploiement. La poursuite des travaux ne nécessite plus de feu vert intermédiaire, sauf arbitrage indispensable ou ressource bloquante.

## Base de reprise et chaîne de compilation

- Archive dev.3 reprise et contrôlée : SHA-256 `66ff3d1f7f998e365b7149f1b70d800a78cbc024be78549933092a4f952e5c12`. Rapports et preuves des tranches précédentes conservés dans `docs/history/` et `docs/evidence/`.
- V5 originale : SHA-256 `193ea52006b1e9ed50df9a197d06be00b075e42690ed9a23f1f29b8adc878a43`. L'adaptation conserve cette source et les extensions TypeScript ; conformité ergonomique complète à vérifier.
- Go 1.27.4 : archive officielle précédemment vérifiée, SHA-256 `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`. Binaire de laboratoire AMD64 compilé et testé avec CGO, libsqlite3 et libargon2, journal DELETE. Pas de binaire cible sans CGO, go.sum cible, qualification Debian 12 ou ARM64. Le code cible est encore limité à l'origine HTTP locale. Le contrôle intégral des types TypeScript reste désactivé (`@ts-nocheck`).

## Nouveautés de la tranche

| Domaine | Réalisé | Écarts et limites |
|---|---|---|
| Schéma 4 | Migration additive des données existantes ; nouveaux jalons, rémunérations, objectifs, récurrences et relations entreprise/campagne. | Ne pas revenir à un binaire antérieur sans restauration cohérente. |
| Candidatures | Événements de gestion lors de création et changements de statut ; déclaration des réponses humaines, entretiens réalisés et propositions ; conservation des révisions et réouverture. | Les jalons ne sont pas inventés lors de la migration ; saisie historique nécessaire pour les statistiques fiables. Historique métier et filtres/UI à compléter. |
| Agenda | Mois, semaine, jour, liste, actions sans date, reprogrammation et glisser-déposer ; récurrences fixes ou après achèvement, jour/semaine/mois/trimestre/an ; achèvement et déclaration facultative d'un événement réel dans une transaction. | Personnalisation des types, calendrier et gestion exhaustive des séries à compléter. Mobile : grille compacte de sept colonnes et ouverture du détail du jour. |
| Statistiques | Six espaces, dénombrement par candidature, cohortes cumulatives, données réelles distinctes des événements de gestion, délais (médiane, moyenne, bornes, effectif), comparaisons, rémunérations comparables, objectifs numériques et accès aux fiches sources. | Données manquantes non imputées ; personnalisation des tableaux de bord, distributions fines, tous filtres et performances à qualifier. Aucun export statistique. |
| Notifications | Préférences serveur, fuseau, plage silencieuse, canal navigateur optionnel, préparation de l'envoi local par sendmail, réservation persistante et contrôle de l'état. | Aucun MTA disponible ni message réel envoyé. Activation explicite serveur + utilisateur requise. Signal navigateur avec session ouverte et permission ; pas de push hors session. Possibles doublons entre onglets. |
| Documents | Extraction locale bornée TXT, EML texte, DOCX et aperçus textuels simplifiés XLSX/PPTX ; états persistants d'extraction, index FTS5 de chaque version, recherche sans accents et aperçu de la version exacte, reconstruction après restauration. | PDF non extrait faute d'environnement isolé ; PDF.js et aperçu fidèle Office non réalisés. Isolation OS des parseurs et indexation à grande échelle non qualifiées. Import multiple et associations à compléter. Pas d'OCR. |
| Sessions | Les lectures/polls ne maintiennent plus artificiellement la session active ; action explicite et écritures maintiennent l'activité. | Délais fixes de 30 min d'inactivité et 12 h maximum ; verrouillage configurable et masquage complet à qualifier. |
| Portabilité | ZIP v4 et restauration v1 à v4 ; nouvelles données métier et rappels conservés ; index documentaire reconstruit ; e-mail désactivé dans l'instance restaurée. | Chiffrement CDX et limites de taille antérieures conservés, non audités ; ZIP fiche individuelle encore absent. |
| SQLite cible | Garde-fou sur la version effective avant activation du WAL, vérification du mode retourné. | Branche de production non exécutée. Politique conservatrice : >=3.51.3 hors 3.52 ; les rétroportages anciens ne sont pas sélectionnés. |
| Construction | `scripts/prepare-dependencies.sh` et renforcement de `scripts/build-target.sh` (go.sum obligatoire, vérification, tests/vet cible et inventaire modules des binaires). | Scripts vérifiés syntaxiquement ; acquisition connectée et compilation cible non effectuées. |

## État des vingt CDC

| CDC | État après dev.4 et principaux écarts |
|---|---|
| 01 | Bureau dérivé V5, persistance serveur ; recette complète, raccourcis, conflits et ergonomie à compléter. |
| 02 | CRUD, relations et fusion conservatrice ; filtres, référentiels, rapprochements et aperçu complet de fusion à compléter. |
| 03 | Contacts, coordonnées, histoire explicite et fusion ; libellés, vues riches et résolution des conflits à compléter. |
| 04 | Saisie, versions, import URL JobPosting et collage élémentaire ; comparaison versions, extraction avancée et sites réels à tester. |
| 05 | CRUD, Kanban, révisions, versions transmises, statut et jalons ; parcours exhaustif et vues avancées à qualifier. |
| 06 | Échanges réels et événements de gestion protégés, conversion d'action planifiée ; éditeur riche, brouillons et référentiels à compléter. |
| 07 | Trois vues Chronos ; échelles, zoom, minimap, vues sauvegardées, exports PDF/XLSX et charge à traiter. |
| 08 | Graphe trois couches, profondeur 1–3 ; navigation, dispositions libres, profondeur illimitée, persistance et exports à traiter. |
| 09 | Calendrier quatre vues, récurrences et rappels persistants ; e-mail réel et navigateur natif à qualifier, personnalisation à compléter. |
| 10 | Campagnes, objectifs, association entreprise et comparaisons ; contexte actif, dashboard et toutes associations à compléter. |
| 11 | Originaux, versions, transmissions, extraction locale et aperçu texte/image partiels ; PDF, Office fidèle, import multiple et associations à compléter. |
| 12 | FTS5, version documentaire et extrait, reconstruction ; fuzzy, commandes, historiques, recherches enregistrées et performance à compléter. |
| 13 | Six espaces descriptifs, taux, délais, rémunérations, campagnes et accès aux sources ; personnalisation et exhaustivité à compléter ; aucun export. |
| 14 | Archives/corbeille, ZIP v4 et anciennes restaurations, chiffrement ; ZIP fiche et parcours de purge protégée complets à traiter. |
| 15 | Contraintes, transactions, fusion et protection ; conflits manuels, réparations, périodicité et journal exhaustif à compléter. |
| 16 | Préférences serveur, sécurité et notifications ; bilinguisme, noyau paramètres, référentiels et personnalisation à compléter. |
| 17 | Go/SQLite/TS REST/SSE, tâches ; WAL cible, dépendances, build statique AMD64/ARM64 et performance non qualifiés. |
| 18 | Auth locale, TOTP, sessions, validations, chiffrement ; isolation système/réseau, sécurité web et audit complet non qualifiés. |
| 19 | Brouillons `.draft`, non installables ; HTTPS/proxy, scripts natifs, rollback, backup/restore et mise à jour webadmin hors catalogue non démontrés. |
| 20 | Tests partiels et preuves cumulatives ; recette intégrale, environnements, audit et qualification utilisateur à réaliser. |

## Tests exécutés

Tous les essais utilisent des bases de laboratoire temporaires et des données fictives. Les résultats détaillés sont conservés dans `docs/evidence/dev4/all-final.log`, `go-final.log` et `browser-final.log`.

| Suite | Résultat effectif |
|---|---:|
| HTTP dev.1 | 22/22 |
| HTTP dev.2 | 26/26 |
| Incidents, reprises et migration dev.1 | 9/9 |
| Relations et migration dev.3 | 19/19 |
| Métier et migration dev.4 | 21/21 |
| Documents, notifications et restauration dev.4 | 9/9 |
| **Total HTTP/reprise** | **106/106** |
| Fonctions Go avec variante laboratoire | 15/15 |
| go vet local | réussi |
| UI dev.4 Chromium reliée au backend réel | 9/9 |

Les preuves historiques des 14 contrôles UI simulés et des 6 contrôles UI reliés au backend en dev.3 sont conservées ; elles ne sont pas comptées comme nouvelles exécutions en dev.4. Les migrations depuis les binaires antérieurs et les restaurations historiques sont testées. La récurrence mensuelle au 31 janvier bissextile passe au 29 février puis revient au 31 mars ; une réouverture ne crée pas une seconde occurrence. Les taux n'infèrent pas un entretien réalisé du seul statut Entretiens. Les tests de portabilité vérifient les jalons, récurrences, statistiques et reconstruction des textes dérivés. Les tests de messagerie ne réalisent aucun envoi réel.

### Portée des essais Chromium

Le navigateur ne peut pas accéder directement au service local du laboratoire. Le script `tests/browser_dev4.py` utilise un pont HTTP de test : l'interface appelle l'API réellement exécutée, les modifications sont contrôlées dans la base par API. Ce dispositif ne qualifie pas les cookies du navigateur, la CSP, EventSource/SSE ni Nginx. Captures dans `docs/evidence/dev4/`. Le backend est testé séparément en HTTP réel. Aucune recette complète R001–R211 n'est validée ; toutes restent **Non testé** dans la matrice, avec preuves partielles.

## Choix provisoires, sécurité et exploitation

- Récurrences calendaires : conservation du jour d'ancrage et ajustement au dernier jour valide ; échéances après achèvement calculées à partir de la date effective. Les événements réels restent distincts des transitions automatiques. Les taux ne doivent pas être interprétés comme des prévisions. Les mesures incomplètes ou non comparables sont exclues des calculs concernés, et non imputées.
- Notifications : contenu e-mail générique, pas de notes, de coordonnées ou de documents professionnels dans le message ; fenêtre silencieuse appliquée aux signaux externes, notifications internes disponibles. Envoi local désactivé par défaut ; absence de rejeu des anciens rappels lors d'une activation ou restauration. Une réservation incertaine après interruption n'est pas renvoyée automatiquement, au prix d'un possible rappel manqué. Une acceptation par sendmail ne garantit pas la livraison. Aucun transport local vérifié. Les destinataires restent sous le contrôle du propriétaire.
- Extraction : 128 Kio maximum de texte par version, traitement d'une version par cycle de 5 secondes ; limites supplémentaires sur archives, parties MIME et XML. EML HTML et pièces jointes non exécutés ; seuls les textes pris en charge sont extraits. Office : aperçu textuel, pas de rendu fidèle ni d'évaluation de formules. PDF : refus de l'extraction non isolée. Les originaux ne sont pas modifiés. Le modèle d'isolation par processus/OS reste à qualifier avant production.
- Limites historiques de fusion conservatrice, graphes, archives et données temporaires conservées. Pas de dérogation définitive au CDC ; revoir limites à la qualification. Les polices, raccourcis, accessibilité et textes mobiles restent à approfondir.
- Le laboratoire ne doit contenir que des données fictives et rester en loopback. Aucun reverse proxy ni exposition à Internet. L'enveloppe chiffrée CDX reste expérimentale et non auditée. Les protections partielles ne démontrent pas l'absence de vulnérabilité.

## Blocages et procédure de reprise

Le résolveur de l'environnement ne permet toujours pas de joindre `proxy.golang.org`. Les modules cibles `modernc.org/sqlite v1.63.0` et `golang.org/x/crypto v0.59.0` et leurs dépendances transitives ne sont pas disponibles ici. Aucun remplacement durable du pilote validé n'a été adopté. Le binaire livré n'est pas un binaire YunoHost de production.

Sur une machine de construction Linux connectée (non root recommandé), extraire le chantier, puis exécuter depuis `corpodex/` :

```sh
bash scripts/prepare-dependencies.sh /chemin/absolu/vers/go/bin/go /chemin/absolu/Corpodex_dependances_Go.tar.gz
```

L'exécutable doit être Go 1.27.4. La destination doit être nouvelle. Le script travaille dans un répertoire temporaire, récupère les modules via le proxy et le service de sommes de contrôle Go officiels, vérifie les versions, rassemble go.mod, go.sum, les artefacts du proxy, l'inventaire et les empreintes. Il ne lance pas Corpodex, n'installe rien et ne lit aucune base personnelle. Cette procédure a été vérifiée syntaxiquement mais non exécutée jusqu'au bout faute de réseau. Transmettre uniquement l'archive de dépendances résultante. Les modules, leurs licences et vulnérabilités doivent être vérifiés avant distribution ; un fichier de sommes de contrôle n'est pas à lui seul une attestation de sécurité.

La garde WAL se fonde sur le correctif amont documenté à https://www.sqlite.org/wal.html (section WAL-reset bug). Le seuil choisi est volontairement conservateur ; la version réellement embarquée par le pilote devra être mesurée. La disponibilité du paquet YunoHost et sa mise à jour native ne découlent pas de la réussite de la compilation. En particulier, GitHub seul (D188 A) reste une exigence à vérifier en webadmin ; pas de catalogue ajouté. Les sauvegardes de sécurité de mise à jour doivent inclure explicitement la base et les documents : ne pas présumer que le helper `ynh_backup` inclut toujours `data_dir` dans une sauvegarde de sécurité (documentation : https://doc.yunohost.org/packaging/).

Autres travaux non bloqués par ce téléchargement mais non achevés dans cette tranche : exports par fiche et vues graphiques, édition enrichie, préférences et référentiels, navigation avancée Chronos/Constellation, détails des répertoires et recherche, qualification de la sécurité. L'isolation PDF, le MTA et les environnements de recette AMD64/ARM64 YunoHost/navigateurs restent des ressources à établir. Pas de qualification stable ni de livraison fonctionnelle intégrale à ce stade.
