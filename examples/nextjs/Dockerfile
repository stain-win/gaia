# Image of the Next.js reference app. The build context is this folder alone: the
# Gaia client comes from npm, pinned in package.json and checked by
# package-lock.json. The whole context is copied before any dependency step, so
# the build stage holds what the app was built from. The build needs no Gaia
# daemon and no GAIA_* variable.
FROM node:24-alpine AS build
ENV NEXT_TELEMETRY_DISABLED=1
WORKDIR /src
COPY . .
RUN npm ci --ignore-scripts --no-fund --no-audit
RUN npm run build

FROM node:24-alpine
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=8080
WORKDIR /app
COPY --from=build /src/.next/standalone ./
COPY --from=build /src/.next/static ./.next/static
USER node
EXPOSE 8080
# Next.js prints "Ready" before the secret is fetched, so health is asked over
# HTTP and not read from the log.
HEALTHCHECK --interval=2s --timeout=3s --retries=15 CMD wget -qO- http://127.0.0.1:8080/api/health
# compose.gaia.yaml sets `user:` to the host UID:GID and mounts the bundle.
CMD ["node", "server.js"]
