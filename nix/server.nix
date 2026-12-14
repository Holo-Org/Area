{ buildGoModule, version }:
buildGoModule (finalAttrs: {
  pname = "area-server";
  inherit version;

  src = ../server;

  vendorHash = "sha256-fQKVWwyarVgTn5Gb53AFLNci4kxwMxj4QdOpdHruEiM=";

  ldflags = [ "-X main.version=${finalAttrs.version}" ];

  postInstall = ''
    mv $out/bin/server $out/bin/area-server
  '';

  meta = {
    description = "The AREA server: its GraphQL API and GraphiQL";
    mainProgram = "area-server";
  };
})
