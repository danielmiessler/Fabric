<div align="center">
    <a href="https://go.warp.dev/fabric" target="_blank">
        <sup>Special thanks to:</sup>
        <br>
        <img alt="Warp sponsorship" width="400" src="https://raw.githubusercontent.com/warpdotdev/brand-assets/refs/heads/main/Github/Sponsor/Warp-Github-LG-02.png">
        <br>
        <h>Warp, built for coding with multiple AI agents</b>
        <br>
        <sup>Available for macOS, Linux and Windows</sup>
    </a>
</div>

<br>

<div align="center">

<img src="./docs/images/fabric-logo-gif.gif" alt="fabriclogo" width="400" height="400"/>

# `fabric`

[![Static Badge](https://img.shields.io/badge/mission-human_flourishing_via_AI_augmentation-purple)](https://github.com/danielmiessler/fabric)
<br />
[![GitHub top language](https://img.shields.io/github/languages/top/danielmiessler/fabric)](https://github.com/danielmiessler/fabric)
[![GitHub last commit](https://img.shields.io/github/last-commit/danielmiessler/fabric)](https://github.com/danielmiessler/fabric/commits/main)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](https://opensource.org/licenses/MIT)
[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/danielmiessler/fabric)

<div align="center">
<h4><code>fabric</code> is an open-source framework for augmenting humans using AI.</h4>
</div>

<p align="center">
  <strong>English</strong> ·
  <a href="README.ar.md">العربية</a> ·
  <a href="README.zh.md">中文</a>
</p>

![Screenshot of fabric](./docs/images/fabric-summarize.png)

</div>

[Updates](#updates) •
[What and Why](#what-and-why) •
[Philosophy](#philosophy) •
[Installation](#installation) •
[Usage](#usage) •
[REST API](#rest-api-server) •
[Examples](#examples) •
[Just Use the Patterns](#just-use-the-patterns) •
[Custom Patterns](#custom-patterns) •
[Helper Apps](#helper-apps) •
[Meta](#meta)

</div>

## What and why

Since the start of modern AI in late 2022 we've seen an **_extraordinary_** number of AI applications for accomplishing tasks. There are thousands of websites, chat-bots, mobile apps, and other interfaces for using all the different AI out there.

It's all really exciting and powerful, but _it's not easy to integrate this functionality into our lives._

<div class="align center">
<h4>In other words, AI doesn't have a capabilities problem—it has an <em>integration</em> problem.</h4>
</div>

**Fabric was created to address this by creating and organizing the fundamental units of AI—the prompts themselves!**

Fabric organizes prompts by real-world task, allowing people to create, collect, and organize their most important AI solutions in a single place for use in their favorite tools. And if you're command-line focused, you can use Fabric itself as the interface!

## Updates

For a deep dive into Fabric and its internals, read the documentation in the [docs folder](https://github.com/danielmiessler/Fabric/tree/main/docs). There is
also the extremely useful and regularly updated [DeepWiki](https://deepwiki.com/danielmiessler/Fabric) for Fabric.

<details>
<summary>Click to view recent updates</summary>

Dear Users,

We've been doing so many exciting things here at Fabric, I wanted to give a quick summary here to give you a sense of our development velocity!

Below are the **new features and capabilities** we've added (newest first):

### Recent Major Features

- [v1.4.695](https://github.com/danielmiessler/fabric/releases/tag/v1.4.695) (Dec 28, 2026) — **Faster CI and Release Builds**: Release builds can now reuse their dedicated Go build cache, introduced in [v1.4.660](https://github.com/danielmiessler/fabric/releases/tag/v1.4.660), even after dependency updates. CI also runs race detection tests ([v1.4.670](https://github.com/danielmiessler/fabric/releases/tag/v1.4.670)) and Nix formatting checks ([v1.4.654](https://github.com/danielmiessler/fabric/releases/tag/v1.4.654)) in parallel with the main Go tests, can refresh its test caches every four hours from `main` ([v1.4.690](https://github.com/danielmiessler/fabric/releases/tag/v1.4.690)), and has fixes for order-dependent tests and wider race detection coverage ([v1.4.692](https://github.com/danielmiessler/fabric/releases/tag/v1.4.692)).
- [v1.4.693](https://github.com/danielmiessler/fabric/releases/tag/v1.4.693) (Dec 28, 2026) — **More Efficient Streaming**: Fabric accumulates streamed replies without repeatedly copying the text received so far, reducing memory allocations for long responses while keeping terminal output and saved sessions unchanged.
- [v1.4.689](https://github.com/danielmiessler/fabric/releases/tag/v1.4.689) (Dec 28, 2026) — **YouTube Playlist and Transcript Options**: Adds `--playlist-skip-errors`, which continues through a YouTube playlist when some videos fail and lists the failed videos on stderr, along with Suprsonic as a third opt-in transcript source ([v1.4.677](https://github.com/danielmiessler/fabric/releases/tag/v1.4.677)).
- [v1.4.687](https://github.com/danielmiessler/fabric/releases/tag/v1.4.687) (Dec 28, 2026) — **HaryAI, Wafer, and OakLM Providers**: Adds OakLM as an OpenAI-compatible provider, following HaryAI and Wafer in [v1.4.675](https://github.com/danielmiessler/fabric/releases/tag/v1.4.675). See [Supported AI Providers](#supported-ai-providers).
- [v1.4.683](https://github.com/danielmiessler/fabric/releases/tag/v1.4.683) (Dec 28, 2026) — **Terminal UI**: Adds `fabric --tui`, an interactive terminal UI for picking a pattern and a model, entering input, and watching the reply stream. See [Terminal UI](#terminal-ui).
- [v1.4.679](https://github.com/danielmiessler/fabric/releases/tag/v1.4.679) (Dec 28, 2026) — **SerpApi Web Search**: Adds `--serpapi_search`, bringing Fabric to 13 standalone web search flags. See [Optional web search](#optional-web-search).
- [v1.4.668](https://github.com/danielmiessler/fabric/releases/tag/v1.4.668) (Dec 26, 2026) — **Many More AI Providers**: Since April, the README's provider list has grown by 71 providers, including Claude Code through the local CLI ([v1.4.481](https://github.com/danielmiessler/fabric/releases/tag/v1.4.481)), llama.cpp ([v1.4.496](https://github.com/danielmiessler/fabric/releases/tag/v1.4.496)), local Apple Foundation Models ([v1.4.497](https://github.com/danielmiessler/fabric/releases/tag/v1.4.497)), OpenCode Zen and Go ([v1.4.504](https://github.com/danielmiessler/fabric/releases/tag/v1.4.504)), OVHcloud, DropRouter, Ainestra Cloud, Voight, and dozens of OpenAI-compatible providers and routers contributed by the community. See [Supported AI Providers](#supported-ai-providers).
- [v1.4.651](https://github.com/danielmiessler/fabric/releases/tag/v1.4.651) (Dec 26, 2026) — **Smarter `--thinking=off`**: Fabric now discovers how each model turns reasoning off, using the OpenRouter model list and the public OpenAI model pages, instead of relying on a list of model names, so new models work without a Fabric release.
- [v1.4.633](https://github.com/danielmiessler/fabric/releases/tag/v1.4.633) (Dec 24, 2026) — **Exa and Olostep Web Search**: Adds `--exa_search` and `--olostep_search`. Fabric now ships 12 standalone web search flags, including Serply, Firecrawl, Keenable (no API key required), Sofya, SearchApi, Parallel, SpecStream, Context.dev, TinyFish, and Perplexity, all documented in one [Optional web search](#optional-web-search) reference.
- [v1.4.610](https://github.com/danielmiessler/fabric/releases/tag/v1.4.610) (Dec 16, 2026) — **Tapline and TranscriptFetch for YouTube**: Adds opt-in hosted sources for YouTube transcripts, comments, metadata, and playlists, with TranscriptFetch added as a second transcript source in [v1.4.644](https://github.com/danielmiessler/fabric/releases/tag/v1.4.644).
- [v1.4.517](https://github.com/danielmiessler/fabric/releases/tag/v1.4.517) (Oct 9, 2026) — **Arabic and Turkish Localization**: Adds Arabic localization with Bahrain and Saudi regional variants, following Turkish in [v1.4.475](https://github.com/danielmiessler/fabric/releases/tag/v1.4.475).
- [v1.4.514](https://github.com/danielmiessler/fabric/releases/tag/v1.4.514) (Oct 5, 2026) — **Prompt Export**: Adds `--print-prompt`, which renders the composed chat messages and exits without calling a model.
- [v1.4.508](https://github.com/danielmiessler/fabric/releases/tag/v1.4.508) (Oct 3, 2026) — **Configurable CORS**: Adds configurable CORS support to the REST and Ollama servers, with origins set through flags or environment variables.
- [v1.4.487](https://github.com/danielmiessler/fabric/releases/tag/v1.4.487) (Sep 28, 2026) — **Code Block Extraction**: Adds `--extract` and `--extract-last` to output only the first or last fenced code block of a response.
- [v1.4.484](https://github.com/danielmiessler/fabric/releases/tag/v1.4.484) (Sep 26, 2026) — **Workflows**: Adds `--workflow` for sequential pattern composition, chaining multiple patterns from a YAML or JSON file and piping each step's output into the next.
- [v1.4.469](https://github.com/danielmiessler/fabric/releases/tag/v1.4.469) (Aug 3, 2026) — **Web App PDF Handling**: Replaces the PDF.js pipeline with a pdf-inspector WASM worker, and sends one chat request for all attached files instead of one per file.
- [v1.4.460](https://github.com/danielmiessler/fabric/releases/tag/v1.4.460) (Jul 24, 2026) — **Claude Opus 5**: Adds Claude Opus 5 support and refreshes dependencies, following Claude Opus 4.8 in [v1.4.453](https://github.com/danielmiessler/fabric/releases/tag/v1.4.453), Claude Fable 5 in [v1.4.455](https://github.com/danielmiessler/fabric/releases/tag/v1.4.455), and Claude Sonnet 5 in [v1.4.457](https://github.com/danielmiessler/fabric/releases/tag/v1.4.457).
- [v1.4.450](https://github.com/danielmiessler/fabric/releases/tag/v1.4.450) (Apr 23, 2026) — **GrokAI Search Grounding**: Adds search grounding for GrokAI through the xAI Responses API, returning grounded results with real source URLs.
- [v1.4.447](https://github.com/danielmiessler/fabric/releases/tag/v1.4.447) (April 16, 2026) — **Claude Opus 4.7**: Updates the Anthropic SDK to v1.37.0 and adds the new [Claude Opus 4.7](https://www.anthropic.com/news/claude-opus-4-7) to the available models, including 1M-token context window support.
- [v1.4.437](https://github.com/danielmiessler/fabric/releases/tag/v1.4.437) (March 16, 2026) — **OpenAI Codex PLugin**: Fabric now supports using OpenAI Codex (with your OpenAI subscription) as a backend!
- [v1.4.417](https://github.com/danielmiessler/fabric/releases/tag/v1.4.417) (Feb 21, 2026) — **Azure AI Gateway Plugin**: Added Azure AI Gateway plugin supporting multiple backends (AWS Bedrock, Azure OpenAI, Google Vertex AI) through a unified Azure APIM Gateway with shared subscription key authentication.
- [v1.4.416](https://github.com/danielmiessler/fabric/releases/tag/v1.4.416) (Feb 21, 2026) — **Azure Entra ID Authentication**: Added Azure Entra ID authentication plugin with shared Azure utilities, Entra ID/MSAL support, and extracted common Azure logic into a reusable `azurecommon` package.
- [v1.4.380](https://github.com/danielmiessler/fabric/releases/tag/v1.4.380) (Jan 15, 2026) — **Microsoft 365 Copilot Integration**: Added support for corporate Microsoft 365 Copilot, enabling enterprise users to leverage AI grounded in their organization's Microsoft 365 data (emails, documents, meetings.
- [v1.4.378](https://github.com/danielmiessler/fabric/releases/tag/v1.4.378) (Jan 14, 2026) — **Digital Ocean GenAI Support**: Added support for Digital Ocean GenAI, along with a [guide for how to use it](./docs/DigitalOcean-Agents-Setup.md).
- [v1.4.356](https://github.com/danielmiessler/fabric/releases/tag/v1.4.356) (Dec 22, 2025) — **Complete Internationalization**: Full i18n support for setup prompts across all 10 languages with intelligent environment variable handling—making Fabric truly accessible worldwide while maintaining configuration consistency.
- [v1.4.350](https://github.com/danielmiessler/fabric/releases/tag/v1.4.350) (Dec 18, 2025) — **Interactive API Documentation**: Adds Swagger/OpenAPI UI at `/swagger/index.html` with comprehensive REST API documentation, enhanced developer guides, and improved endpoint discoverability for easier integration.
- [v1.4.338](https://github.com/danielmiessler/fabric/releases/tag/v1.4.338) (Dec 4, 2025) — Add Abacus vendor support for Chat-LLM
  models (see [RouteLLM APIs](https://abacus.ai/app/route-llm-apis)).
- [v1.4.337](https://github.com/danielmiessler/fabric/releases/tag/v1.4.337) (Dec 4, 2025) — Add "Z AI" vendor support. See the [Z AI overview](https://docs.z.ai/guides/overview/overview) page for more details.
- [v1.4.334](https://github.com/danielmiessler/fabric/releases/tag/v1.4.334) (Nov 26, 2025) — **Claude Opus 4.5**: Updates the Anthropic SDK to the latest and adds the new [Claude Opus 4.5](https://www.anthropic.com/news/claude-opus-4-5) to the available models.
- [v1.4.331](https://github.com/danielmiessler/fabric/releases/tag/v1.4.331) (Nov 23, 2025) — **Support for GitHub Models**: Adds support for using GitHub Models.
- [v1.4.322](https://github.com/danielmiessler/fabric/releases/tag/v1.4.322) (Nov 5, 2025) — **Interactive HTML Concept Maps and Claude Sonnet 4.5**: Adds `create_conceptmap` pattern for visual knowledge representation using Vis.js, introduces WELLNESS category with psychological analysis patterns, and upgrades to Claude Sonnet 4.5
- [v1.4.317](https://github.com/danielmiessler/fabric/releases/tag/v1.4.317) (Sep 21, 2025) — **Portuguese Language Variants**: Adds BCP 47 locale normalization with support for Brazilian Portuguese (pt-BR) and European Portuguese (pt-PT) with intelligent fallback chains
- [v1.4.314](https://github.com/danielmiessler/fabric/releases/tag/v1.4.314) (Sep 17, 2025) — **Azure OpenAI Migration**: Migrates to official `openai-go/azure` SDK with improved authentication and default API version support
- [v1.4.311](https://github.com/danielmiessler/fabric/releases/tag/v1.4.311) (Sep 13, 2025) — **More internationalization support**: Adds de (German), fa (Persian / Farsi), fr (French), it (Italian),
  ja (Japanese), pt (Portuguese), zh (Chinese)
- [v1.4.309](https://github.com/danielmiessler/fabric/releases/tag/v1.4.309) (Sep 9, 2025) — **Comprehensive internationalization support**: Includes English and Spanish locale files.
- [v1.4.303](https://github.com/danielmiessler/fabric/releases/tag/v1.4.303) (Aug 29, 2025) — **New Binary Releases**: Linux ARM and Windows ARM targets. You can run Fabric on the Raspberry PI and on your Windows Surface!
- [v1.4.294](https://github.com/danielmiessler/fabric/releases/tag/v1.4.294) (Aug 20, 2025) — **Venice AI Support**: Added the Venice AI provider. Venice is a Privacy-First, Open-Source AI provider. See their ["About Venice"](https://docs.venice.ai/overview/about-venice) page for details.
- [v1.4.291](https://github.com/danielmiessler/fabric/releases/tag/v1.4.291) (Aug 18, 2025) — **Speech To Text**: Add OpenAI speech-to-text support with `--transcribe-file`, `--transcribe-model`, and `--split-media-file` flags.

These features represent our commitment to making Fabric the most powerful and flexible AI augmentation framework available!

</details>

## Intro videos

Keep in mind that many of these were recorded when Fabric was Python-based, so remember to use the current [install instructions](#installation) below.

- [Network Chuck](https://www.youtube.com/watch?v=UbDyjIIGaxQ)
- [David Bombal](https://www.youtube.com/watch?v=vF-MQmVxnCs)
- [My Own Intro to the Tool](https://www.youtube.com/watch?v=wPEyyigh10g)
- [More Fabric YouTube Videos](https://www.youtube.com/results?search_query=fabric+ai)

## Navigation

- [`fabric`](#fabric)
  - [What and why](#what-and-why)
  - [Updates](#updates)
    - [Recent Major Features](#recent-major-features)
  - [Intro videos](#intro-videos)
  - [Navigation](#navigation)
  - [Changelog](#changelog)
  - [Philosophy](#philosophy)
    - [Breaking problems into components](#breaking-problems-into-components)
    - [Too many prompts](#too-many-prompts)
  - [Installation](#installation)
    - [One-Line Install (Recommended)](#one-line-install-recommended)
    - [Manual Binary Downloads](#manual-binary-downloads)
    - [Using package managers](#using-package-managers)
      - [macOS (Homebrew)](#macos-homebrew)
      - [Arch Linux (AUR)](#arch-linux-aur)
      - [Windows](#windows)
      - [Windows (Scoop)](#windows-scoop)
    - [From Source](#from-source)
    - [Docker](#docker)
    - [Environment Variables](#environment-variables)
    - [Setup](#setup)
    - [Supported AI Providers](#supported-ai-providers)
    - [Per-Pattern Model Mapping](#per-pattern-model-mapping)
    - [Add aliases for all patterns](#add-aliases-for-all-patterns)
      - [Save your files in markdown using aliases](#save-your-files-in-markdown-using-aliases)
    - [Migration](#migration)
    - [Upgrading/Replacing](#upgradingreplacing)
    - [Shell Completions](#shell-completions)
      - [Quick install (no clone required)](#quick-install-no-clone-required)
      - [Zsh Completion](#zsh-completion)
      - [Bash Completion](#bash-completion)
      - [Fish Completion](#fish-completion)
  - [Usage](#usage)
    - [Debug Levels](#debug-levels)
    - [Optional web search](#optional-web-search)
    - [Dry Run Mode](#dry-run-mode)
    - [Prompt Export](#prompt-export)
    - [Extensions](#extensions)
  - [REST API Server](#rest-api-server)
    - [Ollama Compatibility Mode](#ollama-compatibility-mode)
  - [Our approach to prompting](#our-approach-to-prompting)
  - [Examples](#examples)
  - [Just use the Patterns](#just-use-the-patterns)
    - [Prompt Strategies](#prompt-strategies)
      - [Available Strategies](#available-strategies)
  - [Custom Patterns](#custom-patterns)
    - [Setting Up Custom Patterns](#setting-up-custom-patterns)
    - [Using Custom Patterns](#using-custom-patterns)
    - [How It Works](#how-it-works)
  - [Helper Apps](#helper-apps)
    - [`to_pdf`](#to_pdf)
    - [`to_pdf` Installation](#to_pdf-installation)
    - [`code2context`](#code2context)
    - [`generate_changelog`](#generate_changelog)
  - [pbpaste](#pbpaste)
  - [Web Interface (Fabric Web App)](#web-interface-fabric-web-app)
  - [Meta](#meta)
    - [Primary contributors](#primary-contributors)
    - [Contributors](#contributors)
  - [💜 Support This Project](#-support-this-project)

<br />

## Changelog

Fabric is evolving rapidly.

Stay current with the latest features by reviewing the [CHANGELOG](./CHANGELOG.md) for all recent changes.

## Philosophy

> AI isn't a thing; it's a _magnifier_ of a thing. And that thing is **human creativity**.

We believe the purpose of technology is to help humans flourish, so when we talk about AI we start with the **human** problems we want to solve.

### Breaking problems into components

Our approach is to break problems into individual pieces (see below) and then apply AI to them one at a time. See below for some examples.

<img width="2078" alt="augmented_challenges" src="https://github.com/danielmiessler/fabric/assets/50654/31997394-85a9-40c2-879b-b347e4701f06">

### Too many prompts

Prompts are good for this, but the biggest challenge I faced in 2023——which still exists today—is **the sheer number of AI prompts out there**. We all have prompts that are useful, but it's hard to discover new ones, know if they are good or not, _and manage different versions of the ones we like_.

One of `fabric`'s primary features is helping people collect and integrate prompts, which we call _Patterns_, into various parts of their lives.

Fabric has Patterns for all sorts of life and work activities, including:

- Extracting the most interesting parts of YouTube videos and podcasts
- Writing an essay in your own voice with just an idea as an input
- Summarizing opaque academic papers
- Creating perfectly matched AI art prompts for a piece of writing
- Rating the quality of content to see if you want to read/watch the whole thing
- Getting summaries of long, boring content
- Explaining code to you
- Turning bad documentation into usable documentation
- Creating social media posts from any content input
- And a million more…

## Installation

### One-Line Install (Recommended)

**Unix/Linux/macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/danielmiessler/fabric/main/scripts/installer/install.sh | bash
```

**Windows PowerShell:**

```powershell
iwr -useb https://raw.githubusercontent.com/danielmiessler/fabric/main/scripts/installer/install.ps1 | iex
```

> See [scripts/installer/README.md](./scripts/installer/README.md) for custom installation options and troubleshooting.

### Manual Binary Downloads

The latest release binary archives and their expected SHA256 hashes can be found at <https://github.com/danielmiessler/fabric/releases/latest>

### Using package managers

**NOTE:** using Homebrew or the Arch Linux package managers makes `fabric` available as `fabric-ai`, so add
the following alias to your shell startup files to account for this:

```bash
alias fabric='fabric-ai'
```

#### macOS (Homebrew)

`brew install fabric-ai`

#### Arch Linux (AUR)

`yay -S fabric-ai`

#### Windows

Use the official Microsoft supported `Winget` tool:

`winget install danielmiessler.Fabric`

#### Windows (Scoop)

`scoop install fabric-ai`

### From Source

To install Fabric, [make sure Go is installed](https://go.dev/doc/install), and then run the following command.

```bash
# Install Fabric directly from the repo
go install github.com/danielmiessler/fabric/cmd/fabric@latest
```

### Docker

Run Fabric using pre-built Docker images:

```bash
# Use latest image from Docker Hub
docker run --rm -it kayvan/fabric:latest --version

# Use specific version from GHCR
docker run --rm -it ghcr.io/ksylvan/fabric:v1.4.305 --version

# Run setup (first time)
mkdir -p $HOME/.fabric-config
docker run --rm -it -v $HOME/.fabric-config:/home/appuser/.config/fabric kayvan/fabric:latest --setup

# Use Fabric with your patterns
docker run --rm -it -v $HOME/.fabric-config:/home/appuser/.config/fabric kayvan/fabric:latest -p summarize

# Run the REST API server (see REST API Server section)
docker run --rm -it -p 8080:8080 -v $HOME/.fabric-config:/home/appuser/.config/fabric kayvan/fabric:latest --serve
```

**Images available at:**

- Docker Hub: [kayvan/fabric](https://hub.docker.com/repository/docker/kayvan/fabric/general)
- GHCR: [ksylvan/fabric](https://github.com/ksylvan/fabric/pkgs/container/fabric)

See [scripts/docker/README.md](./scripts/docker/README.md) for building custom images and advanced configuration.

### Environment Variables

You may need to set some environment variables in your `~/.bashrc` on linux or `~/.zshrc` file on mac to be able to run the `fabric` command. Here is an example of what you can add:

For Intel based macs or linux

```bash
# Golang environment variables
export GOROOT=/usr/local/go
export GOPATH=$HOME/go

# Update PATH to include GOPATH and GOROOT binaries
export PATH=$GOPATH/bin:$GOROOT/bin:$HOME/.local/bin:$PATH
```

for Apple Silicon based macs

```bash
# Golang environment variables
export GOROOT=$(brew --prefix go)/libexec
export GOPATH=$HOME/go
export PATH=$GOPATH/bin:$GOROOT/bin:$HOME/.local/bin:$PATH
```

### Setup

Now run the following command

```bash
# Run the setup to set up your directories and keys
fabric --setup
```

If everything works you are good to go.

### Supported AI Providers

Fabric supports a wide range of AI providers:

**Native Integrations:**

- OpenAI
- OpenAI Codex (ChatGPT/Codex subscription OAuth via private backend)
- Anthropic (Claude)
- Claude Code (Claude subscription via the local `claude` CLI)
- Google Gemini (API key, or Google OAuth through Vertex AI: see [Gemini OAuth](./docs/Gemini-OAuth.md))
- Ollama (local models)
- Azure OpenAI
- Amazon Bedrock
- Vertex AI
- LM Studio
- Perplexity

**OpenAI-Compatible Providers:**

- Abacus
- AIGROW
- AIML
- Ainestra Cloud
- airub
- AIStupidLevel
- Anubis Router
- API Route
- Apple Foundation Models (local, macOS 27 or later: run `sudo fm license` once, then `fm serve --port 1976`; no API key; select it once in `fabric -S` to enable it)
- Atlara
- AtlasCloud
- AtmoRouter
- BeatAPI
- BF16
- Brocoding
- BullModel
- Cerebras
- cheapaimodel
- Cheaper Inference
- CommentLLM
- DarkAPI
- DeepSeek
- DemonRoute
- DigitalOcean
- Dory2-Metal
- DropRouter
- Eden AI
- Flatkey
- Fluence
- GenMagic
- GMI Cloud
- GrokAI
- Groq
- Guts Verse
- HaryAI
- Hopscotch
- Hostinger Router
- Impact Relay
- Infer
- Inference.net
- Kitool
- Kunavo
- Langdock
- Lebrel
- LiteLLM
- llm.buzz
- LLMTR
- LowRefusal
- Lunomi
- MiniMax
- Mistral
- Morse
- Nodecode
- NotHoly
- Novita AI
- OakLM
- Obscurify AI
- OpenCode Go
- OpenCode Zen
- OpenLux
- OpenRouter
- Opper
- OrcaRouter
- OVHcloud
- Pzero
- Rapid-MLX
- Requesty
- RuAPI
- Scenepond
- Scrokroad
- Sidehop
- SiliconCloud
- StandardCompute
- Straitly
- Synap
- Synthorai
- TeamoRouter
- Together
- TopxAI
- MartLLM
- UncensoredLabs
- Venice AI
- Voight
- Vuto
- Wafer
- Wiro
- WorldRouter
- Xindu (Responses API, select a model available to your key group)
- Y-API
- Z AI

Run `fabric --setup` to configure your preferred provider(s), or use `fabric --listvendors` to see all available vendors.

### Per-Pattern Model Mapping

 You can configure specific models for individual patterns using environment variables
 like `FABRIC_MODEL_PATTERN_NAME=vendor|model`

 This makes it easy to maintain these per-pattern model mappings in your shell startup files.

### Add aliases for all patterns

In order to add aliases for all your patterns and use them directly as commands, for example, `summarize` instead of `fabric --pattern summarize`
You can add the following to your `.zshrc` or `.bashrc` file. You
can also optionally set the `FABRIC_ALIAS_PREFIX` environment variable
before, if you'd prefer all the fabric aliases to start with the same prefix.

```bash
# Loop through all files in the ~/.config/fabric/patterns directory
for pattern_file in $HOME/.config/fabric/patterns/*; do
    # Get the base name of the file (i.e., remove the directory path)
    pattern_name="$(basename "$pattern_file")"
    alias_name="${FABRIC_ALIAS_PREFIX:-}${pattern_name}"

    # Create an alias in the form: alias pattern_name="fabric --pattern pattern_name"
    alias_command="alias $alias_name='fabric --pattern $pattern_name'"

    # Evaluate the alias command to add it to the current shell
    eval "$alias_command"
done

yt() {
    if [ "$#" -eq 0 ] || [ "$#" -gt 2 ]; then
        echo "Usage: yt [-t | --timestamps] youtube-link"
        echo "Use the '-t' flag to get the transcript with timestamps."
        echo "Pipe to a pattern: yt URL | fabric -p extract_wisdom"
        return 1
    fi

    transcript_flag="--transcript"
    if [ "$1" = "-t" ] || [ "$1" = "--timestamps" ]; then
        transcript_flag="--transcript-with-timestamps"
        shift
    fi
    local video_link="$1"
    # Outputs the raw transcript to stdout so it can be piped to a pattern:
    #   yt URL | fabric -p extract_wisdom
    fabric -y "$video_link" $transcript_flag
}
```

You can add the below code for the equivalent aliases inside PowerShell by running `notepad $PROFILE` inside a PowerShell window:

```powershell
# Path to the patterns directory
$patternsPath = Join-Path $HOME ".config/fabric/patterns"
foreach ($patternDir in Get-ChildItem -Path $patternsPath -Directory) {
    # Prepend FABRIC_ALIAS_PREFIX if set; otherwise use empty string
    $prefix = $env:FABRIC_ALIAS_PREFIX ?? ''
    $patternName = "$($patternDir.Name)"
    $aliasName = "$prefix$patternName"
    # Dynamically define a function for each pattern
    $functionDefinition = @"
function $aliasName {
    [CmdletBinding()]
    param(
        [Parameter(ValueFromPipeline = `$true)]
        [string] `$InputObject,

        [Parameter(ValueFromRemainingArguments = `$true)]
        [String[]] `$patternArgs
    )

    begin {
        # Initialize an array to collect pipeline input
        `$collector = @()
    }

    process {
        # Collect pipeline input objects
        if (`$InputObject) {
            `$collector += `$InputObject
        }
    }

    end {
        # Join all pipeline input into a single string, separated by newlines
        `$pipelineContent = `$collector -join "`n"

        # If there's pipeline input, include it in the call to fabric
        if (`$pipelineContent) {
            `$pipelineContent | fabric --pattern $patternName `$patternArgs
        } else {
            # No pipeline input; just call fabric with the additional args
            fabric --pattern $patternName `$patternArgs
        }
    }
}
"@
    # Add the function to the current session
    Invoke-Expression $functionDefinition
}

# Define the 'yt' function as well
function yt {
    [CmdletBinding()]
    param(
        [Parameter()]
        [Alias("timestamps")]
        [switch]$t,

        [Parameter(Position = 0, ValueFromPipeline = $true)]
        [string]$videoLink
    )

    begin {
        $transcriptFlag = "--transcript"
        if ($t) {
            $transcriptFlag = "--transcript-with-timestamps"
        }
    }

    process {
        if (-not $videoLink) {
            Write-Error "Usage: yt [-t | --timestamps] youtube-link"
            Write-Host "Pipe to a pattern: yt URL | fabric -p extract_wisdom"
            return
        }
    }

    end {
        if ($videoLink) {
            # Outputs the raw transcript to stdout so it can be piped to a pattern:
            #   yt URL | fabric -p extract_wisdom
            fabric -y $videoLink $transcriptFlag
        }
    }
}
```

This also creates a `yt` helper that outputs a YouTube transcript to stdout. Pipe it to a pattern to process it with fabric:

```shell
yt https://www.youtube.com/watch?v=4b0iet22VIk | fabric -p extract_wisdom
```

Use `yt` without a pipe to review the raw transcript first.

#### Save your files in markdown using aliases

If in addition to the above aliases you would like to have the option to save the output to your favorite markdown note vault like Obsidian then instead of the above add the following to your `.zshrc` or `.bashrc` file:

```bash
# Define the base directory for Obsidian notes
obsidian_base="/path/to/obsidian"

# Loop through all files in the ~/.config/fabric/patterns directory
for pattern_file in ~/.config/fabric/patterns/*; do
    # Get the base name of the file (i.e., remove the directory path)
    pattern_name=$(basename "$pattern_file")

    # Remove any existing alias with the same name
    unalias "$pattern_name" 2>/dev/null

    # Define a function dynamically for each pattern
    eval "
    $pattern_name() {
        local title=\$1
        local date_stamp=\$(date +'%Y-%m-%d')
        local output_path=\"\$obsidian_base/\${date_stamp}-\${title}.md\"

        # Check if a title was provided
        if [ -n \"\$title\" ]; then
            # If a title is provided, use the output path
            fabric --pattern \"$pattern_name\" -o \"\$output_path\"
        else
            # If no title is provided, use --stream
            fabric --pattern \"$pattern_name\" --stream
        fi
    }
    "
done
```

This will allow you to use the patterns as aliases like in the above for example `summarize` instead of `fabric --pattern summarize --stream`, however if you pass in an extra argument like this `summarize "my_article_title"` your output will be saved in the destination that you set in `obsidian_base="/path/to/obsidian"` in the following format `YYYY-MM-DD-my_article_title.md` where the date gets autogenerated for you.
You can tweak the date format by tweaking the `date_stamp` format.

### Migration

If you have the Legacy (Python) version installed and want to migrate to the Go version, here's how you do it. It's basically two steps: 1) uninstall the Python version, and 2) install the Go version.

```bash
# Uninstall Legacy Fabric
pipx uninstall fabric

# Clear any old Fabric aliases
(check your .bashrc, .zshrc, etc.)
# Install the Go version
go install github.com/danielmiessler/fabric/cmd/fabric@latest
# Run setup for the new version. Important because things have changed
fabric --setup
```

Then [set your environmental variables](#environment-variables) as shown above.

### Upgrading/Replacing

The great thing about Go is that it's super easy to upgrade or replace an existing installation. Just run the same command you used to install it in the first place and you'll always get the latest version, automatically replacing the old one.

```bash
go install github.com/danielmiessler/fabric/cmd/fabric@latest
```

If you're replacing an existing installation, simply run the above command and Go will automatically replace the old version with the new one.

**Important note**: If you run `fabric --setup` after upgrading, you may need to reconfigure some settings or keys if there are configuration changes between versions.

### Shell Completions

Fabric provides shell completion scripts for Zsh, Bash, and Fish
shells, making it easier to use the CLI by providing tab completion
for commands and options.

#### Quick install (no clone required)

You can install completions directly via a one-liner:

```bash
curl -fsSL https://raw.githubusercontent.com/danielmiessler/Fabric/refs/heads/main/completions/setup-completions.sh | sh
```

Optional variants:

```bash
# Dry-run (see actions without changing your system)
curl -fsSL https://raw.githubusercontent.com/danielmiessler/Fabric/refs/heads/main/completions/setup-completions.sh | sh -s -- --dry-run

# Override the download source (advanced)
FABRIC_COMPLETIONS_BASE_URL="https://raw.githubusercontent.com/danielmiessler/Fabric/refs/heads/main/completions" \
    sh -c "$(curl -fsSL https://raw.githubusercontent.com/danielmiessler/Fabric/refs/heads/main/completions/setup-completions.sh)"
```

#### Zsh Completion

To enable Zsh completion:

```bash
# Copy the completion file to a directory in your $fpath
mkdir -p ~/.zsh/completions
cp completions/_fabric ~/.zsh/completions/

# Add the directory to fpath in your .zshrc before compinit
echo 'fpath=(~/.zsh/completions $fpath)' >> ~/.zshrc
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
```

#### Bash Completion

To enable Bash completion:

```bash
# Source the completion script in your .bashrc
echo 'source /path/to/fabric/completions/fabric.bash' >> ~/.bashrc

# Or copy to the system-wide bash completion directory
sudo cp completions/fabric.bash /etc/bash_completion.d/
```

#### Fish Completion

To enable Fish completion:

```bash
# Copy the completion file to the fish completions directory
mkdir -p ~/.config/fish/completions
cp completions/fabric.fish ~/.config/fish/completions/
```

## Usage

Once you have it all set up, here's how to use it.

```bash
fabric -h
```

```plaintext
Usage:
  fabric [OPTIONS]

Application Options:
  -p, --pattern=                    Choose a pattern from the available patterns
  -v, --variable=                   Values for pattern variables, e.g. -v=#role:expert -v=#points:30
  -C, --context=                    Choose a context from the available contexts
      --session=                    Choose a session from the available sessions
  -a, --attachment=                 Attachment path or URL (e.g. for OpenAI image recognition messages)
  -S, --setup                       Run setup for all reconfigurable parts of fabric
  -t, --temperature=                Set temperature (default: 0.7)
  -T, --topp=                       Set top P (default: 0.9)
  -s, --stream                      Stream
  -P, --presencepenalty=            Set presence penalty (default: 0.0)
  -r, --raw                         Use the defaults of the model without sending chat options (temperature,
                                    top_p, etc.). Only affects OpenAI-compatible providers. Anthropic models
                                    always use smart parameter selection to comply with model-specific
                                    requirements.
  -F, --frequencypenalty=           Set frequency penalty (default: 0.0)
  -l, --listpatterns                List all patterns
      --readpattern=                Print the contents of the named pattern to the terminal
  -L, --listmodels                  List all available models
  -x, --listcontexts                List all contexts
  -X, --listsessions                List all sessions
  -U, --updatepatterns              Update patterns
  -c, --copy                        Copy to clipboard
  -m, --model=                      Choose model
  -V, --vendor=                     Specify vendor for the selected model (e.g., -V "LM Studio" -m
                                    openai/gpt-oss-20b)
      --modelContextLength=         Model context length (only affects ollama)
  -o, --output=                     Output to file
      --output-session              Output the entire session (also a temporary one) to the output file
      --extract                     Output only the first fenced code block from the response (full response if
                                    none is found)
      --extract-last                Output only the last fenced code block from the response (full response if
                                    none is found)
  -n, --latest=                     Number of latest patterns to list
  -d, --changeDefaultModel          Change default model
  -y, --youtube=                    YouTube video or play list "URL" to grab transcript, comments from it and
                                    send to chat or print it put to the console and store it in the output file
      --playlist                    Prefer playlist over video if both ids are present in the URL
      --playlist-skip-errors        Skip failed videos in a YouTube playlist and report them on stderr
      --transcript                  Grab transcript from YouTube video and send to chat (it is used per
                                    default).
      --transcript-with-timestamps  Grab transcript from YouTube video with timestamps and send to chat
      --visual                      Extract visual data from video using OCR and FFmpeg
      --visual-sensitivity=         Tolerance for FFmpeg scene detection (0.0 - 1.0) (default: 0.4)
      --visual-fps=                 Extract a specific number of frames per second instead of using scene
                                    detection
      --comments                    Grab comments from YouTube video and send to chat
      --metadata                    Output video metadata
      --yt-dlp-args=                Additional arguments to pass to yt-dlp (e.g. '--cookies-from-browser brave')
      --spotify=                    Spotify podcast or episode URL to grab metadata from and send to chat
  -g, --language=                   Specify the Language Code for the chat, e.g. -g=en -g=zh -g=pt-BR -g=pt-PT
  -u, --scrape_url=                 Scrape website URL to markdown using Jina AI
  -q, --scrape_question=            Search question using Jina AI
      --render-html=                Render a local HTML file to Markdown with Blood Browser
      --serply_search=              Search Google using Serply and send the results to chat
      --parallel_search=            Search the web using Parallel (anonymous by default) and return source excerpts
      --firecrawl_search=           Search the web using Firecrawl and send the top pages to chat as Markdown
      --searchapi_search=           Search Google using SearchApi and send the results to chat
      --serpapi_search=             Search the web using SerpApi and return titles, links and snippets
      --sofya_search=               Search the web using Sofya and send the top pages to chat as Markdown
      --specstream_search=          Search the web using SpecStream and send the top results with page passages to chat
      --contextdev_search=          Search the web using Context.dev and return relevant passages
      --tinyfish_search=            Search the web using TinyFish (requires TINYFISH_API_KEY) and send the top results to chat
      --perplexity_search=          Search with Perplexity and print the results or send them to chat
      --exa_search=                 Search the web using Exa (requires EXA_API_KEY) and return relevant passages
      --olostep_search=             Search the web using Olostep (requires OLOSTEP_API_KEY) and send the top pages to chat as Markdown
      --keenable_search=            Search the web using Keenable (no API key required) and send the results to chat
  -e, --seed=                       Seed to be used for LMM generation
  -w, --wipecontext=                Wipe context
  -W, --wipesession=                Wipe session
      --printcontext=               Print context
      --printsession=               Print session
      --print-prompt                Print the rendered prompt without sending it to a model
      --readability                 Convert HTML input into a clean, readable view
      --input-has-vars              Apply variables to user input
      --no-variable-replacement     Disable pattern variable replacement
      --dry-run                     Show what would be sent to the model without actually sending it
      --serve                       Serve the Fabric Rest API
      --serveOllama                 Serve the Fabric Rest API with ollama endpoints
      --tui                         Open the interactive terminal UI
      --address=                    The address to bind the REST API (default: :8080)
      --api-key=                    API key used to secure server routes
      --cors-origins=               Browser origins that can call the server (repeatable; * for all)
      --config=                     Path to YAML config file
      --version                     Print current version
      --listextensions              List all registered extensions
      --addextension=               Register a new extension from config file path
      --rmextension=                Remove a registered extension by name
      --strategy=                   Choose a strategy from the available strategies
      --liststrategies              List all strategies
      --listvendors                 List all vendors
      --shell-complete-list         Output raw list without headers/formatting (for shell completion)
      --search                      Enable web search tool for supported models (Anthropic, OpenAI, Gemini, Grok)
      --search-location=            Set location for web search results (e.g., 'America/Los_Angeles')
      --image-file=                 Save generated image to specified file path (e.g., 'output.png')
      --image-size=                 Image dimensions: 1024x1024, 1536x1024, 1024x1536, auto (default: auto)
      --image-quality=              Image quality: low, medium, high, auto (default: auto)
      --image-compression=          Compression level 0-100 for JPEG/WebP formats (default: not set)
      --image-background=           Background type: opaque, transparent (default: opaque, only for PNG/WebP)
      --suppress-think              Suppress text enclosed in thinking tags
      --think-start-tag=            Start tag for thinking sections (default: <think>)
      --think-end-tag=              End tag for thinking sections (default: </think>)
      --disable-responses-api       Disable OpenAI Responses API (default: false)
      --transcribe-file=            Audio or video file to transcribe
      --transcribe-model=           Model to use for transcription (separate from chat model)
      --split-media-file            Split audio/video files larger than 25MB using ffmpeg
      --voice=                      TTS voice name for supported models (e.g., Kore, Charon, Puck) (default:
                                    Kore)
      --list-gemini-voices          List all available Gemini TTS voices
      --list-transcription-models   List all available transcription models
      --notification                Send desktop notification when command completes
      --notification-command=       Custom command to run for notifications (overrides built-in notifications)
      --thinking=                   Set reasoning/thinking level (e.g., off, low, medium, high, or numeric
                                    tokens for Anthropic or Google Gemini)
      --show-metadata               Print metadata (input/output tokens) to stderr
      --debug=                      Set debug level (0=off, 1=basic, 2=detailed, 3=trace, 4=wire)

Help Options:
  -h, --help                        Show this help message
```

### Debug Levels

Use the `--debug` flag to control runtime logging:

- `0`: off (default)
- `1`: basic debug info
- `2`: detailed debugging
- `3`: trace level
- `4`: wire level (full request and response bodies)

### Optional web search

These flags search the web and print the results without a model. Add `-p summarize` (or another pattern) to send the results to a configured model.

```bash
# No key needed: Keenable's public endpoint
fabric --keenable_search "golang generics tutorial"

# Send the same results to a configured model
fabric --keenable_search "golang generics tutorial" -p summarize
```

| Flag | Provider | Key | Environment variable | Notes |
| --- | --- | --- | --- | --- |
| `--serply_search` | [Serply](https://serply.io/docs) | Required | `SERPLY_API_KEY` | Google results: titles, URLs and snippets |
| `--firecrawl_search` | [Firecrawl](https://docs.firecrawl.dev/features/search?utm_source=fabric&utm_medium=integration) | Required | `FIRECRAWL_API_KEY` | Full pages as Markdown. [Get a key](https://www.firecrawl.dev/signin?utm_source=fabric&utm_medium=integration) |
| `--parallel_search` | [Parallel](https://docs.parallel.ai/integrations/mcp/quickstart) | Optional | `PARALLEL_API_KEY` | Source URLs and excerpts. Anonymous use needs no key. A key bills your Parallel account |
| `--searchapi_search` | [SearchApi](https://www.searchapi.io/docs/google) | Required | `SEARCHAPI_API_KEY` | Google organic results. [Get a key](https://www.searchapi.io) |
| `--serpapi_search` | [SerpApi](https://serpapi.com/search-api) | Required | `SERPAPI_API_KEY` | Google organic results by default. `SERPAPI_ENGINE` accepts any engine that takes a `q` parameter and returns `organic_results` or `news_results`, such as `search_index`, `google_light` or `google_news`. Engines that take another parameter or return other fields, such as `yahoo`, return an error or empty output. [Get a key](https://serpapi.com/manage-api-key) |
| `--sofya_search` | [Sofya](https://sofya.co/docs) | Required | `SOFYA_API_KEY` | Full pages as Markdown. [Get a key](https://sofya.co) |
| `--specstream_search` | [SpecStream](https://specstream.ai/agents.md) | Required | `SPECSTREAM_API_KEY` | Top results with page passages. [Get a key](https://specstream.ai/workspace) |
| `--contextdev_search` | [Context.dev](https://docs.context.dev) | Required | `CONTEXT_DEV_API_KEY` | Relevant passages |
| `--tinyfish_search` | [TinyFish](https://docs.tinyfish.ai) | Required | `TINYFISH_API_KEY` | Top results. [Get a key](https://agent.tinyfish.ai/api-keys) |
| `--perplexity_search` | [Perplexity Search](https://docs.perplexity.ai/api-reference/search-post) | Required | `PERPLEXITY_SEARCH_API_KEY` | Separate from the Perplexity model vendor, which uses `PERPLEXITY_API_KEY` |
| `--exa_search` | [Exa](https://exa.ai/docs/reference/search) | Required | `EXA_API_KEY` | Relevant passages with source URLs. [Get a key](https://dashboard.exa.ai/api-keys?utm_source=fabric&utm_medium=github&utm_campaign=oss_integrations) |
| `--olostep_search` | [Olostep](https://docs.olostep.com/features/search) | Required | `OLOSTEP_API_KEY` | Full pages as Markdown. [Get a key](https://www.olostep.com/dashboard/api-keys) |
| `--keenable_search` | [Keenable](https://keenable.ai) | Optional | `KEENABLE_API_KEY` | Works without a key. A key uses the keyed endpoint |
| `-q`, `--scrape_question` | [Jina AI](https://jina.ai) | Optional | `JINA_AI_API_KEY` | Answers a search question through `s.jina.ai`. `-u` scrapes one URL with the same key |

**Common setup**

- Set the key in your shell, in `~/.config/fabric/.env`, or with `fabric --setup`. Use the environment variable names in scripts, because the setup menu order can change. If you need encrypted storage, load the key from a secret manager at runtime.
- Run one search flag per standalone run. Fabric runs the first search flag it finds and prints its results. With `-p` or another chat option, Fabric sends the results of every search flag you set.
- Results print to stdout. Add `-o FILE` to save them as well.
- A search flag whose key is missing fails with a "not configured" error and sends no request.
- Search-only runs need no configured model and no existing `.env` file.
- Model-native `--search` is separate from these flags. It uses the search built into Anthropic, OpenAI, Gemini or Grok models. `--search-location` applies only to it.
- Each provider bills its own account. Full-page providers (Firecrawl, Sofya, Olostep) return page text. With `-p`, that text uses your model's context window and counts toward its cost.
- Search results and pages come from the web. Sanitize them before you show them on a web page, and allow only HTTP and HTTPS links.

**Provider notes**

- **Parallel:** uses [Parallel's Unified MCP server](https://docs.parallel.ai/integrations/mcp/quickstart) in its default Fast mode. Fabric exposes only the search tool, not fetch, research, or other server tools. Anonymous access is rate-limited. Authentication and rate-limit errors are returned directly, and Fabric does not retry anonymously.
- **Olostep:** new accounts get 500 free credits. A 5-result search uses about 20 credits.
- **Perplexity:** the search key is separate from `PERPLEXITY_API_KEY`, which the Perplexity model vendor uses.
- **Keenable:** with `KEENABLE_API_KEY`, Fabric uses the keyed endpoint. Without it, Fabric uses the public endpoint.

### Render local HTML to Markdown

With the native [Blood Browser](https://github.com/context-dot-dev/blood-browser/releases/tag/v0.1.14) executable on `PATH`, render a self-contained HTML file, including its inline JavaScript:

```bash
fabric --render-html ./page.html
fabric --render-html ./page.html --output page.md
```

Use a trusted, nonempty UTF-8 HTML file (up to 512 KiB). Fabric configures the browser to block network and local-file subresources, so inline the scripts and styles the page needs. Fabric does not install a browser or use a model, API key, browser profile, or web service for this command. To use the result with a configured model, pipe it to a separate Fabric command, for example `fabric --render-html ./page.html | fabric -p summarize`.

### Terminal UI

`fabric --tui` opens a terminal UI. Pick a pattern and a model, type or paste the input, and press `ctrl+s` to run. The reply streams into the Output tab.

Keys: `tab` and `shift+tab` switch tabs, `enter` chooses the item under the cursor, `/` filters a list, `ctrl+s` runs, and `esc` or the first `ctrl+c` cancels a run. A second `ctrl+c` quits.

- With `-V` and no `-m`, the run goes to that vendor, also when the Models tab shows the default model. `FABRIC_MODEL_<PATTERN>` applies in that case too. With `-m` and no `-V`, a model that two vendors offer is an error. Use `-V` to choose one.
- The reply goes to the Output tab only. These flags are refused: `--output`, `--copy`, `--notification`, `--notification-command`, `--workflow`, `--print-prompt`, `--image-file`, `--suppress-think`, `--extract`, `--extract-last`, `--show-metadata` and `--output-session`. A value set in the YAML config file refuses the TUI too.
- The input stops at 10000 lines. A tab in the input is sent as typed. A tab in the reply shows as four spaces.
- The TUI needs a terminal for its screen. Redirected output stops the TUI with an error. Piped input works when a controlling terminal gives the keys. Without one, the TUI stops with an error.
- An unknown `-p` pattern shows a notice in the status line. The TUI starts with no pattern selected.
- Model list failures and a `--readability` error show as notices in the status line, not on the screen. Extension commands run without their `Executing command` line, so it does not draw over the screen.
- The colors follow the terminal background when the terminal reports it.
- With `--debug`, debug output goes to a private temporary file while the TUI runs. The path is printed when the TUI exits.
- The `create_coding_feature` pattern and TTS models do not run in the TUI.

### Dry Run Mode

Use `--dry-run` to preview what would be sent to the AI model without making an API call:

```bash
echo "test input" | fabric --dry-run -p summarize
```

This is useful for debugging patterns, checking prompt construction, and verifying input formatting before using API credits.

### Prompt Export

Use `--print-prompt` to render Fabric's composed prompt and exit before any model call:

```bash
echo "test input" | fabric --print-prompt -p summarize
```

This is useful when you want to reuse Fabric's prompt library with other CLI LLM tools or inspect the exact system and user message structure Fabric would compose.

Some models need raw mode, which merges the system message into the user message. To show the structure for such a model, give the model with `-m` (or `FABRIC_MODEL_<PATTERN>`). Fabric then finds the vendor, which can send a model-list request. Without a model, the export shows the system and user messages separately, unless you set `--raw`.

### Extensions

Fabric supports extensions that can be called within patterns. See the [Extension Guide](internal/plugins/template/Examples/README.md) for complete documentation.

**Important:** Extensions only work within pattern files, not via direct stdin. See the guide for details and examples.

## REST API Server

Fabric includes a built-in REST API server that exposes all core functionality over HTTP. Start the server with:

```bash
fabric --serve
```

The server provides endpoints for:

- Chat completions with streaming responses
- Pattern management (create, read, update, delete)
- Context and session management
- Model and vendor listing
- YouTube transcript extraction
- Configuration management

For complete endpoint documentation, authentication setup, and usage examples, see [REST API Documentation](docs/rest-api.md).

### Ollama Compatibility Mode

Fabric can serve as a drop-in replacement for Ollama by exposing Ollama-compatible API endpoints. Start the server with:

```bash
fabric --serveOllama
```

This enables the following Ollama-compatible endpoints:

- `GET /api/tags` - List available patterns as models
- `POST /api/chat` - Chat completions
- `GET /api/version` - Server version

Applications configured to use the Ollama API can point to your Fabric server instead, allowing you to use any of Fabric's supported AI providers through the Ollama interface. Patterns appear as models (e.g., `summarize:latest`).

## Our approach to prompting

Fabric _Patterns_ are different than most prompts you'll see.

- **First, we use `Markdown` to help ensure maximum readability and editability**. This not only helps the creator make a good one, but also anyone who wants to deeply understand what it does. _Importantly, this also includes the AI you're sending it to!_

Here's an example of a Fabric Pattern.

```bash
https://github.com/danielmiessler/Fabric/blob/main/data/patterns/extract_wisdom/system.md
```

<img width="1461" alt="pattern-example" src="https://github.com/danielmiessler/fabric/assets/50654/b910c551-9263-405f-9735-71ca69bbab6d">

- **Next, we are extremely clear in our instructions**, and we use the Markdown structure to emphasize what we want the AI to do, and in what order.

- **And finally, we tend to use the System section of the prompt almost exclusively**. In over a year of being heads-down with this stuff, we've just seen more efficacy from doing that. If that changes, or we're shown data that says otherwise, we will adjust.

## Examples

> The following examples use the macOS `pbpaste` to paste from the clipboard. See the [pbpaste](#pbpaste) section below for Windows and Linux alternatives.

Now let's look at some things you can do with Fabric.

1. Run the `summarize` Pattern based on input from `stdin`. In this case, the body of an article.

    ```bash
    pbpaste | fabric --pattern summarize
    ```

2. Run the `analyze_claims` Pattern with the `--stream` option to get immediate and streaming results.

    ```bash
    pbpaste | fabric --stream --pattern analyze_claims
    ```

3. Run the `extract_wisdom` Pattern with the `--stream` option to get immediate and streaming results from any      YouTube video (much like in the original introduction video).

    ```bash
    fabric -y "https://youtube.com/watch?v=uXs-zPc63kM" --stream --pattern extract_wisdom
    ```

4. Create patterns- you must create a .md file with the pattern and save it to `~/.config/fabric/patterns/[yourpatternname]`.

5. Run a `analyze_claims` pattern on a website. Fabric uses Jina AI to scrape the URL into markdown format before sending it to the model.

    ```bash
    fabric -u https://github.com/danielmiessler/fabric/ -p analyze_claims
    ```

6. Compress long input before you run a pattern, to use fewer tokens. See [Input Compression](./docs/Input-Compression.md).

    ```bash
    cat long_document.txt | compress "main ideas and claims" | fabric --pattern summarize
    ```

## Just use the Patterns

<img width="1173" alt="fabric-patterns-screenshot" src="https://github.com/danielmiessler/fabric/assets/50654/9186a044-652b-4673-89f7-71cf066f32d8">

<br />
<br />

If you're not looking to do anything fancy, and you just want a lot of great prompts, you can navigate to the [`/patterns`](https://github.com/danielmiessler/fabric/tree/main/data/patterns) directory and start exploring!

We hope that if you used nothing else from Fabric, the Patterns by themselves will make the project useful.

You can use any of the Patterns you see there in any AI application that you have, whether that's ChatGPT or some other app or website. Our plan and prediction is that people will soon be sharing many more than those we've published, and they will be way better than ours.

The wisdom of crowds for the win.

### Prompt Strategies

Fabric also implements prompt strategies like "Chain of Thought" or "Chain of Draft" which can
be used in addition to the basic patterns.

See the [Thinking Faster by Writing Less](https://arxiv.org/pdf/2502.18600) paper and
the [Thought Generation section of Learn Prompting](https://learnprompting.org/docs/advanced/thought_generation/introduction) for examples of prompt strategies.

Each strategy is available as a small `json` file in the [`/strategies`](https://github.com/danielmiessler/fabric/tree/main/data/strategies) directory.

The prompt modification of the strategy is applied to the system prompt and passed on to the
LLM in the chat session.

Use `fabric -S` and select the option to install the strategies in your `~/.config/fabric` directory.

#### Available Strategies

Fabric includes several prompt strategies:

- `cot` - Chain-of-Thought: Step-by-step reasoning
- `cod` - Chain-of-Draft: Iterative drafting with minimal notes (5 words max per step)
- `tot` - Tree-of-Thought: Generate multiple reasoning paths and select the best one
- `aot` - Atom-of-Thought: Break problems into smallest independent atomic sub-problems
- `ltm` - Least-to-Most: Solve problems from easiest to hardest sub-problems
- `self-consistent` - Self-Consistency: Multiple reasoning paths with consensus
- `self-refine` - Self-Refinement: Answer, critique, and refine
- `reflexion` - Reflexion: Answer, critique briefly, and provide refined answer
- `standard` - Standard: Direct answer without explanation

Use the `--strategy` flag to apply a strategy:

```bash
echo "Analyze this code" | fabric --strategy cot -p analyze_code
```

List all available strategies with:

```bash
fabric --liststrategies
```

Strategies are stored as JSON files in `~/.config/fabric/strategies/`. See the default strategies for the format specification.

## Custom Patterns

You may want to use Fabric to create your own custom Patterns—but not share them with others. No problem!

Fabric now supports a dedicated custom patterns directory that keeps your personal patterns separate from the built-in ones. This means your custom patterns won't be overwritten when you update Fabric's built-in patterns.

### Setting Up Custom Patterns

1. Run the Fabric setup:

   ```bash
   fabric --setup
   ```

2. Select the "Custom Patterns" option from the Tools menu and enter your desired directory path (e.g., `~/my-custom-patterns`)

3. Fabric will automatically create the directory if it does not exist.

### Using Custom Patterns

1. Create your custom pattern directory structure:

   ```bash
   mkdir -p ~/my-custom-patterns/my-analyzer
   ```

2. Create your pattern file

   ```bash
   echo "You are an expert analyzer of ..." > ~/my-custom-patterns/my-analyzer/system.md
   ```

3. **Use your custom pattern:**

   ```bash
   fabric --pattern my-analyzer "analyze this text"
   ```

### How It Works

- **Priority System**: Custom patterns take precedence over built-in patterns with the same name
- **Seamless Integration**: Custom patterns appear in `fabric --listpatterns` alongside built-in ones
- **Update Safe**: Your custom patterns are never affected by `fabric --updatepatterns`
- **Private by Default**: Custom patterns remain private unless you explicitly share them

Your custom patterns are completely private and won't be affected by Fabric updates!

## Helper Apps

Fabric also makes use of some core helper apps (tools) to make it easier to integrate with your various workflows. Here are some examples:

### `to_pdf`

`to_pdf` is a helper command that converts LaTeX files to PDF format. You can use it like this:

```bash
to_pdf input.tex
```

This will create a PDF file from the input LaTeX file in the same directory.

You can also use it with stdin which works perfectly with the `write_latex` pattern:

```bash
echo "ai security primer" | fabric --pattern write_latex | to_pdf
```

This will create a PDF file named `output.pdf` in the current directory.

### `to_pdf` Installation

To install `to_pdf`, install it the same way as you install Fabric, just with a different repo name.

```bash
go install github.com/danielmiessler/fabric/cmd/to_pdf@latest
```

Make sure you have a LaTeX distribution (like TeX Live or MiKTeX) installed on your system, as `to_pdf` requires `pdflatex` to be available in your system's PATH.

### `code2context`

`code2context` is used in conjunction with the `create_coding_feature` pattern.
It generates a `json` representation of a directory of code that can be fed into an AI model
with instructions to create a new feature or edit the code in a specified way.

See [the Create Coding Feature Pattern README](./data/patterns/create_coding_feature/README.md) for details.

Install it first using:

```bash
go install github.com/danielmiessler/fabric/cmd/code2context@latest
```

### `generate_changelog`

`generate_changelog` generates changelogs from git commit history and GitHub pull requests. It walks through your repository's git history, extracts PR information, and produces well-formatted markdown changelogs.

```bash
generate_changelog --help
```

Features include SQLite caching for fast incremental updates, GitHub GraphQL API integration for efficient PR fetching, and optional AI-enhanced summaries using Fabric.

Install it using:

```bash
go install github.com/danielmiessler/fabric/cmd/generate_changelog@latest
```

See the [generate_changelog README](./cmd/generate_changelog/README.md) for detailed usage and options.

## pbpaste

The [examples](#examples) use the macOS program `pbpaste` to paste content from the clipboard to pipe into `fabric` as the input. `pbpaste` is not available on Windows or Linux, but there are alternatives.

On Windows, you can use the PowerShell command `Get-Clipboard` from a PowerShell command prompt. If you like, you can also alias it to `pbpaste`. If you are using classic PowerShell, edit the file `~\Documents\WindowsPowerShell\.profile.ps1`, or if you are using PowerShell Core, edit `~\Documents\PowerShell\.profile.ps1` and add the alias,

```powershell
Set-Alias pbpaste Get-Clipboard
```

On Linux, you can use `xclip -selection clipboard -o` to paste from the clipboard. You will likely need to install `xclip` with your package manager. For Debian based systems including Ubuntu,

```sh
sudo apt update
sudo apt install xclip -y
```

You can also create an alias by editing `~/.bashrc` or `~/.zshrc` and adding the alias,

```sh
alias pbpaste='xclip -selection clipboard -o'
```

## Web Interface (Fabric Web App)

Fabric now includes a built-in web interface that provides a GUI alternative to the command-line interface. Refer to [Web App README](/web/README.md) for installation instructions and an overview of features.

## Meta

> [!NOTE]
> Special thanks to the following people for their inspiration and contributions!

- _Jonathan Dunn_ for being the absolute MVP dev on the project, including spearheading the new Go version, as well as the GUI! All this while also being a full-time medical doctor!
- _Caleb Sima_ for pushing me over the edge of whether to make this a public project or not.
- _Eugen Eisler_ and _Frederick Ros_ for their invaluable contributions to the Go version
- _David Peters_ for his work on the web interface.
- _Joel Parish_ for super useful input on the project's Github directory structure..
- _Joseph Thacker_ for the idea of a `-c` context flag that adds pre-created context in the `./config/fabric/` directory to all Pattern queries.
- _Jason Haddix_ for the idea of a stitch (chained Pattern) to filter content using a local model before sending on to a cloud model, i.e., cleaning customer data using `llama2` before sending on to `gpt-4` for analysis.
- _Andre Guerra_ for assisting with numerous components to make things simpler and more maintainable.

### Primary contributors

<a href="https://github.com/danielmiessler"><img src="https://avatars.githubusercontent.com/u/50654?v=4" title="Daniel Miessler" width="50" height="50" alt="Daniel Miessler"></a>
<a href="https://github.com/xssdoctor"><img src="https://avatars.githubusercontent.com/u/9218431?v=4" title="Jonathan Dunn" width="50" height="50" alt="Jonathan Dunn"></a>
<a href="https://github.com/sbehrens"><img src="https://avatars.githubusercontent.com/u/688589?v=4" title="Scott Behrens" width="50" height="50" alt="Scott Behrens"></a>
<a href="https://github.com/agu3rra"><img src="https://avatars.githubusercontent.com/u/10410523?v=4" title="Andre Guerra" width="50" height="50" alt="Andre Guerra"></a>

### Contributors

<a href="https://github.com/danielmiessler/fabric/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=danielmiessler/fabric" alt="contrib.rocks" />
</a>

Made with [contrib.rocks](https://contrib.rocks).

`fabric` was created by <a href="https://danielmiessler.com/subscribe" target="_blank">Daniel Miessler</a> in January of 2024.
<br /><br />
<a href="https://twitter.com/intent/user?screen_name=danielmiessler">![X (formerly Twitter) Follow](https://img.shields.io/twitter/follow/danielmiessler)</a>

## 💜 Support This Project

<div align="center">

<img src="https://img.shields.io/badge/Sponsor-❤️-EA4AAA?style=for-the-badge&logo=github-sponsors&logoColor=white" alt="Sponsor">

**If you find Fabric useful, please consider supporting its creator, [Daniel Miessler](https://github.com/sponsors/danielmiessler), and its lead maintainer, [Kayvan Sylvan](https://github.com/sponsors/ksylvan), through GitHub Sponsors. 🙏🏼**

</div>
