# One image definition for every pod: --build-arg POD=<name>
# Build context: Backend/
FROM python:3.12-slim
COPY --from=ghcr.io/astral-sh/uv:0.13.0 /uv /usr/local/bin/uv
WORKDIR /app
COPY ml/pyproject.toml ml/uv.lock ./
ARG POD
# Only the nlu pod needs the Bedrock client.
RUN if [ "$POD" = nlu ]; then uv sync --frozen --no-dev --extra bedrock; else uv sync --frozen --no-dev; fi
COPY ml/ ./
ENV POD=${POD} ML_BACKEND=fake PYTHONUNBUFFERED=1 PATH=/app/.venv/bin:$PATH
USER nobody
CMD ["sh", "-c", "exec python -m $POD"]
