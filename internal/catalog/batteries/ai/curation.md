# Curation review, 2026-12-01

## 1. AI orchestration — ADOPT · AI battery

Keep **Genkit Go + its `googlegenai` plugin** for typed tools, flows, streaming and provider substitution. Since v0.2 the battery is deliberately small: provider config, the fake model, `DefineScoped` tools, one example tool and flow, a stateless streaming agent endpoint and the AI SDK UI stream adapter checked against the pinned reducer. Durable conversations, approvals, generative-UI display tools and grounding are recipes. Authorization, tenant scoping and side-effect approval stay in application code, not model output.
- **Evidence:** [`github.com/firebase/genkit/go` v1.14.0](https://proxy.golang.org/github.com/firebase/genkit/go/@v/v1.14.0.info) (2026-10-20; Go ≥1.25.0). [Apache-2.0; 6,649 stars; last commit 2026-11-30](https://github.com/genkit-ai/genkit); [issues 509 open / ≥100 closed](https://github.com/genkit-ai/genkit/issues). OSV 0; [Scorecard unavailable](https://api.securityscorecards.dev/projects/github.com/genkit-ai/genkit).
- [Google Gen AI](https://pkg.go.dev/google.golang.org/genai), [OpenAI](https://github.com/openai/openai-go) and [Anthropic](https://github.com/anthropics/anthropic-sdk-go) direct SDKs: prefer the matching SDK for one provider and one call; otherwise the app owns the orchestration loop and provider differences.
- [Eino](https://github.com/cloudwego/eino): useful for explicitly composed graphs; not a reason to replace the predecessor's tested streaming and approvals. [langchaingo](https://github.com/tmc/langchaingo): broad integrations, but adds another abstraction without a requirement they uniquely satisfy.
- Risk: provider billing and capability drift. Pin plugins; test cancellation, usage accounting and the client wire protocol separately.
