# RELEASE.md — Corpodex

## Construction

1. Vérifier les moyens nécessaires à la livraison.
2. Harmoniser les numéros de version.
3. Vérifier les dépendances et compiler les architectures définies dans ARCHITECTURE.md.
4. Assembler le paquet YunoHost avec les binaires correspondant exactement aux sources.

Procédure technique : [CONSTRUCTION.md](../CONSTRUCTION.md).

## Qualification

- Vérifier les exigences et corrections concernées.
- Exécuter les tests et non-régressions adaptés.
- Contrôler les migrations et le cycle de vie YunoHost.
- Respecter SEC07.
- Vérifier l'intégrité des binaires, archives, fragments et sommes SHA-256.

Conserver les résultats et réserves dans le recueil de développement et les dossiers de qualification par version.

## Publication

Publier le paquet complet sur le dépôt de référence.

Vérifier après publication le commit distant, la version du manifeste, la présence et l'intégrité des binaires ainsi que la complétude du paquet.

Aucune reconstruction ne doit être nécessaire sur le serveur utilisateur.

## Livraison

Fournir les éléments exigés par AGENTS.md, dont les procédures graphique et SSH adaptées à la version publiée.

Actualiser les documents concernés.

## Blocage

Appliquer immédiatement AGENTS.md si une condition de livraison ne peut être satisfaite.
