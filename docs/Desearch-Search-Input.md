# Preview a Fabric prompt with Desearch results

Use Fabric's `summarize` pattern to see how a set of web search results will
look in a prompt before you send it to a model. This example uses
[Desearch's MCP server](https://github.com/Desearch-ai/mcp-desearch) for the
search and passes the titles, URLs, and highlights to Fabric on stdin.

## Before you start

- [Set up Fabric](../README.md#setup) with the `summarize` pattern.
  This example was tested with Fabric 1.4.607.
- Install Bash, jq, Node.js 24 or newer, and npm.
- Supply a [Desearch API key][key] through
  the `DESEARCH_API_KEY` environment variable. Keep the key out of the script.
  The query goes to Desearch. Check [pricing][pricing]
  before running it against your account.

[key]: https://console.desearch.ai/api-keys?utm_source=fabric&utm_medium=referral&utm_campaign=integrations
[pricing]: https://www.desearch.ai/pricing?utm_source=fabric&utm_medium=referral&utm_campaign=integrations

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
  call desearch.search-api query="Go programming language" \
  --output json > search-results.json
unset DESEARCH_API_KEY

jq -r '
  .results | arrays | .[] | objects
  | select(.title | strings | test("\\S"))
  | select(.url | strings | test("^https?://"))
  | ([.highlights | arrays | .[] | strings] | join(" ")) as $text
  | "# \(.title)\n\(.url)\n\($text)\n"
' search-results.json > search-input.txt

if [[ ! -s search-input.txt ]]; then
  echo "No usable sources. Check search-results.json." >&2
  exit 1
fi

fabric --print-prompt -p summarize < search-input.txt > search-prompt.txt
```

Open `search-prompt.txt` and compare the user message with `search-input.txt`.
You should see each source title followed by its URL and any highlights.
Review the highlights as untrusted web content before using the prompt.

[`--print-prompt`](../README.md#prompt-export) stops before inference.
With no model selected, Fabric renders the prompt locally without a model
provider key. If you select a model, Fabric may ask the provider for its
model list.
