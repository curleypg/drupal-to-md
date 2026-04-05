What we're building
drupal-export — a Go CLI tool that connects to a Drupal site's JSON:API (built into Drupal 8+), pulls content, and writes it out as clean Markdown files. Useful for migrations to headless CMSes like Contentlayer, Astro, or any static site generator.

Architecture
Think of it like a three-stage pipeline — fetch → transform → write. Each stage is its own package, which is idiomatic Go and makes the project easy to reason about and extend.
drupal-export/
├── main.go              # Entry point, wires everything together
├── cmd/
│   └── root.go          # CLI commands and flags (using Cobra)
├── client/
│   └── drupal.go        # HTTP client for Drupal JSON:API
├── transform/
│   └── markdown.go      # Converts JSON:API response → Markdown + frontmatter
├── writer/
│   └── file.go          # Writes output files to disk
├── config/
│   └── config.go        # Handles config (base URL, content types, auth)
└── README.md

The three stages in plain English
1. client — Fetch
Makes authenticated HTTP requests to Drupal's JSON:API endpoint (e.g. /jsonapi/node/article). Handles pagination since Drupal pages results at 50 items. Returns raw JSON. This is where you'll learn Go's net/http, structs, and JSON unmarshalling.
2. transform — Convert
Takes the JSON:API response and maps it to a Markdown file with YAML frontmatter — the standard format for headless CMS content. Handles field mapping (title, body, dates, tags). This is the most interesting logic and where you'll learn Go interfaces.
3. writer — Write
Takes the transformed content and writes .md files to disk, organised by content type. Simple, but teaches Go file I/O.

CLI interface it'll expose
bash# Export all articles
drupal-export --url https://mysite.com --type article --out ./content

# Export with basic auth
drupal-export --url https://mysite.com --type page --user admin --pass secret --out ./content

# Export multiple content types
drupal-export --url https://mysite.com --type article,page --out ./content

Key Go concepts you'll learn building this

Structs and JSON unmarshalling — modelling Drupal's JSON:API response shapes
Interfaces — making the transformer swappable (today Markdown, tomorrow JSON)
Error handling — Go's explicit err pattern, which is everywhere in real codebases
net/http — making real HTTP requests
os and bufio — writing files
Cobra — the standard Go CLI library (used by Docker, Kubernetes, Hugo)


Dependencies (minimal by design)

github.com/spf13/cobra — CLI framework
gopkg.in/yaml.v3 — YAML frontmatter generation
That's it. Everything else is Go standard library.


Ready to start scaffolding? We'll begin with main.go and cmd/root.go so you have a working CLI skeleton you can run immediately — then build each stage on top of it.