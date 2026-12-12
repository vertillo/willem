FROM node:26.13.1-alpine@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5 AS ui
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

FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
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
    'busybox>=1.37.0-r21' 'busybox-binsh>=1.37.0-r21' 'ssl_client>=1.37.0-r21' \
    && addgroup -g 10001 willem \
    && adduser -D -H -u 10001 -G willem willem
COPY --from=build /out/willem /usr/local/bin/willem
COPY LICENSE docs/third-party-notices.md /usr/share/licenses/willem/
COPY docs/licenses /usr/share/licenses/willem/licenses/
COPY --from=ui /notices /usr/share/licenses/willem/web/
COPY --from=build /notices /usr/share/licenses/willem/go/
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/willem"]
