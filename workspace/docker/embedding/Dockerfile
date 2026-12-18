# Ollama is the practical arm64 fallback: the TEI GHCR pull is denied on the target host.
FROM ollama/ollama:0.40.22

COPY start.sh /usr/local/bin/harmotrek-embedding-pull
ENTRYPOINT ["/usr/local/bin/harmotrek-embedding-pull"]
