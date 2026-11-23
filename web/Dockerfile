FROM node:24-alpine as Builder
WORKDIR /src
RUN corepack enable && corepack prepare pnpm@11 --activate
COPY ./package.json ./pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY . .
RUN pnpm -r build

FROM nginx:1.27-alpine
WORKDIR /opt/acking
COPY ./nginx.conf/*.conf /etc/nginx/conf.d/
COPY --from=Builder /src/app/blog/dist var/www/blog/dist
COPY --from=Builder /src/app/sso-login/dist var/www/sso-login/dist
COPY --from=Builder /src/app/online-judge/dist var/www/online-judge/dist
EXPOSE 80
EXPOSE 443



