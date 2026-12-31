FROM ollama/ollama:latest

RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    ca-certificates \
    python3 \
    && rm -rf /var/lib/apt/lists/*

COPY entrypoint.sh /usr/local/bin/entrypoint.sh
COPY foundry_bridge.py /usr/local/bin/foundry_bridge.py
RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/foundry_bridge.py

ENV OLLAMA_HOST=0.0.0.0:11434
ENV LOCAL_AI_MODE=auto
ENV FOUNDRY_HOST_URL=http://host.docker.internal:5272
ENV EMBASSY_LLM_MODEL=phi-3.5-mini
ENV OLLAMA_PULL_MODEL=qwen2.5:1.5b
# The runner keeps old prompts in up to 8 GB of RAM, the container's own limit:
# after a few dozen runs the kernel killed it in the middle of a report.
ENV LLAMA_ARG_CACHE_RAM=0

EXPOSE 11434

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
