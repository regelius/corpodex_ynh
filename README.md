# Corpodex 0.1.1 — Bureau épuré

**Paquet compilé 0.1.1~ynh1 pour recette isolée.** Les deux binaires sont fournis, construits à partir des sources 0.1.1. L'AMD64, la migration dev.14 et les hooks émulés ont été vérifiés. La qualification native YunoHost, l'audit complet et la recette des 211 exigences restent ouverts. Ne pas utiliser de données réelles.

Dépôt de référence : [regelius/corpodex_ynh](https://github.com/regelius/corpodex_ynh). Toutes les sources de l'application et le packaging natif sont réunis. La livraison GitHub réunit les sources et les binaires de la version 0.1.1. Le dépôt privé historique ne doit pas être supprimé avant vérification de la publication et de la compilation du nouveau dépôt.

## Arborescence

- `manifest.toml`, `scripts/`, `conf/`, `doc/` : cycle natif YunoHost (install, upgrade, backup, restore, remove, change_url, config).
- `src/cmd`, `src/internal`, `src/web` : moteur Go et interface ; `src/web/app.ts` est la source active, `app.js` est son résultat TypeScript 5.8.3 embarqué. `integration.ts` et `adapt_v5.py` sont historiques.
- `src/tests` : tests et recette ; `src/docs` : historique de développement, matrice des 211 exigences, preuves disponibles et maquette V5. `src/fixtures/dev14` : référence et SHA-256 du binaire historique AMD64 pour tests de migration.
- `assets` : binaires 0.1.1 AMD64/ARM64 et leurs empreintes ; aucun fragment dev.14 n'est réutilisé. `docs/offline-inputs/` : références exactes de construction hors ligne ; les archives elles-mêmes sont dans la livraison autonome.
- `.github/workflows/qualification.yml` : CI proposée, manuelle ou branche `release/v0.1.1`, avec production d'un paquet candidat dans `dist` et SHA-256, sans publication automatique.

## Principes inchangés

Compte propriétaire indépendant de YunoHost, SQLite schéma 5, portabilité ZIP v6, socket Unix privé derrière Nginx, service non-root, licence AGPL-3.0. Les paramètres et brouillons restent côté serveur. Les six hooks natifs préservent les mécanismes de sauvegarde et de retour arrière. La prévalidation des nouveaux assets est ajoutée avant arrêt du service ou modification des données. Le packaging n'installe aucun compilateur sur le serveur.

## Construction et recette

Voir `docs/CONSTRUCTION.md` et `src/docs/RAPPORT_ETAT.md`. Les sources Go et les 11 sommes canoniques enregistrées sont conservées. Les onze archives amont et le compilateur vérifiés ont été récupérés de l'archive autonome dev.14. Compilation hors ligne, Go test/vet, TypeScript exact, migration et suites locales réussis. Les preuves sont dans `docs/qualification-v011/`. Le navigateur avec pont API utilise désormais le moteur 0.1.1 ; le navigateur direct TLS a été bloqué par la politique de l'environnement. Les contrôles HTTP via Nginx TLS/socket Unix sont réussis. La CI connectée et la vérification indépendante sumdb restent à qualifier.

## Mise à jour

Le paquet compilé peut être soumis à la recette native sur une instance isolée. Pour une instance de recette déjà installée, vérifier le SHA-256 externe, extraire dans un dossier privé et utiliser `yunohost app upgrade corpodex --file /chemin/prive/corpodex_ynh` en conservant la sauvegarde automatique. Pas de mise à jour de production qualifiée. D188 reste ouvert. Aucun catalogue ni serveur utilisateur modifié.


## Distribution GitHub
Les archives AMD64 et ARM64 de la livraison 0.1.1 sont transportées en cinq fragments chacune dans `assets/parts/`. Les hooks réassemblent les octets et vérifient les SHA-256 originaux avant toute modification du service ; la sauvegarde et la restauration utilisent les archives complètes installées. La version du moteur est inchangée. Le dépôt contient les sources correspondantes, les tests et le recueil PDF. Les entrées volumineuses de reconstruction autonome (onze archives amont, compilateur), la fixture binaire historique et les captures de preuves historiques sont conservées dans le paquet autonome local, non dupliquées dans Git. La CI connectée récupère la fixture au commit dev.14 immuable et vérifie son SHA-256. Aucune recette native ni CI distante validée à ce stade.
