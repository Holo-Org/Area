# Prototype : détecter les événements d'un service (polling, webhook, hybride)

Preuve pratique pour la question d'architecture :

> Comment détecter les événements des services de façon fiable, sans doublon ni perte,
> y compris quand le serveur redémarre ou n'est pas joignable depuis Internet ?

## Lancer

```sh
python3 experiment.py     # Python 3.10+, bibliothèque standard uniquement, environ 1 min 30
```

Le script régénère `RESULTS.md`. Tout tourne en local : rien n'est envoyé vers l'extérieur.

## Ce que contient le prototype

| Fichier | Rôle |
| --- | --- |
| `fake_service.py` | Service tiers simulé : API `GET /events?after=<id>` pour le polling, webhooks en `POST`. Il compte les appels d'API, peut livrer un webhook en double, et perd les webhooks quand le récepteur est arrêté. |
| `engine.py` | Le moteur : `PollingHook`, `WebhookReceiver`, `HybridHook`, et `Store` (SQLite). Toutes les sources passent par `Store.ingest()`, le point d'entrée unique où se fait la déduplication. |
| `experiment.py` | Les trois expériences, et l'écriture de `RESULTS.md`. |

Deux mécanismes portent la fiabilité, et ils sont indépendants du choix polling ou webhook :

1. **Une clé unique `(hook_id, event_id)` en base.** Un même événement ne démarre qu'un seul workflow,
   qu'il arrive deux fois, par deux canaux, ou après un redémarrage.
2. **Un curseur persisté, écrit dans la même transaction que l'événement.** Après un redémarrage,
   le polling reprend exactement où il s'était arrêté, et un arrêt brutal ne peut pas enregistrer
   l'un sans l'autre.

## Ce que montrent les mesures (voir `RESULTS.md`)

**A. Latence et coût.** Le webhook détecte en quelques millisecondes et ne coûte aucun appel d'API.
Le polling fait payer sa latence en appels : diviser l'intervalle par 4 a fait passer la latence
moyenne d'environ 1 s à environ 0,2 s, mais a quasiment quadruplé les appels. Ces appels ont lieu même
quand il ne se passe rien, pour chaque hook actif de chaque utilisateur.

**B. Doublons.** Avec 30 % de webhooks livrés deux fois, un moteur naïf démarre 38 workflows pour
30 événements : 8 mails envoyés en double, par exemple. Avec la clé unique, 30 sur 30.

**C. Redémarrage.** Avec 4 événements pendant l'arrêt du moteur :

- le webhook seul les **perd tous les quatre**, puisque personne n'écoutait ;
- un curseur gardé en mémoire **retraite tout** (s'il repart de 0) ou **saute les quatre** (s'il repart de « maintenant ») ;
- seuls le polling à curseur persisté et l'hybride traitent les 9 événements exactement une fois.

## La conclusion que ces mesures soutiennent

Ni le webhook ni le polling ne suffisent seuls :

- le webhook est rapide et économe, mais il perd ce qui arrive pendant une panne ;
- le polling est fiable, mais lent ou coûteux selon son intervalle.

Le choix qui ressort est **hybride** :

- **Le polling à curseur persisté est le mécanisme de base.** Il marche avec tous les services, sans URL publique.
- **Le webhook vient en accélérateur,** quand le service en propose et que le serveur est joignable.
  Le polling passe alors à un intervalle long et ne sert plus qu'au rattrapage.
- **La déduplication est commune aux deux canaux,** dans le moteur, et non dans chaque connecteur.

Ce choix se défend surtout par un argument propre à l'AREA. Le produit doit tourner localement via
Docker Compose, chez l'évaluateur, où aucun service extérieur ne peut joindre le serveur. Une architecture
« webhook seul » ne marcherait donc pas en démonstration, alors que le polling marche partout.

## Ce que le prototype ne prouve pas (à dire avant qu'on te le demande)

- **Les latences sont locales.** Sur un vrai service, il faut ajouter le réseau. Les rapports entre
  stratégies restent valables, pas les valeurs absolues.
- **L'URL publique n'est pas testée.** En local, le service simulé joint le récepteur directement.
  En vrai, il faut un serveur exposé ou un tunnel (ngrok, Cloudflare Tunnel).
- **Les vrais services n'ont pas tous des identifiants croissants.** Le curseur peut être un `historyId`,
  une date, un ETag ou un jeton de page. Chaque connecteur doit dire ce qu'est son curseur, et la clé
  unique reste nécessaire quand le curseur est imprécis (dates égales, par exemple).
- **Le comportement des webhooks varie.** Certains services réessaient une livraison échouée, d'autres non.
  Le service simulé ne réessaie jamais, c'est le cas le plus défavorable.
- **La table de déduplication grossit.** Il faudra une politique de purge, par exemple garder les
  identifiants antérieurs au curseur pendant N jours.
- **« Un seul workflow démarré » n'est pas « une seule réaction exécutée ».** Si une réaction échoue
  à mi-chemin, la relancer peut la rejouer. C'est le sujet de l'idempotence des réactions (ENG-RETRY),
  distinct de la détection.
- **La signature des webhooks n'est pas vérifiée.** En vrai, il faut vérifier la signature HMAC fournie
  par le service, sinon n'importe qui peut déclencher des workflows en postant sur l'URL.

## Trame de défense

1. **Besoin** : déclencher un workflow sans client ouvert, sans rater ni doubler un événement,
   y compris après un redémarrage.
2. **Alternatives** : polling, webhook, hybride.
3. **Critères** : latence, coût en quota, fiabilité (pertes, doublons), fonctionnement sans URL publique,
   complexité.
4. **Preuves** : ce prototype, expériences A, B et C.
5. **Décision** : hybride, avec le polling persisté comme base et une déduplication commune.
6. **Compromis acceptés** : une latence de l'ordre de l'intervalle de polling quand il n'y a pas de webhook,
   des appels d'API à vide, une table de déduplication à purger.
7. **Résultat observé** (jalon Final) : reproduire l'expérience C sur le vrai produit et un vrai service.
   On coupe le serveur, on crée un événement, on redémarre : il est traité une fois.
