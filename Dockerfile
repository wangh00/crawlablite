# Releases use a fixed environment, never the previous application image.
ARG NODE_RUNTIME_IMAGE=node@sha256:efd0ab5780c2d9ab1f0f869571a00d5edb17793bff4cce4a2792e3eb0ffc7562
ARG RUNTIME_ENV_IMAGE=crawlablite-runtime-environment

FROM ${NODE_RUNTIME_IMAGE} AS frontend-build
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.25-bookworm@sha256:c268a04d59aea0b180ed9946a658cfab9e7b3391dc90eed6e4969ccff98c851f AS backend-build
WORKDIR /src
ENV GOPROXY=https://proxy.golang.org,direct
COPY go.work go.work.sum ./
COPY backend/ backend/
COPY core/ core/
COPY db/ db/
COPY fs/ fs/
COPY grpc/ grpc/
COPY template-parser/ template-parser/
COPY trace/ trace/
COPY vcs/ vcs/
ARG GO_BUILD_PARALLELISM=2
ARG GO_BUILD_GOMEMLIMIT=768MiB
RUN --mount=type=cache,id=crawlablite-gomod,target=/go/pkg/mod \
    --mount=type=cache,id=crawlablite-gobuild,target=/root/.cache/go-build \
    GOMEMLIMIT=${GO_BUILD_GOMEMLIMIT} CGO_ENABLED=1 go build -p ${GO_BUILD_PARALLELISM} -trimpath -o /out/crawlablite ./backend

# This stage contains only OS/language dependencies and SDK wheels.
FROM ${NODE_RUNTIME_IMAGE} AS crawlablite-runtime-environment
RUN apt-get update && apt-get install -y --no-install-recommends python3 python3-venv nginx ca-certificates cifs-utils util-linux \
    && python3 -m venv /opt/crawlablite/venv \
    && apt-get clean && rm -rf /var/lib/apt/lists/*
ENV PATH="/opt/crawlablite/venv/bin:${PATH}" PYTHONUNBUFFERED=1
COPY sdk/python/ /tmp/crawlablite-sdk/
COPY tools/yearbook/requirements.txt /tmp/crawlablite-tool-requirements.txt
RUN python -m pip install --no-cache-dir /tmp/crawlablite-sdk \
    && python -m pip wheel --no-cache-dir --wheel-dir /opt/crawlablite/wheels /tmp/crawlablite-sdk \
    && python3 -m venv /opt/crawlablite/tools-venv \
    && /opt/crawlablite/tools-venv/bin/python -m pip install --no-cache-dir -r /tmp/crawlablite-tool-requirements.txt \
    && rm -rf /tmp/crawlablite-sdk /tmp/crawlablite-tool-requirements.txt /root/.cache/pip
LABEL org.crawlablite.runtime-environment="1"

# Assemble the public Skill resources without adding one runtime layer per file.
FROM scratch AS skill-resources
COPY skills/crawlablite-control/SKILL.md /skills/crawlablite-control/SKILL.md
COPY skills/crawlablite-control/scripts/client.py /skills/crawlablite-control/scripts/client.py
COPY skills/crawlablite-adapt/SKILL.md /skills/crawlablite-adapt/SKILL.md
COPY skills/crawlablite-adapt/agents/openai.yaml /skills/crawlablite-adapt/agents/openai.yaml
COPY skills/crawlablite-adapt/references/ /skills/crawlablite-adapt/references/

FROM ${RUNTIME_ENV_IMAGE} AS crawlablite-runtime-files
ARG APP_VERSION=0.2.33
ARG RUNTIME_ENV_REF=""
ARG RUNTIME_ENV_ID=""
LABEL org.opencontainers.image.title="crawlablite" org.opencontainers.image.version=${APP_VERSION} \
      org.crawlablite.runtime-environment.ref=${RUNTIME_ENV_REF} org.crawlablite.runtime-environment.id=${RUNTIME_ENV_ID}
# A derived application is not itself an environment base.
LABEL org.crawlablite.runtime-environment="0"
ENV PATH="/opt/crawlablite/venv/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin" PYTHONUNBUFFERED=1 \
    CRAWLABLITE_SKILL_PATH=/app/skills/crawlablite-control CRAWLABLITE_ADAPT_SKILL_PATH=/app/skills/crawlablite-adapt CRAWLABLITE_DOCKER=Y \
    CRAWLABLITE_WORKSPACE=/workspace CRAWLABLITE_LOG_PATH=/var/log/crawlablite \
    CRAWLABLITE_TOOLS_PYTHON=/opt/crawlablite/tools-venv/bin/python CRAWLABLITE_YEARBOOK_WORKER=/app/tools/yearbook/worker.py
WORKDIR /app/backend
# SMB tools belong to the fixed environment; prebuilt application builds stay offline.
# Docker follows destination symlinks for file bind mounts. Keep /etc/localtime
# independent so a host mount cannot overwrite /usr/share/zoneinfo/Etc/UTC.
RUN cp -L /etc/localtime /tmp/crawlablite-localtime \
    && rm /etc/localtime && mv /tmp/crawlablite-localtime /etc/localtime
COPY sdk/python/ /app/sdk/python/
COPY backend/conf/ /app/backend/conf/
COPY nginx/nginx.conf /etc/nginx/nginx.conf
COPY nginx/crawlablite.conf /etc/nginx/conf.d/crawlablite.conf
COPY --chmod=755 bin/ /app/bin/
COPY tools/ /app/tools/
COPY --from=skill-resources /skills/ /app/skills/
ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["/bin/bash", "/app/bin/docker-init.sh"]

FROM crawlablite-runtime-files AS runtime-prebuilt-binary
ARG FRONTEND_ASSET_DIR=deployment/frontend-0.2.33-20261203
ARG BACKEND_BINARY=deployment/backend-0.2.33-20261203/crawlablite-server
COPY --chmod=755 ${BACKEND_BINARY} /usr/local/bin/crawlablite-server
COPY ${FRONTEND_ASSET_DIR}/ /app/dist/

# Compatibility target; now uses the supplied binary instead of compiling Go.
FROM runtime-prebuilt-binary AS runtime-prebuilt
# Compatibility name only: a coherent backend/UI pair is always supplied.
FROM runtime-prebuilt-binary AS runtime-prebuilt-ui

FROM crawlablite-runtime-files AS runtime
COPY --chmod=755 --from=backend-build /out/crawlablite /usr/local/bin/crawlablite-server
COPY --from=frontend-build /app/frontend/dist /app/dist/
