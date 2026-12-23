FROM oven/bun:1.4.3-alpine
WORKDIR /app
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile --ignore-scripts
COPY src ./src
COPY build.ts ./
RUN bun run build.ts && bun build src/server.ts --target=bun --outdir=dist --minify
ENV NODE_ENV=production
CMD ["bun","dist/server.js"]
