# External AI Clients (MCP) and Global AI Provider Ecosystem

This reference documents two complementary surfaces in Mathua:

1. **External AI Client Integration (MCP):** Mathua exposes an authenticated, read-only Model Context Protocol (MCP) server at `/api/mcp` so students worldwide can connect their own AI assistants and coding agents to their Mathua learning state.
2. **Global AI Provider Ecosystem (BYOK, Aggregators and Self-Hosted):** Students can also connect their own AI model providers inside Mathua (for Socratic tutoring, Course Mapper matching suggestions and the Document Assistant) across 30 verified direct providers, aggregators, inference platforms and local runtimes.

---

## 1. MCP Transport and Protocol Contract

Mathua implements a stateless, read-only Streamable HTTP MCP JSON-RPC 2.0 endpoint at `POST /api/mcp` (`internal/server/mcp.go`).

- **Protocol version negotiation:** `initialize` negotiates `protocolVersion` across `2025-11-25`, `2025-06-18`, `2025-03-26` and `2024-11-05` (defaulting to `2025-06-18`) and echoes the negotiated version in the `MCP-Protocol-Version` response header.
- **Streamable HTTP methods:**
  - `POST /api/mcp`: JSON-RPC 2.0 requests (`initialize`, `ping`, `tools/list`, `tools/call`, `resources/list`, `prompts/list`).
  - `DELETE /api/mcp`: stateless session close returning `204 No Content` after Bearer authentication.
  - `GET /api/mcp` and other methods: `405 Method Not Allowed` with `Allow: POST, DELETE`.
- **Notifications and error codes:**
  - `notifications/*` (including `notifications/initialized` and `notifications/cancelled`) return `202 Accepted`.
  - Malformed JSON returns HTTP `400` with JSON-RPC `-32700`; invalid JSON-RPC envelopes return HTTP `400` with `-32600`.
  - Tool calls decode `arguments` strictly (`DisallowUnknownFields`) and return JSON-RPC `-32602` on unknown or malformed arguments.
  - `resources/list` and `prompts/list` return empty arrays (`{"resources": []}` and `{"prompts": []}`).
- **Production edge routing:** `web/next-app/cloudflare/worker.js` proxies `/api/*`, `/.well-known/oauth-protected-resource`, `/.well-known/oauth-protected-resource/api/mcp` and `/.well-known/oauth-authorization-server` to `mathua.fly.dev` while serving `/settings/mcp-authorize` from static assets.

---

## 2. Authentication, OAuth 2.1 and Security Boundaries

Mathua supports two authentication methods for `/api/mcp`, both issuing scoped `mth_pat_*` Bearer tokens hashed with SHA-256 at rest in `personal_access_tokens` (SQLite and Postgres parity):

1. **OAuth 2.1 with PKCE S256 and Dynamic Client Registration** (`internal/server/mcp_oauth.go`):
   - **Protected Resource Metadata (RFC 9728):** `GET /.well-known/oauth-protected-resource` and `GET /.well-known/oauth-protected-resource/api/mcp`.
   - **Authorization Server Metadata (RFC 8414):** `GET /.well-known/oauth-authorization-server`, advertising `authorization_endpoint`, `token_endpoint`, `registration_endpoint`, `revocation_endpoint`, `code_challenge_methods_supported: ["S256"]` and `scopes_supported: ["read:study"]`.
   - **Dynamic Client Registration (RFC 7591):** `POST /api/mcp/oauth/register` validates `https://` or loopback `http://localhost` redirect URIs without fragments or private-network IPs, and returns an HMAC-signed `mth_cli_*` client ID keyed from `auth.DeriveSubkey("mcp-oauth-dcr-v1")` so registrations survive restarts whenever `JWT_SECRET`, `JWT_SECRET_FILE` or the persisted secret file is active.
   - **Authorization Consent:** `/settings/mcp-authorize` preserves its full query string through `/login?return=...` when the learner is signed out, displays the verified `client_name` and exact `redirect_uri` callback destination before approval, and forwards the optional RFC 8707 `resource` indicator to `POST /api/mcp/oauth/authorize`.
   - **PKCE S256 and Resource Indicators (RFC 7636 and RFC 8707):** `POST /api/mcp/oauth/token` consumes the one-time authorization code, validates RFC 7636 `code_verifier` length (43 to 128 characters) and unreserved character set, verifies `S256` against `code_challenge` in constant time, and rejects mismatched `resource` indicators with `400 invalid_target`.
   - **Token Revocation (RFC 7009):** `POST /api/mcp/oauth/revoke` revokes the presented `mth_pat_*` token by SHA-256 hash immediately; unknown or already-revoked tokens return `200 OK` per RFC 7009 Section 2.2.
   - **Challenge Header:** Unauthenticated or invalid requests to `/api/mcp` return `401 Unauthorized` with `WWW-Authenticate: Bearer realm="mathua-mcp", resource_metadata="<origin>/.well-known/oauth-protected-resource/api/mcp", scope="read:study"` (and `error="invalid_token"` when a token was rejected).

2. **Scoped Personal Access Tokens (PATs):**
   - Managed under `GET /api/tokens`, `POST /api/tokens` and `DELETE /api/tokens/{id}` behind normal learner JWT auth (guests are rejected).
   - Maximum 10 active tokens per learner; expiry configurable from 1 to 365 days (default 90 days).
   - Plaintext token is displayed once on creation and never stored or logged.

### Security and CORS Isolation

- **Read-only scope enforcement:** Every `/api/mcp` request verifies that `tok.Scopes` includes `read:study` (missing scope returns `403` with `error="insufficient_scope"`). Regular session JWTs and guest tokens are rejected on `/api/mcp`.
- **Cross-tenant isolation:** Every MCP tool resolves data strictly for `tok.StudentID`. A learner's token can never list, inspect, query or revoke another learner's tokens, course maps, study plans, progress, weaknesses or history.
- **CORS separation:** Public bearer/discovery routes (`/.well-known/oauth-*`, `/api/mcp`, `/api/mcp/oauth/register`, `/api/mcp/oauth/client`, `/api/mcp/oauth/token`, `/api/mcp/oauth/revoke`) use `mcpPublicCORS` (`Access-Control-Allow-Origin: *`, no credentials, exposing `WWW-Authenticate`, `MCP-Protocol-Version` and `Mcp-Session-Id`). The session-authenticated consent route `POST /api/mcp/oauth/authorize` stays strictly on the allowlisted `cors()` middleware.
- **Per-learner rate limiting:** `/api/mcp` uses `mcpLimiter` keyed by authenticated learner ID (`mcp-student:<id>`) after token verification (with a separate unauthenticated IP bucket for abuse), preventing shared cloud egress IPs from cross-throttling learners.

---

## 3. Read-Only MCP Tools (10 Tools)

All 10 tools declare `readOnlyHint: true`, `destructiveHint: false`, `idempotentHint: true` and `openWorldHint: false`. Mathua exposes zero write or account-mutating MCP tools.

Connecting is part of Mathua Plus. `initialize`, `ping` and `tools/list` answer without a paid plan, so a
client can attach and show the learner what exists; `tools/call` returns a tool result with
`isError: true` naming Mathua Plus until the account has the `integrations` capability. The gate is
one check in `internal/server/mcp.go` ahead of the tool dispatch, so a new tool cannot be added
without inheriting it. The per-tool Course Mapper checks remain as a second line, because those
tools read course content.

| Tool | Tier | Description |
|---|---|---|
| `get_learning_profile` | Mathua Plus | Display name, username, plan tier, daily XP goal, XP totals, diagnostic flag, active destination and mastery overview. Never returns email, password hash or tokens. |
| `get_learning_progress` | Mathua Plus | Mastery counts overall and by mathematical domain (optional `domain` filter). |
| `get_due_reviews` | Mathua Plus | Concepts currently due for FSRS-6 spaced-repetition review (`limit` 1 to 50, default 20). |
| `get_weak_concepts` | Mathua Plus | Attempted concepts with weakness score above 0.2, sorted descending (`domain` filter, `limit` 1 to 50). |
| `get_learning_history` | Mathua Plus | Sanitized recent learning events (answers recorded, mastery reached, quizzes, diagnostics, XP adjustments; zero hidden answers; `limit` 1 to 50). |
| `explain_concept_prerequisites` | Mathua Plus | Direct prerequisites and unlocked concepts in Mathua's curriculum DAG alongside the learner's mastery state. |
| `get_concept_study_guide` | Mathua Plus | Knowledge-point practice hints, worked examples and prerequisite readiness for a concept. |
| `get_study_plan` | Mathua Plus | Active destination study plan (remaining XP, daily goal, deadline delta) or a specific Course Mapper study plan. |
| `list_course_maps` | Mathua Plus | Learner's Course Mapper courses with title, code, exam date, readiness counts and status. |
| `get_course_map_gaps` | Mathua Plus | Unmastered topics, transitive missing prerequisites in topological DAG order, due reviews and unplaced syllabus lines. |

---

## 4. Global External AI Client Compatibility Matrix

Verified against official provider documentation on `2026-12-07`. A model provider supporting tool calling via API does not imply its consumer chat application accepts custom remote MCP servers.

| Client | Ecosystem | Remote MCP | Streamable HTTP | OAuth 2.1 | Bearer PAT | Notes |
|---|---|---|---|---|---|---|
| ChatGPT | American (OpenAI) | Yes | Yes | Yes | Optional | Requires Plus, Pro, Business, Enterprise or Edu with Apps and Connectors (Developer mode) and public HTTPS URL. |
| Claude (Web and Desktop) | American (Anthropic) | Yes | Yes | Yes | Optional | Customize -> Connectors -> Add custom connector; requires Pro, Max, Team or Enterprise and public HTTPS URL. |
| Claude Code CLI | American (Anthropic) | Yes | Yes | Yes | Yes | `claude mcp add --transport http mathua <url>` or `.mcp.json`. |
| Google Gemini CLI | American (Google) | Yes | Yes | Yes | Yes | `~/.gemini/settings.json` using `httpUrl` and `headers`. |
| Google Gemini Web | American (Google) | Tier/Region-gated | Yes | Yes | Limited | Custom remote MCP support is gated by account tier and region; Gemini CLI works everywhere. |
| Cursor | American | Yes | Yes | Yes | Yes | `.cursor/mcp.json` (`mcpServers` with `url` and `headers`). |
| VS Code / GitHub Copilot | American (Microsoft) | Yes | Yes | Yes | Yes | `.vscode/mcp.json` (`servers` with `type: "http"`, `url` and `headers`). |
| Microsoft Copilot Studio | American (Microsoft) | Yes (Enterprise) | Yes | Yes | Yes | Custom MCP connector in Copilot Studio; consumer Microsoft Copilot does not expose custom MCP URLs. |
| Windsurf | American | Yes | Yes | Limited | Yes | `~/.codeium/windsurf/mcp_config.json` using `serverUrl`. |
| Cline / Roo Code | Open-source IDE | Yes | Yes | Limited | Yes | Remote MCP entry with `type: "streamableHttp"`. |
| Continue | Open-source IDE | Yes | Yes | Limited | Yes | `.continue/mcpServers/mathua.yaml` with `type: streamable-http`. |
| OpenCode | Open-source CLI | Yes | Yes | Yes | Yes | `opencode.json` (`mcp.mathua.type = "remote"`). |
| Goose | Open-source CLI (Block) | Yes | Yes | Limited | Yes | `~/.config/goose/config.yaml` with `type: streamable_http`. |
| Cherry Studio | International Desktop | Yes | Yes | Limited | Yes | Streamable HTTP remote MCP with Bearer header; widely used with DeepSeek, Qwen, Kimi and GLM API keys. |
| Manus | International Web | Yes | Yes | Yes | Yes | Settings -> Connectors -> Custom MCP over HTTPS. |
| Perplexity | American | Agent API only | Yes | No | Yes | Consumer web chat does not let end users attach arbitrary custom remote MCP URLs. |
| Poe | American | No native remote | No | No | No | Requires community bridges; use Copy study brief or a compatible MCP client. |
| Aider | Open-source CLI | Via wrapper | Via wrapper | No | Via wrapper | Relies on community MCP wrappers. |
| Qwen Code | Chinese (Alibaba) | Yes | Yes | Limited | Yes | Official CLI (`~/.qwen/settings.json` with `httpUrl`). Qwen consumer web chat does not accept custom MCP URLs. |
| Tongyi Lingma / Qoder | Chinese (Alibaba) | Yes | Yes | Limited | Yes | IDE extension MCP settings (`type: "http"`). |
| Kimi Code CLI | Chinese (Moonshot AI) | Yes | Yes | Limited | Yes | Official CLI (`~/.kimi-code/mcp.json` or `/mcp-config`). Kimi consumer web chat does not accept custom MCP URLs. |
| Trae | Chinese (ByteDance) | Yes | Yes | Limited | Yes | Official AI IDE (`.trae/mcp.json` with `type: "http"`). Doubao consumer app does not accept custom MCP URLs. |
| DeepSeek Web/App | Chinese (DeepSeek) | No | No | No | No | Consumer chat does not accept custom remote MCP URLs. Connect via Cherry Studio, OpenCode, Cline or Cursor using a DeepSeek API key. |
| GLM / Zhipu Qingyan | Chinese (Z.ai) | No | No | No | No | Consumer chat does not accept custom remote MCP URLs. Use Cherry Studio, OpenCode, Cline or Qwen Code with a Z.ai API key. |
| MiniMax Consumer App | Chinese (MiniMax) | No | No | No | No | Ships official MCP servers rather than a consumer remote MCP client. Use Cherry Studio or OpenCode with a MiniMax API key. |
| ERNIE / Baidu | Chinese (Baidu) | Developer console only | Via Qianfan | No | Via Qianfan | Consumer ERNIE chat does not accept arbitrary user MCP URLs; use Qianfan AppBuilder or OpenCode/Cherry Studio. |
| Tencent Yuanbao / Hunyuan | Chinese (Tencent) | Developer console only | Via Agent platform | No | Via Agent platform | Consumer Yuanbao chat does not accept arbitrary user MCP URLs; use compatible MCP clients with Hunyuan API keys. |
| Mistral Le Chat | European (France) | Yes | Yes | Yes | Yes | Connectors -> Add Connector -> Custom MCP Connector. |
| HuggingChat | European/Open (HF) | Limited | Yes | Limited | Yes | Hugging Face primarily hosts MCP servers; external remote endpoints are best paired through OpenCode or Cherry Studio. |
| Aleph Alpha Pharia | European (Germany) | Enterprise | Yes | Enterprise | Enterprise | PhariaAssistant Chat supports native MCP connectors for enterprise deployments. |

---

## 5. Global AI Provider Ecosystem (Inside Mathua)

In addition to letting external clients read Mathua via MCP, students can connect their own AI providers inside **Settings -> Connections & AI** (or inline from the `<AIModelButton />` switcher inside Socratic Tutor and Course Mapper):

- **Direct major providers:** OpenAI, Anthropic, Google Gemini, DeepSeek, xAI (Grok), Mistral AI and Cohere.
- **International providers:** Alibaba Cloud Model Studio (Qwen), Z.ai (GLM), MiniMax, Moonshot AI (Kimi), Baidu Qianfan (ERNIE), Tencent Cloud and NVIDIA NIM.
- **Aggregators and gateways:** OpenRouter (first-class discovery and underlying provider attribution) and LiteLLM-compatible gateways.
- **Inference platforms:** Groq, Together AI, Fireworks AI, Cerebras, DeepInfra, Novita AI, SiliconFlow, Replicate and Hugging Face Inference Providers.
- **Self-hosted and local runtimes:** Ollama, vLLM, LM Studio, SGLang and custom OpenAI-compatible endpoints with custom base URLs, HTTPS enforcement for remote hosts, SSRF protection blocking private and loopback ranges from cloud backends, and explicit local-development boundaries.

### Storage and Routing Guarantees

- Credentials are encrypted with AES-256-GCM at rest in `ai_connections` and never returned to the browser after saving.
- Per-task routing (`ai_routing_prefs`) maps capabilities (such as Socratic tutoring, syllabus matching and document Q&A) to the student's chosen connection and model.
- **No silent substitution:** If a requested model lacks a required capability or is unavailable, Mathua reports the block explicitly instead of silently switching to another provider without consent.
- Usage telemetry (`ai_usage_events`) tracks provider, model, latency and token counts for the learner's own inspection under `/api/ai/usage`.
