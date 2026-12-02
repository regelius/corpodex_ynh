# Corpodex — paquet de recette technique (dev.14~ynh2)

**Recette isolée uniquement, avec données fictives.** Ce paquet utilise exactement le moteur dev.14 validé dans le chantier autonome. La révision de packaging assemble automatiquement les fragments binaires lors de l'installation/mise à jour, vérifie les SHA-256 d'origine et conserve les archives normales dans le répertoire installé pour les sauvegardes/restaurations. Aucun compilateur à installer sur YunoHost. Le dépôt privé n'est pas directement accessible au serveur sans autorisation GitHub appropriée. Ne pas saisir de données réelles ; cycle natif YunoHost et audit intégral non qualifiés.

Sources : https://github.com/regelius/corpodex (commit 2a25074b03426028e03ddec3e2e1e068a397999b).


**Paquet de développement non qualifié. Ne pas installer sur un serveur réel.**

Ce dossier contient désormais un manifeste v2, les six hooks natifs, un script de configuration, un panneau de configuration, les modèles Nginx et systemd, deux assets statiques précompilés AMD64/ARM64 et leurs SHA-256. Aucune chaîne Go/Node n'est nécessaire sur le serveur. Les assets sont inclus localement pour le banc de tests ; aucune URL de release inexistante n'est déclarée. Le paquet final utilisera les releases GitHub immuables conformément à D185/D189.

## Comportement prévu

- Compte propriétaire unique indépendant de YunoHost ; pas de confiance dans LDAP/SSO. Vignette et permission visiteurs, authentification applicative pour toutes les données.
- Socket Unix privé entre Nginx et le service non-root, origine HTTPS fixe et sous-chemin compatible ; binaires immuables pour l'utilisateur du service.
- `install` vérifie les assets et initialise le propriétaire via stdin. Une instance conservée après désinstallation n'est ni réinitialisée ni réattribuée.
- `backup` arrête le socket et le service, crée un instantané technique SQLite et documents dans le répertoire de travail de sauvegarde YunoHost, le vérifie, puis reprend l'état de service antérieur. Les sessions et fichiers transitoires sont exclus. L'index FTS intégré est conservé dans la base.
- `upgrade` conserve un instantané final arrêté (les écritures entre le backup de sécurité YunoHost et l'arrêt final sont ainsi prises en compte). Il vérifie et remplace le binaire, contrôle l'instance et redémarre. Le retour arrière automatique est délégué au mécanisme natif YunoHost, avec récupération du dernier instantané arrêté par `restore`.
- `restore` valide l'instantané dans un espace de staging avant remplacement et garde une instance précédente non vide dans un répertoire root-only `.previous-*`. Les assets permettent la sélection d'architecture au moment de la restauration. Le mode safety restaure l'instantané final lorsqu'il existe ; à défaut il préserve une instance retenue et valide.
- `change_url` régénère le proxy et les unités ; `remove` ne détruit pas les données (purge déléguée aux ressources natives).
- Panneau de diagnostic, version/architecture, redémarrage, intégrité hors ligne et récupération du mot de passe/TOTP. La récupération exige la confirmation explicite provisoire `RECOVER` ; le mécanisme de confirmation aléatoire du cahier des charges reste à qualifier. Les journaux du service relèvent de systemd/YunoHost ; exposition native à vérifier.

## Qualification et limites

Les tests `../corpodex/tests/dev6_package.py` exécutent les hooks avec un shim des helpers et de systemd, un binaire cible réel et un compte non privilégié dans un conteneur de test. Ils n'exécutent pas le core YunoHost. Les tests de syntaxe et les requêtes Nginx TLS/socket Unix sont réels. Ni le cycle natif YunoHost 12.1.43/Debian 12, ni le sandboxing systemd, ni ARM64 natif n'ont été qualifiés. Le panneau natif, le nettoyage après échec d'installation, les pannes de stockage, l'atomicité au-delà des points testés et les écritures concurrentes pendant le démarrage final d'upgrade restent à vérifier. Les répertoires `.previous-*` sont volontairement conservés ; politique de nettoyage à définir. Les chemins sont limités aux répertoires spécifiques de l'application (basename corpodex). Le réglage de langue à l'installation reste à raccorder au bilinguisme. Le service autorise le transport SMTP IPv4 loopback 127.0.0.1:25 et tente une sonde PDF ; les rappels e-mail restent désactivés dans les préférences initiales. Aucun envoi réel n’a été testé. `poppler-utils` est déclaré dans les ressources apt ; le parseur n’est jamais lancé sans sonde d’isolation positive. La compatibilité de cette sonde avec les unités systemd sur Debian 12 reste à démontrer.

D188 : le code YunoHost examiné renvoie `url_required` sans version ni URL pour un paquet absent du catalogue. Voir `../corpodex/docs/RAPPORT_ETAT.md`. GitHub seul ne donne donc pas, dans cette implémentation, la détection automatique d'une nouvelle version. Une mise à jour par URL explicite est prise en charge côté core ; déclenchement webadmin à démontrer. Pas de catalogue ajouté, pas de publication, pas de modification du serveur utilisateur. Ne pas considérer le manifeste comme une version stable.

Dev.9 : binaires et assets mis à jour vers le schéma 5 ; le changement de langue dans le profil est disponible mais la localisation et le raccordement à la question de langue native restent partiels.

Dev.10 : mêmes hooks et format technique, binaires reconstruits ; améliorations des préférences et imports documentaires. Les archives locales contiennent les deux architectures. Aucun dépôt GitHub publié, aucune installation native validée.

Dev.11 : question FR/EN initiale, rendu PDF visuel via pdftoppm avec le même confinement que l’extraction, binaires et assets reconstruits. Les limites de qualification native restent inchangées.

Dev.12 : assets reconstruits, base SQLite 5 inchangée, nouveau ZIP portable 6, lecture des anciens formats. Aucun changement du cycle natif ni de ses limites de qualification.

Dev.13 : assets reconstruits, schéma 5 et ZIP portable 6 inchangés. Aperçus OOXML sans nouvelle dépendance système. Les limites de qualification native restent ouvertes.

Dev.14 : amélioration Chronos, archives, journal technique et diagnostic planifié ; hooks inchangés hors version et assets. Qualification native toujours ouverte.
