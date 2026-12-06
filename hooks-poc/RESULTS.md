# Résultats du prototype : détection des événements

Généré par `experiment.py` le 2026-11-30 à 15:04. Service simulé en local, temps compressé : seuls les rapports entre stratégies comptent.

## A. Latence et coût

La même suite de 20 événements, espacés de 0,1 à 0,5 s, sur une fenêtre de 15 s.
La latence va de la création de l'événement chez le service au démarrage du workflow.

| Stratégie | Détectés | Latence moyenne | p95 | Max | Appels d'API | Appels / min |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Polling toutes les 0,5 s | 20/20 | 214 ms | 458 ms | 494 ms | 30 | 120 |
| Polling toutes les 2 s | 20/20 | 993 ms | 1757 ms | 1773 ms | 8 | 32 |
| Webhook seul | 20/20 | 2 ms | 2 ms | 3 ms | 0 | 0 |
| Hybride (webhook + rattrapage 5 s) | 20/20 | 2 ms | 3 ms | 4 ms | 3 | 12 |

Les appels du polling ont lieu même quand il ne se passe rien : ils se répètent pour chaque hook actif de chaque utilisateur, et sont décomptés du quota d'API du service.

## B. Webhooks livrés en double

30 événements, 30% des webhooks livrés deux fois.

| Moteur | Événements | Webhooks reçus | Workflows démarrés | Événements traités deux fois |
| --- | ---: | ---: | ---: | ---: |
| Sans déduplication | 30 | 38 | 38 | 8 |
| Avec clé unique (hook, événement) | 30 | 38 | 30 | 0 |

## C. Redémarrage du moteur

9 événements au total : 3 avant l'arrêt, **4 pendant que le moteur est arrêté**, 2 après le redémarrage. Attendu : chaque événement démarre exactement un workflow.

| Stratégie | Traités une fois | Manqués | Traités deux fois | Webhooks perdus | Rattrapage après redémarrage |
| --- | ---: | --- | --- | ---: | ---: |
| Polling, curseur persisté en base + clé unique | 9/9 | aucun | aucun | 0 | 0,0 s |
| Polling, curseur en mémoire qui repart de 0 | 6/9 | aucun | n°1, n°2, n°3 | 0 | 0,0 s |
| Polling, curseur en mémoire qui repart de « maintenant » | 5/9 | n°4, n°5, n°6, n°7 | aucun | 0 | — |
| Webhook seul + clé unique | 5/9 | n°4, n°5, n°6, n°7 | aucun | 4 | — |
| Hybride (webhook + rattrapage 1 s) + clé unique | 9/9 | aucun | aucun | 4 | 0,0 s |
