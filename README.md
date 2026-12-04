# Corpodex 0.2.1 — Sources et recruteurs

Répertoire des annonces, sociétés, recruteurs et échanges. La version 0.2.1 ajoute une source facultative à chaque annonce : Internet (nom du site), téléphone - recruteur (contact existant ou créé dans le formulaire), téléphone - entreprise (société du répertoire). Les recruteurs partagent le modèle des contacts et sociétés ; leur notation facultative va de 1 à 5.

## Installation / mise à jour

Dépôt unique : https://github.com/regelius/corpodex_ynh. Paquet YunoHost format 2, YunoHost >= 12.1.43, AMD64 / ARM64. Les archives binaires statiques et leurs SHA-256 sont intégrées à la version qualifiée. Le dépôt peut les transporter en fragments contigus vérifiés automatiquement ; les archives autonomes restent complètes. Aucune compilation sur le serveur. Sauvegarder avant mise à jour ; aucune désinstallation nécessaire.

Le schéma 5 reçoit des colonnes facultatives et des relations distinctes de l'employeur. Les fiches historiques, l'authentification locale, le stockage et les outils avancés (`?legacy=1`) sont conservés. Les anciens champs libres de provenance ne sont pas effacés.

## Qualification

Voir le recueil de développement et les résultats GitHub Actions. ARM64 est compilé et contrôlé structurellement ; la recette native YunoHost et l'audit de sécurité complet restent des étapes distinctes.

Licence AGPL-3.0-only.
