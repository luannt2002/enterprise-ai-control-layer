#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${1:-${EAIS_LIVE_ENV_FILE:-$ROOT_DIR/.env.live}}"

if [[ -f "$ENV_FILE" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

if [[ -n "${OPENROUTER_ENV_FILE:-}" && -f "${OPENROUTER_ENV_FILE}" ]]; then
  POOL="$(grep -Eo 'sk-or-[A-Za-z0-9_-]+' "${OPENROUTER_ENV_FILE}" | awk '!seen[$0]++' | paste -sd, -)"
  if [[ -n "$POOL" ]]; then
    export EAIS_EMBED_API_KEY="${EAIS_EMBED_API_KEY:-$POOL}"
    export EAIS_RERANK_API_KEY="${EAIS_RERANK_API_KEY:-$POOL}"
    export EAIS_ANSWER_API_KEY="${EAIS_ANSWER_API_KEY:-$POOL}"
  fi
fi

export EAIS_LIVE_E2E=1
export EAIS_EMBED_PROVIDER="${EAIS_EMBED_PROVIDER:-embeddings}"
export EAIS_EMBED_BASE_URL="${EAIS_EMBED_BASE_URL:-https://openrouter.ai/api/v1}"
export EAIS_EMBED_MODEL="${EAIS_EMBED_MODEL:-nvidia/nemotron-3.5-embed-8b:free}"
export EAIS_EMBED_DIM="${EAIS_EMBED_DIM:-4096}"

export EAIS_RERANK_PROVIDER="${EAIS_RERANK_PROVIDER:-rerank}"
export EAIS_RERANK_BASE_URL="${EAIS_RERANK_BASE_URL:-https://openrouter.ai/api/v1}"
export EAIS_RERANK_MODEL="${EAIS_RERANK_MODEL:-nvidia/nemotron-3.5-rerank-8b:free}"

export EAIS_ANSWER_PROVIDER="${EAIS_ANSWER_PROVIDER:-chat_completions}"
export EAIS_ANSWER_BASE_URL="${EAIS_ANSWER_BASE_URL:-https://openrouter.ai/api/v1}"
export EAIS_ANSWER_MODEL="${EAIS_ANSWER_MODEL:-meta/muse-ember-1.1:free}"

for var in EAIS_EMBED_API_KEY EAIS_RERANK_API_KEY EAIS_ANSWER_API_KEY; do
  if [[ -z "${!var:-}" ]]; then
    echo "ERROR: $var is empty. Provide keys in $ENV_FILE or set OPENROUTER_ENV_FILE=/path/to/keys.env" >&2
    exit 1
  fi
done

cd "$ROOT_DIR"
go test -v -count=1 -run TestLiveProviderFullE2ERAGPipeline ./tenants/workgpt-enterprise/...
