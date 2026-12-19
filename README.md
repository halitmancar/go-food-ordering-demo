# Moon Bakery

A terminal food ordering assistant built in Go. Explore three fictional shops as two guests. The model can inspect the catalog and propose actions. The terminal alone can approve purchases, tips and cancellations. All balances are simulated and disappear on exit.

## Run without a key

Use Go 1.22+ and PowerShell. The first build downloads the JSON Schema validator.

    "menu","search vegan","set 3 1","set 4 1","order","no","orders","profile","help delivery" | go run .
    go test ./...

The bowl misses the shop minimum. A drink brings checkout to 14 credits. Declining leaves Luna with 40 credits and one delivered order. See the [recorded session](sample.txt).

## Try a conversation

Run `go run .` and enter one command per line.

| Commands | Effect |
| --- | --- |
| `profile`, `guest nova`, `guest luna` | Switch wallets, age eligibility and delivery zones |
| `menu mint pier`, `search vegan rice` | Find matching dishes |
| `set 1 2`, `remove 1`, `clear`, `cart` | Edit and quote a single-shop basket |
| `buy 2 pastry`, then `orbit roll` | Resolve an ambiguous name |
| `revise 2 comet bun, 1 orbit roll` | Replace the proposed basket and get a fresh code |
| `repeat 1`, `order` | Rebuild a basket and request checkout |
| `orders`, `latest`, `show 1`, `tips` | Inspect the session history |
| `tip 1 2`, `cancel 2` | Propose a tip or refund a queued order |
| `help delivery`, `help refund`, `help tip` | Retrieve a guide excerpt with its source ID |

Type CONFIRM followed by a space and the displayed code within two minutes. Read commands preserve it. Edits, rejection (`no`), guest changes and wrong codes invalidate it. Five wrong attempts pause proposals for five minutes. A draft edits the basket immediately. Only approval changes the ledger. Bonus credits are used first. Cancellation restores both balances. New orders stay queued.

## Scenarios and output

    "no" | go run . -scenario weekend.json -checkout -json
    "orders","cancel","2","no" | go run . -scenario rush.json
    go run . -guest nova -ask "help delivery" -now 2026-03-01T12:00:00Z

The weekend fixture starts with an expired tipping window and a ready basket. The rush fixture preloads two paid orders. Use `-json` for validated [events](internal/ui/event.schema.json) with display cards and recent action names.

## Optional language models

Run `go run . MODEL` with a local Ollama model that supports structured output. Use `go run . openai:MODEL` with OPENAI_API_KEY for the Responses API. Cloud mode sends requests, recent context and fictional account data to the provider and may incur charges. Run `go run . -check MODEL` to probe routing. Prefix a command with / to bypass the model.

Try “Which pastries are vegan?” or “İki adet Orbit roll sipariş et”. Local routing selects one command. The cloud adapter can inspect data over several turns and compose a multi-item proposal. Both use allowlisted inputs. Tests use mock HTTP transports.

## Code map

The CLI coordinates `internal/config`, `internal/agent` and `internal/ui`. Session state, checkout and one-time approvals live in `internal/tools`. The embedded [catalog](internal/tools/catalog.json) and [knowledge library](internal/knowledge/library.json) are fictional. Retrieval ranks matching terms, source priority and recency while excluding archived entries.
