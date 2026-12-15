# Review: adapters declare their capabilities (ut-docs#3108)

- **Date:** 2026-12-15
- **Card:** ut-docs#3108 (first slice, re-scoped to this plugin: the till's
  `internal/ai` no longer exists since ut-docs#4032)
- **Branch:** `feat/3108-adapter-capabilities` → 2.6.1
- **Author:** Sonnet (Dev). **Tester:** independent agent. **Reviewer:** Opus 5.5
  (different model from the author).
- **Decision:** ADR-0126 §6 (per-capability adapters). No amendment needed:
  §6 already asks for exactly this and names `CanAsk()` as the model.

## What shipped

- `src/ai/capability.go`: `Capability` (identify, ask, generate, image,
  stt, tts), `allCapabilities`, `adapterSpec{caps, hosted, refImages}`,
  `Service.Can(c)`.
- Each of the four adapters (Ollama, OpenAI, OpenAI-compatible, Claude)
  declares one `spec()` next to its constructor. `provider` is now
  declaration-only; calls go through `identifier` / `asker`. The
  `Service.hosted` field and the `refUser`/`usesRefs` markers are gone.
- `CanAsk`, `Hosted`, `UsesReferenceImages` read the declaration;
  `Identify`/`Ask` gate on `Can` first (same error strings as before);
  `src/app/identify.go` gates on `Can(CapabilityIdentify)`.
- `manifest.json` 2.6.0 → 2.6.1, settings byte-identical (no setting,
  locale key, permission or visible change).
- Docs: ut-docs `architecture/ai-plugin.md` "Capabilities" section (separate
  ut-docs PR).

## Verification

- **Behaviour unchanged:** Tester and Reviewer each ran a throwaway probe
  over main and the branch (14 and 38 Service setups: nil, zero, every
  provider value incl. unknown/case/space variants, with/without endpoint
  and key) printing Enabled/Hosted/CanAsk/UsesReferenceImages and the
  Identify/Ask error strings — byte-identical. `config.go` and `New`'s
  provider selection are untouched, so no path reaches a hosted vendor it
  could not reach before; the key still goes only to the selected adapter.
- **Existing tests:** all 178 main results pass on the branch; the only
  edit to an existing test file is a `spec()` on the `identifyOnly` fake.
- **TDD:** re-verified by the Reviewer (source reverted → new tests fail to
  build; `hosted: true` on compat → `TestCapabilityMatrix/openai_compatible`
  and `TestService_Hosted` fail) and, for the fix round, by the
  orchestrator (Identify's `Can` gate removed →
  `TestServiceRefusesUndeclaredCapability` fails with `Identify err =
  <nil>`; restored → passes).
- **Mutation testing (Tester):** 17 mutants; 12 killed, 2 equivalent, 3
  survived → closed by findings 2 and 3 below.
- **Gate:** `gofmt -l .`, `go vet ./...`, wasip1 `go vet`, `go test -race
  ./...`, `scripts/build.sh`, `scripts/validate.sh` (v2.6.1),
  `scripts/guard-plugin-i18n.sh`, `scripts/check-version-bump.test.sh`,
  `shellcheck scripts/*.sh` — all pass after the fix round.

## Findings

| # | Sev | Finding | Status |
|---|---|---|---|
| 1 | low | `TestEveryAdapterIsDriftChecked` scanned only types declaring `spec()` themselves; an adapter embedding another (`struct{ *ollamaProvider }`) escaped the drift check and inherited hosted/refImages silently. | Fixed: go/types method-set scan (`types.Implements` on T/*T vs `provider`); probe type now fails the test. |
| 2 | low (required) | The Service-level `Can` gate in `Identify`/`Ask` was untested (Tester M7/M9). | Fixed: `TestServiceRefusesUndeclaredCapability`; fails with either gate removed. |
| 3 | nit | A constant missing from `allCapabilities` escaped drift/disabled tests (M16). | Fixed: `driftErrors` flags unlisted capabilities; `TestDriftCheckFlagsUnlistedCapability`. |
| 4 | nit | `&Service{enabled:true}` with nil provider panicked in `Can`/`Hosted` (unreachable via `New`). | Fixed: nil guard; `TestCapabilityNilProvider`. |
| 5 | nit | Service doc comment named only `Enabled()` as nil-safe. | Fixed. |

**Verdict:** approve (after fixes).

Pre-flight: review record updated; plugin `README.md`/help n/a (no
user-visible or capability-claim change); `en.json`/locales n/a (no keys);
ADR n/a (ADR-0126 §6 covers it, no amendment); manifest field/host function
n/a (none added); `architecture/ai-plugin.md` updated (ut-docs PR).

## Deferred (on ut-docs#3108)

- Separate provider per capability for text (`ask_provider` and friends;
  empty = same as `provider`), with the ADR-0126 §9 per-capability notice.
- Voice adapters (speech-to-text, text-to-speech), generate.
- Connection guides wait for the ut-docs#3083 shortlist.
