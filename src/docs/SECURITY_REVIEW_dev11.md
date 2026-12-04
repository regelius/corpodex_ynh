# Revue ciblée — consolidation dev.11

Périmètre : modifications PDF, préférences, connexion et question de langue. Cette revue et la régression ne valent ni audit exhaustif indépendant ni avis d'absence de vulnérabilité.

## Contrôles

- Route PDF authentifiée, version et page strictement entières, contrôle du type, de la taille et de l'empreinte de l'original. Refus si l'isolation est indisponible. Session revérifiée avant émission ; aucun cache volontaire d'images. Tests `visual.log`.
- `pdftoppm` est exécuté par le worker non privilégié avec les namespaces, restrictions d'appels système, limites de ressources et racine temporaire de l'extraction existante. Sortie PNG limitée à 12 Mio, dimension 1600 px, décodée et réencodée. Annotation masquée. Délai de 12 secondes, rendu et extraction PDF sérialisés. Les originaux ne sont pas modifiés. Le filtrage seccomp est une liste d'interdiction, non une preuve formelle de confinement.
- La langue initiale est validée avant création de la base, et écrite dans la transaction de création du compte. Aucun accès aux données avant authentification ; page de connexion fixe choisie uniquement selon la langue. Une instance existante ne peut pas être réattribuée par l'installation. Plafond de 32 sessions, remplacement de la session courante corrigé. Tests `language.log`, `package.log`.
- Les sauvegardes de profil d'un navigateur sont sérialisées ; un test retarde une réponse et enchaîne deux modifications. Les conflits entre appareils restent protégés par révision, mais tous les scénarios de fusion ne sont pas qualifiés. Test `browser.log`.
- Reprise d'une base réelle dev.10 et restauration ZIP v5, avec documents, historique et réglages intacts (`migration.log`).
- 201 contrôles historiques rejoués, 14 nouveaux contrôles API/PDF/migration, 12 contrôles du banc de packaging, 14 parcours Chromium. Go test/vet et tests Go instrumentés `-race` réussis. L'instrumentation race ne couvre pas toute l'exécution intégrée ni tous les chemins possibles.

## Limites et décisions provisoires

Le rendu PDF masque les annotations et utilise un raster borné ; pas de compteur de pages ni de moteur d'affichage complet. Refus explicite ou aperçu texte si la capacité est indisponible. Le plafond de sessions peut encore entraîner la consommation préalable d'un code TOTP ou de récupération lors d'une connexion refusée au plafond ; à traiter avant qualification complète. Aucun secret ou fichier personnel réel utilisé dans les essais. L'isolation sous le service systemd réel de Debian 12, la sécurité de Poppler et des dépendances face aux vulnérabilités actuelles, le fuzzing des parseurs, la charge hostile, les incidents physiques et la recette complète restent ouverts. Les deux sommes Go directes ne sont pas indépendamment confirmées. La qualification native YunoHost et ARM64 n'a pas été exécutée. Ne pas utiliser comme application de production.
