{ buildGoModule }:
buildGoModule (finalAttrs: {
  pname = "area-server";
  version = "0.1.0";

  src = ../server;

  vendorHash = "sha256-lqQ9r1DajmrcGtV9D/6bDGD8JksMRYye6vXKbbTLB88=";

  ldflags = [ "-X main.version=${finalAttrs.version}" ];

  postInstall = ''
    mv $out/bin/server $out/bin/area-server
  '';

  meta = {
    description = "The AREA server: its GraphQL API and GraphiQL";
    mainProgram = "area-server";
  };
})
