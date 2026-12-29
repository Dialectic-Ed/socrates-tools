# socrates-tools: tool specs

## search
- Input: `query` (string, required); `max_results` (int, optional, default 5, max 10)
- Calls: `{SEARXNG_URL}/search?q=<query>&format=json` (env `SEARXNG_URL`, default `http://127.0.0.1:8888`)
- Output: `results`, a list of `{title, url, snippet}`
- SearXNG's `content` field becomes our `snippet`
