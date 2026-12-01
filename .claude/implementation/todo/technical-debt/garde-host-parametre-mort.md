+++
id = "garde-host-parametre-mort"
title = "Le garde de Host garde un paramètre et un test pour l'option -H supprimée"
date = 2026-12-01
severite = "avertissement"
chantier = "demon-multi-workspace"
reference = "R4"
pin = false
+++

## Constat

Le démon n'écoute plus que sur `127.0.0.1` et l'option `-H` a disparu, mais `allowedHostSet`
(`internal/server/security.go`) prend encore un nom d'hôte en paramètre, son commentaire parle
toujours de `-H`, et un test vérifie qu'un hôte arbitraire (`mybox`) passe le garde quand on le
lui fournit. Aucun chemin de production ne peut fournir ce nom.

## Pourquoi c'est gênant

Le test prouve une capacité morte, et le commentaire fait croire au lecteur du garde (S3) qu'un
nom d'hôte libre peut être admis : une future option d'écoute pourrait s'y raccrocher sans voir
qu'elle rouvre le garde. Rien n'est faux à l'exécution.

## Pour solder

Retirer le paramètre d'`allowedHostSet` (les noms de boucle locale seuls), corriger son
commentaire, retirer `mybox` du test et le paramètre `listenHost` de `newTestServer`.
