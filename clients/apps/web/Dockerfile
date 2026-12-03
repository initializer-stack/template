# 컨텍스트는 이 폴더, 저장소 루트는 workspace (lockfile · @app/client · contract 타입): docker build --build-context workspace=../../.. .
FROM node:26-slim AS build
WORKDIR /app
COPY --from=workspace package.json ./
RUN npm install --global "$(node -p 'require("./package.json").packageManager')"
COPY --from=workspace pnpm-lock.yaml pnpm-workspace.yaml tsconfig.base.json ./
COPY --from=workspace clients/packages/client/package.json clients/packages/client/
COPY --from=workspace contract/package.json contract/
COPY package.json clients/apps/web/
RUN --mount=type=cache,target=/root/.cache/pnpm --mount=type=cache,target=/pnpm/store \
    pnpm install --store-dir=/pnpm/store --filter @app/web... --frozen-lockfile
COPY --from=workspace clients/packages/client/src clients/packages/client/src
COPY --from=workspace contract/index.ts contract/
COPY --from=workspace contract/openapi contract/openapi
COPY index.html vite.config.ts tsconfig.json clients/apps/web/
COPY src clients/apps/web/src
RUN pnpm --filter @app/web build

# 정적 파일 + /api 프록시 (이 폴더의 nginx.conf.template). 서버 주소(<서버>_URL)는 실행할 때
FROM nginx/nginx-unprivileged:1.30-alpine
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/clients/apps/web/dist /usr/share/nginx/html
ENV NOTES_URL=http://notes:8000 TEMPLATES_URL=http://templates:8003
EXPOSE 8080
