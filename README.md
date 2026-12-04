# Corpodex 0.2.0 — Répertoire

**Version compilée `0.2.0~ynh1`, pour recette YunoHost.** Répertoire V5 validé : accueil, annonces, sociétés, chronologie. L'annonce devient le dossier central, avec cinq champs et création automatique de la société, de la candidature et des liens. Notes mises en forme, tags libres, documents, thème côté serveur.

## Installation / mise à jour

Dépôt : https://github.com/regelius/corpodex_ynh. Le paquet natif YunoHost (format 2, YunoHost >= 12.1.43) fournit les binaires statiques AMD64 et ARM64, sans compilation sur le serveur. Le dépôt transporte les archives en fragments vérifiés avant installation. L'archive autonome séparée contient les tarballs non fragmentés, sources et entrées hors ligne. Sauvegarder l'instance avant mise à jour. Pas de désinstallation nécessaire.

L'authentification locale indépendante, la base SQLite, le stockage documentaire, les sauvegardes et le contrôle de révisions sont conservés. Une migration additive crée le champ Pappers, sans réécriture des versions historiques. Les outils avancés (`?legacy=1`) conservent les fonctionnalités précédentes, notamment sécurité, sauvegardes, archives et données historiques non rattachées à une annonce. Ils ne constituent plus l'interface d'accueil.

## Qualification

Voir `docs/Corpodex_v0.2.0_Recueil_developpement.pdf` et `docs/qualification-v020/`. Go 1.27.4, onze modules vérifiés, compilation hors ligne, tests unitaires et vet, tests API, migration 0.1.1, essais navigateur via pont HTTP réel, tests TLS et hooks YunoHost émulés. ARM64 compilé et contrôlé structurellement, pas exécuté nativement. Pas de qualification native YunoHost ni d'audit complet. Données fictives recommandées pour la première recette.

CI indépendante : `.github/workflows/qualification.yml`. Radar et nouvelle refonte de la chronologie globale ne font pas partie de cette version.

Licence AGPL-3.0-only.
