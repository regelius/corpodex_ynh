# SECURITY.md — Corpodex

## SEC01 — Principes généraux

La sécurité, la confidentialité et l'intégrité des données constituent des exigences permanentes.

Aucune protection existante ne doit être affaiblie pour faciliter le développement ou simplifier l'interface.

## SEC02 — Authentification

Corpodex dispose d'une authentification indépendante de YunoHost.

Le modèle de sécurité repose sur :

- Un compte propriétaire unique.
- L'absence d'inscription publique.
- Le hachage des mots de passe avec Argon2id.
- Une authentification à deux facteurs TOTP facultative.
- Des codes de récupération à usage unique.
- La limitation des tentatives d'authentification.
- Des sessions révocables.
- Une procédure sécurisée de récupération du compte.

## SEC03 — Protection des sessions et des API

Les contrôles d'accès sont effectués côté serveur.

Les protections contre les requêtes non autorisées, les attaques CSRF, les injections, les contenus malveillants et le détournement de session doivent être maintenues.

Les opérations sensibles nécessitent les contrôles et confirmations appropriés.

Aucune donnée d'authentification provenant de YunoHost ne doit être considérée comme une preuve d'identité Corpodex.

## SEC04 — Confidentialité

Les données restent hébergées sur le serveur de l'utilisateur.

Aucune télémétrie ni transmission externe non autorisée ne doit être introduite.

Les fonctionnalités nécessitant une communication externe doivent être identifiées et sécurisées.

Aucune donnée personnelle réelle, aucun secret ni identifiant sensible ne doit apparaître dans les sources, les tests, les rapports publics ou les journaux de développement.

## SEC05 — Données et documents

Les protections suivantes doivent être préservées :

- Validation des données côté serveur.
- Intégrité référentielle et opérations transactionnelles.
- Protection contre les modifications concurrentes.
- Contrôle des fichiers et archives importés.
- Protection contre les accès non autorisés aux documents.
- Contrôles d'intégrité et mode de protection en cas d'anomalie critique.
- Historisation des opérations sensibles.

Les mécanismes de sauvegarde et de restauration doivent préserver l'intégralité des données utilisateur.

Le stockage permanent repose sur des permissions système restrictives. Le chiffrement des exports reste disponible conformément aux décisions validées.

## SEC06 — Sécurité du déploiement

En production, Corpodex utilise HTTPS, Nginx et un socket Unix privé.

Le service s'exécute sous un compte système dédié avec des privilèges limités.

Les binaires, dépendances et archives distribués doivent faire l'objet de contrôles d'intégrité.

Les mises à jour ne doivent ni contourner les protections existantes ni exposer les données utilisateur.

## SEC07 — Contrôles de sécurité

Chaque version fait l'objet de contrôles adaptés aux modifications réalisées.

Un audit exhaustif est requis avant la qualification finale de la v1.0.0, ainsi qu'en cas d'évolution majeure affectant la sécurité.

Les audits distinguent les contrôles réellement exécutés, les analyses statiques et les vérifications restant à réaliser.

L'absence de vulnérabilité détectée ne constitue pas une garantie d'absence de vulnérabilité.

## SEC08 — Suivi des vulnérabilités

Chaque vulnérabilité identifiée reçoit une référence unique de type SEC-001.

Le registre précise :

- La version concernée.
- La gravité.
- Le composant affecté.
- Le statut de traitement.
- La version corrective.
- Les preuves de correction et de non-régression.

Toute vulnérabilité empêchant une livraison sûre constitue un blocage au sens d'AGENTS.md.

Les informations permettant l'exploitation d'une vulnérabilité non corrigée ne doivent pas être publiées sur le dépôt public.

## SEC09 — Historique des audits

Les revues de sécurité historiques sont conservées dans `src/docs/`.

Les preuves de qualification par version sont conservées dans `docs/qualification-*/`.

Les revues historiques ne constituent pas une certification de sécurité des versions ultérieures.

À la date de constitution du référentiel, la v0.2.1 dispose de contrôles ciblés documentés, mais son audit de sécurité exhaustif reste à réaliser.

## SEC10 — Maintenance

Toute évolution significative de la politique de sécurité nécessite la validation du propriétaire.

Les décisions sont enregistrées dans DECISIONS.md, les corrections dans BACKLOG.md, les vérifications dans TESTS.md et les modifications documentaires dans LOG.md.
