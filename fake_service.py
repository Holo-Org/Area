"""Service tiers simulé.

Il joue le rôle d'un service réel (messagerie, forge, stockage...) et offre les
deux moyens de détecter un événement :

- une API de lecture paginée `GET /events?after=<id>` pour le polling ;
- des webhooks envoyés en `POST` vers les URL abonnées.

Il reproduit volontairement les défauts du monde réel qui comptent pour la
décision :

- chaque appel d'API est compté (quota) ;
- un webhook peut être livré en double (livraison « au moins une fois ») ;
- un webhook envoyé pendant que le récepteur est arrêté est perdu (pas de
  nouvel essai). Le comportement réel varie selon les services : à vérifier
  service par service.
"""

import json
import random
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse


class FakeService:
    def __init__(self, dup_rate=0.0, seed=42):
        self.events = []
        self.subscribers = []
        self.api_calls = 0
        self.webhooks_delivered = 0
        self.webhooks_failed = 0
        self.dup_rate = dup_rate
        self.rng = random.Random(seed)
        self.lock = threading.Lock()
        self._deliveries = []
        self.server = ThreadingHTTPServer(("127.0.0.1", 0), self._handler())
        self.url = f"http://127.0.0.1:{self.server.server_address[1]}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    # --- Côté « monde réel » : quelque chose se produit dans le service ---

    def emit(self, payload):
        with self.lock:
            event = {
                "id": len(self.events) + 1,
                "created_at": time.time(),
                "payload": payload,
            }
            self.events.append(event)
            subscribers = list(self.subscribers)
            copies = 2 if self.rng.random() < self.dup_rate else 1
        for url in subscribers:
            t = threading.Thread(target=self._deliver, args=(url, event, copies))
            t.start()
            self._deliveries.append(t)
        return event

    def subscribe(self, url):
        with self.lock:
            self.subscribers.append(url)

    def _deliver(self, url, event, copies):
        body = json.dumps(event).encode()
        for _ in range(copies):
            request = urllib.request.Request(
                url,
                data=body,
                method="POST",
                headers={
                    "Content-Type": "application/json",
                    "X-Event-Id": str(event["id"]),
                },
            )
            try:
                urllib.request.urlopen(request, timeout=2).read()
                with self.lock:
                    self.webhooks_delivered += 1
            except Exception:
                with self.lock:
                    self.webhooks_failed += 1

    def flush(self):
        """Attend que tous les webhooks en vol soient livrés ou perdus."""
        for t in self._deliveries:
            t.join()
        self._deliveries.clear()

    # --- API de lecture, utilisée par le polling ---

    def list_events(self, after, limit):
        with self.lock:
            self.api_calls += 1
            return [e for e in self.events if e["id"] > after][:limit]

    def stop(self):
        self.flush()
        self.server.shutdown()
        self.server.server_close()

    def _handler(self):
        service = self

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):
                url = urlparse(self.path)
                if url.path != "/events":
                    self.send_error(404)
                    return
                query = parse_qs(url.query)
                after = int(query.get("after", ["0"])[0])
                limit = int(query.get("limit", ["50"])[0])
                body = json.dumps({"events": service.list_events(after, limit)}).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, *args):
                pass

        return Handler
