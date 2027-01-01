Because Miller already has a strong technical reputation, thorough documentation, and a 10k+ star
foundation, the highest-leverage way to grow awareness isn't building more features—it is capturing
"intent-driven" discovery where developers are actively trying to solve a messy data problem right
now.  In the context of AEO (Answer Engine Optimization) and low-effort organic growth, here are the
most effective levers you could pull without turning maintenance into a second full-time job:

1. Capture "Problem-First" Prompts (AEO & Search)

LLMs and search engines recommend tools based on the exact problem phrases found in documentation and high-authority community threads. Right now, Miller's docs are very clear on what Miller is, but you can capture more AI recommendations by explicitly publishing short, standalone pages or recipes targeting how people ask questions:

- Target "Vs." and Migration Queries: People constantly ask AI assistants: "DuckDB vs qsv vs Miller"
  or "How to do [specific jq/awk/pandas task] in Miller." Having a dedicated, concise "Miller vs.
  awk / jq / qsv / DuckDB" page in your ReadTheDocs gives answer engines clean, quotable ground
  truth on when Miller is the superior choice (e.g., streaming heterogeneous JSONL, zero-dependency
  single binary, stateful record-by-record DSL).
- Create an llms.txt File: Adding a clean /llms.txt (and /llms-full.txt) to miller.readthedocs.io
  makes it effortless for AI coding agents (like Claude Code, Cursor, and Copilot) to ingest
  Miller's exact syntax. When AI agents write accurate mlr one-liners on the first try, users
  actually run them and adopt the tool.

2. Position Miller for the "AI Agent & Data Prep" Era

The biggest shift in CLI usage right now is AI agents running shell commands and engineers preparing datasets for LLM pipelines:

- JSONL / LLM Log Wrangling: Millions of developers are suddenly dealing with massive .jsonl files
  (evals, fine-tuning datasets, API logs). Highlighting "Processing massive JSONL files without
  running out of RAM" right near the top of your README taps directly into a massive, modern pain
  point where Miller shines over jq or Python scripts.
- Agent-Friendly CLI Patterns: Developers love tools that agents can use cleanly without
hallucinating flags. Emphasizing Miller's predictable, composable verbs (mlr --jsonl filter ... then
stats1 ...) positions it as the ideal data-munging tool for automated workflows.

3. Low-Effort "Cookbook" Distribution

You don't need to aggressively market on social media; instead, plant high-utility seeds in places that index well for years:

- GitHub Topics & Ecosystem Lists: Ensure your repo tags and awesome-* lists (like awesome-cli-apps,
  awesome-data-engineering, awesome-go) highlight modern use cases like jsonl, parquet (if
  applicable/interoperable), and etl.
- Short "Show, Don't Tell" Gists / Posts: Whenever you answer a tricky question in GitHub
  Discussions or Issues, turning that into a 150-word "Recipe of the Month" or sharing a single cool
  one-liner on Hacker News / Mastodon / Bluesky (e.g., "Converting nested JSON logs to flattened CSV
  stats in one streaming pass") tends to get bookmarked heavily by devops and data folks.

4. Make the First 30 Seconds Frictionless

- Copy-Pasteable "Aha!" Examples at the Top: Your README currently leads with architecture and
  installation badges before showing a real command. Moving 3 dead-simple, high-impact one-liners
  (e.g., CSV group-by aggregation, JSON-to-CSV conversion, and in-place column math) above the fold
  lets a skimming visitor immediately see why they should brew install miller right now.

## Status

- README leads with copy-pasteable one-liners (item 4, plus the JSONL point from item 2):
  https://github.com/johnkerl/miller/pull/2367. Adds `docs/src/llm-calls.jsonl` so the JSONL
  example is reproducible.
- llms.txt (item 1): https://github.com/johnkerl/miller/pull/2368. Adds `docs/src/llms.txt`, links
  to it from the README and `ai.md`, and adds a `<link rel="alternate">` to every docs page's
  `<head>` via `docs/overrides/main.html`.
- Agent-friendly CLI (item 2): already in place before this plan, via `ai.md`, `agent-skill.md`,
  `mcp-server.md`, `mlr skill install`, and `mlr mcp`. The remaining gap was promotion, which the
  README link in https://github.com/johnkerl/miller/pull/2368 covers.

## How llms.txt gets served

- Read the Docs serves `llms.txt` and `llms-full.txt` at the domain root
  (https://miller.readthedocs.io/llms.txt) from the build output of the project's **default
  version**. For MkDocs the file only has to be in `docs_dir` (`docs/src`). See
  https://docs.readthedocs.com/platform/en/stable/reference/llms-txt.html.
- The default version is the latest release tag (6.23.1 as of December 2026), so the root URL
  starts working with the first release that includes the file. Until then it's at
  https://miller.readthedocs.io/en/latest/llms.txt.
- Option: a Read the Docs "exact redirect" from `/llms.txt` to `/en/latest/llms.txt` would make the
  root URL work immediately, and would track `latest` rather than the release.

## How models find llms.txt

- Agents and tools that probe `https://SITE/llms.txt` when given a docs URL. Which ones do this,
  and how reliably, is unverified.
- Doc-indexing services that take an llms.txt URL. The most useful is Context7, which coding agents
  query through its MCP server.
- Training crawls may pick it up like any public page. No major model provider is known to treat
  llms.txt specially when crawling, so this is a minor benefit.
- Links: README, `ai.md`, and the `<head>` link on every docs page.

## Next steps

- After the next release, check that https://miller.readthedocs.io/llms.txt resolves.
- Submit to Context7 at https://context7.com/add-library (or its API,
  https://context7.com/docs/api-reference/add-library/add-an-llmstxt-file). Things to check first:
  - Whether Context7 already indexes Miller from the GitHub repo: search https://context7.com for
    "miller".
  - Context7 indexes the Markdown files that llms.txt links to. Our links go to HTML pages, so see
    what it actually picks up.
- Public llms.txt directories are mainly for people to browse, and no agent is known to read them.
  Low value; submit only if it's free and quick:
  - llmstxt.site: https://github.com/krish-adi/llmstxt-site (submission form)
  - llms.txt hub: https://www.producthunt.com/products/llms-txt-hub
  - llmstxtdirectory.org: https://www.producthunt.com/products/llmstxtdirectory-org (add by
    messaging its creator on X)
  - /llms.txt directory form: https://tally.so/r/wAydjB
- `llms-full.txt`: possibly generated during the docs build from `mlr help` output (verbs,
  functions, keywords, flags), so it stays in sync with each release.
- "Miller vs. jq / awk / qsv / DuckDB" comparison page (item 1). Existing material to build on:
  the "Related tools" section of `why.md`, and `unix-toolkit-context.md`.
- GitHub topics (item 3): the repo has `csv`, `json`, `tsv`, `streaming-data`, and others, but not
  `jsonl`, `json-lines`, `etl`, or `llm`.
- Awesome-lists and "recipe" posts (item 3): not started.
