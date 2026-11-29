FROM node:24-alpine as Builder
WORKDIR /src
RUN corepack enable && corepack prepare pnpm@11 --activate
COPY ./package.json ./pnpm-lock.yaml ./pnpm-workspace.yaml ./

COPY ./apps/blog/package.json ./apps/blog/
COPY ./apps/online-judge/package.json ./apps/online-judge/
COPY ./apps/sso-login/package.json ./apps/sso-login/

COPY ./apps/blog/.env.docker ./apps/blog/.env
COPY ./apps/online-judge/.env.docker ./apps/online-judge/.env
COPY ./apps/sso-login/.env.docker ./apps/sso-login/.env

RUN pnpm install --frozen-lockfile

COPY . .
RUN pnpm -r build

FROM nginx:1.27-alpine
WORKDIR /opt/acking

RUN rm -f /etc/nginx/conf.d/default.conf
COPY ./nginx.conf/*.conf /etc/nginx/conf.d/

COPY --from=Builder /src/apps/blog/dist /var/www/blog
COPY --from=Builder /src/apps/sso-login/dist /var/www/sso-login
COPY --from=Builder /src/apps/online-judge/dist /var/www/online-judge
EXPOSE 80 443 5173 5174 5175

CMD ["nginx","-g","daemon off;"]




