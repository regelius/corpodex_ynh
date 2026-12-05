# ARCHITECTURE.md — Corpodex

## Socle technique

| Composant | Technologie |
|---|---|
| Backend | Go |
| Répertoire | HTML, CSS, JavaScript |
| Interface historique | TypeScript compilé |
| Base de données | SQLite / modernc.org/sqlite |
| Communication | API REST |
| Déploiement | YunoHost, packaging 2 |
| Architectures | AMD64, ARM64 |
| Licence | AGPL-3.0 |

## Structure

Navigateur → Nginx → socket Unix → service Go sous systemd.

Moteur métier et base de données uniques, partagés entre les interfaces. Aucun accès direct du navigateur à SQLite.

## Organisation des sources

| Répertoire | Responsabilité |
|---|---|
| src/cmd/corpodex | Point d'entrée |
| src/internal/server | HTTP et API |
| src/internal/store | Données et traitements métier |
| src/internal/auth | Authentification |
| src/internal/deployment | Déploiement |
| src/internal/document | Documents |
| src/internal/acquisition | Acquisition des annonces |
| src/web | Interfaces |
| src/tests | Tests |
| src/scripts | Construction |
| assets | Binaires et intégrité |
| conf | Configuration |
| scripts | Hooks YunoHost |

## Données

Modèle relationnel, transactions multi-entités, intégrité référentielle, contrôle des révisions, historisation et gestion des conflits.

Stockage documentaire privé, séparé du code applicatif.

## Références complémentaires

- Dépendances et versions : manifestes et fichiers de construction.
- Protections : SECURITY.md.
- Construction et distribution : RELEASE.md.
