# PROTOTYPE helper for Nushell users. Asks for the client IDs and secrets
# (the secrets are not echoed), gives them to the server's environment only,
# and runs the server. Nothing is written to a file or kept in your session.
# Press Enter at a prompt to skip a provider.
def main [] {
  with-env {
    GOOGLE_CLIENT_ID: (input "Google client ID: ")
    GOOGLE_CLIENT_SECRET: (input -s "Google client secret: ")
    GITLAB_CLIENT_ID: (input "GitLab application ID: ")
    GITLAB_CLIENT_SECRET: (input -s "GitLab secret: ")
  } {
    cd server
    ^nix shell "nixpkgs#go" -c go run .
  }
}
