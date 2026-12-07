FROM node:24-bookworm-slim AS build
WORKDIR /src
COPY package.json package-lock.json ./
COPY shared/package.json shared/
COPY web/package.json web/
COPY mobile/package.json mobile/
RUN npm ci --workspace web --workspace @freelo/shared --no-audit --no-fund
COPY . .
ENV VITE_API_MOCKS=false
RUN npm run build

FROM nginx:stable-alpine
COPY docker/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/web/dist/ /usr/share/nginx/html/
