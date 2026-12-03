# 1) Front : Vite construit web/ dans server/dist
FROM node:20-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN mkdir -p ../server && npm run build

# 2) Serveur : binaire Go statique avec le front embarqué
FROM golang:1.27-alpine AS go
WORKDIR /src/server
COPY server/ ./
COPY --from=web /src/server/dist ./dist
RUN go test ./... && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /cockpit .

# 3) Image finale : scratch (rien d'autre que le binaire, ~6 Mo)
FROM scratch
COPY --from=go /cockpit /cockpit
ENV PORT=8080 GOMEMLIMIT=200MiB
EXPOSE 8080
USER 65534:65534
ENTRYPOINT ["/cockpit"]
