# Contributing to Ship

Thanks for your interest in contributing. Ship is early-stage, and there's a lot of room to help — from fixing bugs to shaping how AI-generated deployments should behave.

## Ground rules

- Be respectful — see [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
- Open an issue before starting large or breaking changes, so we can align on direction before you invest time.
- Small fixes (typos, docs, small bugs) can go straight to a PR.

## Project layout

```
cmd/            Cobra CLI commands (init, connect, deploy, doctor, logs, config)
internal/ai/    AI provider clients (Anthropic, OpenAI, Gemini) + the deployment-plan prompt
internal/config/  Reads/writes the per-project .ship/config.yaml
internal/detector/  Framework & dependency detection for a project
internal/generator/ Turns an AI deployment plan into Dockerfile/Compose/Nginx/CI files
internal/ssh/       SSH connection + remote command execution
internal/sshkey/    SSH key generation/lookup
internal/ui/        Shared lipgloss/huh styling helpers
frontend/           Marketing site (React + Vite), not shipped in the CLI binary
```

## Development setup

**Requirements:** Go 1.26.11+ (see `go.mod`), and Node 18+ if you're working on `frontend/`.

```bash
git clone https://github.com/Koded0214h/ship-it.git
cd ship-it
go build -o ship .
./ship --help
```

To iterate quickly without rebuilding:

```bash
go run . <command>
```

`ship init` will prompt for an AI provider and API key, writing them to `.ship/config.yaml` inside whatever project directory you run it in. Any of Anthropic, OpenAI, or Gemini works — you only need a key for the provider you're testing against.

### Frontend (marketing site)

```bash
cd frontend
npm install
npm run dev
```

## Making changes

1. Fork the repo and create a branch off `main`, named `<type>/<short-description>` — e.g. `fix/nginx-ssl-fallback`, `feat/shipignore-support`, `docs/config-schema`. Common types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`.
2. Keep PRs focused — one logical change per PR is easier to review than a bundle of unrelated fixes.
3. Run `go build ./...`, `go vet ./...` and `go test ./...` before opening a PR. If you touched `frontend/`, run `npm run lint` and `npm run build` there too.
4. Write a clear PR description: what changed and why, not just what. Follow the PR template — it asks for a linked issue, a summary, and how you tested it.
5. Link the issue your PR addresses. PRs that don't address an open issue (or a clearly-scoped bug you found) may be asked to open one first, so we can agree on direction before reviewing the code.
6. Open the PR against `main` — direct pushes to `main` aren't allowed, and CI must pass before it can merge.

Add tests with non-trivial logic. No server is needed: `internal/deploy` has a fake `Remote`, and `internal/ssh/sshtest` runs an in-process SSH server. The nginx syntax test runs when `nginx` and `openssl` are installed. PRs that only add coverage (issues labeled `testing`) are very welcome.

## AI-assisted contributions

You're welcome to use AI tools (Copilot, Claude, ChatGPT, agents) to help write a contribution. You are still the author, and you're responsible for every line, so the same bar applies as for any PR:

- **Understand and stand behind the change.** Be ready to explain any part of it and to answer review comments yourself. A reply that just pastes a model's output isn't an answer.
- **Only claim what you actually did.** If the PR says you ran the tests, deployed to a server or tried the commands, you did. If you couldn't, say so; that's fine. A check that wasn't run is better than one claimed falsely.
- **Check facts against the code.** Commands, flags, file paths and behaviour you describe must match the repository as it is now. AI tools often invent flags or describe how they expect things to work. For docs, run the commands you document wherever you can.
- **Say that you used AI.** One line in the PR description is enough, e.g. "Drafted with an AI assistant, reviewed and tested by me." It helps reviewers know where to look harder.
- **One person, one PR per issue.** Before starting, check whether someone has already opened a PR for the issue. If you want to take an issue, comment on it first.
- **No automated PR submission.** Bots or agents that open PRs across many repositories, or many PRs here, without a person reviewing each one, will be closed without review, and repeat accounts may be blocked.

PRs that don't meet this bar may be closed with a short explanation, even when the change itself is small.

## Maintainers and merging

Anyone can open a PR. Right now, [@Koded0214h](https://github.com/Koded0214h) is the sole maintainer and the only person who merges to `main`. `main` is protected: no direct pushes, PRs required, CI must pass before merge.

A PR is expected to be rejected or sent back for changes if it:

- doesn't address an open issue (open one first for anything non-trivial),
- lacks tests for new non-trivial logic where tests are reasonably expected,
- introduces a breaking change without prior discussion in an issue,
- is poorly documented (unclear PR description, no comments on non-obvious logic),
- bundles unrelated changes together,
- doesn't meet the [AI-assisted contributions](#ai-assisted-contributions) bar (for example, claims testing that wasn't done, or documents flags that don't exist).

**Becoming a maintainer:** there's no formal process yet, given the project's size — it'll happen organically as contributors show sustained, trustworthy involvement (multiple merged PRs, thoughtful issue triage/review). If you're interested, say so in an issue or PR discussion.

## Where to focus

Good first areas:

- Framework/dependency detection (`internal/detector`) — more languages and frameworks recognized correctly.
- Generated Dockerfile/Compose/Nginx quality (`internal/generator`, and the system prompt in `internal/ai/provider.go`).
- CLI UX and error messages (`internal/ui`, `cmd/`).
- Docs and examples.

Check open issues, especially any labeled `good first issue` or `help wanted`.

## Reporting bugs

Open a GitHub issue with:

- What you ran (command + relevant flags)
- What you expected vs. what happened
- Your OS/arch and `ship --version`
- Relevant output (redact secrets, hostnames, and API keys)

For security vulnerabilities, see [SECURITY.md](SECURITY.md) — please don't open a public issue.

## Commit messages

No strict format is enforced, but a short, descriptive summary line (`fix: handle missing Dockerfile port`, `feat: detect Bun projects`) makes history easier to scan.
