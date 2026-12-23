FROM oven/bun:1.4.3 AS tooling
WORKDIR /tools
RUN printf '{"private":true,"dependencies":{"lighthouse":"13.0.1"}}' > package.json && bun install --ignore-scripts
FROM node:24-bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends chromium fonts-liberation ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=tooling /tools /tools
ENV CHROME_PATH=/usr/bin/chromium
WORKDIR /results
ENTRYPOINT ["node","/tools/node_modules/lighthouse/cli/index.js","--chrome-flags=--headless --no-sandbox --disable-dev-shm-usage --disable-gpu","--quiet","--output=json"]
