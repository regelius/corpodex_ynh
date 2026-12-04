# Corpodex — revue ciblée de sécurité dev.8

## Périmètre et statut

Revue des changements de dev.8 et des composants adjacents (HTTP, préférences, comptes et sessions, SSE, parser PDF, soumission SMTP, conservation d'archives). Tests sur données fictives et binaire Linux AMD64 statique. Ce document n'est pas un audit exhaustif de l'application, de ses dépendances, du noyau, de Poppler ou de YunoHost. Aucune certification ni autorisation de production.

## Constats et corrections

| Constat | Mesure | Preuve / réserve |
|---|---|---|
| Le décodage ordinaire de JSON accepte les doublons de clés et ignore certains types | Structure JSON parcourue avant décodage ; limites de taille et profondeur, vérification des champs métier, statut exact, révision entière | 4 cas de rejet API regroupés. Certains champs inconnus restent tolérés pour compatibilité ; validation sémantique complète encore à étendre. |
| Une lecture lente du corps de connexion pouvait retenir le verrou métier | Verrou de connexion distinct, lecture plafonnée à 8 Kio et délai de 10 s avant acquisition du verrou métier | Revue de code et régression ; pas de campagne DoS intensive. |
| Échecs de connexion anonymes et réauthentification d'une session partageaient leur compteur | Compteurs distincts, session déjà authentifiée conserve son chemin de réauthentification | 5 échecs anonymes, 6e refusé, réauthentification propriétaire autorisée. La limitation de connexion reste globale par instance ; durcissement DoS à qualifier. |
| Une nouvelle connexion avec le même cookie pouvait laisser une ancienne session active | Suppression de l'ancienne session après succès | Test API réel, révocation historique et TOTP rejoués. |
| Flux SSE non bornés et course entre abonnement et premier envoi | Maximum 3 flux par session/64 globaux, capture avant ready, réabonnement avant envoi, échéance d'écriture | Limite par session et notification profil vérifiées ; plafond global non saturé expérimentalement. Les préférences et données utilisent le même signal de changement ; coût des rafraîchissements et concurrence multi-appareils non qualifiés. |
| Transport mail sendmail/postdrop incompatible avec les restrictions prévues | Soumission SMTP uniquement à 127.0.0.1:25, délais, une adresse ASCII validée, contenu générique | Fixture protocolaire acceptation/refus et injection. Pas de test Postfix, TLS SMTP local ni distribution finale. Aucun envoi externe. |
| Extraction PDF absente, risque d'exécuter un analyseur sur l'hôte | Worker séparé, non-root hôte, namespaces user/mount/net/PID/IPC/UTS, mount privé, tmpfs/chroot, montages système en lecture seule, retrait capacités, NoNewPrivileges, filtre seccomp de refus, ressources bornées, stdin/stdout seulement | Sonde et extraction réelle sous UID non privilégié avec bounding set vide. Refus root et invocation directe, fichier invalide, reconstruction et conservation de l'original testés. Pas de qualification sur noyau Debian 12/systemd ni audit du filtre. |
| Descripteurs de vues librement modifiables | Schéma serveur avec identifiants, champs autorisés, types, dates, positions et limites ; mêmes contrôles lors de la restauration | Refus de descripteurs invalides et restauration testés. Les fenêtres ordinaires restent validées en partie côté navigateur. |

## Défense PDF et limites

La sonde s'exécute au démarrage avant activation et vérifie l'absence de `/proc`, `/home`, `/etc/passwd`, `/run`, `/sys` dans la racine isolée, ainsi que le refus des appels socket et mount. Le programme échoue sans analyse si les namespaces ou l'isolement sont indisponibles. L'utilisateur de service ne doit jamais être root hôte. Le parseur est le `/usr/bin/pdftotext` du système ; ses bibliothèques et polices sont accessibles en lecture seule dans la racine isolée, pas le dossier de données. Le filtre seccomp est une **liste de refus, non une liste minimale exhaustive d'appels autorisés** ; il n'est pas une preuve d'invulnérabilité. Le noyau et les dépendances système restent dans le périmètre de confiance. Les limites sont : document 32 Mio, sortie retenue 128 Kio, délai enfant 12 s, CPU 8 s, espace adressable 384 Mio, tmpfs 24 Mio, fichier 256 Kio, descripteurs 64, core 0. Pas d'OCR ; aucun chargement réseau. Extraction refusée si document invalide ou limite dépassée. Une ancienne version marquée unsupported doit être réindexée explicitement. Les sorties Poppler d'erreur ne sont pas relayées dans les journaux.

## SMTP et vie privée

Le service peut proposer le transport local, mais le propriétaire doit activer les notifications e-mail et fournir une adresse valide dans le profil. Le message ne contient ni titre de tâche, entreprise, contact, document ni notes. L'état `sent` signifie acceptation par le MTA local (réponse SMTP DATA 250), pas réception par le destinataire. Une soumission interrompue ou refusée reste incertaine sans renvoi automatique, conformément au choix conservateur précédent. Aucune garantie de livraison, de configuration Postfix ou de politique d'envoi sur le serveur réel.

## Travaux de sécurité restant ouverts

Audit intégral de l'authentification, de la protection SSRF et DNS/redirections, des accès aux objets, des parseurs ZIP/XML/PDF, de l'extraction Office, de la cryptographie et des sauvegardes ; fuzzing, limites CPU/mémoire/concurrence, race detector complet, tests de disque plein/corruption/interruption, tests navigateur natifs CSP et cookies, audit du packaging root et de la configuration systemd, qualification des dépendances et vulnérabilités actuelles. Les deux sommes principales Go ne sont pas indépendamment confirmées au registre ; les 11 archives reçues restent hachées, 9 sommes recoupées entre modules. Le maintien de protections antérieures et le passage des tests ne suffisent pas à déclarer l'absence de défaut critique. Les 211 cas de recette ne sont pas déclarés validés.
