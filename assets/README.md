# Assets de distribution 0.2.0
Deux exécutables reconstruits à partir des sources de cette version avec Go 1.27.4, CGO désactivé. Les tar.gz contiennent chacun exactement un fichier régulier `corpodex`. Les empreintes SHA-256 sont dans `SHA256SUMS`. Le fichier `VERSION` doit indiquer 0.2.0. Les anciens binaires de recette ne sont jamais utilisés comme assets de distribution. L'AMD64 est exécuté par les suites de qualification ; l'ARM64 est compilé et contrôlé structurellement, pas exécuté nativement.

Sur GitHub, les mêmes archives sont transportées dans `parts/`; les hooks les reconstituent et vérifient leur empreinte avant toute opération sur le service.
