# bree-substrate

Where Bree's agents run: the [Agent Substrate](https://github.com/agent-substrate/substrate)
setup Bree depends on, and the images its sandboxes run.

It's part of [Bree](https://github.com/breehq/bree). The vision, architecture
and decisions live in the home repo, and this repo is cloned into it as
`substrate/` by `bin/bootstrap`.

## Why Agent Substrate

Agent Substrate is an open-source runtime for sandboxed agents on Kubernetes.
Bree uses it for three things it would otherwise have to build:

- **Isolation.** Every agent runs in its own sandbox (an *actor*), under
  gVisor by default or in a microVM where nodes have KVM.
- **Durable, cheap sandboxes.** An idle actor is checkpointed, memory and
  processes included, to object storage, and resumes on any free worker when
  there's work. Measured in
  [spike 0003](https://github.com/breehq/bree/blob/main/docs/spikes/0003-resume-vs-size.md):
  a resume on the same node takes 0.1 to 0.3 seconds, from idle to 4 GB,
  because restore is lazy. On another node, the snapshot downloads first.
- **A boundary for credentials.** Every connection a sandbox makes leaves
  through Substrate's egress gateway, which denies by default, intercepts TLS
  for the hosts its policy names, and adds credentials it gets from
  [`bree-egress`](https://github.com/breehq/bree-egress). The sandbox never
  holds one ([ADRs 0003](https://github.com/breehq/bree/blob/main/docs/decisions/0003-credentials-never-in-sandbox.md),
  [0006](https://github.com/breehq/bree/blob/main/docs/decisions/0006-substrate-router-and-egress.md)).

Only [`bree-core`](https://github.com/breehq/bree-core) talks to Substrate's
API. It gives each organization its own atespace, writes each actor's egress
policy, and reaches each sandbox's runner inbound, through Substrate's router.
How Bree integrates with Substrate, checked against its source, is in the home
repo's [reference/substrate.md](https://github.com/breehq/bree/blob/main/docs/reference/substrate.md).

## What's here

| Path | What it is |
|---|---|
| `images/agent` | **The agent layer**, everything a workspace needs to host Bree's agent, under `/opt/bree`: Node, the [runner](https://github.com/breehq/bree-runner), Claude Code, Codex and their ACP adapters. It's self-contained, so [`bree-builder`](https://github.com/breehq/bree-builder) merges it onto any environment's image without touching the environment's own files. |
| `images/sandbox` | The generic sandbox: the same runner and harnesses on Debian, with common tools. Front agents run in it, and so do tasks in repositories that define no environment. |
| `dev/workerpool.yaml` | A worker pool for the local cluster, for gVisor or microVMs. |
| `dev/sandbox-template.yaml` | The sandbox spec: an actor template the core copies into each organization's atespace (ADR 0012). It mounts Substrate's trust bundle, so tools trust the egress gateway's interception. |
| `bin/dev-deploy` | Builds the images, pushes them to the cluster's registry, and deploys the worker pool and spec. The home repo's `bin/dev up` runs it. |
| `bench/` | Benchmarks: suspend and resume time against sandbox size (`bench/run`, `bench/matrix`), and real model turns. |

The harness versions are pinned in the Dockerfiles and move together.
The images configure each harness for egress through Bree: Codex, for
example, uses a custom provider, because its built-in one insists on
WebSocket, which the egress gateway refuses.

## Development

```bash
bin/dev-deploy           # gVisor
bin/dev-deploy microvm   # microVMs, on nodes with KVM
```

It needs the home repo's local cluster (`bin/dev up`), Docker, kubectl, Node,
Python 3 and yq. Read [AGENTS.md](AGENTS.md) before changing anything.

## License

[PolyForm Shield 1.0.0](LICENSE.md): you may use, change and run Bree for
any purpose except providing a product that competes with it.
