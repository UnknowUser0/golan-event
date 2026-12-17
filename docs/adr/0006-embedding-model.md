# ADR 0006 — Embedding model for semantic search (proposal)

Status: **proposed — needs owner decision** · Date: 2026-12-17

## Context
search-svc uses Meilisearch for keyword search and Qdrant for "events like
this" / natural-language queries in Indonesian and English. The model must be
multilingual and cheap enough to embed every event on create/update.

## Options
| Option | Where it runs | Cost shape |
|---|---|---|
| `intfloat/multilingual-e5-small` (384 dims) | self-hosted CPU (e.g. text-embeddings-inference) | no per-call fee; ~1 vCPU + ~1 GB RAM always on |
| `BAAI/bge-m3` (1024 dims) | self-hosted, GPU recommended | better recall; GPU node cost |
| A hosted embedding API | provider | per-token fee; no ops |

Event text is short (title + description + venue), so volume is small: even
10,000 events re-embedded monthly is a few million tokens.

## Recommendation
Start with `multilingual-e5-small` self-hosted on CPU: no per-call fee, no
data leaving our infra, quality good enough for short event text. Revisit if
search quality tests (Phase 2) fall short.

**TODO before Phase 2:** confirm current hosted-API prices and our VPS CPU
cost; prices change and are not verified here.

## How it is wired (Phase 5)
search-svc talks to any **OpenAI-compatible `/v1/embeddings` endpoint**
(`EMBEDDING_URL`, `EMBEDDING_API_KEY`, `EMBEDDING_MODEL`,
`EMBEDDING_DIMENSIONS`). That keeps the choice above open: the self-hosted
text-embeddings-inference container (`--profile embeddings`) and a hosted API
both speak it, so switching is an env change plus a re-index.

- Locally, `--profile dev` runs `fake-embeddings`: a word-hashing stand-in
  baked into the search-svc image. It is not semantic; it only lets the
  pipeline and tests run without downloading a model. It refuses
  `APP_ENV=production`.
- Changing model or dimensions: search-svc refuses to start if the Qdrant
  collection's size differs from `EMBEDDING_DIMENSIONS`. Delete the `events`
  collection (and Meili index); on start search-svc sees an empty store and
  replays `event.events` from Kafka to rebuild both.
- e5 models expect a `passage: ` prefix on indexed text; similar/recommend
  only compare passages with passages, so no `query: ` prefix is needed yet.

The decision itself (which model in production) is still the owner's.
