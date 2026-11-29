# One image definition for both web apps: --build-arg APP=catalog|vendor
# Build context: WebFrontend/
FROM node:24-alpine AS build
WORKDIR /web
ENV NEXT_TELEMETRY_DISABLED=1
COPY package.json package-lock.json ./
COPY ui/package.json ui/
COPY catalog/package.json catalog/
COPY vendor/package.json vendor/
RUN npm ci
COPY . ./
ARG APP
RUN npm run build -w ${APP}

FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000
ARG APP
COPY --from=build /web/${APP}/.next/standalone ./
COPY --from=build /web/${APP}/.next/static ./${APP}/.next/static
COPY --from=build /web/${APP}/public ./${APP}/public
ENV APP=${APP}
USER node
CMD ["sh", "-c", "exec node $APP/server.js"]
