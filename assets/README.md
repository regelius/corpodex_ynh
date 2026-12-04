# Binaires de production

`VERSION`, `SHA256SUMS`, `corpodex-linux-amd64.tar.gz` et `corpodex-linux-arm64.tar.gz` constituent un ensemble indissociable. Le hook vérifie les deux sommes, le format ELF et la version du binaire installé. Les archives sont générées par `src/scripts/package-assets.py` à partir des deux binaires compilés ; Le dépôt GitHub peut transporter chaque archive en fragments contigus de 2 400 000 octets maximum, reconstitués et vérifiés avant installation, sans tailles spécifiques à une version.
