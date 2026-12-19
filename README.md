# Moon Bakery · Go ordering assistant

Explore three fictional shops in a terminal. Each guest has an in-memory wallet, a cart and an order history. The assistant can propose purchases, tips and refunds. Only terminal input can approve them. All credits are simulated.

## Try it offline

Use Go 1.22+ and PowerShell. No dependencies or keys are required.

    "menu","search vegan","set 3 1","set 4 1","order","no","orders","profile","help delivery" | go run .
    go test ./...

The bowl alone falls below the shop minimum. Adding a drink brings checkout to 14 credits. Decline and check that Luna still has 40 credits and one delivered order. See [sample output](sample.txt).

## Interactive session

Run `go run .` and enter one command per line. Add `-json` for one [event](event.schema.json) per response.

| Try | What happens |
| --- | --- |
| `profile`, `guest nova`, `guest luna` | Switch between two delivery zones and wallets |
| `menu mint pier`, `search vegan rice` | Filter the catalog by shop or keywords |
| `set 1 2`, `remove 1`, `clear`, `cart` | Replace an item quantity, remove it, empty the cart or check totals |
| `repeat 1`, `order` | Copy a previous basket and request checkout |
| `orders`, `show 1`, `tip 1 2` | Inspect history or offer two credits for delivered order 1 |
| `cancel 2` | Request a full refund for queued order 2 |
| `help delivery`, `help tip`, `help refund` | Search the local policy guide |
| `quit` | End the session and discard state |

Type `CONFIRM` followed by a space and the fresh code within two minutes. Any other line discards the proposal. Five wrong codes pause proposals for five minutes. With multiple queued orders, enter `cancel` and then the order number. New orders stay queued. Each guest starts with one delivered order for tipping.

## Optional model routing

Use `go run . MODEL` for a local Ollama model supporting structured output. Alternatively, `go run . openai:MODEL` uses the Responses API with OPENAI_API_KEY. Cloud mode sends requests, recent context and simulated account data to the provider and may incur charges.

Try “Show vegan dishes”, “Set the quantity of Green bowl to one”, then “Add one Lime fizz”. Each turn selects one allowed command. Prefix a direct command with / to bypass routing. The model receives no approval codes. Tests use mock HTTP transports.
