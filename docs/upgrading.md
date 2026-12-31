# Upgrading from Ship v0.1.0

`v0.1.0` could remove unrelated containers and upload your local `.env` to the server. `v0.2.0` fixes both behaviours. If you used `v0.1.0`, work through these steps before your next deploy.

## 1. Upgrade the CLI

Use the same method you installed with, then confirm the version:

```sh
brew upgrade ship                       # Homebrew
curl -fsSL https://raw.githubusercontent.com/Koded0214h/ship-it/main/install.sh | sh   # install script
go install github.com/Koded0214h/ship@latest
ship --version                          # should print 0.2.0 or newer
```

Windows users: download the latest `windows_amd64.zip` from the [releases page](https://github.com/Koded0214h/ship-it/releases/latest) and replace the old binary.

## 2. Remove files v0.1.0 uploaded

On the server, look inside each `~/ship/<app>` directory for a `.env` file and SSH keys that `v0.1.0` copied there. Delete anything you did not place there yourself. `v0.2.0` no longer uploads `.env` files or private keys, and it will not overwrite an existing server `.env` or SSH key.

## 3. Rotate exposed secrets

Treat every secret that was in an uploaded `.env` as exposed: rotate database passwords, API keys and tokens. `v0.2.0` also generates random database passwords instead of `changeme`.

## 4. Check for containers removed by an old deploy

`v0.1.0` could stop and remove every container on the server, including ones belonging to other apps. Run `docker ps -a` on the server to see what's left. Containers that `v0.1.0` removed won't appear; bring those apps back with their own `docker compose up -d`, or however you deployed them. Data in named volumes is kept unless it was pruned.

`v0.2.0` builds images first and replaces only the app's own running containers.

## 5. Behaviour changes to expect

- Docker Engine and Compose v2 must already be installed on the server; Ship does not install them.
- HTTPS options were removed — HTTPS generation is not supported yet.
- SSH host keys are verified against `known_hosts`. Run `ship connect` once first to confirm the new server key; a changed key is refused.
- App names with spaces or other special characters are now rejected, and deploys show the exact file plan before asking for confirmation.

For the full list of fixes, see the [0.2.0 entry in CHANGELOG.md](../CHANGELOG.md). For a fresh setup, follow [Getting Started](getting-started.md).
