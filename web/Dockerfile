FROM node:24-alpine AS build
WORKDIR /app
COPY package*.json .
RUN --mount=type=secret,id=ca if [ -f /run/secrets/ca ]; then export NODE_EXTRA_CA_CERTS=/run/secrets/ca; fi && npm ci --no-audit
COPY . .
RUN npm test && npm run build && chmod -R a+rX dist

FROM nginx:1.30-alpine
COPY --from=build /app/dist /usr/share/nginx/html
