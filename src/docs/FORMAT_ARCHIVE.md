# Corpodex — format de portabilité (dev.4)

Ce format est expérimental, documenté pour permettre l'interopérabilité et la reprise. Il ne constitue pas un format cryptographique audité ni une sauvegarde technique YunoHost.

## ZIP standard

- `data.json` : objet JSON UTF-8. `format=2` ; `records` contient les huit collections métier ; `versions` associe chaque UUID à ses révisions historiques ; `preferences` contient les préférences du profil ; `files` décrit chaque version documentaire par `id`, `rev`, `hash`, `filename`, `size` ; `reminders` contient les notifications persistantes (dont lecture et report). Les données d'authentification, les sessions, les secrets TOTP, les codes de récupération et le journal technique ne sont pas inclus.
- `documents/<sha256>` : octets originaux des fichiers, dédupliqués par empreinte. Les métadonnées conservent le nom et les versions logiques.
- `manifest.json` : dictionnaire nom de membre -> SHA-256 hexadécimal minuscule. Il couvre chaque membre sauf lui-même ; une empreinte n'est pas une signature. Les données restent non fiables même si toutes les empreintes concordent.

La restauration accepte aussi le format 1 produit par dev.1. Elle vérifie les membres, les tailles, les chemins, les empreintes, les identifiants, les champs et relations, et les versions. Les clés JSON dupliquées et les membres ZIP dupliqués ou inattendus sont refusés. Elle nécessite une base métier vide et une confirmation unique générée par le serveur. Elle conserve le compte propriétaire local, remplace les préférences métier et reconstruit l'index. Elle ne modifie pas les données en cas d'échec de validation. Les fichiers sont vérifiés dans un répertoire temporaire, puis liés au stockage par contenu sans écraser un fichier existant ; la publication des références SQL se fait par transaction. Un arrêt brutal pendant la préparation peut laisser des fichiers orphelins ou des temporaires privés à diagnostiquer. Ne pas supprimer arbitrairement ces fichiers.

Limites actuelles de laboratoire : 128 Mio de ZIP compressé, 512 Mio décompressés, 50 000 membres, `data.json` 64 Mio, manifeste 8 Mio, 100 000 entités et 100 000 rappels, 32 Mio par document. Une archive trop grande est refusée, et non tronquée. L'export est préparé en mémoire et sur disque ; il n'est pas encore qualifié à grande échelle.

## Enveloppe chiffrée `.cdx`

Il ne s'agit pas d'un ZIP chiffré interopérable avec les logiciels ZIP ordinaires. Le ZIP interne reste standard, et peut être obtenu après déchiffrement de l'enveloppe documentée. Aucun algorithme cryptographique nouveau n'est inventé : le format utilise Argon2id et AES-GCM.

| Offset | Longueur | Contenu |
|---:|---:|---|
| 0 | 8 | ASCII `CDXENC01` |
| 8 | 16 | Sel aléatoire |
| 24 | 12 | Nonce aléatoire GCM |
| 36 | variable | ZIP chiffré, suivi du tag d'authentification GCM de 16 octets |

Dérivation : Argon2id (version 19), temps 3, mémoire 65 536 Kio, parallélisme 2, clé 32 octets ; mot de passe UTF-8 de 12 à 256 octets, sans normalisation implicite dans l'API. Chiffrement AES-256-GCM ; nonce 12 octets ; données associées = les 36 octets d'en-tête. Le contenu n'est écrit en clair lors du déchiffrement qu'après validation du tag. Le mot de passe de l'archive n'est ni conservé ni récupérable. Le format n'est pas ZipCrypto. L'enveloppe est construite en une opération en mémoire ; les limites de taille ne sont pas des objectifs de la version finale.

Dans le laboratoire, un déchiffrement hors interface peut être effectué en passant le mot de passe sur l'entrée standard au binaire :

```sh
read -r -s -p 'Mot de passe archive : ' password; echo
printf '%s\n' "$password" | bin/corpodex-local -decrypt-archive export.cdx -output export.zip
unset password
```

Ne pas utiliser les données professionnelles réelles dans cette version. Le fichier ZIP de sortie est créé exclusivement (pas d'écrasement). Les exports et restaurations utilisent des fichiers temporaires privés en clair avant chiffrement ou après déchiffrement ; un nettoyage après interruption et un contrôle de capacité renforcé restent nécessaires avant production.

## Extension format 3 (dev.3)

Quand des relations interentreprises, transmissions ou fusions existent, `data.json` porte `format=3` et un membre JSON `relations` contenant trois tableaux. Si ces tableaux seraient vides, l'export reste au format 2 pour préserver la compatibilité. Le reste du ZIP et l'enveloppe chiffrée sont inchangés.

- `companies` : `{id,from,to,type,created}` (UUID, source et cible entreprises, relation dirigée).
- `transmissions` : `{id,app,doc,fileRev,event,date,created}` ; `doc/fileRev` doit référencer une version immutable présente dans `files`, `app` une candidature et `event` un événement automatique correspondant.
- `merges` : `{id,kind,keep,absorb,at,undone,changes,beforeRelations,afterRelations,incoming}`. `changes` contient `{id,kind,before,after}` référant aux versions de l'entité avant et après fusion ; les deux tableaux de relations contiennent les liens interentreprises concernés avant/après ; `incoming` est la liste des entités liées après fusion. `undone` vide indique une fusion active. La restauration garde les fiches absorbées et les anciennes versions. L'annulation recontrôle les révisions et les dépendances ; elle peut être refusée.

La restauration accepte v1/v2/v3, vérifie les clés et relations, types des entités, unicité et versions, et refuse les références vers des fiches absorbées. Les contrôles sémantiques et les écritures sont transactionnels. Limites complémentaires : 100 000 relations et transmissions, 10 000 fusions. Les données de fusion ne sont pas des journaux techniques généraux : elles sont nécessaires à la portabilité et à la restitution. Format expérimental, pas d'audit cryptographique ou de sécurité complet.

## Extension format 4 (dev.4)

Les exports portent désormais `format=4`, avec les structures relationnelles du format 3 et les nouveaux champs métier dans les enregistrements (jalons, rémunérations, campagnes, récurrences et filiation d'actions). La restauration accepte les formats 1 à 4 ; elle refuse les cycles de récurrences, les références incohérentes et les versions invalides. Les index et états d'extraction documentaire sont dérivés, non exportés ; ils sont reconstruits à partir des originaux. Les préférences de notification sont conservées, mais `mailEnabled` est désactivé à l'import et les réservations d'envoi ne sont pas transférées. Pas de rejeu automatique d'anciens messages. Les secrets, le compte propriétaire et les sessions restent exclus. L'enveloppe CDX et les limites expérimentales précédentes sont inchangées. Ce format n'est pas une sauvegarde YunoHost.

### Compléments dev.8 (format 4)

Le format portable 4 et le schéma métier 4 sont conservés. Le profil peut contenir des descripteurs de vues nommées validés et leurs options ; les coordonnées peuvent porter des libellés facultatifs, associés à leur valeur exacte. Les anciennes archives restent restaurables selon les tests de régression. L'absence de champs nouveaux est acceptée. Une ancienne version peut ignorer ou perdre ces nouveaux champs lors d'une réécriture : ne pas considérer la rétrogradation comme compatible. Aucun texte PDF dérivé ne remplace le fichier original ; index reconstructible et extraction refusée si l'isolation n'est pas disponible.

## Extension format 5 (dev.9)

Le schéma métier et le ZIP portable passent à 5. Les documents peuvent référencer plusieurs entités de chaque type par les tableaux `companies`, `offers`, `apps`, `events`, `tasks`, en complément des champs existants, des contacts et campagnes. Les références simples antérieures restent valides ; leur présence n'impose aucune duplication des originaux. Les liens actuels sont matérialisés avec contraintes de type et les anciennes révisions restent consultables. La restauration v5 vérifie également l'identité et le type des cibles historiques, y compris les liens qui ne figurent plus sur la version courante. Les formats 1 à 4 restent lisibles ; aucune garantie de rétrogradation. Sauvegarder l'instance avant migration.

Le profil peut contenir `historySearch`, `historyRecords` et `activityHistory` : deux historiques facultatifs, désactivés initialement, 50 entrées distinctes maximum chacun. Une exportation intégrale comprend ces historiques privés si présents ; ils ne sont pas inclus dans le retour ordinaire des préférences. Effacer l'historique concerné avant export si souhaité. Les secrets, compte propriétaire et sessions restent exclus du ZIP portable. Les sauvegardes techniques conservent le compte, mais pas les sessions. Les descripteurs de vues peuvent inclure `graphCollapse` et `graphExpanded` ; ces options n'ont aucun effet sur la structure relationnelle. Les données de notes restent en syntaxe texte bornée, pas en HTML actif.

## Extension format 6 (dev.12)

Le schema SQLite reste 5. Les exports utilisent `format=6`. Les formats 1 a 5 restent acceptes selon leurs regles historiques. Pour le format 6, toute fiche courante doit posseder une revision historique correspondante, avec les memes champs metier, etat, dates, relations et metadonnees documentaires. Les relations multivalues sont comparees comme ensembles, les valeurs ordonnees conservent leur ordre. Les anciens exports pouvaient omettre la revision courante apres une modification documentaire ; lors d'un nouvel export, cette revision manquante est reconstituee depuis la fiche effectivement courante, sans ecrire dans la base ni inventer d'anciens etats. Une version courante presente mais divergente bloque le nouvel export. L'enveloppe chiffree reste inchangee. Cette coherence n'est pas une signature ni une preuve d'authenticite : le manifeste est recalculable par une personne disposant de l'archive en clair.

Le profil peut contenir une image JPEG locale canonique sous forme de data URI, au plus 96 Kio de donnees JPEG et 1600 pixels par cote. Le fichier source n'est pas conserve. Aucune URL distante ou image SVG n'est acceptee. La synchronisation se fait avec les preferences serveur.
