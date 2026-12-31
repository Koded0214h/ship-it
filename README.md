# Ship 🚀

> Deploy your app to your own VPS with one command. Works with or without AI.

[![Downloads](https://img.shields.io/github/downloads/Koded0214h/ship-it/total)](https://github.com/Koded0214h/ship-it/releases)

📚 [Docs](docs/README.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

Ship is a CLI that takes your project from your laptop to a running app on a server you own. It detects your stack, generates a Dockerfile, a `docker-compose.yml` and an Nginx config, shows you every file, and only then deploys over SSH.

```bash
ship init              # detect your project and pick a server
ship deploy --dry-run  # see the exact files Ship would use
ship deploy            # build and start it on your VPS
```

![Ship connecting to a VPS, deploying a Flask app with the built-in templates, and the app answering](docs/assets/demo.gif)

<sub>A real `ship deploy --no-ai` of [`examples/python-flask`](examples/python-flask) (long build pauses shortened, server IP masked).</sub>

Tested on an [InterServer](https://www.interserver.net/) VPS.

> **Early software.** Ship is young: use a server dedicated to your app. **If you used `v0.1.0`, upgrade now.** It could remove unrelated containers and uploaded your local `.env` to the server. Delete any `.env` left in `~/ship/<app>` on the server and rotate the secrets in it. Check your version with `ship --version`. See the [v0.1.0 upgrade guide](docs/upgrading.md) for the full checklist.

**Not supported yet:** HTTPS, CI/CD generation, installing Docker for you, rollbacks, and more than one app per server.

---

## Why Ship?

Putting an app on a VPS usually means hand-writing and debugging:

* A Dockerfile
* A Docker Compose file
* A reverse proxy config (Nginx)
* SSH and upload scripts
* Environment variables
* Health checks

Ship generates these for you, shows you the result, and runs the deploy. The server stays yours: no platform, no lock-in.

---

## AI optional

Ship has two ways to build a deployment plan, and you never need an API key.

* **Built-in templates.** With no API key, Ship generates the Dockerfile, Compose file and Nginx config from the framework and dependencies it detects. This path is deterministic, and CI builds and runs it against the 14 example apps in [`examples/`](examples/).
* **AI provider.** With a key for Claude, OpenAI or Gemini, you describe what you want (for example, "Django with Postgres and Redis") and the provider writes the plan.

You can switch between them:

* `ship deploy --no-ai` uses the templates for one run, even when a provider is configured.
* If the provider fails, Ship offers to finish the deploy with the templates.
* `ship config` lets you add or remove a provider at any time.

Either way, the plan is labelled **AI-generated** or **built-in template**, and you see the exact files before anything touches the server.

> The template path doesn't read your written description (`--describe`). It works from what Ship detects in your project.

---

## Features

* 🔍 Project detection for Node, Python, Go, Rust, Java, Ruby and PHP
* 🐳 Dockerfile, Docker Compose and Nginx generation
* 🤖 Optional AI planning with Claude, OpenAI or Gemini
* 👀 `--dry-run` to see the plan and files without connecting
* 🛡️ Deploys only touch your app's own containers, and images are built before running containers are replaced
* ❌ Failed builds and crashing apps are reported as failures, with a non-zero exit code
* 🔑 SSH host keys verified against `known_hosts`
* 🔐 Passphrase-protected keys and `ssh-agent` supported
* 🙈 `.env` files and private keys are never uploaded; extra files can be excluded with `.shipignore`
* 🩺 `ship doctor` checks your config, SSH, AI key, DNS, Docker, disk space and app containers
* 📜 `ship status` and `ship logs` (including build output) for the deployed app
* 🔌 `app.public_port` to serve on a port other than 80

---

## How it works

```text
           Your project
                │
                ▼
      Ship detects your stack
                │
        ┌───────┴────────┐
        ▼                ▼
   AI provider      Built-in templates
  (if configured)    (no key, --no-ai,
        │             or AI fails)
        └───────┬────────┘
                ▼
     Deployment plan + exact files
                │
                ▼
     You review and confirm
                │
                ▼
   Ship uploads and builds over SSH,
   then starts your app with Docker
   Compose and Nginx on your VPS
```

Your SSH keys and server credentials never leave your machine. When you use an AI provider, it receives only the project information needed to write the plan. Every server operation runs from the CLI on your machine.

---

## Requirements

* An Ubuntu VPS with **Docker and Docker Compose v2 already installed**
* SSH access with a key
* Optional: an API key for Claude, OpenAI or Gemini

---

## Installation

**Homebrew** (macOS/Linux)

```bash
brew install Koded0214h/tap/ship
```

**Install script** (macOS/Linux)

```bash
curl -fsSL https://raw.githubusercontent.com/Koded0214h/ship-it/main/install.sh | sh
```

The script checks the download against the release checksums before installing. It installs to `/usr/local/bin`, or to `~/.local/bin` when it can't write there. Set `SHIP_VERSION=v0.2.0` to pin a version, or `SHIP_INSTALL_DIR` to choose the directory.

**Go install**

```bash
go install github.com/Koded0214h/ship@latest
```

**Windows**: download the `windows_amd64.zip` from the [latest release](https://github.com/Koded0214h/ship-it/releases/latest).

> Already installed? `brew upgrade ship`, or run the install script again, then check `ship --version`.

For uninstall instructions, see [Getting Started](docs/getting-started.md#uninstall).

---

## Quick start

For tab completion, see [Shell completion](docs/getting-started.md#shell-completion).

```bash
ship init              # detect your project, choose a server, SSH key and (optionally) an AI provider
ship connect           # check the SSH connection and host key
ship deploy --dry-run  # see the plan and files without touching the server
ship deploy            # deploy
ship status            # see your app's containers
ship logs              # stream the app's logs
ship doctor            # diagnose problems
```

---

## Commands

| Command | What it does |
|---|---|
| `ship init` | Detects your project and writes `.ship/config.yaml` |
| `ship connect` | Tests the SSH connection and verifies the host key |
| `ship deploy` | Builds a plan, shows the files, asks, then deploys |
| `ship status` | Shows the containers of the deployed app |
| `ship logs` | Streams logs from the deployed app |
| `ship doctor` | Checks config, SSH, AI key, DNS, Docker, disk space and containers |
| `ship config` | Views and edits Ship's settings |

`ship deploy` flags:

| Flag | Meaning |
|---|---|
| `--dry-run` | Show the plan without connecting to the server or changing anything (with AI configured, the provider is still asked for the plan) |
| `--no-ai` | Use the built-in templates even if a provider is configured |
| `--describe "..."` | Give the AI provider your description instead of being asked |
| `-y`, `--yes` | Don't ask questions (for scripts) |

`ship logs` flags: `--service app`, `--tail 500`, `--no-follow`, `--build` (output of the last image build).

---

## Supported frameworks

Backend

* CI builds the apps in [`examples/`](examples/) and requests them over HTTP: Node (Express, pnpm, TypeScript build), Python (Flask, FastAPI, Django, Pipenv, pyproject), Go, Rust, Java (Maven), Ruby (Sinatra) and PHP.
* Other layouts and frameworks (for example Next.js, NestJS, Rails, Gradle) are detected but not tested. You can always keep your own Dockerfile.

Infrastructure

* Docker
* Docker Compose
* PostgreSQL
* Redis
* Ubuntu VPS (Docker and Compose v2 already installed)

Ship deploys server-side applications to a VPS you own; it doesn't host anything itself. See the [Roadmap](#roadmap) for what's planned next.

---

## Philosophy

Ship is not another hosting provider.

It helps developers deploy applications to servers they already own.

You control:

* Your VPS
* Your SSH keys
* Your cloud provider
* Your AI provider, or none at all

Ship simply removes the repetitive DevOps work.

---

## Roadmap

### Shipped

* [x] Project detection
* [x] SSH connections with host-key verification
* [x] Dockerfile, Docker Compose and Nginx generation
* [x] Deployment execution
* [x] Built-in templates, no AI required (v0.2)
* [x] Safe, scoped deploys with honest failure reporting (v0.2)

### v0.3

* [ ] [Automatic HTTPS](https://github.com/Koded0214h/ship-it/issues/16)
* [ ] Working CI/CD generation
* [ ] [Rollbacks](https://github.com/Koded0214h/ship-it/issues/2)
* [ ] [Deployment history](https://github.com/Koded0214h/ship-it/issues/3)
* [ ] [Interactive deployment plan editing](https://github.com/Koded0214h/ship-it/issues/4)
* [ ] [Environment variable management](https://github.com/Koded0214h/ship-it/issues/5)

### v0.4

* [ ] [Monitoring integrations](https://github.com/Koded0214h/ship-it/issues/6)
* [ ] [Automatic backups](https://github.com/Koded0214h/ship-it/issues/7)
* [ ] [Multi-server deployments](https://github.com/Koded0214h/ship-it/issues/8)
* [ ] [Background workers & cron jobs](https://github.com/Koded0214h/ship-it/issues/9)
* [ ] [Plugin system](https://github.com/Koded0214h/ship-it/issues/10)

See the [open issues](https://github.com/Koded0214h/ship-it/issues) for the full backlog, including smaller bugs and cleanup tasks.

---

## Security

* Your SSH keys and server credentials are never sent to any external service.
* SSH host keys are checked against `known_hosts`. New servers must be confirmed, and changed keys are refused.
* `.env` files and private keys are never uploaded or baked into images. An existing `.env` on the server is never overwritten.
* App name, domain, host, user and ports are validated before they're used in remote commands.
* Generated database passwords are random.
* AI providers receive only the project information needed to write the plan, never your local paths or credentials. Ship rejects plans that reach into the host (privileged containers, host networking, the Docker socket, host paths).

Found a vulnerability? Report it privately as described in [SECURITY.md](SECURITY.md).

---

## Contributing

Contributions, ideas, and bug reports are always welcome.

If you've ever thought:

> "Deploying this should be easier."

...you're exactly who Ship is for.

See [CONTRIBUTING.md](CONTRIBUTING.md) for dev setup and how to submit changes, and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) for community guidelines. Security issues should go through [SECURITY.md](SECURITY.md) instead of a public issue.

---

## License

MIT — see [LICENSE](LICENSE).

---

## Built With

* [cobra](https://github.com/spf13/cobra) — CLI framework
* [lipgloss](https://github.com/charmbracelet/lipgloss) — colors & styling
* [bubbles](https://github.com/charmbracelet/bubbles) — interactive components
* [bubbletea](https://github.com/charmbracelet/bubbletea) — terminal UI
* [huh](https://github.com/charmbracelet/huh) — prompts & forms
