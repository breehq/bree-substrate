FROM node:22-bookworm-slim

RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates curl git jq less procps python3 ripgrep \
  && rm -rf /var/lib/apt/lists/*

ARG CLAUDE_CODE_VERSION=2.1.325
ARG CLAUDE_ACP_VERSION=0.107.0
ARG CODEX_ACP_VERSION=2.6.0
ARG CODEX_VERSION=0.166.0
RUN npm install -g --omit=dev \
      "@anthropic-ai/claude-code@${CLAUDE_CODE_VERSION}" \
      "@agentclientprotocol/claude-agent-acp@${CLAUDE_ACP_VERSION}" \
      "@agentclientprotocol/codex-acp@${CODEX_ACP_VERSION}" \
      "@openai/codex@${CODEX_VERSION}" \
  && npm cache clean --force

# The egress gateway dials the destination the sandbox chose and has no IPv6 route on IPv4-only clusters.
RUN echo 'precedence ::ffff:0:0/96 100' >> /etc/gai.conf

RUN useradd --create-home --uid 1001 --shell /bin/bash bree \
  && mkdir -p /workspace && chown bree /workspace

COPY --chown=bree claude-settings.json /home/bree/.claude/settings.json
COPY --chown=bree codex-config.toml /home/bree/.codex/config.toml
COPY .build/bree-runner.tgz /tmp/bree-runner.tgz
RUN npm install -g --omit=dev /tmp/bree-runner.tgz && rm /tmp/bree-runner.tgz && npm cache clean --force
RUN install -d -o bree /home/bree/.bree-runner

# The egress trust bundle is mounted at /run/ate (systemInfo volume); it includes the system roots.
ENV HOME=/home/bree \
    NODE_EXTRA_CA_CERTS=/run/ate/trust-bundle.pem \
    CODEX_CA_CERTIFICATE=/run/ate/trust-bundle.pem \
    GIT_SSL_CAINFO=/run/ate/trust-bundle.pem \
    SSL_CERT_FILE=/run/ate/trust-bundle.pem \
    CURL_CA_BUNDLE=/run/ate/trust-bundle.pem \
    ANTHROPIC_API_KEY=placeholder \
    OPENAI_API_KEY=placeholder \
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 \
    CLAUDE_CODE_DISABLE_OFFICIAL_MARKETPLACE_AUTOINSTALL=1 \
    ENABLE_CLAUDEAI_MCP_SERVERS=false \
    NODE_OPTIONS=--dns-result-order=ipv4first \
    DEFAULT_AUTH_REQUEST='{"methodId":"api-key"}' \
    BREE_STATE_DIR=/home/bree/.bree-runner \
    BREE_ACTOR_METADATA_DIR=/run/ate/actor

USER bree
WORKDIR /workspace
CMD ["bree-runner"]
