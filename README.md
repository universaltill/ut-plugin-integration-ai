# AI Assistant (`com.universaltill.integration-ai`)

Installing this plugin **switches on** Universal Till's AI features:

- 📷 **Identify by camera** on the sale screen (barcode failed? photograph
  the product and pick the match),
- 💬 **Ask your till** on the Reports page (plain-language questions
  about sales, stock and till activity) — it also explains the till's
  settings and, for a few safe on/off ones, proposes the change for you
  to confirm,
- ✂️ **Background removal** for item and category photos, run by your own
  [rembg](https://github.com/danielgatis/rembg) service — see
  [Background removal](#background-removal) below. The button on the
  item and category photo pickers arrives with a coming till release
  (ut-docs#3127); until then these settings are stored but unused.

By default identify and Ask run against **your own [Ollama](https://ollama.com)
server** — on the till, a machine in the store, or your homelab. Nothing
leaves your infrastructure, there is no account and no metering. Uninstall
(or disable) the plugin and every AI feature disappears again.

A shop that would rather use a hosted provider can opt in with its own
API key — see [Hosted provider (opt-in)](#hosted-provider-opt-in) below.

## Settings (Plugins → AI Assistant → Settings)

| key | default | meaning |
|---|---|---|
| `provider` | `self_hosted` | A dropdown on the settings page since 2.4.0 (the address and key fields show only when the choice uses them; till 0.31.9+, ut-docs#2832): `self_hosted` (Ollama, the default), `openai_compatible` (your own OpenAI-compatible server — LM Studio, vLLM, llama.cpp — at `endpoint`), or `claude` / `openai` (both hosted, need `api_key`). Any other value (an older free-text entry) behaves as `self_hosted` and stays selectable until you change it. |
| `endpoint` | `http://localhost:11434` | your Ollama server URL (self-hosted), or your OpenAI-compatible server's base URL (`openai_compatible`; an address with no path gets `/v1` added, e.g. `http://192.168.1.50:1234` → `…:1234/v1`). Must be an `http://` or `https://` address; the plugin can connect to this address and no other on your network. Plain `http://` works only for this machine or your local network — a public address needs `https://`. |
| `vision_model` | `llama3.2-vision` | model for camera identify — with another `provider` this names that provider's model instead (blank = `claude-haiku-4-5` for `claude`, `gpt-4o-mini` for `openai`, `llama3.2-vision` for `openai_compatible`). For `claude` it is also the model Ask your till uses. |
| `ask_model` | `llama3.2` | tool-capable model for Ask your till — self-hosted, `openai_compatible` and `openai` (blank = `gpt-4o-mini` for `openai`). Not used with `claude`, which asks with `vision_model`. |
| `api_key` | *(empty)* | your own API key. Stored masked and encrypted at rest. Required for `provider = claude` or `openai`; optional for `openai_compatible` (sent only to your `endpoint`, and only if your server wants one); never used when self-hosted. |
| `image_provider` | `self_hosted` | provider for background removal. Only `self_hosted` (your own rembg service) exists today; **any other value switches background removal off** — never a hosted call. |
| `image_endpoint` | *(empty)* | your rembg server's base URL, e.g. `http://192.168.1.20:7000`. Empty = background removal off. Must be a plain `http`/`https` URL; the till checks it each time it calls the service and treats anything else as off. |
| `image_model` | `birefnet-general-lite` | the rembg model. Only `birefnet-general-lite` or `u2netp` are accepted; any other value switches background removal off and the settings page says so. |

On the Ollama machine: `ollama pull llama3.2-vision && ollama pull llama3.2`.

Settings changes apply on the next identify, question or background removal; nothing is cached.
Updating from 1.x keeps every value you saved.

## What the plugin may do (permissions)

The till asks you to grant these at install (the admin grants `ai.tools.write:catalog` on the plugin's settings page, ADR-0153):

| permission | why |
|---|---|
| `events:receive` | answer the camera button and the Ask panel |
| `net:@setting:endpoint`, `http:lan` | reach your Ollama or OpenAI-compatible server at the `endpoint` address — on this till or on your shop network — and nothing else there |
| `net:api.openai.com`, `net:api.anthropic.com` | used only when you set `provider` to `openai` or `claude` |
| `view:inventory` | read item names, SKUs, which items have a photo and the reference photos themselves for identify, and stock levels for Ask |
| `view:sales`, `view:audit` | read sales totals, best sellers, payment totals and till-activity counts for Ask (counts only — never customer data or audit details) |
| `view:shop` | read the settings explanations (label, help, link, and the current value of non-secret settings) so Ask can explain any setting |
| `ai.agent`, `ai.send.*` | mark this plugin as the AI assistant and let it be given sales, catalogue, stock, staff and till-activity data (the admin's per-class checkboxes, ADR-0153) |
| `ai.tools.write:catalog` | let the assistant PROPOSE changes to item name, price, category or barcode. Nothing is changed until you press Confirm on the till's own card, and only if your role may edit the catalog; a cashier can never confirm a change, and the item thumbnails and links are not shown to them |
| `ai.tools.write:settings` | let Ask propose a change to a short allow-list of settings. Installs **not granted**: an admin grants it on this plugin's settings page. The till shows every change on its own confirmation card and applies it only after you press Confirm, as you, with the same audit entry as the Settings screen. Tax, payments, fiscal, users, updates and AI settings can never be changed this way |
| `ui:slot:reports.panels`, `ui:page` | draw the Ask your till panel on Reports |

The plugin reads through read-only views and cannot change anything itself.
It can only ask the till to change catalog items (name, price, category, or a
barcode for an item that has none) or a short list of settings: the till shows
exactly what will change and applies it only after you press Confirm, under
your own role. Questions such as "which items have no barcode?" are answered
with item thumbnails and links drawn by the till. A suggestion only adds an
item to the basket when the cashier taps it.

Background removal needs no permission here: the till itself calls your
rembg service with the `image_*` settings below; the plugin's code never
sees the photo.

## Background removal

The item and category photo pickers can cut the product out of its
background and make a clean square tile (the picker button ships with a
coming till release, ut-docs#3127). It runs on **your own rembg
service** — a small HTTP server (`rembg s`, Docker image
`danielgatis/rembg`) on the same machine as Ollama or any machine the till
can reach. The photo goes to that service and nowhere else. It is
configured separately from camera identify and Ask your till: you can use
background removal with those off, and the other way round.

1. Run rembg, for example `docker run -d -p 7000:7000 danielgatis/rembg s --host 0.0.0.0 --port 7000`.
2. Set `image_endpoint` to its URL (`http://<that machine>:7000`).
3. Keep `image_model` on an allowed model:

| model | licence of the model weights | when to use |
|---|---|---|
| `birefnet-general-lite` (default) | BiRefNet — [MIT](https://github.com/ZhengPeng7/BiRefNet/blob/main/LICENSE) | best quality; needs a reasonable CPU or a GPU |
| `u2netp` | U²-Net — [Apache-2.0](https://github.com/xuebinqin/U-2-Net/blob/master/LICENSE) | small and fast, for weak CPUs |

> ⚠️ **rembg's own default model, `bria-rmbg`, needs a paid commercial
> licence from BRIA.** The till always tells rembg which model to use, so
> it never runs `bria-rmbg` by accident, and it **refuses** any `bria-*`
> or other unlisted model: background removal then stays off.

The till waits up to 90 seconds for an answer (CPU inference is slow) and
falls back to the plain photo if the service is unreachable or answers
something unusable. Nothing here is on the sale path.

## Hosted provider (opt-in)

Set `provider` to `claude` or `openai` and enter your **own** API key for
that vendor in `api_key`. This is a shop-chosen, shop-paid alternative:

- **What leaves the shop.** With a hosted provider, what the AI features
  work on is sent to that provider's servers (Anthropic or OpenAI, both
  United States): for camera identify, the product photo plus your
  catalog's item names, SKUs and reference photos; for Ask your till, your
  questions together with the sales and stock figures used to answer them. The settings page shows this notice above
  the key field. Self-hosted keeps all of it on your own hardware.
- **Your account, your cost.** The key is your own account with that
  provider; you pay them directly. Universal Till holds no account with
  any AI vendor and nothing in the product depends on one being set.
- **Fail-safe.** Only the exact values `claude` or `openai` select a
  hosted provider. A typo, a different spelling or any other value falls
  back to self-hosted — never forward to a paid API. `claude`/`openai`
  with no key leaves AI unconfigured (not silently Ollama).
- **Today's coverage.** `provider = claude` and `provider = openai` both
  run camera identify and Ask your till.
- **Switching back.** Set `provider` to `self_hosted` (or clear it); the
  Ollama settings above apply again immediately.

## Your own OpenAI-compatible server

`provider = openai_compatible` points both features at any server that
speaks the OpenAI Chat Completions API — LM Studio, vLLM, llama.cpp's
server (or Ollama's own `/v1`) — at the `endpoint` address, with
`vision_model` / `ask_model` naming its models. `api_key` is optional and
goes only to that server. What is sent is the same as for a hosted
provider (the photo and catalog for identify, questions and figures for
Ask) but it goes to **whatever server `endpoint` names**: your own machine
keeps it in the shop; a public address sends it there. No reference photos
are sent, as with Ollama. Without an `endpoint` AI stays unconfigured.

## How it works

Since 2.0.0 the plugin carries the AI engine itself: a WebAssembly module
(`runtime: "wasm"`, written in Go on the official guest SDK
`github.com/universaltill/universal-till/sdk/plugin`) that the till runs
in its sandbox. Before 2.0.0 the plugin shipped no code and only
configured the till's built-in engine.

- **Identify by camera.** The till owns the camera button and the overlay.
  It sends the photo to the plugin as a background job
  (`catalog.identify`); the plugin reads the active catalog
  (`catalog.items.v1`), with a hosted provider also up to 60 reference
  photos — confirmed photos first, then thumbnails, newest first, from the
  till's `catalog.photos.v1` list of photographed items — asks the model for at most three matches, and answers them as
  suggestions. Tapping one adds the item exactly as if it had been
  scanned, and the till keeps the photo as that item's newest reference
  photo for next time. The sale never waits on it: barcode scan and search
  stay the primary path. The till shows "Identification failed — scan or
  search instead" when the model can't be reached.
- **Ask your till.** A panel on Reports. Asking starts a background job
  that runs a tool loop: the model may call five read-only tools (daily
  sales, best sellers, payment breakdown, stock levels, till-activity
  counts), each answered by one of the till's read views, for at most six
  rounds and two minutes. The answer appears under the question.
- **While the till still has its own engine** (until ut-docs#2851 removes
  it), the plugin's camera button replaces the built-in one, and Reports
  also shows the till's own Ask card next to this plugin's panel.

Known limits, compared with the till's built-in engine:

- **Each model call must answer within 30 seconds.** The till cuts off a
  plugin's web request whose reply hasn't started after 30 s
  (ut-docs#4035), and Ollama replies only when it has finished. A slow
  vision model on a small machine therefore shows "Identification
  failed" where the built-in engine waited up to 90 s. Until that's fixed,
  use a smaller/faster model, or the till's `UT_AI_*` settings.
- When Ask isn't available (AI not set up), the
  panel is hidden by not answering; the till logs one warning line per
  Reports visit for that.

- The assistant learns the shop's name and currency from the till's
  `shop.context.v1` view. On an older till without that view it falls back
  to "this shop" and amounts in minor units with two decimal places, which
  is wrong for a zero-decimal currency such as JPY.
- Reference photos: on a till with the `catalog.photos.v1` view
  (ut-docs#4094) the plugin opens only items that have a photo, confirmed
  photos first, newest first, so a photographed item is sent whatever its
  name. On an older till it falls back to the first 64 catalog items by
  name, the most it may open per identify.
- Large catalogs: like the built-in engine, the model is sent the first
  500 active items by name. With a hosted provider (Claude, OpenAI) the
  plugin reads the whole catalog (up to 10,000 items, inactive ones
  included), so a photographed item past the 500th
  name is still sent and can be matched (ut-docs#4106). An item past the
  500th name **without** a photo can't be matched yet (ut-docs#4288).
- The till's audit log no longer gets an `ai_identify` / `ai_ask` row per
  use; it still records `ai_identify_confirmed` when a cashier picks a
  suggestion.

## Development

```sh
go test ./...                 # engine + handlers on plugin.FakeHost
scripts/build.sh              # GOOS=wasip1 GOARCH=wasm → bin/plugin.wasm
scripts/validate.sh           # manifest sanity (needs the built module)
scripts/guard-plugin-i18n.sh  # locale bundle drift
scripts/package.sh            # dist/<id>_<version>_universal.tar.gz
```

`src/ai` is the engine (Ollama, OpenAI, OpenAI-compatible and Claude
providers, ported from the till's `internal/ai`); `src/app` wires it to the till's events, views
and settings; `src/main.go` is `plugin.Run`. User-facing text lives in
`locales/*.json` (`en` is the base). Release = tag `v<version>` matching
`manifest.json`, cut automatically on merge when the version moved.
