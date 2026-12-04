# Corpodex — état du développement 0.1.0-dev.2

**Statut : deuxième tranche de développement, non qualifiée, non déployable sur YunoHost.** La livraison finale complète v0.1.0 définie par les 211 décisions reste la cible. Aucune décision fonctionnelle n'est modifiée par ce chantier.

## Base de reprise et compilation

- Reprise des sources exactes de `Corpodex_v0.1.0-dev.1_chantier.zip` ; SHA-256 `1b3dfbbc3b67490f45e117b46ec416faff4b62049d4e6f0c8e77ee69369e5569`. Les empreintes du contenu initial ont été vérifiées. Le rapport dev.1 est conservé dans `docs/history/`.
- V5 originale : SHA-256 `193ea52006b1e9ed50df9a197d06be00b075e42690ed9a23f1f29b8adc878a43`, inchangée. Source `web/app.ts` régénérée à partir de cette V5 et de `web/integration.ts`.
- Compilation de laboratoire avec Go 1.27.4 fourni, TypeScript (contrôle de types encore désactivé), CGO, SQLite et Argon2 locaux. `go.mod` cible inchangé, sans `go.sum`. Résolution de `proxy.golang.org` toujours indisponible : pas de compilation cible modernc.org/sqlite sans CGO ni ARM64. Le binaire Linux AMD64 local est lié dynamiquement à libsqlite3 et libargon2, en mode journal DELETE, et refuse encore les origines autres que loopback. Ce ne sont pas des choix de production ni des dérogations permanentes au CDC17.

## Réalisations nouvelles

| Domaine | Réalisé en dev.2 | Limite actuelle |
|---|---|---|
| Authentification indépendante | Activation TOTP confirmée par mot de passe et code ; 10 codes de récupération à usage unique et stockés par empreinte ; protection anti-rejeu ; désactivation avec réauthentification ; liste/révocation des sessions ; récupération CLI hors ligne protégée par verrou exclusif d'instance | Secret TOTP dans la base privée non chiffrée au repos (D176 A) ; saisie manuelle de la clé (pas de QR) ; limitation de tentatives en mémoire, expiration 30 min sans requête / 12 h absolues, pas encore verrouillage configurable selon activité humaine ; audit sécurité à faire |
| Annonces | Import public HTTP/HTTPS par demande explicite ; extraction JSON-LD JobPosting et préremplissage sans enregistrement ; aide au collage local | Extraction indicative limitée aux données structurées ; pas d'aspiration de sites ni de contournement ; aucun essai réussi sur site externe dans l'environnement hors réseau |
| SSRF | Contrôles de protocole, ports, destinations IPv4/IPv6, adresses spéciales et locales, DNS et connexion sur IP validée, redirections contrôlées, absence de proxy/cookies, limites de temps et de taille | Tests de destinations et extraction locaux uniquement ; pas encore validation DNS/redirections sur réseau de test complet ni isolation réseau par processus ; exclusions de tous les domaines du serveur à approfondir avant production |
| Documents | Vérification de signature simple ou structure Office, rejet des formats non pris en charge, chemins contrôlés, refus d'un blob existant altéré, vérification avant téléchargement ; historique de révisions complété pour les nouveaux fichiers et états | Contrôles de forme, pas un antivirus ni un parseur documentaire complet ; lecture/extraction isolée et prévisualisations encore absentes ; nouveaux uploads limités à PDF, PNG/JPEG/GIF/WebP, TXT/CSV UTF-8, EML, DOCX/XLSX/PPTX ; 32 Mio par fichier |
| Portabilité | ZIP v2 avec rappels ; restauration v1/v2 dans instance vide, vérification des empreintes, JSON strict, relations, versions et fichiers ; préservation du propriétaire ; mot aléatoire serveur à usage unique ; export et restauration facultativement chiffrés par enveloppe CDXENC01 (Argon2id/AES-256-GCM) ; CLI de déchiffrement | Limites et format détaillés dans `FORMAT_ARCHIVE.md` ; enveloppe spécifique, pas ZIP chiffré standard ; pas d'export ZIP d'une fiche complète ; pas de sauvegarde technique YunoHost ; nettoyage des fichiers temporaires après interruption et performances à qualifier |
| Intégrité | Contrôle SQLite, FK, métadonnées de fichiers, empreintes des blobs et orphelins, existence des entrées d'index ; reconstruction d'index ; mode de protection au démarrage et diagnostic manuel ; écritures métier refusées si anomalie critique | Pas de vérification périodique complète configurable, de réparation relationnelle interactive ou de contrôle exhaustif du contenu de l'index ; corruption empêchant toute lecture peut empêcher le service de démarrer ; si TOTP actif, la connexion peut être refusée en protection ; traitement hors ligne nécessaire |
| Agenda | Rappels internes persistants côté serveur, génération même sans navigateur, déduplication, lecture/non-lu, report sans changer échéance, reprise après redémarrage, état obsolète en fin de tâche, persistance dans ZIP v2 | Intervalles simples en minutes ; heure par défaut 9 h si aucune heure, fuseau IANA du profil ou serveur, vérification de laboratoire toutes les 5 s ; récurrences, vues calendrier complètes, e-mail et notifications système du navigateur encore manquants |
| Interface | Dialogues sécurité/TOTP, export chiffré, restauration, préremplissage annonce, notifications et paramètre de fuseau horaire ; bouton de verrouillage manuel par fin de session | Contrat API simulé dans Chromium, pas de test HTTP de bout en bout ; pas de conformité V5 complète ni bilinguisme |
| Migration | Schéma 2, tables complémentaires créées transactionnellement ; refus d'une version de schéma inconnue ; migration réelle depuis binaire dev.1 et import ZIP v1 | Sauvegarde native et rollback des migrations de production non qualifiés |

## État des vingt CDC

| CDC | État après dev.2 / reste principal |
|---|---|
| 01 | Bureau V5 repris, fenêtres/Orbital et persistance ; recette ergonomique complète, raccourcis et conflits fins encore nécessaires |
| 02 | Entreprises CRUD ; relations interentreprises, fusion et filtres riches à réaliser |
| 03 | Contacts et coordonnées ; libellés, doublons, fusion et vues contextualisées à réaliser |
| 04 | Saisie et versions, préremplissage URL JSON-LD et collage élémentaire ; tests externes, comparaison de versions, filtres et extraction avancée à compléter |
| 05 | Candidatures, Kanban et révisions ; conservation de la référence d'annonce renforcée ; historiques Chronos automatiques et exactes versions de pièces transmises à compléter |
| 06 | Événements et relations de base ; éditeur riche, brouillons, événements automatiques et conversion depuis agenda manquants |
| 07 | Chronos élémentaire ; pistes, échelles, zoom proportionnel, regroupements, filtres, vues sauvegardées et exports manquants |
| 08 | Graphe V5 élémentaire ; liens historiques, interentreprises, couches, profondeur, dispositions et exports manquants |
| 09 | Rappels internes persistants nouveaux ; calendrier complet, récurrences, e-mail, notifications navigateur et plages silencieuses manquants |
| 10 | Campagnes de base ; contexte, tableaux de bord, objectifs et associations complètes manquants |
| 11 | Stockage immuable et versions, contrôles et diagnostic renforcés ; import multiple, prévisualisation, extraction locale isolée, indexation et transmission historique manquants |
| 12 | FTS5 et reconstruction ; recherche avancée, fautes, historiques, commandes, performances à compléter |
| 13 | Compteurs et distributions simples ; statistiques détaillées, indicateurs historiques fiables et tableaux de bord personnalisables manquants ; aucun export statistique prévu |
| 14 | Archives/corbeille logiques, export/réimport intégral v1/v2, chiffrement et contrôle ; ZIP par fiche et suppression définitive protégée manquants |
| 15 | Contraintes, révisions, intégrité, reconstruction, mode protection ; fusion/annulation, réparation guidée, contrôles périodiques et journal exhaustif manquants |
| 16 | Préférences serveur, thèmes, sécurité et stockage de base ; paramètres orbitaux, référentiels, personnalisation et bilinguisme complets manquants |
| 17 | Socle monolithique Go/SQLite/TS, REST/SSE, tâches de rappel ; build cible sans CGO, WAL, ARM64, performance et architecture complète à qualifier |
| 18 | TOTP, sessions, récupération, validations URL/document/archive, chiffrement et journal sécurité renforcés ; audit complet, verrouillage inactivité réel, isolation OS/réseau, sécurité production non réalisés |
| 19 | Brouillons de paquet inchangés, non installables ; installation, proxy HTTPS, rollback, backup/restore natifs et mise à jour webadmin hors catalogue non démontrés |
| 20 | Contrôles unitaires, API, incidents/migration et Chromium simulé ; 211 recettes complètes non qualifiées, tests multi-environnements et audit final manquants |

## Preuves effectivement obtenues

Tous les essais utilisent des instances temporaires et des données fictives. Les journaux de `docs/evidence/dev2/` correspondent au binaire final de laboratoire ; ils ne valent pas une acceptation utilisateur.

| Suite | Résultat |
|---|---:|
| Fonctions Go de test (TOTP, destinations/extraction, formats document, enveloppe, rappels, JSON strict) | 9 réussies |
| `go vet` sur la variante laboratoire | Réussi |
| API de non-régression dev.1 | 22 contrôles réussis |
| API dev.2 : sessions, TOTP, SSRF, intégrité et portabilité | 26 contrôles réussis |
| Incidents, migration depuis le binaire dev.1, rappels et protection | 9 contrôles réussis |
| Chromium, suite V5 de non-régression sur réponses simulées | 7 contrôles réussis |
| Chromium, nouveaux dialogues et notifications sur réponses simulées | 7 contrôles réussis |

Le total des contrôles HTTP et de reprise est de 57 (22+26+9), distinct des 9 fonctions de test Go et des 14 contrôles UI simulés. Les contrôles SSRF ne constituent pas une preuve de résistance à tous les contournements. Les copies d'écran sont simulées, pas des captures d'une installation YunoHost. Les cas R001–R211 restent **Non testé** en tant que recettes complètes ; la matrice mentionne uniquement les preuves partielles.

## Blocages et décisions de mise en œuvre à revoir avant qualification

- Le pilote cible, le graphe complet des dépendances, les licences/SBOM et vulnérabilités n'ont pas été vérifiés. Le binaire cible et les paquets AMD64/ARM64 ne sont pas produits. Aucun GitHub publié, aucun déploiement effectué. D188 A (GitHub seul) reste à confronter à la webadmin réelle.
- Limites choisies provisoirement : uploads 32 Mio, ZIP 128 Mio compressés/512 Mio décompressés, extraction d'annonces JSON-LD, format d'enveloppe `.cdx`, rappels internes à 9 h sans heure explicite et intervalle de 5 s ; elles ne modifient pas les décisions arbitrées. Format archive et chiffrement à faire auditer. Les fichiers temporaires privés en clair peuvent subsister après un arrêt brutal ; aucune promesse d'effacement forensique.
- Les tests UI directs contre HTTP restent indisponibles dans l'environnement (refus de navigation documenté dans les preuves dev.1) ; les appels API réels ont été testés séparément. Pas de test réseau externe d'acquisition réussi. Pas de recette d'installation YunoHost, d'ARM64, de Debian 12 ou de Safari/Firefox/iOS/Android.
- Pas de contrôle exhaustif des droits/licences des dépendances, de durcissement complet, d'audit de sécurité indépendant, de performances à 10 000 entités ou de simulation de panne physique de disque. Ne pas utiliser avec de vraies données ni exposer le binaire de laboratoire.

Priorités restant à traiter : modèle de relations et fusions réversibles ; enrichissement des parcours de candidature et des documents ; Chronos, Constellation, Agenda et statistiques avancés ; ergonomie/paramètres/bilinguisme ; packaging et qualification de sécurité. Toutes les exclusions validées restent applicables.
