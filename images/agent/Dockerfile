# The agent layer (ADR 0016): everything a workspace needs to host Bree's agent,
# self-contained under /opt/bree so it can be merged onto any environment's
# image without touching the environment's own files. Environments need a glibc
# base (Debian, Ubuntu and the like) for this Node binary.
FROM node:22-bookworm-slim AS build

ARG CLAUDE_CODE_VERSION=2.1.332
ARG CLAUDE_ACP_VERSION=0.113.0
ARG CODEX_ACP_VERSION=2.12.1
ARG CODEX_VERSION=0.172.0

ENV npm_config_prefix=/opt/bree
RUN mkdir -p /opt/bree/bin && cp /usr/local/bin/node /opt/bree/bin/node
RUN npm install -g --omit=dev \
      "@anthropic-ai/claude-code@${CLAUDE_CODE_VERSION}" \
      "@agentclientprotocol/claude-agent-acp@${CLAUDE_ACP_VERSION}" \
      "@agentclientprotocol/codex-acp@${CODEX_ACP_VERSION}" \
      "@openai/codex@${CODEX_VERSION}" \
  && npm cache clean --force
COPY .build/bree-runner.tgz /tmp/bree-runner.tgz
RUN npm install -g --omit=dev /tmp/bree-runner.tgz && npm cache clean --force

COPY claude-settings.json /opt/bree/home/.claude/settings.json
COPY codex-config.toml /opt/bree/home/.codex/config.toml
RUN mkdir -p /opt/bree/state /opt/bree/home \
  && test -x /opt/bree/bin/bree-runner && test -x /opt/bree/bin/claude-agent-acp

FROM scratch
COPY --from=build /opt/bree /opt/bree
