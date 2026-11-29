# AI Configuration

AI in DevLens is **optional and disabled by default**. Core repository analysis and graph visualization work entirely without an AI provider or API key. When enabled, AI generates natural-language architecture descriptions only.

## Supported providers

DevLens uses a provider-independent integration layer. Each provider has an adapter that abstracts authentication and wire-format differences:

| Provider | Notes |
|---|---|---|
| `openai` | OpenAI Chat Completions API |
| `anthropic` | Anthropic Messages API |
| `gemini` | Google Gemini `generateContent` API |
| `local` | Any OpenAI-compatible endpoint (e.g. Ollama, vLLM, LM Studio) |

Adding a new provider means adding one adapter that implements the `Provider` interface; no core changes are required.

## Security

- API keys are stored **server-side only** (PostgreSQL) and are never returned by any API.
- Keys are redacted from logs, frontend source, reports, and commits.
- The UI never echoes the key back after save.
- AI is never a dependency: disable it and everything else still works.

## Configuration via the UI

1. Click the **AI** status indicator in the application header.
2. Toggle **Enable AI integration**.
3. Choose a **provider**.
4. Enter a **model** supported by that provider.
5. Paste your **API key**.
6. Click **save**.

Settings persist across restarts (stored in PostgreSQL).

## Configuration via environment variables

The AI service reads these variables at startup as defaults (runtime UI configuration overrides them):

| Variable | Description | Default |
|---|---|---|---|
| `DEVLENS_AI_ENABLED` | Enable AI (`true`) or not (`false`) | `false` |
| `DEVLENS_AI_PROVIDER` | `openai` \| `anthropic` \| `gemini` \| `local` | (none) |
| `DEVLENS_AI_MODEL` | Model name | (none) |
| `DEVLENS_AI_API_KEY` | Provider API key | (none) |

Example (docker-compose override or shell):

```bash
DEVLENS_AI_ENABLED=true \
DEVLENS_AI_PROVIDER=anthropic \
DEVLENS_AI_MODEL=claude-sonnet-4-5 \
DEVLENS_AI_API_KEY=sk-ant-...
```

> **Never commit an API key.** Use environment variables or a secret manager in production.

## Local model example (Ollama)

1. Install [Ollama](https://ollama.com) and pull a model, e.g. `ollama pull llama3.2`.
2. Start Ollama (serves an OpenAI-compatible API at `http://localhost:11434/v1`).
3. In DevLens AI settings: provider = `local`, model = `llama3.2`, API key = any non-empty placeholder (the local endpoint ignores it).

## API

- `GET /api/v1/ai/status` — returns `enabled`, `provider`, `model`, and available `providers`. Never returns the key.
- `POST /api/v1/ai/configure` — body `{ enabled, provider, model, apiKey }`. Validates provider and requires a key when enabled.
- `POST /api/v1/ai/describe` — generates an architecture description from an IR envelope; returns `AI_DISABLED` when AI is off.
