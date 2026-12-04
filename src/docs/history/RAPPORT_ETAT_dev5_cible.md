# Corpodex 0.1.0-dev.5 — Compilation cible hors ligne

## Base et objet

Reprise exacte de `Corpodex_v0.1.0-dev.5_chantier.zip`, SHA-256 `46198873cb4b3b27b139e79721245fb3e1bc048625b766590cad6e87667fa4d8`. Les 11 archives amont transmises ont été contrôlées (CRC ZIP, chemins, absence de liens symboliques, module et version, SHA-256), puis conservées sans transformation dans `dependencies/archives/`. Le programme de production n'a pas été modifié dans cette étape : pas de migration métier, même version applicative 0.1.0-dev.5 et même schéma 4. Ajouts : chaîne de construction hors ligne, vérification SQLite cible, tests Nginx/TLS et preuves. L'état fonctionnel et les écarts de dev.5 restent décrits dans `history/RAPPORT_ETAT_dev5.md` (et dev.4 dans son rapport historique).

## Résultat de la construction

| Cible | Résultat |
|---|---|
| Go | 1.27.4 (archive Linux AMD64 fournie, incluse avec son SHA-256) |
| SQLite | modernc.org/sqlite v1.63.0 ; moteur embarqué 3.54.1 mesuré en exécution AMD64 |
| Authentification et chiffrement | golang.org/x/crypto v0.59.0 (Argon2id), enveloppe CDX inchangée |
| Linux AMD64 | ELF statique, CGO=0 ; compilation et tests d'exécution natifs |
| Linux ARM64 | ELF AArch64 statique, CGO=0 ; compilation croisée, pas d'exécution native |
| Journal SQLite | WAL mesuré, intégrité ok ; clés étrangères et PRAGMA sur connexion indépendante |
| Reproductibilité | Première construction et deux reconstructions en répertoires neufs et caches de modules vides (dont une avec le compilateur inclus) : binaires identiques octet pour octet sur les deux architectures |
| Source TypeScript | compilation avec tsc 5.8.3 ; JavaScript distribué identique |

SHA-256 des binaires cibles :
- AMD64 : `bc63f4f4c8002150e8e765ac80f1a5ebd753798ebc10c96af40a34f5432d4574`.
- ARM64 : `3de5f9a16416b357f16becbf07b3c44c0f2990e6afd9e5de01e0dc07bf9b2cad`.

La méthode hors ligne utilise `offline.mod` avec des replacements relatifs vers les sources d'origine extraites dans un répertoire temporaire, sans modifier `go.mod` de la voie de construction connectée. `scripts/build-offline.sh` ne télécharge rien (`GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `CGO_ENABLED=0`, nouveau cache de modules), vérifie les archives, teste et construit les deux binaires. Le script `build-offline-bundled.sh` utilise le compilateur Linux AMD64 inclus. Les anciens scripts connectés et le binaire CGO historique sont conservés à titre de comparaison ; ils ne sont plus un prérequis. Les modules utilisés par les builds AMD64/ARM64 sont listés dans `bin/*.modules.txt`. Les dépendances de développement internes des bibliothèques (générateurs, tests amont non utilisés) ne sont pas toutes livrées ; le graphe compilé et les tests de l'application sont couverts. Pas de go.sum issu d'une vérification indépendante sumdb.

## Provenance et intégrité des dépendances

Les empreintes SHA-256 des archives et les hashes Go h1 des contenus de module reconstruits avec `golang.org/x/mod/zip` du compilateur 1.27.4 sont dans `dependencies/modules.json`. Neuf modules sur onze et leurs neuf go.mod correspondent aux hashes inscrits dans les go.sum présents dans les autres sources fournies. Les deux modules principaux SQLite et Crypto n'ont pas de référence indépendante accessible ici (sum.golang.org inaccessible). Cette concordance entre archives n'est pas une validation cryptographique par un registre indépendant. Aucune source n'a été remplacée ou corrigée pour forcer une concordance. Les licences originales restent incluses dans les archives ; inventaire complet de vulnérabilités et audit de licence/SBOM de production restent à effectuer.

## Tests réellement exécutés

| Suite | Résultat |
|---|---:|
| Régression HTTP, CLI, reprise et migrations dev.1–dev.3 → cible | 126/126 |
| Transport Unix hérité avec origine HTTPS et chemin /corpodex | 1/1 |
| Go sur la cible sans CGO (21 tests historiques + contrôle WAL dédié) | 22/22 |
| go vet cible | Réussi |
| Nginx TLS + backend réel, racine et sous-chemin | 6/6 contrôles groupés |
| Syntaxe des modèles Nginx et systemd | 2/2 |

La régression comprend les 22 contrôles initiaux, 26 de sécurité/portabilité, 9 incidents et migrations, 19 relationnels, 21 métier, 9 documentaires, 11 sauvegardes techniques et 9 exports. Les migrations réelles depuis les anciens binaires de laboratoire ont conservé les données et archives. Le nouveau contrôle Go ouvre une seconde connexion au même fichier SQLite et confirme foreign_keys=1, synchronous=FULL et busy_timeout=5000. Les contrôles Nginx font de vraies requêtes HTTPS avec un certificat de test explicitement approuvé par le client, un socket Unix hérité, des vérifications de Host, Origin, cookie Secure/HttpOnly/SameSite, CSP, HSTS, refus d'identité SSO injectée, CSRF, flux SSE et déconnexion. Les configurations temporaires n'ont pas modifié le Nginx système. Le banc de test émule uniquement l'héritage du descripteur par systemd ; il ne valide pas ses ACL effectives ou son sandboxing sur Debian 12. Les tests navigateur précédents sont conservés comme preuves historiques, pas comptés comme nouvelles exécutions. Logs : `docs/evidence/target/`.

## Limites et suite

Le blocage de compilation du binaire cible est résolu. Aucun autre téléchargement de dépendance n'est requis pour reconstruire les binaires actuels et exécuter les tests Go de l'application. Aucun changement de pilote, aucune dégradation de sécurité ni de fonction pour obtenir ce résultat. Le paquet YunoHost reste un brouillon non installable : scripts natifs, initialisation propriétaire, sauvegarde/upgrade/rollback, config panel, installation/restauration/change_url/remove, droits système effectifs, mises à jour webadmin et qualification Debian 12 AMD64/ARM64 restent à réaliser. Les deux dépôts prévus n'étaient pas accessibles lors du dernier contrôle ; aucune publication ni intervention sur le serveur utilisateur. L'éditeur enrichi, le bilinguisme, les référentiels, les vues avancées, la recherche avancée et les autres écarts métier du rapport dev.5 demeurent ; extraction PDF isolée et envoi réel des mails non qualifiés. Les 211 cas de recette complets restent Non testé. Les essais Nginx ne prouvent pas la recette navigateur native ni la sécurité exhaustive. Pas d'installation de production ni de données réelles. Aucune action technique ou feu vert intermédiaire attendu du propriétaire.
