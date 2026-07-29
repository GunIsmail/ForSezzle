# Build the static files in one image and serve them from another, so nginx
# never carries node_modules or the toolchain.
FROM node:24-alpine AS build

WORKDIR /app

# package-lock.json is copied too, because npm ci installs the exact versions it
# records rather than resolving them again.
COPY package.json package-lock.json ./
RUN npm ci

COPY . .

# Run the checks as part of the build, so a broken image cannot be produced.
RUN npm run test && npm run build

FROM nginx:1.27-alpine

# Replaces the default site, which would otherwise serve the nginx welcome page.
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=10s --timeout=3s --start-period=3s --retries=5 \
    CMD wget --quiet --spider http://127.0.0.1/ || exit 1
