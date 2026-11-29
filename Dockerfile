FROM node:22.23.1-alpine@sha256:16e22a550f3863206a3f701448c45f7912c6896a62de43add43bb9c86130c3e2 AS ui
WORKDIR /src
COPY prototype/package*.json /src/prototype/
RUN npm --prefix prototype ci
COPY prototype /src/prototype
RUN npm --prefix prototype test && npm --prefix prototype run build:app \
    && mkdir -p /notices \
    && for package in svelte esm-env vite; do \
        mkdir -p "/notices/$package"; \
        cp "/src/prototype/node_modules/$package"/LICENSE* "/notices/$package/" || exit 1; \
    done \
    && mkdir /notices/clsx && cp /src/prototype/node_modules/clsx/license /notices/clsx/

FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=ui /src/internal/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 go test ./... && CGO_ENABLED=0 go build -trimpath -o /out/willem ./cmd/willem

RUN mkdir /notices && cp /usr/local/go/LICENSE /usr/local/go/PATENTS /notices/ \
    && go list -deps -f '{{with .Module}}{{.Path}}|{{.Dir}}{{end}}' ./cmd/willem | sort -u \
    | while IFS='|' read -r module dir; do \
        if [ -n "$dir" ] && [ "$module" != willem ]; then \
            mkdir -p "/notices/$module"; \
            for notice in "$dir"/LICENSE* "$dir"/NOTICE* "$dir"/PATENTS; do \
                if [ -f "$notice" ]; then cp "$notice" "/notices/$module/"; fi; \
            done; \
        fi; \
    done

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN apk add --no-cache ca-certificates chromaprint=1.5.1-r8 'libcrypto3>=3.5.9-r2' 'libssl3>=3.5.9-r2' \
    && addgroup -g 10001 willem \
    && adduser -D -H -u 10001 -G willem willem
COPY --from=build /out/willem /usr/local/bin/willem
COPY LICENSE docs/third-party-notices.md /usr/share/licenses/willem/
COPY docs/licenses /usr/share/licenses/willem/licenses/
COPY --from=ui /notices /usr/share/licenses/willem/web/
COPY --from=build /notices /usr/share/licenses/willem/go/
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/willem"]
