# Builds the Vue SPA and serves it with Nginx, which also proxies /api to the
# Go backend. Build context: repository root.
FROM node:22-alpine AS build
WORKDIR /app
COPY Tuyensinh123/package.json Tuyensinh123/package-lock.json ./
RUN npm ci
COPY Tuyensinh123/ ./
# build-only: the type-check step is run separately in development.
RUN npx vite build

FROM nginx:1.27-alpine
COPY docker/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
