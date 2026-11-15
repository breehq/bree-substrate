# AGENTS.md: bree-substrate

The platform agent sessions run on: Agent Substrate on Kubernetes, and the sandbox images.

## Read first

This repo is one project of Bree. The rules that apply to every Bree repo are in the home repo:

- `../AGENTS.md` when this repo is checked out inside the home repo, or [benjaminwood/bree/AGENTS.md](https://github.com/benjaminwood/bree/blob/main/AGENTS.md)
- [docs/architecture.md](https://github.com/benjaminwood/bree/blob/main/docs/architecture.md) and [docs/decisions/](https://github.com/benjaminwood/bree/tree/main/docs/decisions)

## Scope

Agent Substrate deployment and configuration, worker pools, sandbox isolation and network policy (all egress through bree-egress), and the sandbox images: base tools, the Claude Code and Codex CLIs with their ACP adapters, the bree-runner release and the egress CA.

Cloud foundations (clusters, accounts, DNS) belong in bree-infra, not here.

## Status

No code yet.
