FROM python:3.12-alpine

WORKDIR /app
COPY openapi.json /app/openapi.json
COPY server.py /app/server.py

EXPOSE 8080

HEALTHCHECK --interval=5s --timeout=3s --retries=5 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/health || exit 1

CMD ["python3", "/app/server.py"]
