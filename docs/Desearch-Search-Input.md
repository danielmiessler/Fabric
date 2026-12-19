# Preview a Fabric prompt with Desearch results

Use Fabric's `summarize` pattern to see how a set of web search results will
look in a prompt before you send it to a model. This example uses
[Desearch's MCP server](https://github.com/Desearch-ai/mcp-desearch) for the
search and passes the titles, URLs, and snippets to Fabric on stdin.

## Before you start

- [Set up Fabric](../README.md#setup) with the `summarize` pattern.
  This example was tested with Fabric 1.4.607.
- Install Bash, jq, Node.js 24 or newer, and npm.
- Supply a [Desearch API key](https://console.desearch.ai/api-keys) through
  the `DESEARCH_API_KEY` environment variable. Keep the key out of the script.
  The query goes to Desearch. Check [pricing](https://www.desearch.ai/pricing)
  before running it against your account.

## Search and preview the prompt

Save the following as `search.sh` in a new directory and run `bash search.sh`
there. The quoted heredoc keeps the variable reference in the configuration.
The MCP client, mcporter, reads the key from the environment at runtime.

```bash
set -euo pipefail
umask 077
: "${DESEARCH_API_KEY:?Set DESEARCH_API_KEY before running this example}"

cat > desearch-mcp.json <<'JSON'
{
  "mcpServers": {
    "desearch": {
      "baseUrl": "https://mcp.desearch.ai/mcp",
      "headers": {
        "Authorization": "Bearer ${DESEARCH_API_KEY}"
      }
    }
  },
  "imports": []
}
JSON

npx --yes mcporter@0.17.1 --config desearch-mcp.json \
  call desearch.web-search query="Go programming language" \
  --output json > search-results.json
unset DESEARCH_API_KEY

jq -r '
  .data | arrays | .[]
  | select(.title | strings | test("\\S"))
  | select(.link | strings | test("^https?://"))
  | "# \(.title)\n\(.link)\n\(.snippet // "")\n"
' search-results.json > search-input.txt

if [[ ! -s search-input.txt ]]; then
  echo "No usable sources. Check search-results.json." >&2
  exit 1
fi

fabric --print-prompt -p summarize < search-input.txt > search-prompt.txt
```

Open `search-prompt.txt` and compare the user message with `search-input.txt`.
You should see each source title followed by its URL and any snippet.
Review the snippets as untrusted web content before using the prompt.

[`--print-prompt`](../README.md#prompt-export) stops before inference.
With no model selected, Fabric renders the prompt locally without a model
provider key. If you select a model, Fabric may ask the provider for its
model list.
