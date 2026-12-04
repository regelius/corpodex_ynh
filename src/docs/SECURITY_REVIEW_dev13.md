# Revue ciblée dev.13

Cette revue ne constitue pas un audit de sécurité exhaustif, un avis d'absence de vulnérabilité ou une qualification de production.

## Aperçus Office

Route GET authentifiée, version positive exacte, contrôle du type, vérification de l'empreinte du contenu immuable, contrôle de session avant retour. Analyse OOXML uniquement dans l'archive locale, sans lancer Office, sans dépendance de conversion externe et sans suivre des URL. Validation ZIP existante ; XML strict, directives refusées, limites par partie et cumulées (4/12 Mio), profondeur 64, attributs 64, 120 000 tokens par partie ; modèle borné (192 Kio de texte, 12 000 objets, 200 blocs, 100 lignes, 32 colonnes, jusqu'à 32 feuilles et 100 diapositives). Contexte 5 s vérifié aux points de contrôle de lecture et analyse ; pas une garantie absolue de temps maximal sous charge. Verrou partagé avec le rendu PDF. Les objets imbriqués actifs, scripts, macros, liens externes et styles du document ne sont pas exécutés. Les valeurs de formules sont uniquement les caches existants, jamais recalculés. L'interface échappe les textes. Les originaux et leurs anciennes versions restent disponibles. Les formats complexes peuvent être limités ou refusés ; retour au texte extrait/téléchargement. Fuzzing exhaustif OOXML et mesure sous charge restent ouverts.

## Notes, graphes, statistiques

Rendu de notes à balises fixes, texte échappé, lien HTTP(S) sans identifiants, collage texte ; annulation/rétablissement bornés à 30 états et budget mémoire. Pas de HTML éditable enregistré côté API. Les graphes limitent le rendu à 160 nœuds/1 200 arêtes par page, sans supprimer les relations filtrées ; détails paginés. Le stockage utilise dbstat lorsque disponible, pas une estimation présentée comme une mesure. Les statistiques cumulées sont une vue des fiches actuellement sélectionnées et datées, non une reconstruction historique de la base.

## Réserves

L'essai de navigation native Chromium derrière Nginx est bloqué par ERR_BLOCKED_BY_ADMINISTRATOR ; conserver le log comme échec de qualification, sans contournement. Les essais Nginx TLS/socket et SSE réels et les essais Chromium via pont HTTP restent séparés. Pas de test YunoHost/systemd natif ni d'exécution ARM64. Pas d'audit complet, de campagne de saturation ou d'inventaire indépendant de vulnérabilités des dépendances. Les neuf recoupements de modules et les deux sommes directes non confirmées indépendamment gardent leur statut. Aucune donnée réelle ni publication.
