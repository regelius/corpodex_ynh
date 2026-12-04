# Corpodex — revue ciblée de consolidation dev.10

Cette revue porte sur les nouvelles interfaces de préférences, l'import de fichiers, les révisions et le report de rappels, et sur les points de sécurité adjacents. Ce n'est pas un audit exhaustif ni une certification de production. Les protections et preuves historiques sont conservées dans `SECURITY_REVIEW_dev8.md` et `history/`.

## Constats, corrections et vérifications

| Constat | Correction | Vérification réussie dans les suites finales |
|---|---|---|
| Le parcours historique crée d'abord une fiche, puis envoie un fichier. Le refus du fichier peut laisser une fiche sans original. | Nouvelle route multipart de création/remplacement : validation bornée, mise en staging, vérification type/empreinte, une transaction pour fiche, fichier, versions et journal. L'interface l'utilise. Ancienne route conservée pour compatibilité. | `api-final.log` : taille, type, métadonnées, partie supplémentaire et révision périmée ; version précédente intacte. |
| Une transaction de versionnement échouée peut laisser un blob nouveau sans référence. Le répertoire de préfixe et ses parents n'étaient pas tous synchronisés. | Publication commune aux deux routes ; synchronisation du fichier et des entrées de répertoire avant référence SQLite ; nettoyage seulement des nouveaux blobs et seulement si la lecture SQL confirme zéro référence. Pas de suppression du contenu déjà référencé. | `api-final.log` : trigger SQL de refus injecté sur une base fictive, refus sur les deux routes, vérification des octets et des références. Ne prouve pas une tenue absolue aux coupures physiques ; les orphelins éventuels restent diagnostiqués. |
| Le profil serveur recevait de nouvelles structures potentiellement malformées. | Validation des types, valeurs bornées, identifiants, options, couleurs, taille documentaire, widgets sans doublon et défauts de répertoires ; contrôle également en restauration. | `api-final.log` : neuf entrées invalides, conflit entre sessions, restauration ZIP. |
| Le chemin de fusion convertissait directement deux nombres flottants en int64. Une révision fractionnaire pouvait correspondre à une révision existante après troncature. | Vérification commune des révisions entières positives dans les bornes exactes de JSON/JavaScript ; révision entière périmée toujours refusée. | `validation-final.log` : valeurs fractionnaires, textuelles, nulles et périmées, aucun changement de fiche. |
| Le test d'appartenance des statuts d'actions acceptait une chaîne composée de deux statuts adjacents. | Comparaison par égalité exacte. | `validation-final.log` : refus en création et modification. |
| La durée de report d'une notification pouvait être tronquée. | Minutes entières, 1 à 10 080 ; aucune mutation si la durée est invalide. | `validation-final.log` : refus des valeurs invalides ; report valide indépendant du statut métier. |

## Périmètres adjacents examinés

- HTTP : contrôle strict de l'hôte et de l'origine pour les mutations, session authentifiée, CSRF, revérification de la session sous verrou, CSP et cookies. Les nouvelles routes ne contournent pas ces contrôles. Les requêtes d'écriture authentifiées lisent encore leur corps sous verrou global ; les délais de lecture de 60 s et de réponse de 90 s limitent mais n'éliminent pas les risques de monopolisation par un propriétaire ou un client compromis. Pas de campagne de saturation menée.
- Acquisition : la source `internal/acquisition/acquisition.go` refuse les destinations privées/locales et les ports non standards, vérifie les adresses DNS puis connecte directement l'adresse vérifiée, revérifie les redirections, refuse les proxies et borne taille et temps. Pas de campagne réseau réelle ni démonstration exhaustive des réseaux de transition/routeurs ; la configuration réseau de l'hôte reste une hypothèse.
- Chiffrement portable : enveloppe versionnée CDXENC01, Argon2id, AES-GCM, salt/nonce générés aléatoirement, en-tête authentifié. L'enveloppe charge le ZIP borné en mémoire (128 Mio plus tampons et KDF). Compatibilité, altération et mot de passe testés historiquement ; revue cryptographique indépendante et mémoire sous charge restent ouvertes. Pas de modification du format.
- Exports et intégrité : rapports accessibles après auth/CSRF, sélection de révisions et limites de taille ; fichiers contrôlés par SHA-256. L'ancien pilote CGO reste uniquement un historique de laboratoire, non utilisé dans les binaires statiques actuels. Aucun changement de schéma/format métier.
- Packaging : revue de séparation service non-root, socket, données et binaires, conservation des scripts natifs. Tests Nginx/TLS et tests de hooks émulés ne constituent pas une démonstration de la sécurité de systemd/YunoHost natif. D188 reste ouvert.

## Risques et limites à traiter avant qualification

- Vérification externe des vulnérabilités des composants Go et système et des sommes des deux modules directs ; pas de base CVE en ligne indépendante vérifiée lors de cette étape. L'inventaire CycloneDX ne suffit pas à cela.
- Audit complet des chemins de restauration (ZIP, XML, fichiers, chiffrement, intégrité sémantique), fusions complexes, exceptions, consommation mémoire, fermeture des sessions et des flux, fuzzing et courses, saturation et pannes de disque réelles. Les tests fonctionnels disponibles n'épuisent pas ces cas.
- L'isolation PDF a une sonde et des tests en laboratoire sous UID non privilégié ; la qualification du noyau Debian 12 et du service systemd reste requise. SMTP réel reste non testé.
- Le navigateur est relié au backend réel via un pont de test ; le rendu, les cookies, CSP, le transport SSE et les appareils doivent être vérifiés de bout en bout sur le serveur cible. TLS/socket/headers sont testés séparément avec Nginx.
- Aucun verdict d'absence de P0/P1 ou de vulnérabilité critique ne peut être rendu avec ce périmètre. Aucun accès à un serveur personnel, aucune donnée réelle ni publication.
