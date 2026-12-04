# Corpodex — état du développement 0.1.0-dev.1

Date de référence du projet : 1 décembre 2026. **Statut : chantier partiel, non qualifié, non déployable sur YunoHost.** La demande de livraison complète v0.1.0 reste inchangée ; cette archive préserve le travail réalisé sans la déclarer satisfaite.

## Références et chaîne de compilation

- V5 originale : SHA-256 `193ea52006b1e9ed50df9a197d06be00b075e42690ed9a23f1f29b8adc878a43`, conforme au dossier de conception. Les styles et le moteur de fenêtres ont été repris et raccordés au serveur ; des écarts d'ergonomie subsistent.
- Go fourni : SHA-256 `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`, identique à la référence publiée sur https://go.dev/dl/ ; `go version go1.27.4 linux/amd64` exécuté. Archive Go non redistribuée dans ce dossier.
- `modernc.org/sqlite` v1.63.0 et `golang.org/x/crypto` v0.59.0 identifiés dans la documentation Go Packages. Impossible de joindre proxy.golang.org dans cet environnement (DNS) ; résolution, go.sum, vérification des modules et compilation cible non effectuées. Aucune dépendance téléchargée depuis une source non vérifiée.
- Dérogation **de laboratoire seulement** : adaptateur SQLite CGO et libargon2 système ; journal DELETE et connexion SQL unique, pas WAL. Ne pas assimiler cette dérogation à un changement de D152/D165. TypeScript compilé avec contrôle de types neutralisé à cette étape. Binaire local AMD64 lié dynamiquement à SQLite et Argon2 ; aucune qualification Debian 12.

## Avancement par chapitre (non-recette)

| CDC | Réalisé dans le chantier | Manque / non qualifié |
|---|---|---|
| 01 | V5, fenêtres, thèmes, barre des tâches, Orbital, dispositions, persistance serveur, adaptation mobile | Conformité stricte, raccourcis, conflits UI fins et recette HTTP navigateur réelle |
| 02 | Fiches entreprises, champs principaux, vues liste/cartes/tableau, recherche locale, doublon indicatif nom/SIREN, archivage | Relations interentreprises, fusion complète, étiquettes multiples et filtres riches |
| 03 | Contacts, coordonnées multiples, rattachement unique, conservation des liens événementiels | Libellés de coordonnées, doublons et fusion, toutes les vues contextualisées |
| 04 | Saisie texte intégral, métadonnées et états, association, versions | Collage intelligent, import URL sécurisé (non activé), comparaison de versions, filtres riches |
| 05 | Candidatures liées ou spontanées, états, Kanban, historique, lien à la révision initiale d'annonce | Historique automatique Chronos, version exacte des pièces transmises, règles et vues complètes |
| 06 | Événements datés, relations réelles, notes et versions | Éditeur riche, événements auto distingués, brouillons et création depuis agenda |
| 07 | Chronos vertical et horizontal, filtre entreprise/type, liens | Échelle proportionnelle, pistes, agrégats, vues sauvegardées, exports PDF/XLSX |
| 08 | Graphe entreprises/contacts hérité V5, focus, pan et zoom de base | Relations historiques et interentreprises, profondeur/couches, dispositions, exports |
| 09 | Tâches, échéances, statut, liste et signalement des tâches dues | Calendrier jour/semaine/mois, moteur persistant de rappels, courriel/navigateur, récurrences, reports |
| 10 | Campagnes, dates/états/notes, association candidature et tâche | Sélecteur de contexte, dashboard, comparaisons, objectifs et associations complètes |
| 11 | Téléversement réel, empreinte SHA-256, déduplication par contenu, versions téléchargeables | Import multiple, vérification de type, extraction isolée, aperçu PDF/Office, index documentaire, version transmise |
| 12 | Palette, recherche locale et FTS5 serveur accents/préfixes | Recherche avancée, tolérance fautes, historique, commandes, indexation complète et performances |
| 13 | Compteurs et distribution par statut sur données réelles | Indicateurs historiques fiables, délais, rémunérations, comparaisons, filtres et personnalisation |
| 14 | Export ZIP JSON et fichiers avec empreintes (non chiffré), archives/corbeille réversibles | Export fiche, import intégral, chiffrement et suppression définitive protégée |
| 15 | UUID, FK, révisions et conflits, transactions SQL, diagnostic SQLite, journal de base | Fusion/annulation, intégrité de tous les blobs et index, vérifications périodiques, réparation et mode protection |
| 16 | Préférences serveur, thèmes, opacité, flou, animations, maintenance élémentaire | Noyau orbital de paramètres, bilinguisme, référentiels, stockage, confidentialité et réglages complets |
| 17 | Go, SQL relationnel, API JSON, SSE, fichiers immuables, code modulaire, ressources locales | Build sans CGO/ARM64, WAL qualifié, tâches persistantes, perf, exports et migrations complètes |
| 18 | Propriétaire explicite CLI, Argon2id, cookies/session, vérification origine/CSRF, accès privé, CSP, stockage hors web | TOTP, récupération et gestion sessions, durcissement, SSRF, traitement documents/archives, chiffrement, audit exhaustif |
| 19 | Structure préparatoire distincte, modèles de manifest/configuration | Pas de paquet opérationnel, pas de dépôt publié ; installation, sauvegarde/restore, rollback, mise à jour webadmin hors catalogue non testés |
| 20 | 22 contrôles API réels et 7 contrôles UI sur réponses simulées, sources et preuves | Tous les tests de recette complets, charge, incidents, multi-environnements, audit et acceptation utilisateur |

## Résultats effectivement obtenus

Le journal `evidence/smoke-final.log` contient les 22 contrôles API exécutés sur base vierge contre le binaire reconstruit. Les contrôles incluent refus anonyme, erreur mot de passe, CSRF, UUID, coordonnées multiples, FK et rattachements, historique et révisions concurrentes, archivage, FTS5, document et ancienne version, export avec SHA256, diagnostic et déconnexion. Les 7 vérifications `evidence/browser-offline-final.log` ont été exécutées dans Chromium avec un **contrat API simulé**, sans accès serveur. Le journal `evidence/browser.log` documente le refus de navigation `ERR_BLOCKED_BY_ADMINISTRATOR`. Les captures utilisent uniquement des données fictives. Les deux ensembles de tests sont distincts et ne remplacent pas une recette de bout en bout.

## Blocages et risques avant qualification

P1 : dépendances cibles non disponibles, pas de binaire sans CGO ni ARM64 ; paquet YunoHost non qualifié, mise à jour native depuis GitHub seul non démontrée. P1 : fonctionnalités validées encore non implémentées (voir tableau). P0 potentiel à traiter avant toute exposition : audit complet, protections de fichiers/URL, TOTP, restauration, gestion des sessions et corruption. Les API actuelles sont limitées et non conçues pour une exposition en production. L'export non chiffré peut contenir des données sensibles ; ne pas utiliser avec de vraies données. Aucune annonce récupérée sur Internet, aucun service tiers appelé, aucune publication GitHub effectuée.

Sources de référence technique consultées : https://go.dev/dl/ ; https://pkg.go.dev/modernc.org/sqlite ; https://pkg.go.dev/golang.org/x/crypto/argon2 ; https://doc.yunohost.org/en/dev/packaging/manifest/ ; https://doc.yunohost.org/dev/packaging/resources/ ; https://github.com/YunoHost/example_ynh .
