# The edge: nginx serves the built web client and forwards the API to the server,
# so both answer on one origin and no CORS header is ever needed.
#
# `site` is the server block's body without its `listen`, and expects an
# upstream named `area_api`, so that a NixOS module can serve the same site
# behind its own listeners and upstream.
{
  lib,
  writeTextFile,
  nginx,
  web,
  listen ? "127.0.0.1:8080",
  api ? "127.0.0.1:8081",
}:
let
  # Every path the server answers. Any other path is the client's, and an
  # unknown one gets index.html, so a server route missing here fails silently.
  routes = [
    "/graphql"
    "/csp-reports"
    "/health"
  ];

  policy = lib.concatStringsSep "; " [
    "default-src 'none'"
    "script-src 'self'"
    "style-src 'self'"
    "img-src 'self' data:"
    "connect-src 'self'"
    "base-uri 'none'"
    "form-action 'self'"
    "frame-ancestors 'none'"
    "report-uri /csp-reports"
  ];

  # A location with an add_header of its own inherits none from its server
  # block, so every location that sets one repeats these.
  commonHeaders = ''
    add_header X-Content-Type-Options "nosniff" always;
    add_header Referrer-Policy "no-referrer" always;
  '';

  proxy = route: ''
    location = ${route} {
      proxy_pass http://area_api;
      proxy_http_version 1.1;
      proxy_set_header Host $host;
      proxy_set_header X-Forwarded-For $remote_addr;
      proxy_set_header X-Forwarded-Proto $scheme;
    }
  '';

  site = ''
    root ${web};

    location / {
      try_files $uri /index.html;
      ${commonHeaders}
      add_header Cache-Control "no-cache" always;
      add_header Content-Security-Policy-Report-Only "${policy}" always;
      add_header X-Frame-Options "DENY" always;
    }

    location /assets/ {
      try_files $uri =404;
      ${commonHeaders}
      add_header Cache-Control "public, max-age=31536000, immutable" always;
    }

    ${lib.concatMapStrings proxy routes}
  '';
in
writeTextFile {
  name = "area-edge.conf";
  text = ''
    daemon off;
    pid nginx.pid;
    error_log stderr;
    events {}

    http {
      include ${nginx}/conf/mime.types;
      default_type application/octet-stream;
      access_log /dev/stdout;
      server_tokens off;
      sendfile on;
      charset utf-8;
      charset_types text/css application/javascript image/svg+xml;
      gzip on;
      gzip_types text/css application/javascript image/svg+xml;

      client_body_temp_path client_body;
      proxy_temp_path proxy;
      fastcgi_temp_path fastcgi;
      uwsgi_temp_path uwsgi;
      scgi_temp_path scgi;

      upstream area_api {
        server ${api};
      }

      server {
        listen ${listen};
        ${site}
      }
    }
  '';
  derivationArgs.passthru = { inherit routes site; };
}
