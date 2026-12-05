# SECURITY.md — Corpodex

## SEC01 — Principes

Préserver les protections existantes conformément à AGENTS.md.

## SEC02 — Authentification

Compte propriétaire unique, indépendant de YunoHost, sans inscription publique.

Argon2id, TOTP facultatif, codes de récupération à usage unique, limitation des tentatives, sessions révocables et récupération sécurisée du compte.

## SEC03 — API et sessions

Contrôles d'accès côté serveur. Protection contre les injections, CSRF, contenus malveillants et détournements de session.

Contrôles et confirmations des opérations sensibles. Aucune confiance dans l'identité transmise par YunoHost.

Évolutions demandées le 5 décembre 2026 pour la prochaine version :

- Page de connexion : case à cocher « Se souvenir de moi » pour éviter la déconnexion automatique pour inactivité lorsqu'elle est cochée.
- Paramètres : durée d'inactivité avant déconnexion, au choix 1, 2, 3 ou 6 heures, ou « Jamais » (pas de déconnexion pour inactivité).

Ces demandes concernent l'expiration pour inactivité, pas la suppression de la déconnexion volontaire ni de la révocation des sessions. Les modalités de persistance et d'expiration maximale des sessions, la valeur par défaut et les éventuels arbitrages de sécurité restent à préciser avant implémentation ; conserver les protections non concernées.

## SEC04 — Confidentialité

Aucune télémétrie ni transmission externe non autorisée. Communications externes identifiées et sécurisées.

## SEC05 — Données

Validation serveur, contrôle des fichiers et archives importés, accès documentaire protégé.

Contrôles d'intégrité, mode de protection en cas d'anomalie critique et journalisation des opérations sensibles.

Sauvegarde et restauration intégrales. Permissions restrictives et chiffrement facultatif des exports.

Intégrité relationnelle : voir ARCHITECTURE.md.

## SEC06 — Déploiement

HTTPS obligatoire, socket Unix privé, compte système dédié et privilèges minimaux.

Intégrité des composants distribués : voir RELEASE.md.

## SEC07 — Audits

Contrôles proportionnés à chaque version. Audit exhaustif avant qualification finale de la v1.0.0 et lors d'évolutions majeures de sécurité.

Une absence de vulnérabilité détectée ne constitue pas une garantie de sécurité.

## SEC08 — Vulnérabilités

Identifiant SEC-xxx, version concernée, gravité, composant, statut et version corrective.

Corrections suivies dans BACKLOG.md ; preuves dans les dossiers de qualification par version.

Ne jamais publier de détails exploitables concernant une vulnérabilité non corrigée.

Appliquer AGENTS.md en cas de blocage de livraison.

## SEC09 — Références historiques

Revues : `src/docs/`.

Les audits antérieurs ne qualifient pas automatiquement les versions ultérieures.
