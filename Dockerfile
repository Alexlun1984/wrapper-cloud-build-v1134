FROM golang:1.26-bookworm AS backend-build

WORKDIR /src/backend
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -modfile=go.fixture.mod -trimpath -ldflags="-s -w" -o /out/wrapper-api ./cmd/api-fixture
RUN go run -modfile=go.fixture.mod ./cmd/embed-materials -out /out/materials-local.json -reuse-existing=false

FROM node:22-bookworm-slim AS frontend-build

WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./

ENV NEXT_PUBLIC_DATA_SOURCE=api \
    NEXT_PUBLIC_AUTH_MODE=demo \
    NEXT_PUBLIC_API_URL=http://127.0.0.1:8081/api/v1 \
    NEXT_PUBLIC_API_TOKEN=local-master-02-token \
    NEXT_PUBLIC_HR_API_TOKEN=local-hr-01-token \
    NEXT_PUBLIC_EMPLOYEE_API_TOKEN=local-employee-02-token \
    NEXT_PUBLIC_ADMIN_API_TOKEN=local-admin-01-token \
    NEXT_PUBLIC_STUDENT_API_TOKEN=local-student-01-token \
    NEXT_PUBLIC_CURATOR_API_TOKEN=local-curator-01-token \
    BACKEND_API_ORIGIN=http://127.0.0.1:8081

RUN npm run build && npm prune --omit=dev

FROM node:22-bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

ENV NODE_ENV=production \
    STORAGE_MODE=fixture \
    AUTH_MODE=dev_static \
    ENV=development \
    APP_VERSION=1.1.34 \
    MATERIAL_EMBEDDINGS_PATH=/app/data/embeddings/materials.json \
    EMPLOYEES_FIXTURE_PATH=/app/data/fixtures/employees.json \
    PRACTICAL_TASKS_FIXTURE_PATH=/app/data/fixtures/practical-tasks.json \
    ALLOWED_ORIGIN=https://placeholder.invalid \
    GOOGLE_CLOUD_LOCATION=europe-west4 \
    GEMINI_MODEL=gemini-2.5-flash \
    BACKEND_API_ORIGIN=http://127.0.0.1:8081

WORKDIR /app/frontend
COPY --from=backend-build /out/wrapper-api /app/backend/wrapper-api
COPY data/ /app/data/
COPY --from=backend-build /out/materials-local.json /app/data/embeddings/materials.json
COPY --from=frontend-build /src/frontend/package.json /src/frontend/package-lock.json ./
COPY --from=frontend-build /src/frontend/node_modules ./node_modules
COPY --from=frontend-build /src/frontend/.next ./.next
COPY --from=frontend-build /src/frontend/public ./public
COPY --from=frontend-build /src/frontend/next.config.mjs ./next.config.mjs

EXPOSE 8080
CMD ["sh", "-c", "PORT=8081 /app/backend/wrapper-api & exec npm run start -- -H 0.0.0.0 -p \"${PORT:-8080}\""]
