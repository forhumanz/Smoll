# Build the landing page from the pnpm workspace root.
FROM node:22-bookworm-slim AS build
RUN npm install -g pnpm@10.33.0
WORKDIR /app
COPY . .
RUN pnpm install --frozen-lockfile
# The API URL is compiled into the bundle, so it must be known at build time.
ARG VITE_API_URL
RUN pnpm --filter web build

# Runtime: reinstall dependencies inside this image so platform binaries
# (the Cloudflare workerd binary used by vite preview) are present here.
FROM node:22-bookworm-slim
RUN npm install -g pnpm@10.33.0
WORKDIR /app
COPY --from=build /app /app
RUN pnpm install --frozen-lockfile
WORKDIR /app/apps/web
ENV NODE_ENV=production
EXPOSE 8080
CMD ["pnpm", "exec", "vite", "preview", "--host", "0.0.0.0", "--port", "8080"]
