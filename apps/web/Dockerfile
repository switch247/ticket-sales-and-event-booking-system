# ---------------------------------------------------------------------------
# Build the SPA and serve it behind nginx with API proxying.
# ---------------------------------------------------------------------------
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .

ARG VITE_APP_NAME=TicketFlow
ARG VITE_API_BASE_URL=/api/v1
ARG VITE_DEFAULT_LOCALE=en
ARG VITE_DEFAULT_THEME=system
ENV VITE_APP_NAME=$VITE_APP_NAME \
    VITE_API_BASE_URL=$VITE_API_BASE_URL \
    VITE_DEFAULT_LOCALE=$VITE_DEFAULT_LOCALE \
    VITE_DEFAULT_THEME=$VITE_DEFAULT_THEME
RUN npm run build

FROM nginx:1.27-alpine AS production
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s CMD wget -qO- http://127.0.0.1/ >/dev/null || exit 1
