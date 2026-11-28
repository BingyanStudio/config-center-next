FROM node:24-alpine AS build
WORKDIR /app
RUN corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

FROM nginx:1-alpine
ENV BACKEND_HOST=backend:8080
ENV NGINX_ENVSUBST_FILTER=^BACKEND_HOST$
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/build/client /usr/share/nginx/html
EXPOSE 80
