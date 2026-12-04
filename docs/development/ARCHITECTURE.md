# ARCHITECTURE.md — Corpodex

## 1. Principes architecturaux

Corpodex est une application web auto-hébergée, autonome et intégrée à YunoHost.

Son architecture privilégie la simplicité de déploiement, la fiabilité, la sécurité, la maintenabilité et la pérennité des données.

Le dépôt unique `regelius/corpodex_ynh` contient les sources de l'application et son packaging YunoHost.

## 2. Socle technique

| Composant | Technologie de référence |
|---|---|
| Backend | Go |
| Interface Répertoire | HTML, CSS, JavaScript |
| Interface historique | TypeScript compilé en JavaScript |
| Base de données | SQLite avec modernc.org/sqlite |
| Communication | API REST interne |
| Serveur frontal | Nginx |
| Gestion du service | systemd |
| Distribution | YunoHost, packaging format 2 |
| Architectures cibles | Linux AMD64 et ARM64 |
| Licence | AGPL-3.0 |

Les versions exactes des dépendances sont définies dans les fichiers de construction et les manifestes techniques.

## 3. Organisation générale

Le navigateur communique en HTTPS avec Nginx, qui transmet les requêtes au service Corpodex par un socket Unix privé.

Le backend assure l'authentification, les traitements métier, la gestion des données, les documents et les opérations de maintenance.

Les interfaces utilisent les API du backend et ne doivent pas accéder directement à la base de données.

## 4. Organisation du code

| Répertoire | Responsabilité |
|---|---|
| `src/cmd/corpodex/` | Point d'entrée de l'application |
| `src/internal/server/` | Serveur HTTP et API |
| `src/internal/store/` | Données, relations et traitements métier |
| `src/internal/auth/` | Authentification |
| `src/internal/deployment/` | Transport et déploiement |
| `src/internal/document/` | Traitement documentaire |
| `src/internal/acquisition/` | Acquisition des annonces |
| `src/web/` | Interfaces utilisateur |
| `src/tests/` | Tests fonctionnels et techniques |
| `src/scripts/` | Construction et qualification |
| `assets/` | Binaires et contrôles d'intégrité |
| `conf/` | Configuration du déploiement |
| `scripts/` | Hooks YunoHost |

Les traitements métier doivent rester centralisés et réutilisables par les différentes interfaces.

## 5. Données et intégrité

SQLite constitue la base de données de référence.

Le modèle relationnel assure la cohérence des sociétés, annonces, contacts, recruteurs, candidatures, échanges et documents.

Les opérations impliquant plusieurs entités doivent être transactionnelles.

Les mécanismes de contrôle des révisions, d'intégrité référentielle, d'historisation et de détection des conflits doivent être préservés.

Les documents sont conservés dans le stockage privé de l'application, séparément des fichiers applicatifs.

Les migrations doivent préserver les données, relations, historiques et préférences utilisateur.

## 6. Interface utilisateur

Le Répertoire constitue l'interface principale depuis la v0.2.0.

Les fichiers de référence sont `repertoire.html`, `repertoire.css` et `repertoire.js`.

L'ancienne interface reste accessible via les outils avancés et s'appuie sur le même moteur applicatif.

Aucune duplication de la base de données ou du moteur métier ne doit être introduite pour accompagner une évolution graphique.

## 7. Déploiement et exploitation

Corpodex dispose d'une authentification indépendante de YunoHost.

Le service s'exécute sous un compte système dédié, avec des permissions restrictives.

Les binaires AMD64 et ARM64 sont compilés avant publication et intégrés au paquet YunoHost avec leurs sommes de contrôle.

L'installation et les mises à jour ne nécessitent aucune compilation sur le serveur de l'utilisateur.

Les procédures détaillées de construction et de livraison relèvent de RELEASE.md.

## 8. Évolutions architecturales

Le socle technique actuel doit être conservé tant qu'aucune décision contraire n'a été validée.

Toute modification structurelle, nouvelle dépendance significative ou évolution de l'architecture doit être soumise au propriétaire.

L'architecture doit évoluer en fonction des besoins réels de Corpodex, sans introduire de complexité injustifiée.

Les décisions sont historisées dans DECISIONS.md et les modifications documentaires dans LOG.md.
