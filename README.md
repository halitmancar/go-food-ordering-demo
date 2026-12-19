# Moon Bakery

A Go CLI for a fictional bakery. Try the offline demo with Go 1.22+ in PowerShell.

    "menu", "order", "no" | go run .

Run `go run .` interactively and enter menu, order, tip or cancel. Each change requires CONFIRM followed by the displayed code on the next line. State lives in memory. Credits are fictional.

For natural language, run `go run . MODEL` with an installed local Ollama model supporting structured output. A JSON string enum limits tool selection. Only the CLI reads approvals.

Run tests with `go test ./...`.
