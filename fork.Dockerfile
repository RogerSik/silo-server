# Official image with only the server binary (web app embedded) replaced.
FROM ghcr.io/silo-server/silo-server:0.24.1
COPY silo /usr/local/bin/silo
