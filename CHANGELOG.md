# Changelog

All notable changes to this project are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- `ship` on its own now shows a welcome screen with the next command to run.
- `ship deploy` shows its steps live, with timings and the end of the build output, as a freighter loads a container for each step on its way to your server. Ctrl+O shows more output, Ctrl+C stops cleanly, and a second Ctrl+C leaves at once.

### Changed
- Every command and prompt has a new look, and adapts to light and dark terminals. When output is piped or runs in CI, Ship still prints plain lines.
- `ship status` marks which containers are running.

### Fixed
- `ship init` showed only "Skip" when asking for an AI provider; Claude, OpenAI and Gemini were scrolled out of view.
- The nginx, postgres and redis containers are now named `<app>-nginx`, `<app>-postgres` and `<app>-redis`, and deploy renames any `container_name` in a plan the same way, so two apps on one server no longer collide on container names. The second app still needs its own `app.public_port`, because both would otherwise publish host port 80.

## [0.2.0] - 2026-11-29

**Upgrade from 0.1.0.** 0.1.0 can remove unrelated containers and overwrite production secrets.

### Known limitations
- No HTTPS, CI/CD generation or rollback.
- A redeploy can briefly answer 502 while containers are replaced.
- One app per server is the supported setup.
- Only a small Python app has been deployed to a real server. Postgres, Redis, workers and AI-generated plans have not.

### Security
- Built with Go 1.26.11 and updated modules, fixing known vulnerabilities in the standard library, `golang.org/x/crypto`, `x/net` and others.
- SSH host keys are verified against `known_hosts`; new servers must be confirmed and changed keys are refused.
- `.env` files and private keys are no longer uploaded or baked into images. `v0.1.0` uploaded them; remove any left in `~/ship/<app>` and rotate what was exposed.
- App name, domain, host, user and ports are validated before being used in remote commands.
- Generated database passwords are random instead of `changeme`.
- The local project path is no longer sent to AI providers.

### Fixed
- Generated Dockerfiles for Node (npm, pnpm, build step), Python (Flask, FastAPI, Django, Pipenv, pyproject), Go (including `cmd/`), Rust, Java Maven, Ruby and PHP now build and serve the apps in `examples/`. Before, only a flat Go app did.
- Deploys no longer stop and remove every container on the server, or prune the build cache.
- A failed build or crashing app is reported as a failure, with a non-zero exit code.
- Images are built before running containers are replaced.
- `app.port` is now used; deploys run from the project root.
- An existing server `.env` and SSH key are never overwritten.
- Generated Nginx no longer answers the app's `/health` routes.
- Detection of capitalised Python requirements, Node `pg`, Rails `bullet` and non-Postgres database URLs.

### Changed
- Deploy shows the exact files before asking for confirmation, and rejects plans that reach into the host.
- Docker with Compose v2 must already be installed.
- Existing app names with spaces or other special characters are now rejected.
- The install script finds the latest release without the rate-limited GitHub API.
- Links point to the renamed `Koded0214h/ship-it` repository. The Go module path is unchanged.

### Removed
- GitHub Actions workflow generation, which did not work.
- HTTPS options and claims, until certificate issuance exists.

### Added
- `ship deploy --no-ai`, and an offer to use the template when the AI provider fails.
- `ship deploy --dry-run`, `--yes` and `--describe`.
- ssh-agent and passphrase-protected keys.
- `.shipignore`.
- `ship doctor` checks DNS against the server, disk space and container state.
- `ship init` accepts an `~/.ssh/config` alias and a typed key path.
- `app.public_port`, to run beside a server already using port 80. The app container no longer publishes a host port.
- `ship status`, and `ship logs --tail/--service/--no-follow/--build`.
- The install script verifies release checksums, accepts `SHIP_VERSION` to pin a version, and falls back to `~/.local/bin` when `/usr/local/bin` isn't writable.
- Deterministic fallback for language/framework detection when no AI provider is configured.
- Open-source project scaffolding: `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, issue/PR templates.

## [0.1.0] - 2026-06-29

Initial public release.

### Added
- `ship init` — detect the project's language/framework and scaffold a deployment config.
- `ship deploy` — AI-generated deployment plan (Dockerfile, docker-compose, nginx config) executed over SSH.
- `ship doctor` — one-shot health check against the deployed app.
- Support for multiple AI providers.
- Domain + optional SSL configuration in `.ship/config.yaml`.

[Unreleased]: https://github.com/Koded0214h/ship-it/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/Koded0214h/ship-it/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/Koded0214h/ship-it/releases/tag/v0.1.0
