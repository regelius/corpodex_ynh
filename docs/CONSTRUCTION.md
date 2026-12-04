# Construction et qualification — Corpodex 0.2.1

Les sources sont dans `src/`. La chaîne CI `.github/workflows/qualification.yml` vérifie le compilateur Go 1.27.4, TypeScript 5.8.3, les onze modules auprès du proxy Go et de sumdb, les tests Go, la compilation AMD64 et ARM64, les suites historiques, les migrations et le Répertoire V5, puis produit un paquet candidat. Elle ne modifie pas la branche principale. La qualification native YunoHost, l'exécution ARM64 et l'audit de sécurité complet restent des portes séparées.

## Reconstruction hors ligne

Le paquet autonome comprend les onze archives vérifiées dans `dependencies/` et le compilateur dans `toolchain/`. `bash src/scripts/build-offline-bundled.sh /chemin/neuf/build-output` reconstruit les deux cibles hors ligne. Cette construction ne remplace pas la vérification indépendante sumdb ni la CI connectée. Ne pas modifier les sommes historiques pour faire passer une construction.

## Distribution

Le paquet autonome contient deux tarballs, `assets/VERSION` et `assets/SHA256SUMS`. Le dépôt GitHub peut transporter les mêmes tarballs en fragments de 2 400 000 octets maximum, contigus, bornés et contrôlés. Les hooks refusent les archives absentes, ambiguës, les liens symboliques, les sommes non conformes ou une version de binaire incorrecte. Ils ne compilent rien sur YunoHost. Le format tar interne contient exactement un fichier régulier `corpodex`.

## Recette 0.2.1

`src/tests/recruiters_api.py` vérifie les sources, les relations, les créations transactionnelles, la migration depuis le véritable binaire 0.2.0, les révisions, la restauration, l'authentification et le CSRF. `src/tests/repertoire_browser.py` vérifie le formulaire, le registre des recruteurs et le parcours historique via Chromium et le moteur HTTP réel. Voir le recueil de développement et les journaux de qualification.
