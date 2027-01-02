# Changelog

## v1.4.698 (2027-01-02)

### PR [#2269](https://github.com/danielmiessler/Fabric/pull/2269) by [taljeon](https://github.com/taljeon) and [ksylvan](https://github.com/ksylvan): fix: reactivate vendors selected by model prefix

- Fixed vendor reactivation when a vendor is selected using a model prefix, including when the initial model list fails.
- Fixed model prefixes for unconfigured vendors: `-m <vendor>/<model>` no longer falls back to the default vendor and returns the same error as `-V <vendor> -m <model>`.

### PR [#2540](https://github.com/danielmiessler/Fabric/pull/2540) by [jayant733](https://github.com/jayant733): ci: add path-scoped frontend build and tests

- Fixed type check errors in the frontend.
- Added CI checks that run web builds and tests when frontend files change.
- Added production UI smoke tests and an accompanying CI guide.

### PR [#2541](https://github.com/danielmiessler/Fabric/pull/2541) by [victor-studios](https://github.com/victor-studios): fix(web): load a saved session when it is selected

- Fix(web): load a saved session when it is selected

### PR [#2563](https://github.com/danielmiessler/Fabric/pull/2563) by [ksylvan](https://github.com/ksylvan): fix: prevent vendor activation races and stale web session loads

- Fixed a race condition in concurrent vendor activation by protecting active vendor lookups with a separate lock that does not wait for remote model discovery.
- Added a fallback that activates the vendor named in a "vendor/model" prefix when the default vendor fails and no vendor is active, preserving full catalog IDs that contain a slash.
- Ensured only the most recent web session load can update the chat or surface an error, preventing stale history from being applied.
- Cleared previous history at the start of a load and canceled in-flight loads when the session changes or the user clears or imports a chat, and discarded file imports that newer work makes obsolete.
- Blocked sending until the session history loads, and blocked session changes, clear, import and revert until the reply is complete.
- The session selector fetches only the session names when it mounts. Naming waits until the names load, and a failed load shows a Retry button.
- Naming an unnamed chat cancels a file import that is still open, without erasing the chat.
- Added a Retry button for failed session loads, which goes away when the user starts new work, and enabled history loading when a user types the name of a saved session.

### Direct commits

- Ci: run path-scoped web checks on develop too

## v1.4.697 (2027-01-02)

### PR [#2315](https://github.com/danielmiessler/Fabric/pull/2315) by [pcbeingused33](https://github.com/pcbeingused33) and [ksylvan](https://github.com/ksylvan): fix(lmstudio): send the sampling options in chat requests

- Fixed the LM Studio plugin so that sampling options are now included in chat requests.
- Raw mode omits the sampling options but keeps a positive `max_tokens` limit.
- Added test coverage in `internal/plugins/ai/lmstudio/lmstudio_test.go` to verify the updated chat request behavior.

### PR [#2553](https://github.com/danielmiessler/Fabric/pull/2553) by [garvit-pandia](https://github.com/garvit-pandia): fix(template): validate extension timeout before registering

- Moved the `time.ParseDuration(ext.Timeout)` check before `em.registry.Register(absPath)` in `ExtensionManager.RegisterExtension` so missing or invalid timeouts fail without persisting the extension in `extensions.yaml`.
- Added `TestRegisterExtensionMissingTimeoutDoesNotPersist` to verify that a missing timeout returns an error and does not write the registry entry.

### PR [#2554](https://github.com/danielmiessler/Fabric/pull/2554) by [praffulomg](https://github.com/praffulomg) and [ksylvan](https://github.com/ksylvan): fix(server): apply the documented temperature and topP defaults in POST /chat

- Used temperature 0.7 and top P 0.9 in `POST /chat` when the request does not set them, as the REST API documentation says. They were 0 before.
- Applied the same defaults to the Ollama-compatible `/api/chat` endpoint when `options.temperature` or `options.top_p` is not set. The endpoint now sends the values that the request sets, including 0, to `POST /chat`.

## v1.4.696 (2027-01-02)

### PR [#2316](https://github.com/danielmiessler/Fabric/pull/2316) by [pcbeingused33](https://github.com/pcbeingused33) and [ksylvan](https://github.com/ksylvan): fix(gemini): pass --seed through to the generation config

- Fixed the Gemini integration so the `--seed` option is now passed through to the generation config. Gemini uses the seed on a best-effort basis, so the same seed can give different outputs.

### PR [#2537](https://github.com/danielmiessler/Fabric/pull/2537) by [socaseinpoint](https://github.com/socaseinpoint): fix(vertexai): show Gemini sources when streaming and report blocked replies

- Fixed the VertexAI vendor so that Gemini web search sources are displayed when responses are streamed.
- Fixed the VertexAI vendor so that a Gemini prompt or reply blocked by a safety filter returns an error with the reason when streaming is off.

### PR [#2539](https://github.com/danielmiessler/Fabric/pull/2539) by [ramizwebti](https://github.com/ramizwebti): fix(copilot): keep streamed responses when data has no following space

- Fix(copilot): keep streamed responses when data has no following space

### PR [#2546](https://github.com/danielmiessler/Fabric/pull/2546) by [avirenusurya](https://github.com/avirenusurya): fix(gemini): skip empty messages of a session

- Fix(gemini): skip empty messages of a session
- Fixed continuing a session on Gemini and Vertex AI when an earlier reply has no text, for example a `create_coding_feature` reply with only file changes. Before, Fabric sent a message without `parts`, which Google does not allow.

### PR [#2552](https://github.com/danielmiessler/Fabric/pull/2552) by [Mort1d](https://github.com/Mort1d): fix(openai): keep the text of all messages in a Responses API reply

- Kept the text of all messages when a Responses API reply is read without streaming. Before, only the first message was returned.
- Restored the answer and its sources when the model writes a short note before a web search.

### Direct commits

- Ci: run Go CI on pushes and pull requests to develop
- Chore: Update new major releases section

## v1.4.695 (2026-12-29)

### PR [#2534](https://github.com/danielmiessler/Fabric/pull/2534) by [ksylvan](https://github.com/ksylvan): ci: reuse the release build cache when go.sum changes

- Reordered the release cache key to place the `.goreleaser.yaml` hash first and the `go.sum` hash second, so dependency updates no longer force a cold release build.
- Added a fallback restore that reuses the newest cache entry matching the OS, architecture, Go version, and `.goreleaser.yaml` when no exact `go.sum` match exists.
- Updated the save step to use the primary key provided by the restore step.
- Aligned the benchmark workflow with the same key order, allowing its seed and target to use different `go.sum` files.
- Changed the benchmark baseline job to start with an empty dedicated `GOCACHE`, mirroring a release build with no cache hit.

## v1.4.694 (2026-12-28)

### PR [#2521](https://github.com/danielmiessler/Fabric/pull/2521) by [ramizwebti](https://github.com/ramizwebti): fix(cli): preserve audio files created while waiting for TTS

- Fix(cli): preserve audio files created while waiting for TTS

## v1.4.693 (2026-12-29)

### PR [#2523](https://github.com/danielmiessler/Fabric/pull/2523) by [yqc1](https://github.com/yqc1): perf(core): avoid copying the full reply on every streamed chunk

- Perf(core): avoid copying the full reply on every streamed chunk
Accumulate streamed text in a strings.Builder so long answers no longer allocate a copy of the partial reply for each chunk. Keep terminal output and session contents unchanged.

## v1.4.692 (2026-12-29)

### PR [#2533](https://github.com/danielmiessler/Fabric/pull/2533) by [Malekabokhatwa](https://github.com/Malekabokhatwa): test: reset i18n state between runs and add two packages to the race job

- Test: reset i18n state between runs and add two packages to the race job
Clear the shared translator and its `sync.Once` together around every i18n test that calls `Init`, so shuffled and repeated runs no longer panic on a nil translator. The CI race job also covers the YouTube tool and the changelog generator's GitHub client.

## v1.4.691 (2026-12-29)

### PR [#2525](https://github.com/danielmiessler/Fabric/pull/2525) by [socaseinpoint](https://github.com/socaseinpoint) and [ksylvan](https://github.com/ksylvan): fix(anthropic): show web search sources when streaming

- Fixed the Anthropic integration so web search sources are displayed when responses are streamed.
- Merged the latest `main` branch into the `fix/anthropic-stream-sources` branch.
- Removed the redundant `TestCitationFormatting` test and its unused `strings` import, since `TestSendAndSendStream_WebSearchSources` already covers Sources output for both `Send` and `SendStream`.

## v1.4.690 (2026-12-29)

### PR [#2532](https://github.com/danielmiessler/Fabric/pull/2532) by [ksylvan](https://github.com/ksylvan): ci: save the Go test caches once per 4-hour window

- Keyed the `test-go` and `test-race` caches by fixed 4-hour UTC windows. A job restores the entry for its window, or the newest entry for its OS, architecture, and Go version.
- Saved each cache only after a successful job on a push to `main`, and only when the window had no entry at restore time. The first successful save in a window wins.
- Kept separate cache prefixes for normal, race, and release builds.
- Marked the save steps as `continue-on-error`, so a failed save does not fail the job.
- Disabled the `setup-go` cache and removed the steps that touched every restored file. The Go command can now trim entries that are unused for five days.

## v1.4.689 (2026-12-29)

### PR [#2526](https://github.com/danielmiessler/Fabric/pull/2526) by [csking2001](https://github.com/csking2001): feat(youtube): add --playlist-skip-errors for partial playlist runs

- With `--playlist-skip-errors`, Fabric continues through a YouTube playlist and lists failed videos on stderr. Without the flag, it still stops at the first error.
- If every video fails, Fabric reports all errors and exits without calling the model.

## v1.4.688 (2026-12-29)

### PR [#2524](https://github.com/danielmiessler/Fabric/pull/2524) by [yqc1](https://github.com/yqc1): test(cli): keep TUI model discovery offline

- Test(cli): keep TUI model discovery offline
Serve the OpenAI model list through the existing CLI test transport. Check that the TUI receives the model so a failed lookup cannot silently pass as a successful startup.

## v1.4.687 (2026-12-28)

### PR [#2522](https://github.com/danielmiessler/Fabric/pull/2522) by [jamg26](https://github.com/jamg26): feat(providers): add OakLM as an OpenAI-compatible provider

- Added OakLM as an OpenAI-compatible provider.

## v1.4.686 (2026-12-28)

### PR [#2518](https://github.com/danielmiessler/Fabric/pull/2518) by [dholakashyap](https://github.com/dholakashyap) and [ksylvan](https://github.com/ksylvan): fix(youtube): show the yt-dlp error when there are no subtitles

- Show the error of `yt-dlp`, for example "Private video", when a YouTube video gives no subtitles. Before, the message was only "no VTT files found in directory".

## v1.4.685 (2026-12-28)

### PR [#2520](https://github.com/danielmiessler/Fabric/pull/2520) by [xiami-sh](https://github.com/xiami-sh) and [ksylvan](https://github.com/ksylvan): fix(ollama): report streams that end before done

- Fix(ollama): report streams that end before done
- Test(ollama): check early EOF and usage on complete streams

## v1.4.684 (2026-12-28)

### PR [#2519](https://github.com/danielmiessler/Fabric/pull/2519) by [dholakashyap](https://github.com/dholakashyap): fix(anthropic): send valid parameters with a thinking budget

- Make `--thinking=low`, `medium`, `high` and numbers work with Claude Haiku 4.5, Opus 4.5, Sonnet 4.6 and Opus 4.6. Before, the API refused each request because of its `temperature`, `max_tokens` or budget.

## v1.4.683 (2026-12-28)

### PR [#2404](https://github.com/danielmiessler/Fabric/pull/2404) by [ykakade](https://github.com/ykakade) and [ksylvan](https://github.com/ksylvan): feat(cli): add an MVP terminal UI with --tui

- Added `fabric --tui`, a new terminal UI built with Bubble Tea that provides four panes: a pattern list with fuzzy filtering, a model picker, an input pane, and a streaming output pane. The TUI reuses the standard chatter, so flags such as `--temperature`, `--session`, and `-v` continue to work.
- Rebuilt the TUI on Bubble Tea v2, bubbles/v2, and lipgloss/v2, adding list filtering, a textarea with a movable cursor, a scrolling viewport with soft wrapping, and correct layout for wide characters and emoji. All TUI text was moved to i18n keys across locales.
- Aligned TUI model routing with the CLI: `-V`, `FABRIC_MODEL_<PATTERN>`, and the default vendor behave as they do on the command line, and unsupported flags (for example `--image-file`, `--extract`, `--show-metadata`, and `--notification-command`) are now rejected up front.
- Hardened security and error handling by masking URL credentials in provider errors, stripping bidi control characters, creating config directories as 0700 and `.env` files as 0600, adding a 30-second timeout to attachment HEAD requests, and routing debug output to a private temporary file.
- Fixed several output and lifecycle bugs: cached vendor model-list failures are no longer printed on every REST and CLI call, canceled runs reliably report "Canceled," unfinished terminal escape sequences no longer leak stray characters, and status notices no longer overwrite the screen.

## v1.4.682 (2026-12-28)

### PR [#2516](https://github.com/danielmiessler/Fabric/pull/2516) by [ksylvan](https://github.com/ksylvan): chore: update Go to 1.27.5, Go modules and GitHub Actions

- Update Go to 1.27.5 in `go.mod`, the Dockerfile and the Nix flake.
- Update the Go modules to their latest compatible releases, including `anthropic-sdk-go` v2.27.0, `openai-go` v3.111.0, Gin v1.13.0 and `go-github` v94.
- Remove the retired Claude Sonnet 4.5 models from the Anthropic model list.
- Update the `checkout`, `setup-go`, `upload-artifact` and `goreleaser-action` GitHub Actions, and regenerate `actions.lock`.

## v1.4.681 (2026-12-28)

### PR [#2515](https://github.com/danielmiessler/Fabric/pull/2515) by [garvit-pandia](https://github.com/garvit-pandia) and [ksylvan](https://github.com/ksylvan): fix(cli): send attachments to the first workflow step

- Fix(cli): send attachments to the first workflow step
- Give the files from `-a` to the first step of a `--workflow` run. Before, Fabric dropped them without a warning.

## v1.4.680 (2026-12-28)

### PR [#2514](https://github.com/danielmiessler/Fabric/pull/2514) by [shivanshjain456](https://github.com/shivanshjain456) and [ksylvan](https://github.com/ksylvan): fix(openai,codex): report Responses API error stream events

- Fix(openai,codex): report Responses API error stream events
- Return the provider error when a Responses API stream emits a flat `error` event (type `"error"` with top-level `code` and `message`), and stop reading trailing deltas in `openai.sendStreamResponses`, `codex.Send`, and `codex.SendStream`.

## v1.4.679 (2026-12-28)

### PR [#2513](https://github.com/danielmiessler/Fabric/pull/2513) by [ilyazub](https://github.com/ilyazub): feat: add SerpApi web search (--serpapi_search)

- Added `--serpapi_search` (SerpApi, `SERPAPI_API_KEY`, optional `SERPAPI_ENGINE`) using `searchutil.NewHTTPClient`, `searchutil.Do`, and `searchutil.Section`.

## v1.4.678 (2026-12-28)

### PR [#2512](https://github.com/danielmiessler/Fabric/pull/2512) by [garvit-pandia](https://github.com/garvit-pandia) and [ksylvan](https://github.com/ksylvan): fix(cli): use FABRIC_MODEL_<PATTERN> in workflow steps

- Fix(cli): use FABRIC_MODEL_<PATTERN> in workflow steps
- Use the model from `FABRIC_MODEL_<PATTERN>` for a `--workflow` step that sets no model or vendor. Before, the step ran with the default model.

## v1.4.677 (2026-12-28)

### PR [#2476](https://github.com/danielmiessler/Fabric/pull/2476) by [founden-bot](https://github.com/founden-bot) and [ksylvan](https://github.com/ksylvan): feat(youtube): add Suprsonic as an opt-in transcript source

- Added Suprsonic as an opt-in transcript source for YouTube processing.
- Refactored shared transcript HTTP and WebVTT logic into `internal/tools/transcriptutil`, allowing each client to act as a transcript source and removing the need for three separate adapters.
- Fixed Suprsonic error handling to read documented error details, report unknown caption languages, and avoid extra requests that could consume credits.
- Removed the pricing link from HTTP 402 errors and pointed Suprsonic setup text to the vendor-neutral provider URL across all locales.
- Localized CLI and provider errors with 48 new translation keys across 14 locales, and improved WebVTT caption handling by preserving angle brackets and arrows.

## v1.4.676 (2026-12-28)

### PR [#2509](https://github.com/danielmiessler/Fabric/pull/2509) by [garvit-pandia](https://github.com/garvit-pandia) and [ksylvan](https://github.com/ksylvan): fix(cli): check the -o file before calling the model

- Fix(cli): check the -o file before calling the model
- Stop with the same error before a transcription, a YouTube download or a model call when the `-o` file already exists. Before, the check came after the answer, so the calls were wasted.

## v1.4.675 (2026-12-28)

### PR [#2511](https://github.com/danielmiessler/Fabric/pull/2511) by [sunsiyuan](https://github.com/sunsiyuan), [technoabsurdist](https://github.com/technoabsurdist) and [ksylvan](https://github.com/ksylvan): feat(providers): add HaryAI and Wafer as OpenAI-compatible providers

- Added HaryAI as an OpenAI-compatible provider. From [#2507](https://github.com/danielmiessler/Fabric/pull/2507) by [sunsiyuan](https://github.com/sunsiyuan).
- Added Wafer as an OpenAI-compatible provider. From [#2508](https://github.com/danielmiessler/Fabric/pull/2508) by [technoabsurdist](https://github.com/technoabsurdist).

## v1.4.674 (2026-12-27)

### PR [#2506](https://github.com/danielmiessler/Fabric/pull/2506) by [yqc1](https://github.com/yqc1): fix(openai): report failed Responses API calls without streaming

- Fix(openai): report failed Responses API calls without streaming
Return the provider error when a non-streaming response has failed, even if it contains partial text. This keeps scripts from accepting a truncated answer as a successful result.

## v1.4.673 (2026-12-27)

### PR [#2504](https://github.com/danielmiessler/Fabric/pull/2504) by [boonyongyang](https://github.com/boonyongyang): fix(youtube): keep caption lines that start with NOTE, STYLE, Kind: or Language:

- Keep YouTube caption lines that start with `NOTE`, `STYLE`, `Kind:` or `Language:` in transcripts, with and without timestamps.

## v1.4.672 (2026-12-27)

### PR [#2505](https://github.com/danielmiessler/Fabric/pull/2505) by [avirenusurya](https://github.com/avirenusurya): fix(core): keep file changes in the reply when they are not applied

- Fix(core): keep file changes in the reply when they are not applied
- Show the full reply of `create_coding_feature` when Fabric cannot parse or write its file changes. Before, the changes were removed from the output, the output file and the session, and only a warning was left.

## v1.4.671 (2026-12-27)

### PR [#2503](https://github.com/danielmiessler/Fabric/pull/2503) by [tiepviet](https://github.com/tiepviet): fix(core): apply variables and {{input}} to the input text when there is an attachment

- Fix: with `--attachment`, apply `--input-has-vars` and the `{{input}}` of a pattern to the input text, as without an attachment

## v1.4.670 (2026-12-27)

### PR [#2502](https://github.com/danielmiessler/Fabric/pull/2502) by [ksylvan](https://github.com/ksylvan): ci: run the race tests in a parallel job and keep the OpenAI test local

- CI: the `Go Build` workflow runs the race tests in their own job, in parallel with the other Go tests. The `Run tests` check fails if the Go, race or formatting job does not succeed.
- The race job also hashes `go.sum` into its cache key, so that each Go job saves its own cache.
- Replaced the real OpenAI requests in the image warning test with a local server. The test now checks the request, the returned text and the saved image.
- Ran eight independent tests in parallel in the `fsdb`, `bedrock`, `lmstudio` and `githelper` packages. Refs #2483.

## v1.4.669 (2026-12-27)

### PR [#2499](https://github.com/danielmiessler/Fabric/pull/2499) by [Unwin41](https://github.com/Unwin41): fix(template): do not capitalize contraction endings in text:title

- Fix: `{{plugin:text:title:...}}` gives "Don't" and "1st" instead of "Don'T" and "1St", and capitalizes single-letter words

### Direct commits

- Docs: update README navigation and simplify AI provider setup instructions

- Rename the upgrading section link to include replacement

- Add web search and prompt export navigation links
- Remove Anubis Router and Ainestra Cloud setup instructions

- Standardize Markdown formatting for the web search table
- Docs: update README to highlight 71 new AI providers in v1.4.668

- Update the AI provider count from 68 to 71
- Highlight DropRouter, Ainestra Cloud, and Voight as new providers

- Update the provider release reference to v1.4.668
- Reorder recent major features to prioritize the latest release

## v1.4.668 (2026-12-26)

### PR [#2498](https://github.com/danielmiessler/Fabric/pull/2498) by [Seenfinity](https://github.com/Seenfinity): feat(providers): add Voight as an OpenAI-compatible provider

- Feat(providers): add Voight as an OpenAI-compatible provider

## v1.4.667 (2026-12-26)

### PR [#2444](https://github.com/danielmiessler/Fabric/pull/2444) by [arturict](https://github.com/arturict) and [ksylvan](https://github.com/ksylvan): fix(template): let the file plugin tail read lines longer than 64 KB

- Fix: `{{plugin:file:tail:PATH|N}}` reads files with a line of more than 64 KB, up to the 1 MB file limit, instead of stopping with "token too long"

## v1.4.666 (2026-12-26)

### PR [#2432](https://github.com/danielmiessler/Fabric/pull/2432) by [skssingh-source](https://github.com/skssingh-source) and [ksylvan](https://github.com/ksylvan): fix: pass the user input to template plugins that use {{input}}

- Fabric now replaces `{{input}}` with the user's text before a template plugin runs, just as it does for extensions. For example, `{{plugin:text:lower:{{input}}}}` now returns the input in lowercase instead of an internal placeholder.

## v1.4.665 (2026-12-26)

### PR [#2497](https://github.com/danielmiessler/Fabric/pull/2497) by [AthrunChen](https://github.com/AthrunChen): feat(providers): add Ainestra Cloud as an OpenAI-compatible provider

- Added Ainestra Cloud as an OpenAI-compatible provider.

## v1.4.664 (2026-12-26)

### PR [#2468](https://github.com/danielmiessler/Fabric/pull/2468) by [avirenusurya](https://github.com/avirenusurya) and [ksylvan](https://github.com/ksylvan): fix(anthropic): send the pattern of each session turn to Claude

- Claude models now get the pattern, context, strategy, and language of each turn in a `--session`. Before, Claude got only those of the first turn.
- Claude on Vertex AI now accepts local image and PDF attachments. It does not accept image or PDF URLs, and Fabric shows an error if you attach one.

## v1.4.663 (2026-12-26)

### PR [#2460](https://github.com/danielmiessler/Fabric/pull/2460) by [Neaj-Morshad-101](https://github.com/Neaj-Morshad-101) and [ksylvan](https://github.com/ksylvan): fix(lmstudio): return errors sent inside the response stream

- Fabric now shows the errors that LM Studio sends inside a response stream. Before, it reported an empty response or accepted an incomplete reply as complete.

## v1.4.662 (2026-12-26)

### PR [#2492](https://github.com/danielmiessler/Fabric/pull/2492) by [JaredStivala](https://github.com/JaredStivala) and [ksylvan](https://github.com/ksylvan): feat(providers): add DropRouter as an OpenAI-compatible provider

- Feat(providers): add DropRouter as an OpenAI-compatible provider

## v1.4.661 (2026-12-26)

### PR [#2493](https://github.com/danielmiessler/Fabric/pull/2493) by [PettingFishV](https://github.com/PettingFishV) and [ksylvan](https://github.com/ksylvan): fix(youtube): keep lines that are said again later in the plain transcript

- Keep lines in the plain `-y` transcript that are said again later in the video. Only a repeat within 10 seconds is dropped, as in the transcript with timestamps.

## v1.4.660 (2026-12-26)

### PR [#2495](https://github.com/danielmiessler/Fabric/pull/2495) by [ksylvan](https://github.com/ksylvan): ci: restore and save a release build cache

- Added build cache restoration to the release job, selecting the newest cache that matches the Go version, `go.sum`, and `.goreleaser.yaml`.
- Wired the restored cache into GoReleaser through `GOCACHE` to speed up release builds.
- Saved a fresh cache after each build using a key scoped to the workflow run ID, leaving the test job, release arguments, and publishing steps unchanged.

### Direct commits

- Docs: update README sponsor paragraph
Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>

## v1.4.659 (2026-12-26)

### PR [#2494](https://github.com/danielmiessler/Fabric/pull/2494) by [ksylvan](https://github.com/ksylvan): ci: seed a release build cache and reuse it on a nearby commit

- Added a CI benchmark that runs three jobs for a seed commit and a target commit: the seed job saves a dedicated GOCACHE, the baseline job builds the target using the setup-go cache, and the reuse job restores the seed cache before building the target.
- Made both target jobs read-only, and added `seed` and `target` inputs that accept commit SHAs.
- Extended the benchmark report to show per-step times along with total job times.

## v1.4.658 (2026-12-26)

### PR [#2491](https://github.com/danielmiessler/Fabric/pull/2491) by [ksylvan](https://github.com/ksylvan): ci: add a manual benchmark for a dedicated release build cache

- Added a manually triggered CI workflow to benchmark release build caching, comparing the current release cache against cold and warm dedicated GOCACHE runs
- Built a GoReleaser v2.20.7 snapshot during the benchmark without publishing any artifacts

## v1.4.657 (2026-12-26)

### PR [#2489](https://github.com/danielmiessler/Fabric/pull/2489) by [olivervr3](https://github.com/olivervr3): feat(providers): add Lebrel as an OpenAI-compatible provider

- Feat(providers): add Lebrel as an OpenAI-compatible provider

## v1.4.656 (2026-12-26)

### PR [#2488](https://github.com/danielmiessler/Fabric/pull/2488) by [pcaarvalho](https://github.com/pcaarvalho) and [ksylvan](https://github.com/ksylvan): fix(codex): return the error of a failed response without streaming

- Fix(codex): return the error of a failed response without streaming
Without `-s`, a Codex response that fails on the server now returns its
error, instead of an empty or partial answer.

## v1.4.655 (2026-12-26)

### PR [#2487](https://github.com/danielmiessler/Fabric/pull/2487) by [ksylvan](https://github.com/ksylvan): test: remove fixed waits from four slow tests

- Set a 1ms retry wait in the Codex HTTP error test, so the SDK still retries but does not use its default backoff.
- Used `testing/synctest` for the one-second wait between YouTube playlist pages.
- Replaced a fixed server delay and a sleep in the OpenAI reasoning tests with signals that show each caller joined the shared discovery.
- Kept all tests, assertions and production code. Refs #2483.

## v1.4.654 (2026-12-26)

### PR [#2486](https://github.com/danielmiessler/Fabric/pull/2486) by [ksylvan](https://github.com/ksylvan): ci: run the Nix formatting check in parallel with the Go tests

- CI: the `Go Build` workflow runs the Nix formatting check in its own job, in parallel with the Go tests. The `Run tests` check fails if the Go job or the formatting job does not succeed.

## v1.4.653 (2026-12-26)

### PR [#2485](https://github.com/danielmiessler/Fabric/pull/2485) by [ksylvan](https://github.com/ksylvan): chore(web): migrate to SvelteKit 3 and TypeScript 6

- Migrated the web app to SvelteKit 3 and TypeScript 6, moving configuration from `svelte.config.js` into the `sveltekit()` plugin in `vite.config.ts`, since SvelteKit 3 no longer reads `svelte.config.js`.
- Raised the minimum supported Node.js version to 22.17 (breaking change for older environments).
- Replaced `$app/stores` with `$app/state` and `$app/environment` with `$app/env` to match the new SvelteKit APIs.
- Removed the `cookie` dependency overrides, as SvelteKit 3 requires `cookie` 2.
- Extended `$app/tsconfig`, preserved `$lib` imports via an alias, and deleted the unused `jsconfig.json`. Fixes #2349.

## v1.4.652 (2026-12-26)

### PR [#2484](https://github.com/danielmiessler/Fabric/pull/2484) by [ksylvan](https://github.com/ksylvan): ci: keep race objects in the Go build cache

- CI: the `Go Build` job keeps the race test objects in its build cache when a restored cache is more than 5 days old. The `Go Build` cache key includes `ci.yml`, so the release workflow no longer shares that cache.

## v1.4.651 (2026-12-26)

### PR [#2482](https://github.com/danielmiessler/Fabric/pull/2482) by [ksylvan](https://github.com/ksylvan): feat(openai): discover how each model turns reasoning off

- Feature: `--thinking=off` now finds the capability of the selected model instead of using a list of model names. Fabric reads the OpenRouter model list and the public OpenAI model pages, and keeps the result in the model cache for 24 hours. New models work without a Fabric release.
- `--thinking=off` now works for OpenRouter models that let you turn reasoning off.
- Fabric writes a warning to stderr if a model from OpenAI or an OpenAI-compatible provider cannot turn reasoning off, or if Fabric cannot verify it. The request then uses the provider default.

## v1.4.650 (2026-12-26)

### PR [#2480](https://github.com/danielmiessler/Fabric/pull/2480) by [ksylvan](https://github.com/ksylvan): fix(openai): send reasoning effort "none" for --thinking=off

- Fix: `--thinking=off` turns reasoning off for Dory2-Metal and for the OpenAI models that support the effort `none`, for example `gpt-5.6-terra`. Fabric sends the setting in Chat Completions and in Responses. Other models and providers get the same requests as before. Reported by [maralski](https://github.com/maralski) in [#2477](https://github.com/danielmiessler/Fabric/pull/2477).

## v1.4.649 (2026-12-26)

### PR [#2477](https://github.com/danielmiessler/Fabric/pull/2477) by [maralski](https://github.com/maralski): feat(providers): add Dory2-Metal as a local OpenAI-compatible provider

- Add Dory2-Metal, a local server for Nemotron-Labs-Dory2.0-4B on Apple silicon, as an OpenAI-compatible provider that needs no API key.

## v1.4.648 (2026-12-26)

### PR [#2478](https://github.com/danielmiessler/Fabric/pull/2478) by [ksylvan](https://github.com/ksylvan): fix(code2context): scan ".git" root paths and trim -ignore patterns

- Fix: `code2context` returns the files of a project when its folder path contains ".git", for example `mysite.github.io`. Credit: [#2435](https://github.com/danielmiessler/Fabric/pull/2435) by [skssingh-source](https://github.com/skssingh-source).
- Fix: `code2context -ignore` no longer skips the whole project for an empty pattern, and a space after a comma no longer stops a pattern from matching. Credit: [#2474](https://github.com/danielmiessler/Fabric/pull/2474) by [farisbasha](https://github.com/farisbasha).
- Fix: `code2context` does not read git metadata when the root folder is a `.git` folder or is in one.

## v1.4.647 (2026-12-25)

### PR [#2473](https://github.com/danielmiessler/Fabric/pull/2473) by [clean99](https://github.com/clean99): fix(gemini): list all models, not only the first page

- Read every page of the Gemini model list, so `fabric -L` and `-V Gemini -m <model>` also know the models after the first 50.

## v1.4.646 (2026-12-25)

### PR [#2472](https://github.com/danielmiessler/Fabric/pull/2472) by [anubisrouter](https://github.com/anubisrouter) and [ksylvan](https://github.com/ksylvan): Add Anubis Router as an OpenAI-compatible provider

- List only the Anubis Router models available to the current API key and plan, without using the shared model cache.

## v1.4.645 (2026-12-25)

### PR [#2430](https://github.com/danielmiessler/Fabric/pull/2430) by [qirh](https://github.com/qirh) and [ksylvan](https://github.com/ksylvan): feat(perplexity): add X-Pplx-Integration header to Perplexity requests

- Added the `X-Pplx-Integration` header to outgoing Perplexity API requests.

## v1.4.644 (2026-12-25)

### PR [#2461](https://github.com/danielmiessler/Fabric/pull/2461) by [chandlercasey13](https://github.com/chandlercasey13) and [ksylvan](https://github.com/ksylvan): feat(youtube): add TranscriptFetch as a second opt-in transcript source

- Added TranscriptFetch (`TRANSCRIPTFETCH_API_KEY`) as an opt-in source for YouTube transcripts, asked after Tapline and before yt-dlp.
- Added a `transcriptSource` interface that Tapline and TranscriptFetch share, so a hosted transcript goes through the same parsing and fallbacks whichever service serves it.
- Made the transcript fallback messages name the source, in every locale.

## v1.4.643 (2026-12-25)

### PR [#2470](https://github.com/danielmiessler/Fabric/pull/2470) by [clean99](https://github.com/clean99): fix(youtube): get the transcript of videos with a long non-Latin title

- Name the temporary subtitle file after the video ID instead of the title, so the transcript of a video with a long Thai, Hindi, Chinese or Japanese title no longer fails with "no VTT files found in directory" on Linux.

## v1.4.642 (2026-12-25)

### PR [#2471](https://github.com/danielmiessler/Fabric/pull/2471) by [clean99](https://github.com/clean99): fix(jina): send the whole question when it contains #, ? or %

- Encode the question that `-q` puts into the `s.jina.ai` URL, so a question with `#`, `?` or `%` is no longer cut or refused.

## v1.4.641 (2026-12-25)

### PR [#2469](https://github.com/danielmiessler/Fabric/pull/2469) by [socaseinpoint](https://github.com/socaseinpoint) and [ksylvan](https://github.com/ksylvan): fix: send PDF and other attachments to OpenAI Responses and Gemini

- Send PDF attachments to the OpenAI Responses API as `input_file` parts, from a local file or a `.pdf` URL. Before, the API stopped with a 400 error. From [#2465](https://github.com/danielmiessler/Fabric/pull/2465) by [socaseinpoint](https://github.com/socaseinpoint).
- Send attachments to Gemini and Vertex AI Gemini models as inline data, with and without `--stream`. Before, Fabric dropped them with no error. From [#2464](https://github.com/danielmiessler/Fabric/pull/2464) by [socaseinpoint](https://github.com/socaseinpoint).
- Share one safe attachment loader, `util.LoadAttachment`, between Ollama and Gemini. It reads only public addresses and stops at 20 MB.
- Share the PDF URL check, `util.IsPDFURL`, between the Anthropic and OpenAI vendors.
- Add tests for the request body of `Send` and `SendStream`, for Chat Completions, which does not change, and for remote, cancelled and unreadable Gemini attachments.

## v1.4.640 (2026-12-25)

### PR [#2467](https://github.com/danielmiessler/Fabric/pull/2467) by [shakeebshams](https://github.com/shakeebshams): feat(providers): add CommentLLM as an OpenAI-compatible provider

- Feat(providers): add CommentLLM as an OpenAI-compatible provider

## v1.4.639 (2026-12-25)

### PR [#2413](https://github.com/danielmiessler/Fabric/pull/2413) by [Chkhikvadze](https://github.com/Chkhikvadze): docs: preview a Fabric prompt with Desearch results

- Docs: preview a Fabric prompt with Desearch results

### PR [#2439](https://github.com/danielmiessler/Fabric/pull/2439) by [sevenv1](https://github.com/sevenv1) and [ksylvan](https://github.com/ksylvan): fix(patterns): do not print an empty line with --latest

- Fix `--latest` printing an empty line instead of the newest pattern.

## v1.4.638 (2026-12-24)

### PR [#2462](https://github.com/danielmiessler/Fabric/pull/2462) by [lingozhi](https://github.com/lingozhi) and [ksylvan](https://github.com/ksylvan): feat(providers): add Scenepond OpenAI-compatible provider

- Added Scenepond as an OpenAI-compatible provider at `https://open.scenepond.ai/v1`.
- Scenepond now lists models with the active API key without reusing cached results from other keys.

## v1.4.637 (2026-12-24)

### PR [#2463](https://github.com/danielmiessler/Fabric/pull/2463) by [socaseinpoint](https://github.com/socaseinpoint): fix(youtube): keep non-Latin letters in playlist file names

- Keep letters, marks and numbers of all scripts in the file names that `--playlist` writes, so a playlist with Russian, Chinese or Hindi titles no longer stops at the second video.
- Cut these file names at 240 bytes.

## v1.4.636 (2026-12-24)

### PR [#2457](https://github.com/danielmiessler/Fabric/pull/2457) by [MaxUaLLM](https://github.com/MaxUaLLM): fix(youtube): decode character references in transcripts

- Fix(youtube): decode character references in transcripts

## v1.4.635 (2026-12-24)

### PR [#2458](https://github.com/danielmiessler/Fabric/pull/2458) by [sweetyknight](https://github.com/sweetyknight) and [ksylvan](https://github.com/ksylvan): feat(providers): add Kitool with key-scoped model discovery

- Added the Kitool provider with key-scoped model discovery.
- Merged the main branch into `codex/kitool-provider` and consolidated shared key-scoped model tests.

## v1.4.634 (2026-12-24)

### PR [#2459](https://github.com/danielmiessler/Fabric/pull/2459) by [ksylvan](https://github.com/ksylvan): feat(providers): add Flatkey as an OpenAI-compatible provider

- Added Flatkey (<https://router.flatkey.ai/v1>) to the OpenAI-compatible provider map, enabling it as a supported provider.
- Authenticated Flatkey requests using the `FLATKEY_API_KEY` environment variable.
- Extended the `TestCreateClient` table test to cover the new Flatkey provider.
- Updated the three provider lists in the README to document Flatkey support.

## v1.4.633 (2026-12-24)

### PR [#2455](https://github.com/danielmiessler/Fabric/pull/2455) by [vermakhushboo](https://github.com/vermakhushboo), [Olostep-devs](https://github.com/Olostep-devs) and [ksylvan](https://github.com/ksylvan): feat: add Exa and Olostep web search (--exa_search, --olostep_search)

- Added `--exa_search` (Exa, `EXA_API_KEY`) to search the web and return relevant passages from each page.
- Added `--olostep_search` (Olostep, `OLOSTEP_API_KEY`) to search the web and return the full Markdown of the top pages.
- Added `searchutil.DoLimit` and `searchutil.Section`, so both tools share the redirect-blocking client, bounded reads and result formatting.

## v1.4.632 (2026-12-22)

### PR [#2442](https://github.com/danielmiessler/Fabric/pull/2442) by [pcaarvalho](https://github.com/pcaarvalho): fix(core): report an empty streamed reply as an error

- Fix(core): report an empty streamed reply as an error
Without --stream, a reply with no text fails with "empty response". With
--stream, most vendors send a final newline, so the reply was "\n", the
check did not match, and Fabric printed a blank line and exited with 0.
A named session also kept the blank reply.
Ignore surrounding whitespace in the check, so both modes fail the same way.

## v1.4.631 (2026-12-24)

### PR [#2454](https://github.com/danielmiessler/Fabric/pull/2454) by [honqusafu-eng](https://github.com/honqusafu-eng) and [ksylvan](https://github.com/ksylvan): feat(providers): add Xindu provider

- Added the Xindu provider (`https://xindu.xyz/v1`, `XINDU_API_KEY`) as an opt-in Responses API provider.
- Listed the new Xindu provider in the project READMEs.
- Opted Xindu into key-scoped model discovery, so each key group sees only its own models.

## v1.4.630 (2026-12-24)

### PR [#2453](https://github.com/danielmiessler/Fabric/pull/2453) by [honqusafu-eng](https://github.com/honqusafu-eng) and [ksylvan](https://github.com/ksylvan): feat(providers): add key-scoped model discovery and refuse redirects on direct /models fetch

- Added an opt-in `KeyScopedModels` flag to `openai_compatible.ProviderConfig`, allowing flagged providers to list models through the SDK client using the active API key.
- Ensured key-scoped providers bypass the URL-keyed model cache entirely, with no fallback on empty lists or errors.
- Fixed unconfigured client handling so it returns a descriptive error instead of causing a nil-pointer panic.
- Enabled key-scoped model discovery for 15 providers, including GrokAI, Mistral, Langdock, LiteLLM, Cheaper Inference, Synthorai, the New API gateways, and the LiteLLM gateways.
- Hardened security by refusing HTTP redirects in the direct `/models` fetch clients, preventing API keys from being forwarded to another URL, with a new test pinning openai-go's cross-origin refusal behavior.

## v1.4.629 (2026-12-24)

### Direct commits

- Fix(setup): keep saved secrets and .env entries across setup
Bedrock setup masked saved credentials itself, and Enter wrote the mask
to the environment. A later default-model choice then saved the mask.
Remove Bedrock's own mask so the shared SetupQuestion prompt, which
already hides secrets, handles it.
SaveEnv now merges into the existing .env file instead of overwriting
it, so entries it does not manage (FABRIC_API_KEY, FABRIC_CORS_ORIGINS,
FABRIC_MODEL_*) survive fabric -U, --changeDefaultModel and --setup.
An entry is removed only when its env var is empty, which is what a
reset leaves behind.
Default vendor/model and language resets now empty their env var so the
merge removes the stale setting.
Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>

## v1.4.628 (2026-12-24)

### PR [#2446](https://github.com/danielmiessler/Fabric/pull/2446) by [avirenusurya](https://github.com/avirenusurya): fix(domain): keep backslashes intact when parsing file changes

- Fixed `create_coding_feature` writing no files, or files with an extra backslash, when the content has backslashes such as PHP namespaces or Windows paths.
- `ParseFileChanges` now parses valid JSON as received, and the repair step for invalid JSON keeps `\\` pairs intact.

### PR [#2449](https://github.com/danielmiessler/Fabric/pull/2449) by [homer-fish](https://github.com/homer-fish): docs: add Optional TinyFish web search section to README

- Docs: add Optional TinyFish web search section to README

## v1.4.627 (2026-12-24)

### PR [#2451](https://github.com/danielmiessler/Fabric/pull/2451) by [ksylvan](https://github.com/ksylvan): feat(providers): add Guts Verse, Sidehop, and BeatAPI OpenAI-compatible providers

- Added Guts Verse, Sidehop, and BeatAPI as OpenAI-compatible providers. Credit: [#2447](https://github.com/danielmiessler/Fabric/pull/2447) by [bynguts](https://github.com/bynguts), [#2440](https://github.com/danielmiessler/Fabric/pull/2440) by [hotairbag](https://github.com/hotairbag), and [#2437](https://github.com/danielmiessler/Fabric/pull/2437) by [erickkkyt](https://github.com/erickkkyt).
- Added Sidehop to the provider lists in the README files.

## v1.4.626 (2026-12-24)

### PR [#2450](https://github.com/danielmiessler/Fabric/pull/2450) by [MaxUaLLM](https://github.com/MaxUaLLM): fix(youtube): do not report a rate limit when the title or ID contains 429

- Fix(youtube): do not report a rate limit when the title or ID contains 429

## v1.4.625 (2026-12-23)

### PR [#2426](https://github.com/danielmiessler/Fabric/pull/2426) by [andrewmadson-pplx](https://github.com/andrewmadson-pplx) and [ksylvan](https://github.com/ksylvan): feat: add Perplexity web search via --perplexity_search flag

- Added Perplexity web search support through the new `--perplexity_search` flag.
- Simplified the Perplexity search redirect tests.
- Added a changelog entry for the incoming changes.

## v1.4.624 (2026-12-22)

### PR [#2438](https://github.com/danielmiessler/Fabric/pull/2438) by [sevenv1](https://github.com/sevenv1) and [ksylvan](https://github.com/ksylvan): fix(server): find the strategies folder on Windows in GET /strategies

- Fixed the `GET /strategies` endpoint to locate the strategies folder on Windows by using `os.UserHomeDir`.
- Simplified cross-platform home directory setup in the strategies handler tests.
- Set `HOME` and `USERPROFILE` consistently across all platforms, and cleared both variables when testing fallback behavior.
- Removed platform-specific conditionals and the unnecessary `runtime` import.
- Added the corresponding changelog entry for this change.

## v1.4.623 (2026-12-21)

### PR [#2436](https://github.com/danielmiessler/Fabric/pull/2436) by [BullModel](https://github.com/BullModel): feat(providers): add BullModel as an OpenAI-compatible provider

- Feat(providers): add BullModel OpenAI-compatible provider

## v1.4.622 (2026-12-20)

### PR [#2433](https://github.com/danielmiessler/Fabric/pull/2433) by [skssingh-source](https://github.com/skssingh-source): fix: return valid JSON from the Ollama /api/version endpoint

- Fix: return valid JSON from the Ollama-compatible `/api/version` endpoint and correct the start command in the README

## v1.4.621 (2026-12-21)

### PR [#2420](https://github.com/danielmiessler/Fabric/pull/2420) by [SMAbbasHussain](https://github.com/SMAbbasHussain) and [ksylvan](https://github.com/ksylvan): fix(youtube): address playlist follow-up fixes (#2410)

- Fixed YouTube playlist follow-up issues reported in #2410.
- Simplified YouTube playlist processing by using direct boolean assignment for tool handling and removing redundant delay checks during pagination.
- Consolidated CSV title sanitization and formula injection checks, and returned CSV writer errors directly after flushing.
- Removed the Windows test double and skipped the affected playlist tests.
- Simplified mock chat responses in CLI tests using inline JSON.

## v1.4.620 (2026-12-20)

### PR [#2415](https://github.com/danielmiessler/Fabric/pull/2415) by [cooldk](https://github.com/cooldk) and [ksylvan](https://github.com/ksylvan): feat: add Kunavo with chat-only model discovery

- Added Kunavo chat model discovery to the OpenAI-compatible providers.
- Simplified Kunavo chat model filtering logic and its associated tests.
- Removed the non-empty model ID requirement for chat models.
- Streamlined test coverage by removing configuration, authentication, and context cancellation assertions.
- Added a changelog entry for this release.

## v1.4.619 (2026-12-19)

### PR [#2427](https://github.com/danielmiessler/Fabric/pull/2427) by [agent-n41](https://github.com/agent-n41): Add DarkAPI to the OpenAI-compatible provider list

- Feat: add DarkAPI to the OpenAI-compatible provider list

## v1.4.618 (2026-12-19)

### PR [#2425](https://github.com/danielmiessler/Fabric/pull/2425) by [pcaarvalho](https://github.com/pcaarvalho): feat(providers): add Scrokroad as an OpenAI-compatible provider

- Added Scrokroad as a new OpenAI-compatible provider.

## v1.4.617 (2026-12-18)

### PR [#2424](https://github.com/danielmiessler/Fabric/pull/2424) by [founden-bot](https://github.com/founden-bot): feat(providers): add GenMagic as an OpenAI-compatible provider

- Feat(providers): add GenMagic as an OpenAI-compatible provider

## v1.4.616 (2026-12-18)

### PR [#2423](https://github.com/danielmiessler/Fabric/pull/2423) by [DesolateYH](https://github.com/DesolateYH) and  [ksylvan](https://github.com/ksylvan): fix(util): resolve ~user paths instead of expanding under current home

- Fixed `GetAbsolutePath` so that `~user` and `~user/...` paths resolve through `os/user.Lookup` instead of being silently expanded under the current user's home directory (for example, `~alice/file.txt` no longer becomes `$HOME/alice/file.txt`).
- Limited current-home expansion to bare `~` and `~/...` paths, plus `~\...` on Windows.
- Added explicit errors when a named user cannot be found or has no home directory.
- Added user-specific home directory error translations across fourteen locales.
- Added unit tests covering current-home expansion, `~user` resolution, unknown users, plain paths, localized lookup errors, and symlink resolution fallbacks.

## v1.4.615 (2026-12-01)

### PR [#2374](https://github.com/danielmiessler/Fabric/pull/2374) by [adityajai119](https://github.com/adityajai119): fix(template): return Saturday for datetime endofweek

- Fix(template): return Saturday for datetime endofweek

## v1.4.614 (2026-12-15)

### PR [#2418](https://github.com/danielmiessler/Fabric/pull/2418) by [robpalumbowow](https://github.com/robpalumbowow): feat(providers): add Hopscotch as an OpenAI-compatible provider

- Added Hopscotch as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://api.hopscotchlabs.ai/v1` and authentication via the `HOPSCOTCH_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Hopscotch provider.
- Updated the README provider lists (English, Chinese, Arabic) to document Hopscotch.

## v1.4.613 (2026-12-15)

### PR [#2416](https://github.com/danielmiessler/Fabric/pull/2416) by [mathkartel](https://github.com/mathkartel): feat(providers): add NotHoly as an OpenAI-compatible provider

- Added NotHoly as a new OpenAI-compatible provider.

## v1.4.612 (2026-12-17)

### PR [#2373](https://github.com/danielmiessler/Fabric/pull/2373) by [adityajai119](https://github.com/adityajai119): fix(youtube): keep numeric caption lines in VTT transcripts

- Fix(youtube): keep numeric caption lines in VTT transcripts

## v1.4.611 (2026-12-17)

### PR [#2417](https://github.com/danielmiessler/Fabric/pull/2417) by [Totara-thib](https://github.com/Totara-thib) and [ksylvan](https://github.com/ksylvan): chore(ci): lock GoReleaser and the Nix installer by commit, keep tokens out of .git/config

- Disabled credential persistence in checkouts that never push, so the job token is no longer written to `.git/config` for the test, patterns artifact, and release build jobs.
- Added `.github/workflows/actions.lock` to pin every workflow action to an exact commit, protecting the jobs that push to `main` and publish releases from moved tags.
- Added lockfile verification to the Go Build workflow on pull requests, with the verification action itself pinned in the lockfile.
- Scoped the patterns workflow to `contents: read` permissions instead of relying on the repository default, and removed a redundant Git fetch step.
- Documented how contributors should refresh and verify the lockfile after changing any `uses:` line.

## v1.4.610 (2026-12-16)

### PR [#2386](https://github.com/danielmiessler/Fabric/pull/2386) by [bibbycodes](https://github.com/bibbycodes) and and [ksylvan](https://github.com/ksylvan): feat(youtube): add opt-in Tapline source for transcripts, comments, metadata and playlists

- Added an opt-in Tapline source for YouTube transcripts, comments, metadata, and playlists.
- Hardened playlist handling: subtitles are written to a fixed file name, entries with invalid 11-character video IDs are skipped, and the walk stops on a repeated cursor, an empty page, the depth limit, or 200 pages.
- Improved language handling: a message is printed when Tapline serves another language, fallback languages are sent as a single comma-joined parameter, and language codes are truncated at the first hyphen or underscore.
- Strengthened HTTP safety and error reporting: redirects are never followed, response bodies are bounded, error bodies are quoted, and errors are prefixed with "Tapline: ".
- Refined results validation: both errors are returned when Tapline and yt-dlp fail, metadata without a video ID or title is rejected, and empty comments are skipped.

## v1.4.609 (2026-12-16)

### PR [#2419](https://github.com/danielmiessler/Fabric/pull/2419) by [a37836323](https://github.com/a37836323): feat(providers): add OpenLux as an OpenAI-compatible provider

- Added OpenLux as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://api.openlux.ai/v1` and authentication via the `OPENLUX_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new OpenLux provider.
- Updated the README provider lists (English, Chinese, Arabic) to document OpenLux.

## v1.4.608 (2026-12-16)

### PR [#2412](https://github.com/danielmiessler/Fabric/pull/2412) by [KeithZhai](https://github.com/KeithZhai): feat: add TinyFish web search via --tinyfish_search flag

- Added a `--tinyfish_search` flag that searches the web with TinyFish and sends the top results to chat.
- New `internal/tools/tinyfish` client: key sent only in `X-API-Key`, redirects never followed, bounded response reads and error diagnostics, result and field caps.
- Wired into the plugin registry, optional setup group, search-only runs, README flag list and shell completions, with help and setup strings in all 14 locales.

## v1.4.607 (2026-12-14)

### PR [#2324](https://github.com/danielmiessler/Fabric/pull/2324) by [tanishqbaweja](https://github.com/tanishqbaweja) and [ksylvan](https://github.com/ksylvan): fix(cli): apply --extract to --workflow output and print it with --stream

- Fixed `--workflow` to honor `--extract` and `--extract-last`, so the extracted code block is printed, copied (`-c`), and written (`-o`) instead of the full final-step response.
- Fixed silent output when combining `--workflow` with `--stream`: buffered stream results are now printed, so `fabric --workflow wf.yaml -s --extract` no longer exits with empty stdout.
- Hardened CLI output security by removing sensitive configuration, prompts, and responses from debug logs and hiding provider error details in workflow diagnostics.
- Centralized fenced code extraction across chat and workflow processing, preserving indentation and trailing whitespace.
- Improved file output reliability with atomic writes using owner-only permissions, removal of duplicate trailing newlines, and reporting of stdout write failures.

## v1.4.606 (2026-12-13)

### PR [#2411](https://github.com/danielmiessler/Fabric/pull/2411) by [ksylvan](https://github.com/ksylvan): chore(ci): update nix-installer-action to v23

- Update `DeterminateSystems/nix-installer-action` from v21 to v23 in the CI and version update workflows.
- v21 targets Node.js 20, which GitHub Actions deprecated. v22 and later target Node.js 24.

## v1.4.605 (2026-12-13)

### PR [#2362](https://github.com/danielmiessler/Fabric/pull/2362) by [ZainnQureshii](https://github.com/ZainnQureshii) and [ksylvan](https://github.com/ksylvan): fix(cli): save patterned YouTube playlist output to the requested file

- Fixed `--playlist` with `--pattern` and `-o` writing a video-list CSV to the output file and passing empty input to the pattern; the CSV export now runs only when the command is not a chat request.
- Added a regression test with a local YouTube API fixture and a fake model that checks both the standalone CSV export and the saved pattern response.

## v1.4.604 (2026-12-13)

### PR [#2371](https://github.com/danielmiessler/Fabric/pull/2371) by [Lanqiao-Luca](https://github.com/Lanqiao-Luca) and [ksylvan](https://github.com/ksylvan): Remove Markdown fence indentation from extracted code

- Fix: `--extract` and `--extract-last` now remove the opening-fence indentation from each body line. Relative indentation in the body is kept.

## v1.4.603 (2026-12-13)

### PR [#2409](https://github.com/danielmiessler/Fabric/pull/2409) by [ksylvan](https://github.com/ksylvan): fix(ai): forward --maxTokens and --seed in OpenAI raw mode, Ollama, and POST /chat

- Fixed the OpenAI provider so raw mode keeps the `--maxTokens` limit. The Responses API now gets `max_output_tokens`, and Chat Completions gets `max_completion_tokens` for the reasoning model prefixes (`gpt-5`, `gpt-6`, `o1`, `o3`, `o4`) and `max_tokens` for other models.
- Shared one reasoning-model prefix list between `NeedsRawMode` and the new `isOpenAIReasoningModel` check.
- Fixed the Ollama provider to map `--maxTokens` to `num_predict` and `--seed` to `seed` in the request options.
- Fixed the REST `POST /chat` handler to forward `maxTokens`, `seed`, and `raw` from the request body to the chatter through a new `buildPromptChatOptions` helper.
- Added tests for each path. Consolidated and superseded #2317, #2396, and #2397 by @pcbeingused33.

## v1.4.602 (2026-12-13)

### PR [#2408](https://github.com/danielmiessler/Fabric/pull/2408) by [ksylvan](https://github.com/ksylvan): feat(providers): add Brocoding and Vuto as OpenAI-compatible providers

- Added Brocoding (`https://brocod.ing/v1`) and Vuto (`https://vuto.ai/v2`) to the OpenAI-compatible ProviderMap.
- Added `TestCreateClient` cases for both providers.
- Updated the provider lists in the English, Chinese, and Arabic README files.
- Consolidated and superseded two earlier provider pull requests (#2405 and #2402) into a single change.

## v1.4.601 (2026-12-10)

### PR [#2401](https://github.com/danielmiessler/Fabric/pull/2401) by [nurlanmnn](https://github.com/nurlanmnn): fix(domain): ignore brackets inside JSON strings when parsing file changes

- Fix(domain): ignore brackets inside JSON strings when parsing file changes

## v1.4.600 (2026-12-11)

### PR [#2403](https://github.com/danielmiessler/Fabric/pull/2403) by [airub-ru](https://github.com/airub-ru): feat(providers): add airub as an OpenAI-compatible provider

- Added airub as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://api.airub.ru/v1` and authentication via the `AIRUB_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new airub provider.
- Updated the README provider lists (English, Chinese, Arabic) to document airub.

## v1.4.599 (2026-12-11)

### PR [#2361](https://github.com/danielmiessler/Fabric/pull/2361) by [raullenchai](https://github.com/raullenchai): feat(providers): add Rapid-MLX as an OpenAI-compatible provider

- Added Rapid-MLX, a local inference server for Apple Silicon, as an OpenAI-compatible provider with the default base URL `http://localhost:8000/v1` and an optional API key (`RAPID_MLX_API_KEY`).
- Added a `TestCreateClient` case for Rapid-MLX and extended `TestIsConfiguredOptionalKey` to cover it.
- Updated the README provider lists (English, Chinese, Arabic) to document Rapid-MLX.

## v1.4.598 (2026-12-11)

### PR [#2395](https://github.com/danielmiessler/Fabric/pull/2395) by [slatesys](https://github.com/slatesys): feat(providers): add Lunomi as an OpenAI-compatible provider

- Feat(providers): add Lunomi as an OpenAI-compatible provider

## v1.4.597 (2026-12-11)

### PR [#2399](https://github.com/danielmiessler/Fabric/pull/2399) by [simplast](https://github.com/simplast): fix(codex): send the web_search tool type the Codex backend accepts

- Fixed the Codex vendor to send the `web_search` tool type instead of `web_search_preview`, resolving HTTP 400 errors when running `fabric --search` (refs #2398).
- Added a unit test that verifies the shape of the Codex Responses request.

## v1.4.596 (2026-12-08)

### PR [#2393](https://github.com/danielmiessler/Fabric/pull/2393) by [sachinkrgarg](https://github.com/sachinkrgarg): feat(providers): add Atlara as an OpenAI-compatible provider

- Added Atlara as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://api.atlara.ai/v1` and authentication via the `ATLARA_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Atlara provider.
- Updated the README provider lists (English, Chinese, Arabic) to document Atlara.

## v1.4.595 (2026-12-07)

### PR [#2392](https://github.com/danielmiessler/Fabric/pull/2392) by [ksylvan](https://github.com/ksylvan): feat(providers): add seven OpenAI-compatible providers

- Added seven new OpenAI-compatible providers to the ProviderMap: AtlasCloud, Fluence, Impact Relay, Inference.net, LowRefusal, RuAPI, and TopxAI.
- Extended the TestCreateClient test suite with cases covering each of the new providers.
- Updated the provider lists in the English, Chinese, and Arabic README files to document the new integrations.
- Consolidated and superseded seven earlier provider pull requests (#2384, #2385, #2387, #2388, #2389, #2390, and #2391) into a single change.

## v1.4.594 (2026-12-05)

### PR [#2381](https://github.com/danielmiessler/Fabric/pull/2381) by [ThomShark](https://github.com/ThomShark): feat(providers): add Nodecode as an OpenAI-compatible provider

- Added Nodecode as a new OpenAI-compatible provider.

## v1.4.593 (2026-12-05)

### PR [#2380](https://github.com/danielmiessler/Fabric/pull/2380) by [FiendSaws](https://github.com/FiendSaws): feat(providers): add BF16 (bf16.ai) as an OpenAI-compatible provider

- Feat(providers): add BF16 (bf16.ai) as an OpenAI-compatible provider

## v1.4.592 (2026-12-05)

### PR [#2378](https://github.com/danielmiessler/Fabric/pull/2378) by [phatstraws](https://github.com/phatstraws) and [ksylvan](https://github.com/ksylvan): fix(template): end the week on Saturday and start the hour in local time

- Fixed the `endofweek` boundary so a week now runs Sunday through Saturday instead of spanning eight days.
- Fixed `startofhour` and `endofhour` to use local time, correcting results in zones with half-hour offsets such as India (+05:30).
- Preserved the UTC offset when calculating repeated-hour boundaries during daylight saving fall-back.
- Rejected relative week offsets that overflow when converted to days.
- Documented the Sunday-through-Saturday week in the datetime plugin and added tests for repeated-hour offsets, week overflow, and calendar boundaries.

## v1.4.591 (2026-12-05)

### PR [#2379](https://github.com/danielmiessler/Fabric/pull/2379) by [ksylvan](https://github.com/ksylvan): feat: add SpecStream and Context.dev search, share search i18n keys

- Added `--specstream_search` (SpecStream) and `--contextdev_search` (Context.dev) search plugins, both following the existing Sofya plugin pattern.
- Consolidated the per-plugin error keys for Firecrawl, Keenable, SearchApi, Serply, and Sofya into four shared `search_*` i18n keys.
- Removed the `*_label` i18n keys, since brand names are not translated.
- Enabled search-only runs to start when `~/.config/fabric/.env` is missing, so keyless search works on a fresh install.

## v1.4.590 (2026-12-03)

### PR [#2364](https://github.com/danielmiessler/Fabric/pull/2364) by [KunalSiyag](https://github.com/KunalSiyag): feat(providers): add GMI Cloud preset

- Feat(providers): add GMI Cloud preset

## v1.4.589 (2026-12-04)

### PR [#2376](https://github.com/danielmiessler/Fabric/pull/2376) by [xenxenxen00](https://github.com/xenxenxen00): feat(providers): add UncensoredLabs as an OpenAI-compatible provider

- Added UncensoredLabs as a new OpenAI-compatible provider.

## v1.4.588 (2026-12-01)

### PR [#2372](https://github.com/danielmiessler/Fabric/pull/2372) by [tarunspandit](https://github.com/tarunspandit): feat(providers): add Infer as an OpenAI-compatible provider

- Added Infer as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://infer.flow7.org/v1` and authentication via the `INFER_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Infer provider.
- Updated the README provider lists (English, Chinese, Arabic) to document Infer.

## v1.4.587 (2026-11-30)

### PR [#2369](https://github.com/danielmiessler/Fabric/pull/2369) by [askmorse](https://github.com/askmorse): feat(providers): add Morse as an OpenAI-compatible provider

- Added Morse as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://inference.trymorse.ai/v1` and authentication via the `MORSE_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Morse provider.
- Updated the README provider lists (English, Chinese, Arabic) to document Morse.

## v1.4.586 (2026-11-30)

### PR [#2368](https://github.com/danielmiessler/Fabric/pull/2368) by [LeonxLJX](https://github.com/LeonxLJX): fix(youtube): panic when GrabDuration receives empty video items

- Fix(youtube): panic when GrabDuration receives empty video items

## v1.4.585 (2026-11-27)

### PR [#2363](https://github.com/danielmiessler/Fabric/pull/2363) by [knowhycodata](https://github.com/knowhycodata): feat(providers): add LLMTR as an OpenAI-compatible provider

- Added LLMTR as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://llmtr.com/v1` and authentication via the `LLMTR_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new LLMTR provider.
- Updated the README provider lists (English, Chinese, Arabic) to document LLMTR.

## v1.4.584 (2026-11-27)

### PR [#2360](https://github.com/danielmiessler/Fabric/pull/2360) by [al-global-tech](https://github.com/al-global-tech): Rename UberLLM to MartLLM

- Renamed UberLLM to MartLLM, with the same service, accounts, and API keys carried over.
- Updated the site to <https://martllm.com> and the API base URL to <https://api.martllm.com/v1>, while the legacy uberllm.dev addresses continue to work.

## v1.4.583 (2026-11-24)

### PR [#2357](https://github.com/danielmiessler/Fabric/pull/2357) by [2867297362mjb-sketch](https://github.com/2867297362mjb-sketch): feat(providers): add TeamoRouter as an OpenAI-compatible provider

- Added TeamoRouter as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://api.teamorouter.com/v1` and authentication via the `TEAMOROUTER_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new TeamoRouter provider.
- Updated the README provider lists (English, Chinese, Arabic) to document TeamoRouter.

## v1.4.582 (2026-11-23)

### PR [#2355](https://github.com/danielmiessler/Fabric/pull/2355) by [HashimSyedUBC](https://github.com/HashimSyedUBC): feat(providers): add Straitly as an OpenAI-compatible provider

- Added Straitly as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://api.straitly.ai/v1` and authentication via the `STRAITLY_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Straitly provider.
- Updated the README provider lists (English, Chinese, Arabic) to document Straitly.

## v1.4.581 (2026-11-22)

### PR [#2353](https://github.com/danielmiessler/Fabric/pull/2353) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(openai): report usage from the Responses API stream

- Fixed missing token counts in `--metadata` for streamed Responses API requests by reporting usage from the `response.completed` event, which was previously read only for search sources.
- Fixed empty usage data when a Responses stream ends without completing: usage is now read from the `response.incomplete` and `response.failed` events and sent before returning a failure.
- Refactored the usage test helper to use `slices.Backward` for locating the last OpenAI stream usage update instead of manual reverse indexing.
- Updated the OpenAI stream test to reuse the `reportedUsage` helper in place of an inline usage scan, while preserving checks for usage emission and exact token totals.

## v1.4.580 (2026-11-21)

### PR [#2352](https://github.com/danielmiessler/Fabric/pull/2352) by [guglielmo-io](https://github.com/guglielmo-io): feat(providers): add AIGROW as an OpenAI-compatible provider

- Added AIGROW as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://aigrow.gg/v1` and authentication via the `AIGROW_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new AIGROW provider.
- Updated the README provider lists (English, Chinese, Arabic) to document AIGROW.

## v1.4.579 (2026-11-20)

### PR [#2350](https://github.com/danielmiessler/Fabric/pull/2350) by [Opgeek-1](https://github.com/Opgeek-1): feat(providers): add WorldRouter as an OpenAI-compatible provider

- Added WorldRouter as an OpenAI-compatible provider with base URL `https://inference-api.worldrouter.ai/v1`.
- The API key is read from `WORLDROUTER_API_KEY`.
- Added a `TestCreateClient` case for the new provider.
- Listed WorldRouter in the English, Chinese and Arabic READMEs.

### PR [#2351](https://github.com/danielmiessler/Fabric/pull/2351) by [moldach](https://github.com/moldach): Add explain_http_error pattern for HTTP 4xx responses

- Feat: add a pattern for explaining HTTP client errors

## v1.4.578 (2026-11-18)

### PR [#2329](https://github.com/danielmiessler/Fabric/pull/2329) by [tanishqbaweja](https://github.com/tanishqbaweja): fix(cli): keep --notification from hiding the -o error or failing the command

- Fix notifications hiding the `-o` error: with `--notification`, `--notification-command` or the matching `config.yaml` keys, an output file that already exists or cannot be created now gives an error and exit code 1 instead of a silent exit 0.
- Fix a failed notification failing the command after the result was printed: a custom command that exits non-zero, a missing built-in notifier or a missing `sh` is now only logged.

### PR [#2344](https://github.com/danielmiessler/Fabric/pull/2344) by [ksylvan](https://github.com/ksylvan): docs: use Gemini with Google OAuth through the VertexAI vendor

- Added documentation explaining how to use Gemini with Google OAuth through the Vertex AI vendor, which already sends Gemini requests using Google Application Default Credentials.
- Clarified why subscription-based OAuth (Gemini CLI or Antigravity client) is not supported.
- Linked the new guide from the README for easier discovery. Closes #1911.

### PR [#2345](https://github.com/danielmiessler/Fabric/pull/2345) by [ksylvan](https://github.com/ksylvan): docs: compress input before you run a pattern

- Added a guide that shows how to compress long input with SuperCompress before you send it to a pattern. Fabric reads `stdin`, so the compressor goes in the pipe and Fabric needs no new flag.
- Added a warning that SuperCompress sends the input to a hosted API.
- Linked the new guide from the README examples. Closes #2151.

## v1.4.577 (2026-11-18)

### PR [#2343](https://github.com/danielmiessler/Fabric/pull/2343) by [ksylvan](https://github.com/ksylvan): fix: do not cache model discovery when all vendors fail

- Retry model discovery instead of caching total failures.
- Preserve successful partial catalogs, including empty vendor results.
- Allow manual Codex model selection when model listing fails.
- Localize errors when all vendors fail model discovery.
- Add regression tests for retries and Codex fallback.

## v1.4.576 (2026-11-15)

### PR [#2334](https://github.com/danielmiessler/Fabric/pull/2334) by [georgeatparallel](https://github.com/georgeatparallel) and [ksylvan](https://github.com/ksylvan): Add opt-in Parallel MCP web search to the CLI

- Added opt-in Parallel MCP web search to the CLI.
- Unified search handling into a single shared processing loop across all providers.
- Called Parallel web search directly, removing the tool discovery step.
- Added Parallel search shell completions for Bash, Zsh, and Fish.
- Standardized provider configuration error messages and localized Parallel help text.

## v1.4.575 (2026-11-13)

### PR [#2340](https://github.com/danielmiessler/Fabric/pull/2340) by [Rutvij97](https://github.com/Rutvij97): feat: add create_investigation_visualization_mermaid pattern

- Added the `create_investigation_visualization_mermaid` pattern, a Mermaid-based variant of `create_investigation_visualization` that renders investigation graphs natively in GitHub, GitLab, Obsidian, and other Markdown viewers without requiring a Graphviz toolchain.
- Registered the new pattern in `pattern_explanations`, `suggest_pattern`, and the pattern description and extract indexes. (Closes #322)

### PR [#2341](https://github.com/danielmiessler/Fabric/pull/2341) by [gabsferreira](https://github.com/gabsferreira): feat: add SearchApi Google search via --searchapi_search flag

- Added an optional SearchApi Google search plugin (`SEARCHAPI_API_KEY`) exposed through the new `--searchapi_search` flag, which runs a Google search and appends the organic results to the chat as markdown, alongside the existing `--serply_search` and `--firecrawl_search` tools. Installations without a key remain unchanged.
- Wired the plugin into the setup wizard's optional configuration group, the plugin registry and the `.env` writer, with help and error strings in all 14 locales.
- Documented the `--searchapi_search` flag in the README and added it to the bash, zsh and fish completions.
- Added unit tests covering the Bearer authentication header, request parameters, markdown output and the API error path.

## v1.4.574 (2026-11-13)

### PR [#2335](https://github.com/danielmiessler/Fabric/pull/2335) by [yusufgurdogan](https://github.com/yusufgurdogan): feat: add Sofya web search via --sofya_search flag

- Feat: add Sofya web search via --sofya_search flag

## v1.4.573 (2026-11-13)

### PR [#2330](https://github.com/danielmiessler/Fabric/pull/2330) by [KGKallasmaa](https://github.com/KGKallasmaa) and [ksylvan](https://github.com/ksylvan): feat: add --keenable_search web search (no API key required)

- Add `--keenable_search` flag to search the web with Keenable and send results to chat
- Use Keenable public endpoint without a key; optional API key switches to the keyed endpoint
- Add i18n strings for all locales, README help, and shell completions

## v1.4.572 (2026-11-13)

### PR [#2313](https://github.com/danielmiessler/Fabric/pull/2313) by [pcbeingused333](https://github.com/pcbeingused333): fix(bedrock): omit temperature for Claude models that reject it

- Fixed Bedrock integration to omit the temperature parameter for Claude models that reject it, including on the Send path.
- Replaced `ModelDisallowsSamplingParams` with `ModelAcceptsSamplingParams`, limiting the allowlist to older Claude models.
- Restricted the sampling-parameter skip to model IDs containing `anthropic.claude`, so Nova, Llama, and Mistral models retain temperature support.
- Extended `TestSampling_KeptForOtherModels` to cover `us.amazon.nova-pro-v1:0`.

## v1.4.571 (2026-11-13)

### PR [#2342](https://github.com/danielmiessler/Fabric/pull/2342) by [weare-linkrra](https://github.com/weare-linkrra): feat(providers): add Synap as an OpenAI-compatible provider

- Added Synap as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://synap402.com/v1` and authentication via the `SYNAP_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Synap provider.
- Updated the README provider lists (English, Chinese, Arabic) to document Synap.

## v1.4.570 (2026-11-13)

### PR [#2339](https://github.com/danielmiessler/Fabric/pull/2339) by [BeckleyTenriajeng](https://github.com/BeckleyTenriajeng): feat(providers): add AtmoRouter as an OpenAI-compatible provider

- Added AtmoRouter as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://atmorouter.dev/v1` and authentication via the `ATMOROUTER_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new AtmoRouter provider.
- Updated the README provider list to document AtmoRouter.

## v1.4.569 (2026-11-12)

### PR [#2337](https://github.com/danielmiessler/Fabric/pull/2337) by [EminBudak](https://github.com/EminBudak): feat(providers): add Wiro AI as an OpenAI-compatible provider

- Added Wiro AI as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://llm.wiro.ai/v1` and authentication via the `WIRO_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Wiro provider.
- Updated the README provider lists (English, Chinese and Arabic) to document Wiro.

## v1.4.568 (2026-11-10)

### PR [#2338](https://github.com/danielmiessler/Fabric/pull/2338) by [ksylvan](https://github.com/ksylvan): feat(anthropic): upgrade to anthropic-sdk-go v2.8.0

- Upgraded the Anthropic SDK to v2 while preserving Claude compatibility, including migrated Anthropic, Vertex AI, and error handling imports.
- Upgraded Go to 1.26.10 and refreshed project dependencies.
- Preserved legacy sampling controls across requests and beta retries, with Vertex AI sampling requests pinned to the legacy version.
- Restricted X-Api-Key authentication to custom Anthropic endpoints only.
- Added support for the Claude Fable 5.2 and Mythos 5.2 models.

## v1.4.567 (2026-11-08)

### PR [#2336](https://github.com/danielmiessler/Fabric/pull/2336) by [henrikdukefoss](https://github.com/henrikdukefoss): feat(providers): add StandardCompute as an OpenAI-compatible provider

- Added StandardCompute as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://api.stdcmpt.com/v1` and authentication via the `STANDARDCOMPUTE_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new StandardCompute provider.
- Updated the README provider list to document StandardCompute.

## v1.4.566 (2026-11-08)

### PR [#2333](https://github.com/danielmiessler/Fabric/pull/2333) by [bigconnect](https://github.com/bigconnect): feat(providers): add llm.buzz as OpenAI-compatible provider

- Feat(providers): add llm.buzz as OpenAI-compatible provider

## v1.4.565 (2026-11-04)

### PR [#2332](https://github.com/danielmiessler/Fabric/pull/2332) by [PSA-Team-source](https://github.com/PSA-Team-source): feat(providers): add UberLLM as an OpenAI-compatible provider

- Added UberLLM as an OpenAI-compatible provider, with a new ProviderMap entry using the base URL `https://api.uberllm.dev/v1` and authentication via the `UBERLLM_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new UberLLM provider.
- Updated the provider lists in README.md, README.zh.md and README.ar.md.

## v1.4.564 (2026-11-03)

### PR [#2322](https://github.com/danielmiessler/Fabric/pull/2322) by [tonydavis629](https://github.com/tonydavis629): feat: add Obscurify AI as an OpenAI-compatible provider

- Added Obscurify AI as an OpenAI-compatible provider, including a new ProviderMap entry with the base URL `https://obscurify.ai/v1` and authentication via the `OBSCURIFY_AI_API_KEY` environment variable.
- Added a `TestCreateClient` test case covering the new Obscurify AI provider.
- Updated the README provider list to document Obscurify AI.

## v1.4.563 (2026-11-02)

### PR [#2328](https://github.com/danielmiessler/Fabric/pull/2328) by [tanishqbaweja](https://github.com/tanishqbaweja) and [ksylvan](https://github.com/ksylvan): fix(core): stop --dry-run from applying file changes and saving the session

- Fix `--dry-run -p create_coding_feature` overwriting `README.md` and creating `src/main.c` from the example in the pattern; the dry run now prints the full request and changes no files.
- Fix `--dry-run --session` saving the fake reply to the session, where the next real request sent it to the model; a dry run no longer creates or changes a session file.
- New helper function `captureStdout(t, fn) []byte` to refactor common test pattern.

## v1.4.562 (2026-11-01)

### PR [#2319](https://github.com/danielmiessler/Fabric/pull/2319) by [nicho810](https://github.com/nicho810): feat(providers): add cheapaimodel as an OpenAI-compatible provider

- Feat: add cheapaimodel as an OpenAI-compatible provider

## v1.4.561 (2026-11-01)

### PR [#2323](https://github.com/danielmiessler/Fabric/pull/2323) by [tanishqbaweja](https://github.com/tanishqbaweja) and [ksylvan](https://github.com/ksylvan): fix(cli): stop config.yaml from overriding flags and zeroing options it omits

- Fix `config.yaml` resetting every option it leaves out to zero: a config with a single key such as `ytDlpArgs:` or `notification: true` no longer runs with temperature 0 and top_p 0.
- Fix command-line flags losing to `config.yaml` when written as bundled short flags (`-sp summarize`), attached values (`-t0.2`) or the Windows forms (`/t 0.2`, `/temperature:0.2`).

## v1.4.560 (2026-10-28)

### PR [#2320](https://github.com/danielmiessler/Fabric/pull/2320) by [jaeminbird](https://github.com/jaeminbird): fix(plugins): match zoned IPv6 hosts and normalize FABRIC_ALLOW_INSECURE_LAN entries

- `FABRIC_ALLOW_INSECURE_LAN` CIDR and exact-IP entries now match zoned IPv6 hosts such as `http://[fe80::1%25eth0]:11434`, which only the `lan` keyword allowed before.
- Allowlist entries are trimmed of `[]` brackets and a trailing dot, so `[fd00::5]` and `nas.lan.` match like `fd00::5` and `nas.lan`.

## v1.4.559 (2026-11-01)

### PR [#2325](https://github.com/danielmiessler/Fabric/pull/2325) by [bigconnect](https://github.com/bigconnect): feat(providers): add llm.buzz as an OpenAI-compatible provider

- Feat: add llm.buzz as an OpenAI-compatible provider

## v1.4.558 (2026-11-01)

### PR [#2321](https://github.com/danielmiessler/Fabric/pull/2321) by [wozhenbang2004](https://github.com/wozhenbang2004) and
[ksylvan](https://github.com/ksylvan): fix: report configured vendor initialization failures

- Fix: report configured vendor initialization failures

## v1.4.557 (2026-10-27)

### PR [#2318](https://github.com/danielmiessler/Fabric/pull/2318) by [Adam-Dalloul](https://github.com/Adam-Dalloul): feat: add EmpirioLabs AI as an OpenAI-compatible provider

- Feat: add EmpirioLabs AI as an OpenAI-compatible provider

## v1.4.556 (2026-10-26)

### PR [#2312](https://github.com/danielmiessler/Fabric/pull/2312) by [mrhy7176](https://github.com/mrhy7176): feat: add CloudGPU as an OpenAI-compatible provider

- Feat: add CloudGPU as an OpenAI-compatible provider

## v1.4.555 (2026-10-25)

### PR [#2309](https://github.com/danielmiessler/Fabric/pull/2309) by [heydryft](https://github.com/heydryft): feat: add Runcrate as an OpenAI-compatible provider

- Feat: add Runcrate as an OpenAI-compatible provider

## v1.4.554 (2026-10-25)

### PR [#2310](https://github.com/danielmiessler/Fabric/pull/2310) by [mattjoyce](https://github.com/mattjoyce) and [ksylvan](https://github.com/ksylvan): feat: opt-in allowlist for plaintext http to private/LAN model servers

- Add `FABRIC_ALLOW_INSECURE_LAN`, an opt-in allowlist of hosts that can use plaintext `http`. Use it for a model server on a private network, LAN, or tailnet. Separate entries with commas or spaces. An entry can be an exact IP, a CIDR (`192.168.20.0/24`), an exact hostname, a hostname suffix (`*.ts.net`), or the keyword `lan`.
- The `lan` keyword matches private, CGNAT, link-local, and ULA addresses, and hostnames that end in `.local`, `.ts.net`, `.lan`, `.internal`, or `.home.arpa`. It never matches a public address.
- The default does not change. When the variable is unset or empty, it matches nothing. The check reads only the host in the URL and does not resolve names.

## v1.4.553 (2026-10-23)

### PR [#2306](https://github.com/danielmiessler/Fabric/pull/2306) by [pcbeingused333](https://github.com/pcbeingused333): fix(anthropic): don't send thinking.type=disabled to models that reject it

- Fixed an Anthropic provider issue where `--thinking=off` sent `thinking.type=disabled` to models that reject it (Opus 5.5, Sonnet 5.5, Fable 5/5.1, and the Mythos models), causing 400 errors.
- Replaced the unsupported setting with `thinking.type=between_tools` for Sonnet 5.5 and adaptive thinking at low effort for models that cannot disable thinking entirely.

## v1.4.552 (2026-10-23)

### PR [#2307](https://github.com/danielmiessler/Fabric/pull/2307) by [StudioPlatforms](https://github.com/StudioPlatforms): feat(providers): add AI Stupid Level as an OpenAI-compatible provider

- Added AI Stupid Level as an OpenAI-compatible provider (vendor `AIStupidLevel`) with base URL `https://aistupidlevel.info/v1`.
- The API key is read from `AISTUPIDLEVEL_API_KEY`.
- Added a `TestCreateClient` case for the new provider.
- Listed AIStupidLevel in the English, Chinese and Arabic READMEs.

## v1.4.551 (2026-10-23)

### PR [#2308](https://github.com/danielmiessler/Fabric/pull/2308) by [ksylvan](https://github.com/ksylvan): fix: honor caller context in AI vendor plugins

- Fixed caller context cancellation handling across all AI providers.
- Propagated caller contexts through streaming requests for every AI provider.
- Honored cancellation during model discovery and credential lookup.
- Passed caller contexts to Abacus model catalog requests.
- Added regression tests covering cancellation and deadline handling.

## v1.4.550 (2026-10-23)

### PR [#2299](https://github.com/danielmiessler/Fabric/pull/2299) by [ksylvan](https://github.com/ksylvan): fix: protect provider error details and bound response memory usage

- Redacted private provider error details in responses unless debug mode is enabled, preventing sensitive information leaks.
- Capped non-streaming model responses at 50 MiB and stopped retaining streaming response content in server memory to bound resource usage.
- Replaced the Ollama SDK with direct HTTP requests and removed the unused Ollama dependencies from the Go and Nix manifests.
- Added auditing for storage and configuration changes without logging sensitive request bodies.
- Documented authentication throttling, access scope, limits, and audit events, and added tests covering redaction, auditing, response limits, and compatibility.

## v1.4.549 (2026-10-23)

### PR [#2292](https://github.com/danielmiessler/Fabric/pull/2292) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(openai): return the error of a failed Responses API stream

- Fixed the OpenAI integration so that errors from a failed Responses API stream are properly returned instead of being silently ignored.
- Simplified error handling in the OpenAI response stream by returning stream errors before processing response failure events.
- Formatted response failures inline with the associated message and error code for clearer diagnostics.
- Removed the standalone helper used to format response failure errors, reducing redundant code.
- Ensured trailing content is emitted only after the stream is confirmed successful.

## v1.4.548 (2026-10-23)

### PR [#2293](https://github.com/danielmiessler/Fabric/pull/2293) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(codex): return the error of a failed Responses stream and report its usage

- Fixed the Codex plugin so that errors from a failed Responses stream are returned to the caller and the associated usage is reported.
- Returned response failure errors immediately during streaming instead of deferring their handling.
- Included error codes in failure messages when they are available.
- Removed the redundant error helper and its fallback message.
- Added test coverage in `internal/plugins/ai/codex/codex_test.go`.

## v1.4.547 (2026-10-23)

### PR [#2296](https://github.com/danielmiessler/Fabric/pull/2296) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(gemini): return an error when a response is blocked or stopped by a safety filter

- Fixed Gemini streaming responses to return an error when a stream is blocked or stopped by a safety filter.
- Fixed non-streaming Gemini responses to return an error when the response is blocked.
- Treated image prohibited-content and image recitation stop reasons as blocked responses.

## v1.4.546 (2026-10-23)

### PR [#2288](https://github.com/danielmiessler/Fabric/pull/2288) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(server): lock out a client after repeated wrong API keys

- Added rate limiting that locks out a client address for one minute after 10 invalid API keys within a minute, returning HTTP 429 with a `Retry-After` header for all subsequent requests, including those with a valid key.
- Excluded requests with missing API keys from the failure count, since they are not treated as guesses.
- Bounded the table of tracked clients to prevent unlimited memory growth.
- Improved pruning of authentication failures by removing all unlocked clients while preserving active lockouts.
- Simplified the authentication limit tests with directly controlled clock values and numeric client identifiers.

## v1.4.545 (2026-10-23)

### PR [#2287](https://github.com/danielmiessler/Fabric/pull/2287) by [pcbeingused333](https://github.com/pcbeingused333): fix(fsdb): make existing session and context folders and files private

- Fixed session and context storage permissions so that configuration now strips group and other permission bits from the sessions and contexts folders, as well as the files within them.
- Addressed a privacy issue in which histories saved by earlier versions with 0755 and 0644 modes remained readable by other users, since Save preserves the mode of an existing file.
- Ensured permissions are never widened and that symlinks are left untouched during the update.

## v1.4.544 (2026-10-23)

### PR [#2295](https://github.com/danielmiessler/Fabric/pull/2295) by [ricardasbitinas-jpg](https://github.com/ricardasbitinas-jpg): feat(providers): add Hostinger Router as an OpenAI-compatible provider

- Added Hostinger Router as an OpenAI-compatible provider with base URL `https://router.hostinger.com/v1`.
- The API key is read from `HOSTINGER_ROUTER_API_KEY`.
- Added a `TestCreateClient` case for the new provider.
- Listed Hostinger Router in the English, Chinese and Arabic READMEs.

## v1.4.543 (2026-10-23)

### PR [#2297](https://github.com/danielmiessler/Fabric/pull/2297) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(claude): omit temperature and top_p for Claude models that reject them on Bedrock gateway and Vertex AI

- Fixed Claude requests by omitting `temperature` and `top_p` for models that reject them on the Bedrock gateway and Vertex AI.
- Centralized Claude sampling parameter logic so it is shared across the Anthropic and Vertex AI integrations.
- Preserved per-model restrictions and the mutually exclusive handling of sampling parameters.
- Moved sampling tests into the shared Anthropic package for consistent coverage.
- Added the corresponding changelog entry for this change.

## v1.4.542 (2026-10-23)

### PR [#2298](https://github.com/danielmiessler/Fabric/pull/2298) by [pcbeingused333](https://github.com/pcbeingused333): fix: drop retired Bedrock and Vertex AI models from the Azure AI Gateway lists

- Removed retired Bedrock and Vertex AI models from the Azure AI Gateway model lists.

## v1.4.541 (2026-10-22)

### PR [#2286](https://github.com/danielmiessler/Fabric/pull/2286) by [pcbeingused333](https://github.com/pcbeingused333) and [ksyvan](https://github.com/ksyvan): fix(server): log request values quoted and upstream error bodies cut

- Fixed log injection in the chat handler by logging the request language with `%q` instead of `%s`, preventing clients from forging log entries with line breaks.
- Quoted and truncated upstream error response bodies in the Ollama chat handler to 512 bytes, so echoed prompts no longer land in the log in full (part of #2256, S05).
- Refactored server log tests to use split iterators instead of slice-based string splitting, while preserving the checks that guard against forged log lines.

## v1.4.540 (2026-10-21)

### PR [#2285](https://github.com/danielmiessler/Fabric/pull/2285) by [pcbeingused333](https://github.com/pcbeingused333): fix(bedrock): emit usage after MessageStop and return mid-stream errors

- Report the token usage of a Bedrock stream and return the error that ends it instead of a cut-off answer.

## v1.4.539 (2026-10-22)

### PR [#2283](https://github.com/danielmiessler/Fabric/pull/2283) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(server): set nosniff and no-store on every API response

- Added a middleware, installed first in `newSecuredEngine`, that sets `X-Content-Type-Options: nosniff` and `Cache-Control: no-store` on every API response, including 401, 403, and 413 replies from later checks.
- Preserved handler-specific `Cache-Control` overrides, so responses such as the chat stream keep their own caching behavior.
- Applied the default no-store caching policy to all routes, including the Swagger UI pages.
- Removed obsolete Swagger caching assertions and unused imports.

## v1.4.538 (2026-10-21)

### PR [#2294](https://github.com/danielmiessler/Fabric/pull/2294) by [ksylvan](https://github.com/ksylvan): chore: update Go SDK dependencies and frontend build tooling

- Upgraded the Anthropic, OpenAI, and Ollama Go SDK dependencies.
- Updated AWS Bedrock, runtime, eventstream, and Smithy dependencies.
- Refreshed Google API, certificate proxy, and GAX dependencies.
- Upgraded Vite to 8.3.5 and Rolldown to 1.2.14.
- Updated PostCSS, Nanoid, OXC types, and platform bindings, and synchronized Go checksums with the npm and pnpm lockfiles.

## v1.4.537 (2026-10-21)

### PR [#2291](https://github.com/danielmiessler/Fabric/pull/2291) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(lmstudio): close the stream channel on every error path

- Fixed LM Studio streaming so the stream channel is closed on every error path, preventing hangs and leaked goroutines.
- Consolidated the LM Studio stream error channel closure tests, combining HTTP failure and unavailable server scenarios into subtests.
- Updated tests to call `SendStream` directly and verify immediate channel closure, removing redundant goroutines, error channels, and timeout dependencies.

## v1.4.536 (2026-10-21)

### PR [#2289](https://github.com/danielmiessler/Fabric/pull/2289) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(plugins): refuse plaintext http to remote hosts for OpenAI, Exolab and Codex

- Fixed a security issue where plaintext HTTP connections to remote hosts could expose API keys and prompts; OpenAI-compatible clients, Exolab, and Codex now require HTTPS.
- Allowed HTTP only for localhost, loopback addresses, and `*.localhost`, leaving all built-in defaults unchanged.
- Tightened server bind authentication by requiring API keys for binds using localhost subdomains.
- Consolidated Codex authentication and API endpoint security checks, with shared loopback detection across endpoint validation and middleware.
- Localized base URL validation errors across all supported locales.
- If you use an `http://` base URL to a host other than localhost, change it to `https://` or use a local tunnel. Otherwise the vendor is not loaded. Run with `--debug=3` to see the reason.

## v1.4.535 (2026-10-21)

### PR [#2284](https://github.com/danielmiessler/Fabric/pull/2284) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(gemini): keep thought summaries out of the output and count thinking tokens

- Leave Gemini and Vertex AI thought summaries out of the response text and report thinking tokens as output tokens.

## v1.4.534 (2026-10-21)

### PR [#2282](https://github.com/danielmiessler/Fabric/pull/2282) by [pcbeingused333](https://github.com/pcbeingused333): fix(openai): replace the image models OpenAI retires on 2026-10-23

- Use gpt-image-2.5-sunburst for the image generation tool and gpt-5.6-luna instead of gpt-4.1-nano in the supported image models.

## v1.4.533 (2026-10-21)

### PR [#2281](https://github.com/danielmiessler/Fabric/pull/2281) by [pcbeingused333](https://github.com/pcbeingused333): fix(anthropic): return the error that ends a stream

- Return a mid-stream Anthropic error from SendStream instead of printing it and exiting with status 0.

## v1.4.532 (2026-10-20)

### PR [#2280](https://github.com/danielmiessler/Fabric/pull/2280) by [pcbeingused333](https://github.com/pcbeingused333): fix(plugins): mask secret setting values in setup prompts and output

- Mark settings named like a credential as sensitive and show a mask instead of their value in the setup prompt, `Print` and the invalid-setting error.

## v1.4.531 (2026-10-20)

### PR [#2279](https://github.com/danielmiessler/Fabric/pull/2279) by [pcbeingused333](https://github.com/pcbeingused333): fix: keep the Codex login waiting after a callback with the wrong state

- Kept the Codex OAuth login waiting when a callback arrives with the wrong state, answering it with 400 instead of ending the pending login.
- Added a regression test for a callback with a mismatched state followed by a valid one.

## v1.4.530 (2026-10-20)

### PR [#2277](https://github.com/danielmiessler/Fabric/pull/2277) by [pcbeingused333](https://github.com/pcbeingused333) and [ksylvan](https://github.com/ksylvan): fix(server): redact the API key in the recovery request dumps

- Fixed the server so that `gin.Recovery()` request dumps no longer leak the `X-API-Key` header in clear text; `Cookie` and `Proxy-Authorization` are now masked as well.
- Applied the redaction through the Gin recovery middleware, so both the REST and Ollama servers are protected, with tests covering the debug-mode panic dump and the broken-pipe dump.
- Exported `RedactingWriter` and simplified the recovery log redaction logic, splitting request dumps on CRLF and matching header prefixes case-sensitively.
- Fixed flaky CLI image tests by isolating their files in a private temporary directory instead of the shared `/tmp`, preventing "image file already exists" failures during parallel runs.
- Switched image test paths to automatic `t.TempDir()` cleanup and portable path construction with `filepath.Join`.

## v1.4.529 (2026-10-20)

### PR [#2278](https://github.com/danielmiessler/Fabric/pull/2278) by [ksylvan](https://github.com/ksylvan): feat: add OVHcloud as an OpenAI-compatible AI provider

- Added OVHcloud as a new OpenAI-compatible AI provider.
- Registered OVHcloud with its OpenAI-compatible API endpoint configuration.
- Disabled Responses API support for the OVHcloud provider.
- Documented OVHcloud support in the README and changelog.

## v1.4.528 (2026-10-19)

### PR [#2276](https://github.com/danielmiessler/Fabric/pull/2276) by [ksylvan](https://github.com/ksylvan): fix(perplexity): move the Perplexity vendor to the Agent API

- Fixed Perplexity requests that failed with "Sonar is now the Agent API". The vendor now uses the Perplexity Agent API (`/v1/responses`) through the OpenAI client, and the `perplexity-go` dependency is removed.
- Saved Sonar model names continue to work: `sonar` maps to `perplexity/sonar`, `sonar-pro` to the `fast` preset, and `sonar-reasoning-pro` to the `low` preset. `fabric -L` lists the Agent API models and presets.
- Perplexity search results show as numbered sources, in streaming and non-streaming modes. The numbers agree with the `[n]` markers in the answer.
- Fixed streamed Perplexity answers that showed two times.

## v1.4.527 (2026-10-19)

### PR [#2273](https://github.com/danielmiessler/Fabric/pull/2273) by [ksylvan](https://github.com/ksylvan): fix(web): run predev and prebuild scripts on Windows

- Fixed the web `predev` and `prebuild` scripts failing on Windows, where `cmd.exe` lacks the `mkdir -p` and `cp` commands and caused `npm run dev` to abort before Vite started.
- Replaced the shell commands with Node's `fs.cpSync`, which creates the `static/data` directory when missing and works across all platforms.

## v1.4.526 (2026-10-18)

### PR [#2270](https://github.com/danielmiessler/Fabric/pull/2270) by [pcbeingused333](https://github.com/pcbeingused333) and [kaylvan](https://github.com/kaylvan): fix(anthropic): send adaptive thinking and no sampling params to Haiku 5.5, Mythos and Opus 4.7/4.8

- Fixed Anthropic requests by omitting sampling parameters (such as the default 0.7 temperature) for Claude Haiku 5.5 and Mythos models, which reject non-default values.
- Extended adaptive thinking support to Opus 4.7, Opus 4.8, Haiku 5.5, and Mythos 5/5.1, preventing 400 errors caused by sending `budget_tokens` with `thinking.type=enabled`; Opus 4.6 remains the newest model that accepts it.
- Added new Claude models, including Fable 5.1, Sonnet 5.5, Haiku 5.5, and Mythos 5 and 5.1.
- Enabled million-token context beta support for all newly listed models.
- Upgraded dependencies: mimetype to v1.4.16, Ollama to v0.40.6, and openai-go to v3.81.0.

## v1.4.525 (2026-10-18)

### PR [#2272](https://github.com/danielmiessler/Fabric/pull/2272) by [ksylvan](https://github.com/ksylvan): fix: refuse writes into .git through its Windows 8.3 short name

- Fixed a security gap that allowed writes into the `.git` directory through its Windows 8.3 short name (`GIT~1`), which could let `create_coding_feature` plant a Git hook.
- Updated `unsafePath` to reject any path component that resolves to the same file as the `.git` entry in its parent directory, using `os.SameFile`.
- Added a Windows test covering the `git~1` alias.
- Added a `windows-latest` job to the CI workflow.
- Limited the Windows CI job to the file manager domain tests (run with `-v`), since other packages fail on Windows due to path separators, shell scripts, and a notification timeout.

## v1.4.524 (2026-10-16)

### PR [#2244](https://github.com/danielmiessler/Fabric/pull/2244) by [taljeon](https://github.com/taljeon): fix(core): preserve the selected vendor model spelling

- Preserve the selected vendor's canonical model spelling for explicit vendor and vendor/model-prefix requests.
- Add regression tests for case-insensitively equal IDs with different vendor spellings and catalog order.

## v1.4.523 (2026-10-16)

### PR [#2243](https://github.com/danielmiessler/Fabric/pull/2243) by [taljeon](https://github.com/taljeon) and [ksylvan](https://github.com/ksylvan): fix(ai): refresh model catalogs after vendor membership changes

- Fixed model catalogs so they refresh automatically after vendor membership changes, ensuring newly registered vendors are reflected immediately.
- Simplified cache invalidation in `AddVendors` by taking the `modelsMu` lock and clearing the cached models, reducing the change from 463 added lines to 25.
- Reduced `GetModels` to a concise lock-and-read implementation, removing the retry loop and defensive copies.
- Removed the `modelsVersion`, `modelsLoading`, and `modelsDiscovery` machinery, along with `vendorsSnapshot()`, eliminating unnecessary generation tracking and waiter coalescing.
- Reconciled model catalog synchronization with `main`, preserving generation-scoped invalidation behavior while integrating the upstream concurrent-model-read regression fix and its test coverage.

## v1.4.522 (2026-10-15)

### PR [#2268](https://github.com/danielmiessler/Fabric/pull/2268) by [shiftysheep](https://github.com/shiftysheep): fix(bedrock): handle reasoning content blocks

- Fix(bedrock): skip reasoning response blocks

## v1.4.521 (2026-10-15)

### PR [#2141](https://github.com/danielmiessler/Fabric/pull/2141) by [putramkti](https://github.com/putramkti) and [ksylvan](https://github.com/ksylvan): fix: handle carriage return input in interactive setup prompts

- Fixed interactive setup hanging when terminals (such as kitty on macOS) send a bare carriage return instead of a newline; prompts now accept Enter reliably.
- Added a `readLine` helper that terminates on either `\r` or `\n`, strips the `\n` from `\r\n` pairs, and shares a single `bufio.Reader` so buffered input is not lost between questions.
- Simplified plugin input handling by removing redundant newline trimming from setup question answers.
- Removed mutex locking from the shared standard input reader initialization.
- Consolidated line-ending tests into table-driven LF, CRLF, and CR cases, replacing the standalone carriage-return and scripted setup question tests.

## v1.4.520 (2026-10-15)

### PR [#2101](https://github.com/danielmiessler/Fabric/pull/2101) by [shaun0927](https://github.com/shaun0927) and [ksylvan](https://github.com/ksylvan): fix(youtube): preserve ffmpeg frame timing in visual OCR cues

- Fixes YouTube visual OCR cues so timestamps come from real ffmpeg frame timing instead of the OCR result index.
- Parses `pts_time` from ffmpeg `showinfo` output and formats cue ranges from actual frame times, with a safe fallback.
- Adds regression coverage for the timestamp parser, cue-range helper, and the end-to-end visual extraction path.

## v1.4.519 (2026-10-14)

### PR [#2266](https://github.com/danielmiessler/Fabric/pull/2266) by [jayervilha](https://github.com/jayervilha): fix: remove zero-width spaces and BOMs from write_nuclei_template_rule pattern

- Removed 53 zero-width spaces (U+200B) and 5 byte order marks (U+FEFF) from the `write_nuclei_template_rule` pattern; no other content changed.
- Restored 10 code fences that a leading zero-width space had stopped CommonMark from recognising.

### PR [#2267](https://github.com/danielmiessler/Fabric/pull/2267) by [T145](https://github.com/T145): feat: add WebWright as an OpenAI-compatible provider

- Added WebWright as an OpenAI-compatible provider.
- Added a changelog entry documenting the new WebWright provider.

## v1.4.518 (2026-10-10)

### PR [#2265](https://github.com/danielmiessler/Fabric/pull/2265) by [Owaid0723666](https://github.com/Owaid0723666): feat: add onomeo as an OpenAI-compatible provider

- Added onomeo as an OpenAI-compatible provider, registered in the ProviderMap with the base URL `https://onomeo.com/v1`.
- Added a matching `TestCreateClient` test case.

## v1.4.517 (2026-10-10)

### PR [#2263](https://github.com/danielmiessler/Fabric/pull/2263) by [aldoyh](https://github.com/aldoyh) and [ksylvan](https://github.com/ksylvan): Add Arabic localization file with application options and commands

- Added an Arabic localization file covering application options and commands.
- Expanded Bahrain Arabic translations across the CLI, setup flow, and error messages.
- Added Saudi Arabic translations that match the Bahrain locale coverage.
- Removed generic Arabic translations in favor of a regional fallback strategy, with tests for locale candidate resolution and the default Bahrain fallback order.
- Refactored the code structure for improved readability and maintainability.

## v1.4.516 (2026-10-07)

### PR [#2261](https://github.com/danielmiessler/Fabric/pull/2261) by [ksylvan](https://github.com/ksylvan): fix: harden REST server, template engine and plugins

- Reworked the template engine to resolve each token exactly once in a single linear scan, preventing variable values from being re-expanded into plugin or extension calls and eliminating quadratic processing time on long brace runs.
- Added loopback security middleware and JSON content-type enforcement to the REST and Ollama-compatible servers, so that, when no API key is set, these servers accept only loopback or configured CORS hosts and origins.
- Confined the file plugin to a root directory with `os.Root`, rejecting absolute, `~`, `..`, and escaping symlink paths, and enforcing read size limits on special files such as `/dev/zero`.
- Restricted the fetch plugin and the Ollama image loader to public network addresses through a shared HTTP client with DNS-level address checks, a 30-second timeout, a 5-redirect limit, and no API key sent to image hosts.
- Added per-session locking with atomic writes, request body size limits (50 MiB), merged `.env` updates, and DOMPurify sanitization plus a Content-Security-Policy in the web UI to prevent data loss, memory exhaustion, and unsafe HTML in rendered output.
- Breaking: With no API key, the server gives 403 to a request whose Host is not loopback. To use a LAN address or another host name, add its origin with `--cors-origins`.
- Breaking: JSON endpoints need `Content-Type: application/json`. Other requests get 415. This includes the Ollama-compatible `/api/chat`: add `-H 'Content-Type: application/json'` to a `curl -d` call.
- Breaking: The file plugin reads only relative paths.
- Breaking: The template engine does not expand a variable value again. With `x = "{{name}}"`, `{{x}}` gives `{{name}}`.
- Breaking: The fetch plugin and the Ollama image loader ignore `HTTP_PROXY`, and they refuse loopback, private and other non-public addresses. This also applies to the CLI. An Ollama image URL on a LAN host now gives an error.
- Breaking: Fabric removes terminal control sequences (other than colors) from the CLI output. `GET /config` shows a fixed mask in place of each API key. After the upgrade, get the configuration again before you send it to `POST /config/update`. The server keeps an old mask, such as `****abcd`, as a new key value.
- Breaking: The Streamlit UI binds to `127.0.0.1`. To open it from a different computer, start it with `--server.address 0.0.0.0` and set `FABRIC_UI_TOKEN`.
- Breaking: In a workflow, `--input-has-vars` applies only to the first input and to each input from the workflow file. The output of a step goes to the next step as literal text.
- `code2context` and the pattern update (`-U`) skip symbolic links.
- New session and context files get mode `0600`, and new storage folders get mode `0700`. Existing files and folders keep their mode.
- `--notification-command` gets the title and the message with no `"`, no `'` and no `\`. `POST /config/update` merges into `.env` and answers 400 for CR, LF or NUL. A strategy name must obey the storage name rules, which refuse Windows device names such as `con` and `aux` on all platforms.
- Breaking: The REST server runs only the `text` and `datetime` template plugins in a pattern. A `sys`, `file` or `fetch` plugin token or an extension token in a pattern gives an error on `/patterns/:name/apply` and `/chat`. The CLI runs all plugins.
- Breaking: With no API key, the server accepts a `POST`, `PUT`, `DELETE` or `PATCH` request with an `Origin` header only from the same origin (host and port), a `--cors-origins` entry or a JSON request from the web UI on port 5173 or 4173 (`vite preview`). Before, it accepted each loopback origin on any port.

## v1.4.515 (2026-10-05)

### PR [#2260](https://github.com/danielmiessler/Fabric/pull/2260) by [Felixkw12](https://github.com/Felixkw12): feat: add Opper as an OpenAI-compatible provider

- Added Opper as an OpenAI-compatible provider, registered in the ProviderMap with the base URL `https://api.opper.ai/v3/compat`.
- Listed Opper in the OpenAI-Compatible Providers section of README.md and README.zh.md.
- Added a matching `TestCreateClient` test case.

## v1.4.514 (2026-10-05)

### PR [#2082](https://github.com/danielmiessler/Fabric/pull/2082) by [cp89cyber](https://github.com/cp89cyber) and by [ksylvan](https://github.com/ksylvan): Add `--print-prompt` prompt export mode

- Added a new `--print-prompt` flag that renders the composed chat messages and exits without calling a model.
- Reused the shared message formatting logic so dry-run and prompt export produce consistent output.
- Added validation, documentation, and tests for the new prompt export mode.
- Rejected `--print-prompt` when combined with `--workflow`, returning an error consistent with `--dry-run` and `--output-session`.
- Translated the `--print-prompt` help text and error messages across all 11 non-English locales.
- Changed the `--dry-run` role headers from lowercase (`user:`, `assistant:`) to capitalized (`User:`, `Assistant:`) to match the prompt export format.

## v1.4.513 (2026-10-05)

### PR [#2258](https://github.com/danielmiessler/Fabric/pull/2258) by [JuampiHernandez](https://github.com/JuampiHernandez): feat: add Firecrawl web search via --firecrawl_search flag

- Feat: add Firecrawl web search via --firecrawl_search flag

## v1.4.512 (2026-10-05)

### PR [#2257](https://github.com/danielmiessler/Fabric/pull/2257) by [ksylvan](https://github.com/ksylvan): feat: add DemonRoute as an OpenAI-compatible AI provider

- Added DemonRoute as an OpenAI-compatible AI provider.
- Registered DemonRoute with its OpenAI-compatible API base URL.
- Added DemonRoute to the README’s list of supported AI providers.

## v1.4.511 (2026-10-04)

### PR [#2107](https://github.com/danielmiessler/Fabric/pull/2107) by [johnpippett](https://github.com/johnpippett): Security: fix remote file write and shell injection in template extensions

- Fixed a remote arbitrary file write vulnerability by disabling automatic application of file changes when running in API mode, preventing unsupervised writes triggered through the REST API's `PatternName` input.
- Replaced the weak `strings.Contains(path, "..")` check in the file manager with proper path containment validation that rejects absolute paths and confirms resolved paths stay within the project root.
- Hardened the path containment check in `ApplyFileChanges` by using `filepath.Rel`, correctly handling edge cases such as a project root of `/`.
- Consolidated path validation in `ParseFileChanges` and `ApplyFileChanges` to a single `filepath.IsLocal` call, which rejects absolute paths, empty paths, directory traversal, and Windows reserved names.
- Added a regression test that fails if the path containment guard is removed.

### PR [#2187](https://github.com/danielmiessler/Fabric/pull/2187) by [moritzschmitz-oviva](https://github.com/moritzschmitz-oviva): feat: add Eisenhower Matrix prioritization pattern

- Added a new Eisenhower Matrix prioritization pattern for task triage and decision-making.
- Renamed the pattern from `eisenhower` to `eisenhower_matrix` and removed the old pattern directory.
- Relocated the Eisenhower Matrix pattern into `data/patterns`.
- Registered the pattern's description and metadata with the BUSINESS, SELF, and STRATEGY tags.
- Added task classification and a weekly planning extract to the pattern.

## v1.4.510 (2026-10-04)

### PR [#2255](https://github.com/danielmiessler/Fabric/pull/2255) by [ksylvan](https://github.com/ksylvan): fix: SSE streaming fixes (supersedes #2102, #2128, #2213, #2242, #2247)

- Fixed SSE streaming behavior by correcting chat SSE headers and suppressing completion events after errors.
- Prevented canceled chat requests from blocking stream update delivery.
- Upgraded the OpenAI SDK to v3.71.1 and refreshed dependency manifests.
- Restored Azure deployment routing through native SDK endpoint configuration. Chat Completions use deployment-scoped paths; Responses use `/openai/responses` with the deployment name in the `model` field. Azure endpoints must use HTTPS, and credentials do not follow cross-origin redirects.
- Improved error handling by preserving provider error details, surfacing Claude scanner failures, and keeping streaming Ollama error responses labeled with NDJSON headers.

## v1.4.509 (2026-10-04)

### PR [#2201](https://github.com/danielmiessler/Fabric/pull/2201) by [ghrom](https://github.com/ghrom): feat: refresh Ultimate Law patterns to current doctrine, add judge_ultimate_law

- Add `judge_ultimate_law` pattern: derives ethical verdicts by applying the Ultimate Law framework's executable rulebook stratum by stratum — deny-by-default consent, derivation chains, integrity constraints, and a falsifiability line naming the fact that would flip each verdict.
- Refresh `ultimate_law_safety` to the framework's current doctrine: the Law quoted verbatim, consent channels, and new Forfeiture and Theft-by-withholding definitions (proportionality measured in kinds of harm; inability is never theft).
- Refresh `audit_consent` with the consent-channel threshold test (words, conduct carrying intention, agreement, or prior permission — otherwise there is no consent to audit) and doctrine-grounded revocability.
- Register the new pattern in pattern descriptions and extracts JSON files, categorize it under ANALYSIS and CR THINKING in `suggest_pattern`, and update `pattern_explanations.md` with renumbered entries.

### PR [#2223](https://github.com/danielmiessler/Fabric/pull/2223) by [googio](https://github.com/googio) and [ksylvan](https://github.com/ksylvan): feat: add Serply web search via --serply_search flag

- Added an optional Serply web search plugin (`SERPLY_API_KEY`) exposed through the new `--serply_search` flag, which runs a Google search and appends the results to the chat as markdown alongside the existing Jina `scrape_question` tool. Installations without configuration remain unchanged.
- Refactored the Serply integration to use a shared HTTP client with a 30-second timeout, removing per-instance client configuration.
- Simplified Serply request setup and removed the custom Fabric User-Agent header so requests use the default HTTP User-Agent.
- Documented the `--serply_search` flag in the README and added it to the shell completions.
- Updated search tests to use the shared HTTP client and dropped the obsolete User-Agent assertion.

### PR [#2253](https://github.com/danielmiessler/Fabric/pull/2253) by [ksylvan](https://github.com/ksylvan): feat: expand pattern suggestions with Chinese workflows

- Added five Chinese-language workflow patterns across the relevant suggestion categories, covering summaries, reviews, translation, and poetry.
- Introduced deconstructive, rhetorical, and philosophical analytical lenses for text analysis.
- Documented eight additional patterns in the suggestion catalog, including descriptions, category tags, and prompt extracts.
- Renumbered subsequent catalog entries to accommodate the eight new additions.
- Updated the changelog with the entry for this release.

## v1.4.508 (2026-10-04)

### PR [#2252](https://github.com/danielmiessler/Fabric/pull/2252) by [ksylvan](https://github.com/ksylvan): feat: add configurable CORS support to REST and Ollama servers

- Added configurable CORS support to the REST and Ollama servers, with origins set through repeatable flags and environment variables.
- Applied shared CORS middleware across both the REST and Ollama servers.
- Required API keys for wildcard origins and excluded null origins for tighter security.
- Handled preflight requests before authentication and removed hardcoded chat origins.
- Loaded server settings from `.env` while preserving explicit overrides.

### Direct commits

- Merge branch 'main' into pr/pattern-input-normalization
- Merge branch 'main' into fix/readme-yt-helper

## v1.4.507 (2026-10-03)

### PR [#2173](https://github.com/danielmiessler/Fabric/pull/2173) by [OdinKral](https://github.com/OdinKral) and [ksylvan](https://github.com/ksylvan): fix: clearer error when binary name used as pattern fallback

- Added a clearer error hint when a pattern is derived from the binary name, explaining that the executable name was used as a fallback and how to specify a pattern explicitly with `-p`.
- Introduced a `patternFromBinaryName()` helper and explicit tracking of binary-derived pattern names during flag initialization, so fallback hints appear only when a pattern truly came from the binary name.
- Prevented `fabric-ai` from automatically selecting a pattern by binary name by centralizing the list of executable names that do not trigger pattern selection.
- Added the `pattern_from_binary_name_hint` key with localized text across all ten non-English locale files for a consistent i18n bundle.
- Simplified error wrapping, removed obsolete detection tests, and added coverage for default executable exclusion and extension-stripped pattern selection.

### Direct commits

- Merge branch 'main' into docs/sync-chinese-readme

## v1.4.506 (2026-10-03)

OpenAI Get "https://api.openai.com/v1/models": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
### PR [#2249](https://github.com/danielmiessler/Fabric/pull/2249) by [ksylvan](https://github.com/ksylvan): fix: respect user subtitle language arguments in yt-dlp

- Fixed yt-dlp handling so user-specified subtitle language arguments are respected.
- Skipped built-in language filters whenever users supply their own subtitle languages.
- Preserved user arguments when retrying downloads without the built-in language filters.
- Added tests covering language defaults, user overrides, and empty language selections.

## v1.4.505 (2026-10-01)

### PR [#2225](https://github.com/danielmiessler/Fabric/pull/2225) by [aiapienthusiast](https://github.com/aiapienthusiast): feat(providers): add Cheaper Inference as an OpenAI-compatible provider

- Feat(providers): add Cheaper Inference as an OpenAI-compatible provider

## v1.4.504 (2026-10-01)

### PR [#2221](https://github.com/danielmiessler/Fabric/pull/2221) by [jamesf-coder](https://github.com/jamesf-coder) and [ksylvan](https://github.com/ksylvan): feat: add OpenCode Zen and Go vendors with session routing

- Added OpenCode Zen and OpenCode Go vendors with support for session routing.
- Simplified session ID handling by replacing UUID generation with `crypto/rand.Text` and dropping the UUID dependency.
- Preserved existing session IDs and gave preference to named sessions.
- Standardized the User-Agent value for both OpenCode providers to `fabric`.
- Removed the version detection utilities and their associated tests.

## v1.4.503 (2026-10-01)

### PR [#2218](https://github.com/danielmiessler/Fabric/pull/2218) by [DennyHo0917](https://github.com/DennyHo0917): feat(providers): add API Route as an OpenAI-compatible provider

- Added API Route (https://global.api-route.com/v1) as an OpenAI-compatible AI provider in Fabric.
- Standardized the provider's brand name to "API Route" across the codebase.
- Merged the latest changes from `main` into the feature branch.

## v1.4.502 (2026-10-01)

### PR [#2194](https://github.com/danielmiessler/Fabric/pull/2194) by [jperla](https://github.com/jperla): feat: add TrustedRouter as an OpenAI-compatible provider

- Added TrustedRouter as an OpenAI-compatible provider via a single `ProviderMap` entry, which the plugin registry picks up automatically.
- Mapped the provider name to the `TRUSTEDROUTER_API_KEY` environment variable in `BuildEnvVariable`.
- Updated the REST configuration handlers with the matching TrustedRouter field alongside the other providers.

## v1.4.501 (2026-10-01)

### PR [#2193](https://github.com/danielmiessler/Fabric/pull/2193) by [Marc-oss-hub](https://github.com/Marc-oss-hub): feat: add OrcaRouter as OpenAI-compatible provider

- Added OrcaRouter as an OpenAI-compatible provider, registered in the ProviderMap with the base URL `https://api.orcarouter.ai/v1`.
- Updated the README supported-providers list and the cSpell dictionary to include OrcaRouter.
- Added a matching `TestCreateClient` test case to cover the new provider.

## v1.4.500 (2026-10-01)

### PR [#2165](https://github.com/danielmiessler/Fabric/pull/2165) by [MVS-source](https://github.com/MVS-source): feat: add Eden AI as an OpenAI-compatible provider

- Feat: add Eden AI as an OpenAI-compatible provider

## v1.4.499 (2026-10-01)

### PR [#2163](https://github.com/danielmiessler/Fabric/pull/2163) by [Thibaultjaigu](https://github.com/Thibaultjaigu): Add Requesty as an OpenAI-compatible provider

- Added Requesty as an OpenAI-compatible provider, registered in the provider config with the base URL `https://router.requesty.ai/v1`, mirroring the existing OpenRouter entry.
- Derived the `REQUESTY_API_KEY` environment variable automatically from the provider name using the existing plugin machinery, consistent with `OPENROUTER_API_KEY`.
- Documented Requesty in the OpenAI-compatible providers section of the README.

## v1.4.498 (2026-10-01)

### PR [#2241](https://github.com/danielmiessler/Fabric/pull/2241) by [ksylvan](https://github.com/ksylvan): fix: require explicit configuration for optional-key AI providers

- Fixed optional-key AI providers so they now require explicit configuration before activation.
- Required base URL environment variables for providers that do not need an API key.
- Preserved existing configuration checks for providers that require an API key.
- Added tests covering optional-key activation and required-key checks without credentials.
- Documented Apple Foundation Models activation through `fabric -S`.

## v1.4.497 (2026-10-01)

### PR [#2240](https://github.com/danielmiessler/Fabric/pull/2240) by [ksylvan](https://github.com/ksylvan): feat: add local Apple Foundation Models provider support

- Added support for the local Apple Foundation Models provider.
- Registered Apple Foundation Models with a local server endpoint.
- Made API keys optional during provider setup.
- Explicitly disabled streaming for non-streaming chat completion requests.
- Documented macOS requirements, license activation, and local server startup.

## v1.4.496 (2026-10-01)

### PR [#2239](https://github.com/danielmiessler/Fabric/pull/2239) by [ksylvan](https://github.com/ksylvan): feat: add llama.cpp support through the LM Studio-compatible client

- Added llama.cpp support through the LM Studio-compatible client, registered with a localhost endpoint and an optional API key.
- Replaced dots with underscores in environment variable names so dotted plugin names resolve correctly.
- Added tests covering dotted plugin names to confirm the expected environment prefixes.

## v1.4.495 (2026-09-30)

### PR [#2204](https://github.com/danielmiessler/Fabric/pull/2204) by [ericcurtin](https://github.com/ericcurtin): feat: add llmman to the OpenAI-compatible providers

- Added llmman as an OpenAI-compatible provider, enabling local models distributed as OCI artifacts to be served through an OpenAI-compatible API on port 17434.
- Implemented the integration with a single `ProviderMap` entry, following the LiteLLM precedent for a localhost `BaseURL` and requiring no special handling.
- Extended the existing `TestCreateClient` table with a new case covering the llmman provider.

## v1.4.494 (2026-09-29)

### PR [#2212](https://github.com/danielmiessler/Fabric/pull/2212) by [pacocartones](https://github.com/pacocartones): fix(ollama): honor caller context in SendStream and ListModels

- Fixed `SendStream` and `ListModels` in the Ollama vendor to honor the caller's `context.Context` instead of substituting `context.Background()`, so cancellations now propagate to `o.client.Chat` and `o.client.List`.
- Resolved an issue where disconnecting web clients left Ollama generations running in the SSE server path, wasting compute and leaking in-flight requests (closes #2196).
- Added a table-driven `httptest` regression test that cancels mid-stream and asserts `SendStream` returns `context.Canceled` promptly without draining the full stream.
- Simplified the Ollama stream cancellation test coverage, including streamlined streaming responses and server cancellation checks.
- Replaced manual cancellation error assertions with `require.ErrorIs` checks and removed explicit timeout guards and stream completion tracking.

## v1.4.493 (2026-09-29)

### PR [#2236](https://github.com/danielmiessler/Fabric/pull/2236) by [ksylvan](https://github.com/ksylvan): chore: clarify comments and remove obsolete code examples across backend and web

- Removed redundant comments across Go sources and Svelte components.
- Clarified documentation for provider authentication, streaming, and model discovery.
- Documented cache behavior, configuration precedence, and locale fallback rules.
- Added notes on security safeguards, implementation limitations, and existing test boundaries.
- Deleted obsolete commented-out code without altering runtime behavior.

## v1.4.492 (2026-09-29)

### PR [#2235](https://github.com/danielmiessler/Fabric/pull/2235) by [ksylvan](https://github.com/ksylvan): fix: honor configured yt-dlp arguments for REST API transcripts

- Fixed the REST API so that configured yt-dlp arguments are honored for transcript requests.
- Passed flag and configuration arguments through to the YouTube plugin.
- Applied plugin arguments to both plain and timestamped transcripts.
- Added server wiring tests to verify yt-dlp argument propagation.
- Documented configuration support for the REST transcript endpoint.

## v1.4.491 (2026-09-29)

### PR [#2234](https://github.com/danielmiessler/Fabric/pull/2234) by [ksylvan](https://github.com/ksylvan): chore: update web dependencies and refresh npm and pnpm lockfiles

- Upgraded Svelte to 5.57.1 and SvelteKit to 2.70.3.
- Bumped Vite to 8.3.1 and Vitest to 4.1.11.
- Updated Skeleton to 5.0.1 and Zag to 1.43.0.
- Upgraded TypeScript ESLint, Svelte linting, and formatting tools.
- Refreshed both lockfiles, updated Rolldown bindings, and removed WebAssembly runtime dependencies.

## v1.4.490 (2026-09-29)

### PR [#2106](https://github.com/danielmiessler/Fabric/pull/2106) by [FuturMix](https://github.com/FuturMix): feat: add FuturMix as OpenAI-compatible provider

- Added FuturMix as a new OpenAI-compatible provider.
- Added a test case covering the FuturMix provider.

## v1.4.489 (2026-09-29)

### PR [#2189](https://github.com/danielmiessler/Fabric/pull/2189) by [dependabot](https://github.com/apps/dependabot): build(deps): bump nanoid from 5.0.9 to 5.1.16 in /web in the npm_and_yarn group across 1 directory

- Bumped `nanoid` from 5.0.9 to 5.1.16 in the `/web` directory as part of the `npm_and_yarn` dependency group, addressing a security-related dependency update.
- Merged the latest changes from `main` into the Dependabot branch to keep the update in sync with the current codebase.

## v1.4.488 (2026-09-29)

### PR [#2207](https://github.com/danielmiessler/Fabric/pull/2207) by [scottidler](https://github.com/scottidler) and [ksylvan](https://github.com/ksylvan): fix(anthropic): adaptive thinking on Claude 5 + add --maxTokens flag

- Added a `--maxTokens` CLI flag that caps model output tokens, wiring the existing `ChatOptions.MaxTokens` field through to the provider; a value of `0` preserves the vendor default, so existing behavior is unchanged.
- Fixed Anthropic thinking support on Claude 5 models (`claude-sonnet-5`, `claude-opus-5`, `claude-fable-5`), which rejected the legacy `thinking.type=enabled` plus `budget_tokens` shape and returned HTTP 400 for every `--thinking` value except `off`.
- Reworked `parseThinking` to select the correct request shape per model: `thinking.type=disabled` for `off`, adaptive thinking with `output_config.effort` for Claude 5, and the legacy enabled/budget shape for older models.
- Preserved numeric thinking budgets on adaptive models by bucketing them onto the nearest effort level using the same thresholds as the named levels, so `--thinking=2048` and `--thinking=medium` behave consistently.
- Added `--maxTokens` shell completion support for Bash, Zsh, and Fish, treating it as an option that requires an argument.

## v1.4.487 (2026-09-14)

### PR [#2219](https://github.com/danielmiessler/Fabric/pull/2219) by [anandghegde](https://github.com/anandghegde): feat: add --extract and --extract-last to output only a fenced code block

- Feat: add `--extract` and `--extract-last` flags that output only the first or last fenced code block of the response, like `llm -x`
- Falls back to the full response when no fenced code block is found

### Direct commits

- Merge branch 'main' into docs/sync-chinese-translation

## v1.4.486 (2026-09-27)

### PR [#2147](https://github.com/danielmiessler/Fabric/pull/2147) by [medhwu](https://github.com/medhwu): feat: add Chinese AI vendors, i18n translation fixes, and 5 Chinese patterns

- Added OpenAI-compatible provider support for three Chinese AI vendors: Aliyun DashScope (Tongyi Qianwen), Zhipu AI (bigmodel.cn/GLM), and ByteDance Ark (Doubao).
- Added test coverage for all three new Chinese AI vendor providers.
- Improved Chinese (i18n) translation quality by unifying "provider" terminology across 24 entries and correcting residual English text.
- Introduced five new Chinese-language patterns: article summarization, contract risk review, classical poetry analysis, English-to-Chinese news translation, and code review.

## v1.4.485 (2026-09-27)

### PR [#2169](https://github.com/danielmiessler/Fabric/pull/2169) by [ksylvan](https://github.com/ksylvan): fix(core): route user input to the user message in BuildSession

- Routed user input through user messages in `BuildSession`, ensuring every request ends with a user message for broader model compatibility.
- Tracked explicit input placeholders instead of automatically appending input to the prompt.
- Separated system instructions from user input so input is no longer duplicated.
- Preserved raw mode input, attachment text, and multipart content during message construction.
- Maintained pattern endpoint responses by appending input when necessary, with new regression tests for message routing and pattern substitution.

## v1.4.484 (2026-09-26)

### PR [#2069](https://github.com/danielmiessler/Fabric/pull/2069) by [1rashiid](https://github.com/1rashiid) and [ksylvan](https://github.com/ksylvan): feat(cli): add --workflow for sequential pattern composition

- Added a `--workflow` flag that chains multiple patterns together from a YAML or JSON file, piping each step's output into the next step's input.
- Preserved compatibility with existing flags, including `--stream`, `--dry-run`, `-m`/`-V`, `--context`, `--strategy`, and `--language`, while leaving the single-pattern `-p` path untouched.
- Added pre-flight validation that catches empty steps, missing or repeated patterns, and unknown pattern names before any LLM call is made.
- Added per-step overrides for input, model, vendor, and variables, with progress and error messages prefixed as `[step N/TOTAL pattern]` on stderr to keep stdout pipe-clean.
- Added shell completions for `--workflow` in Bash, Zsh, and Fish, including workflow file path suggestions.

## v1.4.483 (2026-09-26)

### PR [#2229](https://github.com/danielmiessler/Fabric/pull/2229) by [ksylvan](https://github.com/ksylvan): Show provider error details in Codex 401 responses

- Preserved Codex provider details in authentication errors, appending them after the localized login error message.
- Retained the underlying authentication errors so they can be inspected through unwrapping.
- Added regression test coverage for Codex 401 provider messages.
- Removed the unused `calculateFileHash` method from the extension registry, along with its `crypto/sha256`, `encoding/hex`, and `io` imports.
- Removed the unused `Verify` and `ListExtensions` methods from the extension registry.

## v1.4.482 (2026-09-25)

### PR [#2228](https://github.com/danielmiessler/Fabric/pull/2228) by [ksylvan](https://github.com/ksylvan): refactor: simplify Ollama chat prompt building and error replies

- Refactored Ollama prompt construction to unify message joining using `strings.Builder`.
- Centralized error handling and responses while preserving streaming and JSON output formats.
- Added tests covering streaming errors and multiple-message forwarding.

## v1.4.481 (2026-09-24)

### PR [#2226](https://github.com/danielmiessler/Fabric/pull/2226) by [ksylvan](https://github.com/ksylvan): feat: add Claude Code provider through the local CLI

- Added a Claude Code CLI provider that authenticates through an existing local subscription login.
- Added support for streaming responses, model selection, and configurable thinking effort.
- Added handling for local images and base64 attachments via temporary files.
- Stripped Anthropic environment variables to preserve subscription-based billing.
- Added Claude Opus 5.5 with extended context support.

## v1.4.480 (2026-09-23)

### PR [#2224](https://github.com/danielmiessler/Fabric/pull/2224) by [ksylvan](https://github.com/ksylvan): chore: remove GitHub Models provider integration and documentation

- Removed the GitHub Models provider from the compatible provider registry, dropping the integration entirely.
- Dropped GitHub API version headers from model discovery requests.
- Replaced GitHub cache fixtures with generic test providers and removed GitHub header verification along with its supporting test utilities.
- Deleted the GitHub Models setup documentation and the Copilot cross-reference.
- Removed GitHub Models listings from both the English and Chinese READMEs.

## v1.4.479 (2026-09-17)

### PR [#2220](https://github.com/danielmiessler/Fabric/pull/2220) by [jiweiyeah](https://github.com/jiweiyeah): feat(providers): add Y-API as an OpenAI-compatible provider

- Feat(providers): add Y-API as an OpenAI-compatible provider

## v1.4.478 (2026-09-06)

### PR [#2216](https://github.com/danielmiessler/Fabric/pull/2216) by [ctbaum](https://github.com/ctbaum): fix: enable raw mode for GPT-6 models

- Fix: enable raw mode for GPT-6 models

## v1.4.477 (2026-09-03)

### PR [#2211](https://github.com/danielmiessler/Fabric/pull/2211) by [ksylvan](https://github.com/ksylvan): fix: prevent pattern loader temporary directory leaks

- Prevent pattern loader leaks by lazily creating temporary directories during database population and cleaning them up after successful or failed downloads.
- Add regression tests for lazy directory creation and cleanup.

## v1.4.476 (2026-09-03)

### PR [#2210](https://github.com/danielmiessler/Fabric/pull/2210) by [ksylvan](https://github.com/ksylvan): feat: add Pzero as an OpenAI-compatible AI provider

- Added Pzero as an OpenAI-compatible AI provider.
- Registered Pzero with its OpenAI-compatible API base URL.
- Added Pzero to the README’s list of supported AI providers.

## v1.4.475 (2026-09-03)

### PR [#2209](https://github.com/danielmiessler/Fabric/pull/2209) by [kadiryildiz283](https://github.com/kadiryildiz283): feat(i18n): add Turkish (tr) translation

- Feat(i18n): add Turkish (tr) translation

## v1.4.474 (2026-09-02)

### PR [#2206](https://github.com/danielmiessler/Fabric/pull/2206) by [ksylvan](https://github.com/ksylvan): fix: confine storage names and authenticate Ollama serve

- Reject unsafe cross-platform storage names and directory traversal attempts.
- Confine symlink targets to configured filesystem storage directories.
- Require API keys for non-loopback server bindings and authenticate Ollama routes.
- Validate chat pattern, context, and session names early while preventing internal filesystem details from leaking through client errors.
- Default the REST server to loopback port 8080 and add regression coverage for traversal, symlink, and authentication security.

## v1.4.473 (2026-08-29)

### PR [#2203](https://github.com/danielmiessler/Fabric/pull/2203) by [pacocartones](https://github.com/pacocartones) and [ksylvan](https://github.com/ksylvan): fix(web): preserve multi-byte UTF-8 split across SSE chunks in chat stream

- Fix: preserve split UTF-8 characters in streaming responses
- Decode API response chunks with persistent streaming state
- Reuse streaming decoder when inspecting chat backend events

## v1.4.472 (2026-08-29)

### PR [#2198](https://github.com/danielmiessler/Fabric/pull/2198) by [cuihuan](https://github.com/cuihuan): feat(providers): add Synthorai as an OpenAI-compatible provider

- Feat(providers): add Synthorai as an OpenAI-compatible provider

### Direct commits

- Chore: delete generate_changelog noise in README.

## v1.4.471 (2026-08-28)

### PR [#2200](https://github.com/danielmiessler/Fabric/pull/2200) by [ksylvan](https://github.com/ksylvan): fix: persist Codex OAuth tokens after refresh

- Persist refreshed Codex OAuth tokens securely across processes, writing rotated credentials atomically with cross-process locks.
- Reload stored tokens before refresh and return valid in-memory tokens first, preventing stale disk values from overwriting fresh credentials.
- Reuse valid refresh tokens before launching interactive authentication, requiring account identifiers and unexpired tokens for fast-path reuse.
- Preserve existing environment values, save environment files atomically while holding locks, and enforce secret-only permissions.
- Reactivate configured vendors and surface configuration and provider failures immediately, with localized Codex prompts and persistence errors.

## v1.4.470 (2026-08-04)

### PR [#2186](https://github.com/danielmiessler/Fabric/pull/2186) by [giodamelio](https://github.com/giodamelio): Update Nixpkgs version for newer Go version

- Updated the Nixpkgs version to provide a Go release that satisfies the `go.mod` requirement of Go >= 1.26.0, as the previously pinned Nixpkgs only shipped Go 1.25.4.

## v1.4.469 (2026-08-03)

### PR [#2185](https://github.com/danielmiessler/Fabric/pull/2185) by [ksylvan](https://github.com/ksylvan): feat(web): replace PDF.js pipeline with pdf-inspector WASM worker

- Replaced the PDF.js processing pipeline with the new `pdf-inspector.worker.ts`, backed by `@firecrawl/pdf-inspector-wasm`. The worker initializes WASM one time and processes transferred ArrayBuffers.
- Added worker error handling. A worker crash now rejects all pending requests with a clear error and terminates the worker. The next request starts a new worker.
- Fixed the file attachment behavior. The app now parses each file and stores its content without a chat request. One submit sends exactly one `streamChat` call, not one call for each attached file.
- Removed the legacy PDF dependency chain: `pdf-to-markdown-core`, `pdfjs-dist`, `pdf-config.ts`, and the related build configuration. `@firecrawl/pdf-inspector-wasm` is now the only PDF dependency.
- Simplified the worker boundary in follow-up refactors: merged redundant methods, removed dead code, and inlined a single-use interface. The full test suite continued to pass.

## v1.4.468 (2026-08-02)

### PR [#2182](https://github.com/danielmiessler/Fabric/pull/2182) by [drawliin](https://github.com/drawliin): fix(ollama): close stream channel on errors

- Fix(ollama): close stream channel on errors

## v1.4.467 (2026-07-31)

### PR [#2171](https://github.com/danielmiessler/Fabric/pull/2171) by [OdinKral](https://github.com/OdinKral): feat(scripts): add pattern/maintenance audit script

- Adds `scripts/audit-patterns.sh`, a dependency-free audit tool for the patterns library that detects thin patterns (under 15 lines), bloated patterns (over 50 KB), stale hardcoded model references, missing `INPUT` sections, i18n key gaps, and shell completion gaps. The script is read-only and exits with code `0` by default, or `1` when run with `--strict` for CI integration.

## v1.4.466 (2026-07-30)

### PR [#2116](https://github.com/danielmiessler/Fabric/pull/2116) by [ksylvan](https://github.com/ksylvan) and [dependabot](https://github.com/apps/dependabot): fix(web): repair the chat page and modernize the build toolchain

- Modernized the web stack by upgrading Tailwind, Skeleton, SvelteKit, Vite, and supporting dependencies.
- Replaced removed Skeleton components with compatible local implementations to restore UI functionality.
- Improved pre-stream chat error reporting to prevent duplication of streamed errors, and hardened vendor list parsing to return empty model arrays on malformed input.
- Fixed stream completion crashes, normalized displayed error messages, corrected toast stacking order, and added warning notification support.
- Restored linting, formatting, testing, and pnpm override configuration, and preserved custom themes through the Tailwind CSS-based configuration migration.

### PR [#2178](https://github.com/danielmiessler/Fabric/pull/2178) by [OdinKral](https://github.com/OdinKral) and [ksylvan](https://github.com/ksylvan): feat(patterns): add generate_frontmatter for PKM/Obsidian users

- Add `generate_frontmatter` to conversion, extraction, and writing categories
- Document PKM-ready YAML metadata fields in pattern explanations
- Register pattern descriptions and extracts for suggestion workflows
- Credit both contributors in incoming changelog entry

## v1.4.465 (2026-07-29)

### PR [#2180](https://github.com/danielmiessler/Fabric/pull/2180) by [ksylvan](https://github.com/ksylvan): fix: include Grok in localized --search help text

- Fix: Updated all 11 locale entries in the i18n message catalog to include "Grok" in the `enable_web_search_tool` help text, ensuring Grok (xAI) web search support is discoverable via `fabric --help`. Also updates the generated README help block to match. No functional change.

## v1.4.464 (2026-07-29)

### PR [#2179](https://github.com/danielmiessler/Fabric/pull/2179) by [ksylvan](https://github.com/ksylvan): fix: declare completion arguments and synchronize CLI help

- Fix: declare completion arguments and synchronize CLI help
- Declare Fish completion arguments for dynamic and fixed values
- Enable filtered file suggestions for supported path options
- Add Spotify, transcription, metadata, and wire-debug completion options
- Include Grok among providers supporting web search completion
- Keep the input/output token detail in the show-metadata description

## v1.4.463 (2026-07-28)

### PR [#2168](https://github.com/danielmiessler/Fabric/pull/2168) by [ksylvan](https://github.com/ksylvan): fix: complete localized setup and error messages for supported locales

- Fix: complete localized setup and error messages across supported locales
- Translate Bedrock setup prompts across nine supported locales
- Localize datetime and system template errors consistently
- Translate Persian Spotify errors and setup guidance
- Correct Japanese and Polish file operation log labels

## v1.4.462 (2026-07-28)

### PR [#2123](https://github.com/danielmiessler/Fabric/pull/2123) by [ksylvan](https://github.com/ksylvan) and [OdinKral](https://github.com/OdinKral): fix: block path traversal in pattern name lookup

- **Security Fix:** Blocked path traversal attacks in pattern name lookup (closes #2094) — pattern names containing `..` could previously escape the patterns directory and read arbitrary files via `filepath.Join`; a guard has been added at the top of `getFromDB`, an i18n key `pattern_invalid_name` has been added to all 11 locale files, and test cases now cover all common traversal variants.
- New translations for the "invalid pattern" user-facing string.

## v1.4.461 (2026-07-28)

### PR [#2152](https://github.com/danielmiessler/Fabric/pull/2152) by [AUTHENSOR](https://github.com/AUTHENSOR): fix: shell-escape extension values to prevent command injection

- **Fix:** Shell-escape extension values to prevent command injection in the extension executor, which previously ran commands via `sh -c` with unescaped, user-controlled values interpolated into the command string. All user-controlled values are now wrapped in single quotes with embedded-single-quote escaping prior to interpolation, ensuring the shell treats them as literal arguments. A regression test (`ShellInjectionBlocked`) has been added to verify that malicious input (e.g., `hello; touch /marker`) does not execute unintended shell commands.

## v1.4.460 (2026-07-24)

### PR [#2166](https://github.com/danielmiessler/Fabric/pull/2166) by [ksylvan](https://github.com/ksylvan): feat: add Claude Opus 5 support and refresh dependencies

- Add Claude Opus 5 to the supported model selection.
- Disable sampling parameters for Claude Opus 5 requests.
- Restrict one-million-token beta headers to compatible Claude models only.
- Remove unsupported 200K-context models from the beta header mapping.
- Upgrade Anthropic, AWS, Ollama, Google, and supporting dependencies.

## v1.4.459 (2026-07-16)

### PR [#2135](https://github.com/danielmiessler/Fabric/pull/2135) by [octo-patch](https://github.com/octo-patch): feat: upgrade MiniMax default model to M3

- Upgraded the MiniMax default model to M3, making it the new flagship selection.
- Added MiniMax-M3 to the static model list as the first entry, establishing it as the default.
- Retained MiniMax-M2.7 and MiniMax-M2.7-highspeed as available alternative models.
- Removed deprecated models (M2.5, M2.5-highspeed, M2.5-lightning, M2, M2.1, and M2.1-lightning) from the static list.

## v1.4.458 (2026-07-12)

### PR [#2161](https://github.com/danielmiessler/Fabric/pull/2161) by [ksylvan](https://github.com/ksylvan): fix: respect Anthropic chat option max token overrides

- Fix: respect Anthropic chat option max token overrides

- Use configured Anthropic max tokens as default
- Apply chat option max tokens when provided

- Preserve existing behavior for missing token overrides
- Add tests for default max token selection

- Add tests for explicit max token overrides

### Direct commits

- Chore: clean up ChangeLog

## v1.4.457 (2026-07-09)

### PR [#2155](https://github.com/danielmiessler/Fabric/pull/2155) by [ksylvan](https://github.com/ksylvan): Claude Sonnet 5 Anthropic support

- Add Claude Sonnet 5 to supported Anthropic models
- Enable one-million-token context beta for Claude 5 models
- Omit sampling parameters for Claude Sonnet 5 requests
- Centralize Anthropic sampling restrictions behind prefix matching
- Remove older Claude 4 aliases from model listings

### PR [#2156](https://github.com/danielmiessler/Fabric/pull/2156) by [ksylvan](https://github.com/ksylvan): Make it possible to back-fill missing ChangeLog entries

- Add support for changelog generation for closed pull requests via a new `--closed-ok` flag, bypassing open-state validation.
- Skip mergeability checks when processing closed pull requests to allow smooth back-filling of missing entries.
- Store the closed pull request allowance setting in the generator configuration for consistent behavior.
- Improve error messaging to guide users toward using `--closed-ok` when validation errors occur on closed PRs.
- Introduce the `--closed-ok` flag as the primary mechanism for enabling back-fill workflows on previously closed pull requests.

## v1.4.455 (2026-06-09)

### PR [#2138](https://github.com/danielmiessler/Fabric/pull/2138) by [ksylvan](https://github.com/ksylvan): New Claude Fable model + cache OpenAI model discovery and handle provider rate limits

- Add persistent cache for provider model discovery results, improving performance and reliability of provider integrations.
- Serve stale model caches during discovery failures, ensuring continued operation when upstream providers are unavailable.
- Add Claude Fable 5 Anthropic model support, with sampling parameters automatically omitted for compatibility.
- Return concise localized errors for rate-limited model fetches, with updated translations across all supported locales.
- Update Go dependencies for AI provider integrations to keep upstream libraries current.

## v1.4.454 (2026-06-02)

### PR [#2136](https://github.com/danielmiessler/Fabric/pull/2136) by [ksylvan](https://github.com/ksylvan): chore: extend sampling param exclusion to Opus 4.8 models

- Extends the sampling parameter exclusion logic to cover Opus 4.8 models, ensuring consistent behavior alongside the existing Opus 4.7 exclusion.
- Adds the `claude-opus-4-8` model prefix to the sampling parameter exclusion check.
- Updates the associated code comment to explicitly reference Opus 4.8 models.

## v1.4.453 (2026-05-28)

### PR [#2132](https://github.com/danielmiessler/Fabric/pull/2132) by [ksylvan](https://github.com/ksylvan): Add Claude Opus 4.8 model and bump Go toolchain and dependencies

- Add Claude Opus 4.8 to the list of supported models.
- Upgrade the Go toolchain to version 1.26.0.
- Bump `anthropic-sdk-go` to v1.46.0.
- Update AWS SDK and Bedrock service modules to their latest versions.
- Bump the Ollama client to v0.24.0.

## v1.4.452 (2026-05-04)

### PR [#2111](https://github.com/danielmiessler/Fabric/pull/2111) by [ksylvan](https://github.com/ksylvan): fix: omit Anthropic sampling params for Claude Opus 4.7

- Fix: Omit Anthropic sampling parameters for Claude Opus 4.7 to ensure compatibility.
- Add a sampling parameter guard specifically for Opus 4.7.
- Omit `temperature` and `top_p` for models that do not support these parameters.
- Preserve existing `TopP` and temperature selection behavior for compatible models.
- Add unit test coverage for the Opus 4.7 sampling parameter omission.

## v1.4.451 (2026-04-23)

### PR [#2079](https://github.com/danielmiessler/Fabric/pull/2079) by [teamsincetoday](https://github.com/teamsincetoday): Add 3 commerce intelligence patterns: affiliate extraction, video entities, monetization

- Added `extract_affiliate_products` pattern to surface both sponsored and organic affiliate opportunities from any video transcript, going beyond the existing `extract_sponsors` pattern.
- Added `extract_video_commerce_entities` pattern to identify all commercial entities in video content, categorized by type, timestamp position, and purchase likelihood.
- Added `analyze_monetization_opportunities` pattern to map audience intent to revenue strategies, covering affiliate links, sponsorships, and digital products.
- Registered all three new patterns in `pattern_descriptions.json` and `pattern_extracts.json` with appropriate metadata and tags.
- Integrated all three patterns into `suggest_pattern` under the ANALYSIS, BUSINESS, and EXTRACT categories, and documented them in `pattern_explanations.md`.

### PR [#2086](https://github.com/danielmiessler/Fabric/pull/2086) by [majiayu000](https://github.com/majiayu000): fix: parse vendor prefix from model name for vendor/model convention

- **Fix:** Added fallback logic to parse the vendor prefix from a model name when no vendor is explicitly specified. When a model string such as `ollama/llama3` is passed, the lookup no longer fails with a "could not find vendor" error; instead, the first path segment is split and checked against known vendors, correctly resolving the model to `llama3` under the `Ollama` vendor group.

## v1.4.450 (2026-04-23)

### PR [#2092](https://github.com/danielmiessler/Fabric/pull/2092) by [Resistor52](https://github.com/Resistor52): feat(openai): add GrokAI search grounding via xAI Responses API

- Added support for GrokAI search grounding via xAI's Responses API, fixing HTTP 422 errors caused by a hardcoded OpenAI `web_search_preview` tool name in `buildResponseParams`.
- Introduced two new fields to `openai_compatible.ProviderConfig`: `WebSearchToolName` (to override the default web search tool name) and `EnableXSearch` (to append xAI's `x_search` tool when search is enabled).
- Both new fields default to empty/false, preserving full backwards compatibility for all existing providers.
- GrokAI is pre-configured with `WebSearchToolName` set to `"web_search"` and `EnableXSearch` set to `true`, enabling grounded search results with real source URLs via `fabric -V GrokAI --search`.
- Added tests in `openai_test.go` covering the new override paths and confirming default provider behavior remains unchanged.

## v1.4.449 (2026-04-23)

### PR [#2089](https://github.com/danielmiessler/Fabric/pull/2089) by [dependabot](https://github.com/apps/dependabot) and [ksylvan](https://github.com/ksylvan): chore(deps-dev): bump vite from 5.4.21 to 8.0.8 in /web in the npm_and_yarn group across 1 directory

- Chore(deps-dev): bump vite
Bumps the npm_and_yarn group with 1 update in the /web directory: [vite](<https://github.com/vitejs/vite/tree/HEAD/packages/vite).>

Updates `vite` from 5.4.21 to 8.0.8

- [Release notes](<https://github.com/vitejs/vite/releases)>
- [Changelog](<https://github.com/vitejs/vite/blob/main/packages/vite/CHANGELOG.md)>

- [Commits](<https://github.com/vitejs/vite/commits/v8.0.8/packages/vite)>
updated-dependencies:

- dependency-name: vite
dependency-version: 8.0.8
dependency-type: direct:development
dependency-group: npm_and_yarn
Signed-off-by: dependabot[bot] <support@github.com>

### PR [#2103](https://github.com/danielmiessler/Fabric/pull/2103) by [dependabot](https://github.com/apps/dependabot) and [ksylvan](https://github.com/ksylvan): chore(deps): bump github.com/go-git/go-git/v5 from 5.17.2 to 5.18.0 in the go_modules group across 1 directory

- Upgraded Vite from 5.4.21 to 8.0.8 in the web layer, representing a significant major-version jump with potential performance and build tooling improvements.
- Bumped `@sveltejs/vite-plugin-svelte` from 4.0.4 to 7.0.0, a major version update aligning the Svelte plugin with the upgraded Vite 8 runtime.
- Updated AWS SDK Go v2 modules to their latest patches, ensuring up-to-date cloud integration support and security fixes.
- Updated the Ollama client from 0.20.4 to 0.21.1, keeping local AI model support current with the latest client improvements.
- Upgraded `go-git` from 5.17.2 to 5.18.0, incorporating the latest fixes and improvements to Git operations within the Go module ecosystem.

### Direct commits

- Docs: add Scoop install instructions and expand cSpell dictionary

- Add Windows Scoop install section to Chinese README
- Link Scoop install entry in both README tables of contents

- Extend cSpell dictionary with APIM, MSAL, and related terms
- Ignore `.vscode/**` paths during cSpell checks

- Allow `strong` tag in cSpell markdown configuration
- Docs: add Scoop installation instructions

## v1.4.447 (2026-04-17)

### PR [#2097](https://github.com/danielmiessler/Fabric/pull/2097) by [ksylvan](https://github.com/ksylvan): Add Claude Opus 4.7 model support and bump Anthropic SDK to v1.37.0

- Added Claude Opus 4.7 model support and bumped the Anthropic SDK to v1.37.0.
- Upgraded the `anthropic-sdk-go` dependency from v1.34.0 to v1.37.0.
- Added `claude-opus-4-7` to the supported models list.
- Enabled the 1M context window beta feature for Opus 4.7.
- Updated model beta comments to reflect Opus 4.7 support.

## v1.4.446 (2026-04-15)

### PR [#2093](https://github.com/danielmiessler/Fabric/pull/2093) by [alecjmckanna](https://github.com/alecjmckanna): feat: add --readpattern flag to print pattern contents to terminal

- Adds a new `--readpattern <name>` CLI flag that prints the raw contents of a named pattern's `system.md` file to stdout, making it easy to inspect a pattern's instructions without navigating the filesystem manually.
- Custom pattern directories are respected: the user's custom patterns directory is checked first before falling back to the main patterns directory, consistent with all other pattern lookups.

### Direct commits

- Docs: update Docker config mount path for appuser

- Replace container config mount path from root to appuser
- Align setup example with non-root container home directory

- Align pattern usage example with appuser config location
- Align REST API example with updated config mount target

- Update English and Chinese README Docker instructions consistently

## v1.4.445 (2026-04-13)

### PR [#2091](https://github.com/danielmiessler/Fabric/pull/2091) by [jimscard](https://github.com/jimscard) and [ksylvan](https://github.com/ksylvan): Update Dockerfile for best practices and critical CVE fixes

- Pins Alpine 3.21 and Go 1.25.9 explicitly for reproducible, auditable builds.
- Installs the Go toolchain directly in the builder stage, removing the dependency on an unavailable upstream `golang` tag.
- Upgrades `setuptools` to remediate the critical vulnerability CVE-2025-47273.
- Refreshes the `yt-dlp` installation path to align with current packaging conventions.
- Configures the final image to run as a non-root user, reducing the container's attack surface.

## v1.4.444 (2026-04-09)

### PR [#2088](https://github.com/danielmiessler/Fabric/pull/2088) by [ksylvan](https://github.com/ksylvan): Combined dependabot fixes plus other Go module upgrades

- Upgraded `anthropic-sdk-go` from v1.27.1 to v1.34.0, bringing in several versions of improvements and fixes from the Anthropic Go SDK.
- Upgraded `ollama` from v0.18.2 to v0.20.4, incorporating two minor version bumps of enhancements to the Ollama client library.
- Upgraded `google.golang.org/grpc` from v1.79.3 to v1.80.0, picking up the latest gRPC release for Go.
- Upgraded `google.golang.org/genai` from v1.51.0 to v1.53.0 and bumped `google.golang.org/api` from v0.272.0 to v0.275.0, keeping Google AI and API client libraries current.
- Bumped `go-sqlite3` from v1.14.37 to v1.14.42, updated `go-git/v5` from v5.17.0 to v5.17.2, and refreshed `golang.org/x` packages (crypto, net, sys, text, mod) and OpenTelemetry packages from v1.42.0 to v1.43.0 alongside AWS SDK v2 patch releases.

## v1.4.443 (2026-04-06)

### PR [#2073](https://github.com/danielmiessler/Fabric/pull/2073) by [sathvikc](https://github.com/sathvikc) and [ksylvan](https://github.com/ksylvan): feat(youtube): Implement visual text extraction via FFmpeg and OCR

- Implemented FFmpeg and Tesseract-based visual text extraction from YouTube videos, enabling OCR on video frames.
- Added configurable CLI flags for visual extraction parameters, giving users fine-grained control over the feature.
- Fixed support for multi-line `yt-dlp` outputs and updated syntax compatibility with modern FFmpeg versions.
- Refactored OCR processing to use bounded concurrency, context timeouts, and hardened CLI argument handling for improved stability and security.
- Resolved multiple reliability issues including Tesseract CLI argument handling, racy error handling, and timestamp overflow bugs.

### Direct commits

- Docs: make README badges clickable

## v1.4.442 (2026-03-25)

### PR [#2075](https://github.com/danielmiessler/Fabric/pull/2075) by [ksylvan](https://github.com/ksylvan) and [mikaelpr](https://github.com/mikaelpr): refactor: extract OAuth and auth logic from Codex client module

- Refactored the Codex client module by extracting all OAuth and authentication logic into a dedicated module, improving separation of concerns.
- Removed the OAuth flow, PKCE handling, and token refresh logic from `codex.go`, streamlining the client's core responsibilities.
- Removed the auth transport round-trip retry logic, simplifying the HTTP transport layer.
- Removed JWT parsing and token expiry utilities, along with unused OAuth types and helper structs, reducing dead code in the package.
- Added a test for `SendStream` HTTP error mapping and channel close behavior, improving test coverage for the client module.

## v1.4.441 (2026-03-22)

### PR [#2068](https://github.com/danielmiessler/Fabric/pull/2068) by [dependabot](https://github.com/apps/dependabot) and [ksylvan](https://github.com/ksylvan): chore(deps): bump google.golang.org/grpc from 1.79.0 to 1.79.3 in the go_modules group across 1 directory

- Bumped `google.golang.org/grpc` from v1.79.0 to v1.79.3 as an indirect dependency update.
- Bumped `anthropic-sdk-go` from v1.23.0 to v1.27.1, keeping the Anthropic client library up to date.
- Removed deprecated `ModelClaude4Sonnet20250514` and `ModelClaude4Opus20250514` model aliases from the Go module.
- Updated `gin-gonic/gin` to v1.12.0 and `go-git` to v5.17.0, bringing in the latest framework improvements.
- Bumped `ollama/ollama` from v0.16.2 to v0.18.2, incorporating the latest Ollama client updates.

## v1.4.440 (2026-03-19)

### PR [#2064](https://github.com/danielmiessler/Fabric/pull/2064) by [JasonYeYuhe](https://github.com/JasonYeYuhe) and [ksylvan](https://github.com/ksylvan): docs: add Chinese translation (README.zh.md)

- Added a new Chinese translation of the README file (`README.zh.md`).
- Refined Chinese translations for improved idiomaticity and natural language flow.
- Removed a duplicate key in the Chinese (`zh`) locale file.

## v1.4.439 (2026-03-18)

### PR [#2066](https://github.com/danielmiessler/Fabric/pull/2066) by [octo-patch](https://github.com/octo-patch): feat: upgrade MiniMax default model to M2.7

- Upgraded the MiniMax default model to M2.7, the latest flagship model with enhanced reasoning and coding capabilities.
- Added MiniMax-M2.7 and MiniMax-M2.7-highspeed to the static model list.
- Placed M2.7 models at the top of the list as the new defaults.
- Retained all previous models (M2.5, M2.5-highspeed, M2.5-lightning, M2, M2.1, M2.1-lightning) as available alternatives.

## v1.4.438 (2026-03-18)

### PR [#2061](https://github.com/danielmiessler/Fabric/pull/2061) by [praxstack](https://github.com/praxstack): fix(chat): prevent streaming deadlock and unify strategy handling

- **Fixed a streaming deadlock in `Chatter.Send`** by introducing `recordFirstStreamError()`, which uses a non-blocking `select/default` to safely send only the first error to the buffered error channel, preventing goroutine leaks when both the `SendStream` goroutine and the stream-update loop attempt to write simultaneously.
- **Unified strategy handling across the CLI and REST API server** by passing `StrategyName` through to `GetChatter()` and `ChatRequest`, ensuring the core `Chatter.BuildSession()` layer handles strategy loading consistently instead of duplicating logic in the server handler.
- **Removed inline `os.ReadFile` strategy loading from the server handler**, which previously bypassed the core Chatter layer, causing strategy prompts to be incorrectly prepended to `UserInput` rather than the system message.
- **Replaced raw string concatenation for system message assembly** with a new `joinPromptSections()` helper that trims whitespace, skips empty sections, and joins strategy, context, and pattern prompts with a single newline separator.
- **Added regression and unit tests**, including a 2-second timeout deadlock test (`TestChatter_Send_StreamingErrorUpdateAndReturnDoesNotDeadlock`), a session-assembly validation test (`TestChatter_BuildSession_SeparatesSystemSections`), and a helper verification test (`TestBuildPromptChatRequest_PreservesStrategyAndUserInput`).

## v1.4.437 (2026-03-16)

### PR [#2056](https://github.com/danielmiessler/Fabric/pull/2056) by [mikaelpr](https://github.com/mikaelpr) and [ksylvan](https://github.com/ksylvan): feat: add Codex vendor with OpenAI OAuth

- Add new Codex AI vendor plugin with OpenAI OAuth PKCE flow
- Implement browser-based login with automatic token refresh on 401
- Allow explicit Codex model selection bypassing model listing
- Expose shared OpenAI `BuildResponseParams` and `ExtractText` helpers, and move system/developer messages into Codex `instructions` field
- Add comprehensive unit tests for Codex OAuth, streaming, and retry
- New internationalization keys added for all 11 languages.

## v1.4.436 (2026-03-15)

### PR [#2060](https://github.com/danielmiessler/Fabric/pull/2060) by [octo-patch](https://github.com/octo-patch): feat: add MiniMax-M2.5-highspeed to static model list

- Added the `MiniMax-M2.5-highspeed` model variant to the static MiniMax model list. This variant delivers the same performance as `MiniMax-M2.5` but with faster inference speed.

## v1.4.435 (2026-03-12)

### PR [#2058](https://github.com/danielmiessler/Fabric/pull/2058) by [dependabot](https://github.com/apps/dependabot): chore(deps-dev): bump devalue from 5.6.3 to 5.6.4 in /web in the npm_and_yarn group across 1 directory

- Bumps the indirect dependency `devalue` from version 5.6.3 to 5.6.4 in the `/web` directory as part of the `npm_and_yarn` dependency group.

## v1.4.434 (2026-03-09)

### PR [#2052](https://github.com/danielmiessler/Fabric/pull/2052) by [praxstack](https://github.com/praxstack) and [ksylvan](https://github.com/ksylvan): feat(bedrock): dynamic region fetching and AWS_PROFILE conflict fix

- Added dynamic Bedrock region fetching from `botocore`'s `endpoints.json`, expanding support to 40+ regions instead of a hardcoded list of 6, with a static fallback on error.
- Fixed `AWS_PROFILE` environment variable conflict that caused `'failed to get shared config profile'` errors for users who had `AWS_PROFILE` set for other tools (e.g., Terraform, AWS CLI) while using explicit access keys or static credentials.
- Improved empty auth choice handling to gracefully skip the selection instead of throwing an error.

## v1.4.433 (2026-03-07)

### PR [#2054](https://github.com/danielmiessler/Fabric/pull/2054) by [pretyflaco](https://github.com/pretyflaco): fix(ollama): Map thinking levels to Ollama API and convert single system-role messages

- Fix(ollama): map thinking levels and convert single system-role messages

### Direct commits

- Fix: Manual edit of changelog.db and fixes for ChangeLog

## v1.4.432 (2026-03-06)

### PR [#2050](https://github.com/danielmiessler/Fabric/pull/2050) by [ksylvan](https://github.com/ksylvan): Update web dependencies - fix npm override issue

- Chore: update web dependencies - fix npm override issue

## v1.4.431 (2026-03-06)

### PR [#2049](https://github.com/danielmiessler/Fabric/pull/2049) by [ksylvan](https://github.com/ksylvan): Security Hardening: API Key Redaction, Path Traversal Prevention, and Shell Injection Elimination

- Fix: Redact API keys in config responses and eliminate shell injection surfaces.
- Added `maskAPIKey` to redact all but the last 4 characters of API keys, mitigating sensitive data exposure (CWE-200).
- Masked all provider API keys in the `GET /config` response payload to prevent accidental credential leakage.
- Replaced `exec`/shell commands in the Obsidian route with native `fs` APIs, fully eliminating shell injection vectors (CWE-78).
- Added path-confinement validation ensuring resolved file paths remain within their intended target directories, blocking path traversal attacks (CWE-22).

## v1.4.430 (2026-03-06)

### PR [#2044](https://github.com/danielmiessler/Fabric/pull/2044) by [PrakharMNNIT](https://github.com/PrakharMNNIT) and [ksylvan](https://github.com/ksylvan): feat: Add Bedrock bearer token (ABSK) authentication and guided setup

- Adds 3-tier authentication for AWS Bedrock: bearer token (ABSK), static AWS credentials (access key + secret key), and the default AWS credential chain.
- Introduces a custom guided setup flow covering auth method selection, region, and model configuration.
- Removes the `hasAWSCredentials()` gate so that Bedrock always appears in the setup wizard.
- Applies a temperature-only fix (no `top_p`) for Claude models running on Bedrock, along with API key masking during re-setup.
- Adds a fallback model list for when the `ListFoundationModels` API is inaccessible, i18n support for 11 locales (3 new keys each), and 25 unit tests.

### PR [#2047](https://github.com/danielmiessler/Fabric/pull/2047) by [bvandevliet](https://github.com/bvandevliet): Explicitly instruct YT summary task to be aware of possible transcription errors

- Added one line to make YT summary task explicitly aware of possible transcript typos.

## v1.4.429 (2026-03-05)

### PR [#2046](https://github.com/danielmiessler/Fabric/pull/2046) by [ksylvan](https://github.com/ksylvan): refactor: add `GetRaw` method to encapsulate raw pattern loading logic

- Add `GetRaw` method to `PatternsEntity` for unprocessed pattern retrieval
- Replace inline raw pattern loading logic in server handler with `GetRaw`
- Remove manual `Pattern` struct construction from `PatternsHandler.Get`
- Simplify server handler by delegating storage access to database layer
- Add test coverage for `GetRaw` with custom patterns directory

## v1.4.428 (2026-03-02)

### PR [#2040](https://github.com/danielmiessler/Fabric/pull/2040) by [Twozee-Tech](https://github.com/Twozee-Tech): Add Polish (pl) locale

- Add Polish (pl) locale with a complete translation file containing all 683 keys, matching the structure of existing locale files in `internal/i18n/locales/`.

## v1.4.427 (2026-03-01)

### PR [#2038](https://github.com/danielmiessler/Fabric/pull/2038) by [ksylvan](https://github.com/ksylvan): Add Git CLI Fallback to `FetchFilesFromRepo`

- Feat: add git CLI fallback to `FetchFilesFromRepo` for improved compatibility
- Add git CLI fallback when go-git in-memory clone fails, with detection via `exec.LookPath`
- Implement `fetchFilesViaGitCLI` using a shallow `--depth 1` clone into a temp directory with deferred cleanup
- Respect `SingleDirectory` and `PathPrefix` options in the CLI path, and surface a combined error when both go-git and CLI fallback fail
- Extract `fetchFilesViaGoGit` into a dedicated helper function and add a `copyFile` helper to support CLI-based file extraction

## v1.4.426 (2026-02-28)

### PR [#2036](https://github.com/danielmiessler/Fabric/pull/2036) by [ksylvan](https://github.com/ksylvan): WebUI: YouTube URL Processing Refactor & Dependency Updates

- Feat: Inline YouTube transcripts into the chat flow, replacing YouTube URLs with fetched transcript blocks and supporting multiple links per message
- Feat: Always render the user message before processing the response, with a YouTube-specific loading indicator displayed during transcript fetch
- Fix: Reset YouTube URL state after submission processing to prevent stale data across messages
- Chore: Upgrade SvelteKit, Svelte, Tailwind, and TypeScript toolchain versions, along with bumped `pdfjs-dist` and `@napi-rs/canvas` optional dependency versions
- Chore: Regenerate `pnpm`/`npm` lockfiles to reflect updated transitive dependencies

## v1.4.425 (2026-02-28)

### PR [#2033](https://github.com/danielmiessler/Fabric/pull/2033) by [dependabot](https://github.com/apps/dependabot) and [ksylvan](https://github.com/ksylvan): Web UI: Dependabot upgrades and bug fixes

- Update Svelte to version 5.53.5 and upgrade @sveltejs/vite-plugin-svelte to 4.0.0, keeping core dependencies current
- Upgrade Rollup to version 4.59.0 and lucide-svelte to version 0.575.0 for improved bundling and iconography support
- Replace custom npm and pnpm install scripts with a standardized postinstall script for svelte-kit sync, simplifying the setup process
- Fix self-closing tags in Svelte components and update transcript joining to use newlines, resolving rendering and formatting issues
- Make the `cleanPatternOutput` method public in `ChatService` and remove the `svelte-markdown` dependency, reducing bundle size and improving API accessibility

### PR [#2034](https://github.com/danielmiessler/Fabric/pull/2034) by [konstantint](https://github.com/konstantint) and [ksylvan](https://github.com/ksylvan): feat: add create_slides pattern

- Add new `create_slides` pattern for generating Reveal.js HTML slideshows
- Register `create_slides` across CONVERSION, VISUALIZE, and WRITING categories
- Add `create_slides` to the pattern explanations index and `suggest_pattern` user guide
- Insert `create_slides` entry into `pattern_descriptions.json` and `pattern_extracts.json` with relevant tags
- Shift pattern numbering from 97 onward to accommodate the new entry

## v1.4.424 (2026-02-27)

### PR [#2025](https://github.com/danielmiessler/Fabric/pull/2025) by [dependabot](https://github.com/apps/dependabot): chore(deps): bump the npm_and_yarn group across 1 directory with 5 updates

- Updated `@sveltejs/kit` from version 2.49.5 to 2.53.1 in the `/web` directory.
- Updated `svelte` from version 4.2.20 to 5.51.5 in the `/web` directory.
- Updated `ajv` from version 6.12.6 to 6.14.0 in the `/web` directory.
- Updated `devalue` from version 5.6.2 to 5.6.3 in the `/web` directory.
- Updated `minimatch` from version 3.1.2 to 3.1.4 in the `/web` directory.

## v1.4.423 (2026-02-26)

### PR [#2032](https://github.com/danielmiessler/Fabric/pull/2032) by [ksylvan](https://github.com/ksylvan): Refactor: Consolidate `NeedsRawMode` Default Implementation into `PluginBase`

- Refactor: move `NeedsRawMode` default implementation to `PluginBase`
- Add default `NeedsRawMode` method to shared `PluginBase` struct
- Remove redundant `NeedsRawMode` implementations across all AI vendor plugins
- Consolidate default `false` return logic into single base plugin method
- Clean up duplicate boilerplate from anthropic, bedrock, copilot, gemini plugins

## v1.4.422 (2026-02-26)

### PR [#2031](https://github.com/danielmiessler/Fabric/pull/2031) by [ksylvan](https://github.com/ksylvan): Web UI: Add Vendor Filter Dropdown to Model Selection UI

- Add a vendor selector dropdown to filter available models in the chat UI
- Introduce `selectedVendor` writable store and `vendorNames` derived store with sorted, unique vendor names
- Add `filteredModels` derived store to dynamically filter models by the selected vendor
- Fix model deduplication to use a `vendor:name` composite key, with models sorted by vendor then name (case-insensitive)
- Display the vendor prefix in model option labels for improved clarity

## v1.4.421 (2026-02-26)

### PR [#2029](https://github.com/danielmiessler/Fabric/pull/2029) by [ksylvan](https://github.com/ksylvan): Web UI: Fix streaming chat: tokens now accumulate in order into a single message

- Feat: improve streaming message handling and SSE buffer parsing
- Append content to existing assistant messages instead of replacing, and fix loading message removal to search by index rather than position
- Refactor SSE buffer splitting to always retain incomplete segments, and trim segments before parsing to handle whitespace edge cases
- Consolidate duplicate message update logic across chat components and process remaining buffer after stream completion more reliably

## v1.4.420 (2026-02-23)

### PR [#2021](https://github.com/danielmiessler/Fabric/pull/2021) by [jlec](https://github.com/jlec) and [ksylvan](https://github.com/ksylvan): Enhanced Azure AI Gateway with i18n Support and documentation

- Added configurable API version support for the Azure OpenAI backend, defaulting to `2025-04-01-preview` while maintaining backward compatibility.
- Implemented URL validation with HTTPS enforcement and a cancellable context in `SendStream` with a 300-second timeout.
- Added a 10MB response body size limit using `io.LimitReader` and improved error body truncation from 200 to 500 characters.
- Added file-level documentation across all backend files and enforced lowercase error messages per Go convention.
- Fixed Bedrock `max_tokens` to correctly respect `opts.MaxTokens` with a fallback, and added error checks for empty message lists across all backends.

## v1.4.419 (2026-02-22)

### PR [#2020](https://github.com/danielmiessler/Fabric/pull/2020) by [ksylvan](https://github.com/ksylvan): Add `wire` Debug Level for LLM Request/Response Logging

- Feat: add `wire` debug level (4) for full LLM request/response debug logging
- Add `Wire` log level constant to debug level enum and expose `GetLevel()` for safe concurrent level reads
- Log outbound message roles/content, inbound stream updates, token usage, and non-streaming LLM responses at wire debug level
- Update `--debug` flag description and `set_debug_level` locale strings across all 10 languages to include new level 4
- Update zsh, bash, and fish shell completions to include the new `4` (`wire`) debug level value

## v1.4.418 (2026-02-22)

### PR [#2019](https://github.com/danielmiessler/Fabric/pull/2019) by [ksylvan](https://github.com/ksylvan): feat: replace hardcoded error strings with i18n translation keys

- Replace hardcoded error messages with `i18n.T()` calls across Go source files, covering chat, attachment, storage, template, plugin registry, server, and utility packages
- Added approximately 80 new translation keys to all locale files (en, de, es, fa, fr, it, ja, pt-BR, pt-PT, zh), with keys sorted alphabetically
- Internationalized error strings across githelper, notifications, patterns, sessions, and provider modules (DigitalOcean, Gemini, OpenAI-compatible)
- Refactored `fmt.Errorf("%s", ...)` usages to `errors.New()` and normalized i18n error strings to lowercase per Go conventions
- Updated `db_error_loading_env_file` format verb from `%s` to `%w` to support proper error wrapping

## v1.4.417 (2026-02-21)

### PR [#2014](https://github.com/danielmiessler/Fabric/pull/2014) by [jlec](https://github.com/jlec) and [ksylvan](https://github.com/ksylvan): feat: add Azure AI Gateway plugin support

- Added Azure AI Gateway plugin to the plugin registry, enabling it as an available AI provider
- Imported the new `azureaigateway` plugin package and registered `azureaigateway.NewClient()` in the plugin registry

## v1.4.416 (2026-02-21)

### PR [#2013](https://github.com/danielmiessler/Fabric/pull/2013) by [ByronPogson](https://github.com/ByronPogson) and [ksylvan](https://github.com/ksylvan): feat: add Azure Entra ID authentication plugin

- Added a new Azure Entra ID authentication plugin with shared Azure utilities, integrating it into the plugin registry.
- Extracted shared Azure logic into a new `azurecommon` package, consolidating `ParseDeployments`, `BuildEndpoint`, and middleware.
- Upgraded `azidentity` to v1.13.1 with Entra ID/MSAL support, and added `golang-jwt`, `pkg/browser`, and `go-keychain` as new dependencies.
- Added `azure_credential_failure` and `azure_base_url_question` i18n keys across all locales, and enforced non-empty validation for Azure deployment names on configure.

## v1.4.415 (2026-02-19)

### PR [#2016](https://github.com/danielmiessler/Fabric/pull/2016) by [ksylvan](https://github.com/ksylvan): Extend Anthropic model beta map with 1M context models

- Extends the Anthropic model beta map to include 1M context window models, adding Claude Sonnet 4.6, Claude Opus 4.5, and Claude Opus 4.6 to the beta entries.
- Documents 1M token context window model support and clarifies the model beta list maintenance and update strategy.
- Groups model variants under clearer, annotated sections for improved readability and organization.

## v1.4.414 (2026-02-19)

### PR [#2015](https://github.com/danielmiessler/Fabric/pull/2015) by [ksylvan](https://github.com/ksylvan): Implement comprehensive i18n support across all plugins and tools

- Implement comprehensive internationalization (i18n) support across all AI vendor plugins, tools, and template plugins.
- Update localization files for multiple languages with new translation keys.
- Replace hardcoded strings in Spotify and YouTube tools with localized equivalents.
- Add unit tests for localized error handling in Ollama.
- Standardize setup questions using the new i18n translation framework.

## v1.4.413 (2026-02-18)

### PR [#2012](https://github.com/danielmiessler/Fabric/pull/2012) by [ksylvan](https://github.com/ksylvan): Remove unused `gemini_openai` plugin and `oauth_storage` utility

- Removed the unused `gemini_openai` plugin package, including its OpenAI-compatible client wrapper.
- Removed the `OAuthToken` struct and its expiry-check logic from the `util` package.
- Removed the `OAuthStorage` utility, including persistent token save, load, and delete handlers.
- Dropped the `HasValidToken` helper function and atomic file-write token saving mechanism.
- Deleted all `oauth_storage` unit tests covering the token lifecycle.

## v1.4.412 (2026-02-18)

### PR [#1996](https://github.com/danielmiessler/Fabric/pull/1996) by [ksylvan](https://github.com/ksylvan): chore: bump Go dependencies and remove deprecated Anthropic models

- Bump go-sqlite3 from v1.14.33 to v1.14.34, ollama from v0.15.6 to v0.16.1, google.golang.org/api from v0.265.0 to v0.266.0, and google.golang.org/grpc from v1.78.0 to v1.79.0 to keep dependencies up to date.
- Removed deprecated Claude 3.x model references from the Anthropic client and the claude-3-7-sonnet model from the OpenAI-compatible provider config.

## v1.4.411 (2026-02-18)

### PR [#2011](https://github.com/danielmiessler/Fabric/pull/2011) by [ksylvan](https://github.com/ksylvan): Add support for Claude Sonnet 4.6

- Upgraded the `anthropic-sdk-go` dependency from v1.22.0 to v1.23.0 to support the latest Anthropic SDK features.
- Added Claude Sonnet 4.6 to the list of supported models.
- Updated `go.sum` checksums to reflect the new SDK version.

## v1.4.410 (2026-02-17)

### PR [#1999](https://github.com/danielmiessler/Fabric/pull/1999) by [ghrom](https://github.com/ghrom): feat: add 3 patterns from cross-model AI dialogue research

- Add `audit_consent` pattern for detecting manufactured consent via power asymmetry analysis, surfaced from a devil's advocate "consent theater" critique across multi-model stress testing.
- Add `detect_silent_victims` pattern to identify harmed parties who cannot speak for themselves, including future generations and unaware victims.
- Add `audit_transparency` pattern for evaluating whether decisions are explainable to affected parties across five dimensions.
- Register all three new patterns in pattern descriptions and extracts JSON files, and categorize them under ANALYSIS and CR THINKING in `suggest_pattern`.
- Update `pattern_explanations.md` with renumbered entries to reflect the newly added patterns.

### Direct commits

- Fix: update Buy Me a Coffee links to correct profile URL

## v1.4.409 (2026-02-17)

### PR [#2006](https://github.com/danielmiessler/Fabric/pull/2006) by [konstantint](https://github.com/konstantint): feat: When running from a symlink, use the executable name as the pattern argument

- Feat: When running from a symlink, use the executable name as the pattern argument

## v1.4.408 (2026-02-17)

### PR [#2007](https://github.com/danielmiessler/Fabric/pull/2007) by [ksylvan](https://github.com/ksylvan): Add optional API key authentication to LM Studio client

- Add optional API key authentication to LM Studio client
- Add optional API key setup question to client configuration
- Add `ApiKey` field to the LM Studio `Client` struct
- Create `addAuthorizationHeader` helper to attach Bearer token to requests
- Apply authorization header to all outgoing HTTP requests

## v1.4.407 (2026-02-16)

### PR [#2005](https://github.com/danielmiessler/Fabric/pull/2005) by [ksylvan](https://github.com/ksylvan): I18N: For file manager, Vertex AI, and Copilot errors

- Internationalized file manager, Vertex AI, and Copilot error messages via i18n by replacing hardcoded error strings with translation keys
- Added file manager, Vertex AI, and Copilot i18n keys to all 10 locale files
- Fixed JSON trailing comma syntax errors across all locale files
- Normalized German locale JSON indentation from tabs to spaces
- Updated Bedrock AWS region setup to use `AddSetupQuestionWithEnvName`

## v1.4.406 (2026-02-16)

### PR [#2004](https://github.com/danielmiessler/Fabric/pull/2004) by [ksylvan](https://github.com/ksylvan): Add i18n translations for VertexAI, Gemini, Bedrock, and fetch plugins

- Add i18n translations for VertexAI, Gemini, Bedrock, and fetch plugins across 10 locale files
- Replace hardcoded English strings with `i18n.T()` calls in Bedrock, Gemini, VertexAI, and fetch plugins
- Add error handling for fetch operations with new error messages in i18n
- Use `errors.New` instead of `fmt.Errorf` for non-formatted error strings
- Add Gemini TTS and audio error translations, AWS Bedrock client error translations, and fetch plugin error translations to all locales

## v1.4.405 (2026-02-16)

### PR [#2002](https://github.com/danielmiessler/Fabric/pull/2002) by [ksylvan](https://github.com/ksylvan): Internationalization Polish

- Added i18n translations for ollama, extensions, lmstudio, and spotify modules
- Replaced hardcoded English strings with `i18n.T()` calls across all modules
- Added translations for all new keys in de, en, es, fa, fr, it, ja, pt-BR, pt-PT, and zh locales
- Added i18n strings for extension registry, executor, and manager operations
- Added i18n strings for Spotify API client error messages

### PR [#2003](https://github.com/danielmiessler/Fabric/pull/2003) by [ksylvan](https://github.com/ksylvan): Add internationalization support for chatter and template file operations

- Add internationalization support for chatter and template file operations
- Replace hardcoded strings with i18n keys in chatter.go and file.go
- Provide translations in nine languages: German, English, Spanish, Persian, French, Italian, Japanese, Portuguese, and Chinese
- Enable localized output for stream updates and file plugin operations
- Maintain backward compatibility with existing functionality

### Direct commits

- MAESTRO: i18n: extract hard-coded strings from internal/tools/spotify/spotify.go
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>

- MAESTRO: i18n: extract hard-coded strings from internal/plugins/template/extension_executor.go
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>

- MAESTRO: i18n: extract hard-coded strings from internal/plugins/ai/openai/openai.go
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>

- MAESTRO: i18n: extract hard-coded strings from internal/plugins/template/extension_registry.go
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>

- MAESTRO: i18n: extract hard-coded strings from internal/plugins/ai/lmstudio/lmstudio.go
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>

- MAESTRO: i18n: extract hard-coded strings from internal/plugins/template/extension_manager.go
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>

- MAESTRO: i18n: extract hard-coded strings from internal/server/ollama.go
Replace 37 hard-coded error/log strings with i18n.T() calls and add
translations for all 10 supported languages (en, de, es, fa, fr, it,
ja, pt-BR, pt-PT, zh). Keys use ollama_ prefix following project
conventions.
Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>

## v1.4.404 (2026-02-13)

### PR [#1997](https://github.com/danielmiessler/Fabric/pull/1997) by [ksylvan](https://github.com/ksylvan): Enable responses API usage for GrokAI (xAI) provider

- Enable responses API for GrokAI (xAI) provider
- Set ImplementsResponses to true for GrokAI provider

## v1.4.403 (2026-02-13)

### PR [#1995](https://github.com/danielmiessler/Fabric/pull/1995) by [ksylvan](https://github.com/ksylvan): OpenAI gpt-4o, GPT-4 deprecations, plus other model list updates

- Update default summarize model to `claude-sonnet-4-5`
- Replace `gpt-4o` and `gpt-4o-mini` references with `gpt-5.2` and `gpt-5-mini` throughout documentation and code
- Remove deprecated GPT-4 models (`gpt-4o`, `gpt-4o-mini`, `gpt-4.1`, `gpt-4.1-mini`) from image generation supported list, effective February 13, 2026
- Add MiniMax-M2.5 and M2.5-lightning to static models list
- Update tests to use `gpt-5.2` instead of `gpt-4o` as the example supported model

## v1.4.402 (2026-02-12)

### PR [#1993](https://github.com/danielmiessler/Fabric/pull/1993) by [ksylvan](https://github.com/ksylvan): Add dynamic Abacus RouteLLM model list and update fallback static list

- Add dynamic model fetching from Abacus RouteLLM API with `fetchAbacusModels()` function and fallback to static list on failure
- Add GPT-5 Codex variants (5, 5.1, 5.1-max, 5.2) and GPT-5.2-chat-latest to static model list
- Add claude-opus-4-6, gemini-3-flash-preview, kimi-k2.5, glm-4.7, and glm-5 to static models
- Rename `qwen/qwen3-Max` to lowercase `qwen3-max` for consistency
- Handle `static:abacus` as special case in `ListModels` routing logic

## v1.4.401 (2026-02-09)

# Release Notes

### PR [#1988](https://github.com/danielmiessler/Fabric/pull/1988) by [ghrom](https://github.com/ghrom) and [ksylvan](https://github.com/ksylvan): feat: add Ultimate Law AGI safety pattern suite

- Add four patterns implementing minimal, falsifiable ethical constraints for AGI safety evaluation
- Add `ultimate_law_safety` pattern for evaluating actions against "no unwilling victims" principle
- Add `detect_mind_virus` pattern for identifying manipulative reasoning that resists correction
- Add `check_falsifiability` pattern for verifying claims can be tested and proven wrong
- Add `extract_ethical_framework` pattern for surfacing implicit ethics in documents and policies

### PR [#1990](https://github.com/danielmiessler/Fabric/pull/1990) by [davejpeters](https://github.com/davejpeters) and [ksylvan](https://github.com/ksylvan): add pattern `explain_terms_and_conditions`

- Added `explain_terms_and_conditions` pattern for comprehensive legal agreement analysis with focus on consumer protection
- Renamed `suggest_moltbot_command` to `suggest_openclaw_pattern` with updated branding
- Registered new patterns in pattern descriptions and extracts JSON
- Updated `suggest_pattern` documentation with new pattern summaries
- Removed deprecated `suggest_moltbot_command` pattern

### PR [#1991](https://github.com/danielmiessler/Fabric/pull/1991) by [ksylvan](https://github.com/ksylvan): Upgrade project dependencies including AWS, Anthropic, and Google SDKs

- Chore: upgrade project dependencies including AWS, Anthropic, and Google SDKs
- Update Anthropic SDK to version 1.22.0 for improved functionality
- Bump AWS SDK and Bedrock runtime to improve cloud integration
- Upgrade Ollama dependency to version 0.15.6 for model support
- Refresh Google API and GenAI libraries to current stable releases

## v1.4.400 (2026-02-05)

### PR [#1986](https://github.com/danielmiessler/Fabric/pull/1986) by [ksylvan](https://github.com/ksylvan): Support Anthropic Opus 4.6

- Upgrade anthropic-sdk-go from v1.20.0 to v1.21.0
- Add `ClaudeOpus4_6` to supported Anthropic model list
- Remove unused indirect dependencies from go.mod and go.sum
- Clean up legacy protobuf and gRPC version references
- Drop unused table writer and console dependencies

## v1.4.399 (2026-02-03)

### PR [#1983](https://github.com/danielmiessler/Fabric/pull/1983) by [dependabot](https://github.com/apps/dependabot): chore(deps): bump @isaacs/brace-expansion from 5.0.0 to 5.0.1 in /web in the npm_and_yarn group across 1 directory

- Updated @isaacs/brace-expansion dependency from version 5.0.0 to 5.0.1 in the web directory

## v1.4.398 (2026-02-03)

### PR [#1981](https://github.com/danielmiessler/Fabric/pull/1981) by [infinitelyloopy-bt](https://github.com/infinitelyloopy-bt): fix(azure): support GPT-5 and o-series reasoning models

- Fix Azure OpenAI integration to support GPT-5 and o-series reasoning models
- Update default API version from 2024-05-01-preview to 2025-04-01-preview (required for o-series and GPT-5 models)
- Remove NeedsRawMode override that always returned false, inheriting parent logic that correctly skips temperature/top_p for reasoning models
- Add /responses route to deployment middleware for future v1 API support
- Style: remove trailing blank line in azure.go to fix gofmt check

## v1.4.397 (2026-01-31)

### PR [#1979](https://github.com/danielmiessler/Fabric/pull/1979) by [ksylvan](https://github.com/ksylvan): Update Anthropic SDK to v1.20.0 and reorganize model definitions

- Feat: update Anthropic SDK to v1.20.0 and reorganize model definitions
- Bump `anthropic-sdk-go` dependency from v1.19.0 to v1.20.0
- Add deprecation notice for pre-February 2026 legacy models
- Add new Claude Sonnet 4.0 and Opus 4.0 model aliases
- Extend 1M context beta support to all Sonnet 4 variants

## v1.4.396 (2026-01-30)

### PR [#1975](https://github.com/danielmiessler/Fabric/pull/1975) by [koriyoshi2041](https://github.com/koriyoshi2041): feat: add suggest_moltbot_command pattern for Moltbot (formerly Clawdbot) CLI

- Added new pattern for suggesting Moltbot CLI commands based on natural language intent
- Fixed multi-command output format inconsistency to preserve pipe-friendly behavior
- Updated all CLI references and command examples to use new `moltbot` binary name
- Added new dictionary words for VSCode spellcheck and fixed markdown table formatting

### PR [#1978](https://github.com/danielmiessler/Fabric/pull/1978) by [ksylvan](https://github.com/ksylvan): chore: remove OAuth support from Anthropic client

- Remove OAuth support from Anthropic client and delete related OAuth files
- Simplify configuration handling to check only API key instead of OAuth credentials
- Clean up imports and unused variables in anthropic.go
- Update server configuration methods to remove OAuth references
- Remove OAuth-related environment variables from configuration

### Direct commits

- Docs: fix ChangeLog snippet for PR 1975

## v1.4.395 (2026-01-25)

### PR [#1972](https://github.com/danielmiessler/Fabric/pull/1972) by [ksylvan](https://github.com/ksylvan): More node package updates: remove cn, fix string and request vulnerabilities

- Removed cn (Chuck Norris jokes) package to resolve security vulnerabilities
- Fixed 5 Dependabot alerts including ReDoS vulnerabilities in string package and SSRF/Remote Memory Exposure issues in request package
- Enhanced security posture by eliminating vulnerable dependencies with no available patches

## v1.4.394 (2026-01-25)

### PR [#1971](https://github.com/danielmiessler/Fabric/pull/1971) by [ksylvan](https://github.com/ksylvan): Security fix high medium low priority dependabot alerts for npm dependencies

- Fixed medium severity esbuild vulnerability that allowed websites to send requests to development server and read responses
- Updated esbuild from vulnerable version 0.21.5 to secure version 0.27.2
- Fixed low severity @eslint/plugin-kit ReDoS vulnerability through ConfigCommentParser
- Updated @eslint/plugin-kit from vulnerable version 0.2.8 to secure version 0.5.1
- Verified all builds and tests pass successfully after security updates

## v1.4.393 (2026-01-25)

### PR [#1969](https://github.com/danielmiessler/Fabric/pull/1969) by [ksylvan](https://github.com/ksylvan): Critical and High Impact NPM dependabot issues fixed

- Security: fix critical and high priority npm vulnerabilities including form-data upgrade to 4.0.5, glob upgrade to ≥10.5.0, and qs upgrade to 6.14.1
- Security: fix critical ollama authentication vulnerability by updating from v0.13.5 to v0.15.1 to prevent unauthorized model management operations
- Security: add npm support with package-lock.json for dual package manager compatibility, enabling both npm and pnpm users to maintain consistent security posture

### Direct commits

- Chore: remove deprecated wisdom extraction patterns from pattern libraries

- Remove extract_wisdom_short from pattern descriptions catalog
- Drop extract_wisdomjm pattern extract definition

- Delete extract_wisdom_short extract template block

## v1.4.392 (2026-01-25)

### PR [#1968](https://github.com/danielmiessler/Fabric/pull/1968) by [ksylvan](https://github.com/ksylvan): New `extract_all_quotes` and move misplaced patterns

- Move orphaned pattern files from patterns/ to data/patterns/
- Add extract_all_quotes pattern for quote extraction
- The extract_all_quotes is originally from [PR #176](https://github.com/danielmiessler/Fabric/pull/176) by [@CPAtoCybersecurity](https://github.com/CPAtoCybersecurity)
- The `suggest_pattern` pattern is updated with the following additions.
- extract_bd_ideas for actionable idea extraction
- suggest_gt_command for GT command suggestions
- create_bd_issue for issue tracking commands

## v1.4.391 (2026-01-24)

### PR [#1965](https://github.com/danielmiessler/Fabric/pull/1965) by [infinitelyloopy-bt](https://github.com/infinitelyloopy-bt): fix(azure): Fix deployment URL path for Azure OpenAI API

- Fixed deployment URL path construction for Azure OpenAI API to correctly include deployment names in request URLs
- Added custom middleware to transform API paths and extract deployment names from request body model fields
- Moved StreamOptions configuration to only apply to streaming requests, as Azure rejects stream_options for non-streaming requests
- Added Azure OpenAI troubleshooting documentation with technical details and configuration guidance
- Resolved SDK route matching bug that was preventing proper URL generation for Azure OpenAI endpoints

## v1.4.390 (2026-01-24)

### PR [#1964](https://github.com/danielmiessler/Fabric/pull/1964) by [jessesep](https://github.com/jessesep): feat: add design system, golden rules, and discord structure patterns

- Added create_design_system pattern to generate CSS design systems with tokens, typography scales, and dark/light mode support from requirements
- Added create_golden_rules pattern to extract implicit and explicit rules from codebases into testable, enforceable guidelines
- Added analyze_discord_structure pattern to audit Discord server organization, permissions, and naming conventions

### PR [#1967](https://github.com/danielmiessler/Fabric/pull/1967) by [ksylvan](https://github.com/ksylvan): chore: add MiniMax provider support and update API endpoints

- Add MiniMax provider configuration with API endpoint updates
- Implement NeedsRawMode method for MiniMax model handling
- Define static MiniMax model list with M2 variants
- Add Infermatic and Novita to VS Code extensions
- Configure MiniMax models as static discovery

## v1.4.389 (2026-01-23)

### PR [#1960](https://github.com/danielmiessler/Fabric/pull/1960) by [ksylvan](https://github.com/ksylvan): fix: consume all positional arguments as input

- Fix: consume all positional arguments as input by joining all positional arguments with spaces instead of using only the last argument, allowing commands to process entire phrases correctly

## v1.4.388 (2026-01-23)

### PR [#1957](https://github.com/danielmiessler/Fabric/pull/1957) by [ksylvan](https://github.com/ksylvan): Add Novita AI as a new OpenAI-compatible provider

- Add Novita AI as a new OpenAI-compatible provider
- Add Novita AI provider configuration with API endpoint
- Update README to include Novita AI in supported providers list
- Configure Novita AI to use OpenAI-compatible interface

## v1.4.387 (2026-01-21)

### PR [#1950](https://github.com/danielmiessler/Fabric/pull/1950) by [cleong14](https://github.com/cleong14): feat: add suggest_gt_command pattern

- Added new suggest_gt_command pattern that suggests Gas Town (gt) CLI commands based on natural language descriptions
- Covers 85+ commands across work management, agents, communication, services, diagnostics, and recovery
- Includes pipe-friendly output with raw command on first line for easy command extraction
- Integrates with Gas Town CLI tool for enhanced command-line workflow automation

### PR [#1951](https://github.com/danielmiessler/Fabric/pull/1951) by [ksylvan](https://github.com/ksylvan): Add `extract_wisdom_with_attribution` pattern for speaker-attributed quotes

- Add new `extract_wisdom_with_attribution` pattern that extends `extract_wisdom` functionality with speaker attribution capabilities
- Create comprehensive documentation including README and system.md files for the new pattern
- Update pattern_explanations.md with detailed entry for the new pattern
- Add pattern to suggest_pattern category lists for improved discoverability
- Update pattern metadata files including pattern_descriptions.json and pattern_extracts.json with relevant tags and content

### PR [#1952](https://github.com/danielmiessler/Fabric/pull/1952) by [ksylvan](https://github.com/ksylvan): Fix: using attachments with Anthropic models

- Feat: add multi-content support for images and PDFs in Anthropic client
- Update toMessages to handle multi-content messages with text and attachments
- Add contentBlocksFromMessage to convert message parts to Anthropic blocks
- Implement support for image URLs including data URLs and base64 images
- Add PDF attachment handling via data URLs and URL-based PDFs

## v1.4.386 (2026-01-21)

### PR [#1945](https://github.com/danielmiessler/Fabric/pull/1945) by [ksylvan](https://github.com/ksylvan): feat: Add Spotify API integration for podcast metadata retrieval

- Add Spotify metadata retrieval via --spotify flag
- Add Spotify plugin with OAuth token handling and metadata
- Wire --spotify flag into CLI processing and output
- Register Spotify in plugin setup, env, and registry
- Update shell completions to include --spotify option

## v1.4.385 (2026-01-20)

### PR [#1947](https://github.com/danielmiessler/Fabric/pull/1947) by [cleong14](https://github.com/cleong14): feat(patterns): add extract_bd_ideas pattern

- Added extract_bd_ideas pattern that extracts actionable ideas from content and transforms them into well-structured bd issue tracker commands
- Implemented identification system for tasks, problems, ideas, improvements, bugs, and features
- Added actionability evaluation and appropriate scoping functionality
- Integrated priority assignment system (P0-P4) with relevant labels
- Created ready-to-execute bd create commands output format

### PR [#1948](https://github.com/danielmiessler/Fabric/pull/1948) by [cleong14](https://github.com/cleong14): feat(patterns): add create_bd_issue pattern

- Added create_bd_issue pattern that transforms natural language issue descriptions into optimal bd (Beads) issue tracker commands
- Implemented comprehensive bd create flag reference for better command generation
- Added intelligent type detection system that automatically categorizes issues as bug, feature, task, epic, or chore
- Included priority assessment capability that assigns P0-P4 priority levels based on urgency signals in descriptions
- Integrated smart label selection feature that automatically chooses 1-4 relevant labels for each issue

### PR [#1949](https://github.com/danielmiessler/Fabric/pull/1949) by [ksylvan](https://github.com/ksylvan): Fix #1931 - Image Generation Feature should warn if the model is not capable of Image Generation

- Add image generation compatibility warnings for unsupported models
- Add warning to stderr when using incompatible models with image generation
- Add GPT-5, GPT-5-nano, and GPT-5.2 to supported image generation models
- Create `checkImageGenerationCompatibility` function in OpenAI plugin
- Add comprehensive tests for image generation compatibility warnings

## v1.4.384 (2026-01-19)

### PR [#1944](https://github.com/danielmiessler/Fabric/pull/1944) by [ksylvan](https://github.com/ksylvan): Add Infermatic AI Provider Support

- Add Infermatic provider to ProviderMap as part of Phase 1 implementation for issue #1033
- Add test coverage for the Infermatic AI provider in TestCreateClient to verify provider exists and creates valid client
- Replace go-git status API with native `git status --porcelain` command to fix worktree compatibility issues
- Simplify `IsWorkingDirectoryClean` and `GetStatusDetails` functions to use CLI output parsing instead of go-git library
- Use native `git rev-parse HEAD` to get commit hash after commit and remove unused imports from walker.go

## v1.4.383 (2026-01-18)

### PR [#1943](https://github.com/danielmiessler/Fabric/pull/1943) by [ksylvan](https://github.com/ksylvan): fix: Ollama server now respects the default context window

- Fix: Ollama server now respects the default context window instead of using hardcoded 2048 tokens
- Add parseOllamaNumCtx() function with type-safe extraction supporting 6 numeric types and platform-aware integer overflow protection
- Extract num_ctx from client request options and add ModelContextLength field to ChatRequest struct
- Implement DoS protection via 1,000,000 token maximum limit with sanitized error messages
- Add comprehensive unit tests for parseOllamaNumCtx function covering edge cases including overflow and invalid types

## v1.4.382 (2026-01-17)

### PR [#1941](https://github.com/danielmiessler/Fabric/pull/1941) by [ksylvan](https://github.com/ksylvan): Add `greybeard_secure_prompt_engineer` to metadata, also remove duplicate json data file

- Add greybeard_secure_prompt_engineer pattern to metadata (pattern explanations and json index)
- Refactor build process to use npm hooks for copying JSON files instead of manual copying
- Update .gitignore to exclude generated data and tmp directories
- Modify suggest_pattern categories to include new security pattern
- Delete redundant web static data file and rely on build hooks

## v1.4.381 (2026-01-17)

### PR [#1940](https://github.com/danielmiessler/Fabric/pull/1940) by [ksylvan](https://github.com/ksylvan): Rewrite Ollama chat handler to support proper streaming responses

- Refactor Ollama chat handler to support proper streaming responses with real-time SSE data parsing
- Replace single-read body parsing with streaming bufio.Scanner approach and implement writeOllamaResponse helper function
- Add comprehensive error handling improvements including proper HTTP error responses instead of log.Fatal to prevent server crashes
- Fix upstream error handling to return stringified error payloads and validate Fabric chat URL hosts
- Implement proper request context propagation and align duration fields to int64 nanosecond precision for consistency

## v1.4.380 (2026-01-16)

### PR [#1936](https://github.com/danielmiessler/Fabric/pull/1936) by [ksylvan](https://github.com/ksylvan): New Vendor: Microsoft Copilot

- Add Microsoft 365 Copilot integration as a new AI vendor with OAuth2 authentication for delegated user permissions
- Enable querying of Microsoft 365 data including emails, documents, and chats with both synchronous and streaming response support
- Provide comprehensive setup instructions for Azure AD app registration and detail licensing, technical, and permission requirements
- Add troubleshooting steps for common authentication and API errors with current API limitations documentation
- Fix SendStream interface to use domain.StreamUpdate instead of chan string to match current Vendor interface requirements

## v1.4.379 (2026-01-15)

### PR [#1935](https://github.com/danielmiessler/Fabric/pull/1935) by [dependabot](https://github.com/apps/dependabot): chore(deps): bump the npm_and_yarn group across 1 directory with 2 updates

- Updated @sveltejs/kit from version 2.21.1 to 2.49.5
- Updated devalue dependency from version 5.3.2 to 5.6.2

## v1.4.378 (2026-01-14)

### PR [#1933](https://github.com/danielmiessler/Fabric/pull/1933) by [ksylvan](https://github.com/ksylvan): Add DigitalOcean Gradient AI support

- Feat: add DigitalOcean Gradient AI Agents as a new vendor
- Add DigitalOcean as a new AI provider in plugin registry
- Implement DigitalOcean client with OpenAI-compatible inference endpoint
- Support model access key authentication for inference requests
- Add optional control plane token for model discovery

### Direct commits

- Chore: Update README with a links to other docs

## v1.4.377 (2026-01-12)

### PR [#1929](https://github.com/danielmiessler/Fabric/pull/1929) by [ksylvan](https://github.com/ksylvan): Add Mammouth as new OpenAI-compatible AI provider

- Feat: add Mammouth as new OpenAI-compatible AI provider
- Add Mammouth provider configuration with API base URL
- Configure Mammouth to use standard OpenAI-compatible interface
- Disable Responses API implementation for Mammouth provider
- Add "Mammouth" to VSCode spell check dictionary

## v1.4.376 (2026-01-12)

### PR [#1928](https://github.com/danielmiessler/Fabric/pull/1928) by [ksylvan](https://github.com/ksylvan): Eliminate repetitive boilerplate across eight vendor implementations

- Refactor: add NewVendorPluginBase factory function to reduce duplication
- Update 8 vendor files (anthropic, bedrock, gemini, lmstudio, ollama, openai, perplexity, vertexai) to use the factory function
- Add 3 test cases for the new factory function
- Add centralized factory function for AI vendor plugin initialization
- Chore: exempt json files from VSCode format-on-save

### Direct commits

- Docs: Add GitHub sponsor section to README
I spend hundreds of hours a year on open source. If you'd like to help support this project, you can sponsor me here.
Co-Authored-By: Claude Opus 4.5 <noreply@anthropic.com>

## v1.4.375 (2026-01-08)

### PR [#1925](https://github.com/danielmiessler/Fabric/pull/1925) by [ksylvan](https://github.com/ksylvan): docs: update README to document new AI providers and features

- Docs: update README to document new AI providers and features
- List supported native and OpenAI-compatible AI provider integrations
- Document dry run mode for previewing prompt construction
- Explain Ollama compatibility mode for exposing API endpoints
- Detail available prompt strategies like chain-of-thought and reflexion

### PR [#1926](https://github.com/danielmiessler/Fabric/pull/1926) by [henricook](https://github.com/henricook) and [ksylvan](https://github.com/ksylvan): feat(vertexai): add dynamic model listing and multi-model support

- Dynamic model listing from Vertex AI Model Garden API
- Support for both Gemini (genai SDK) and Claude (Anthropic SDK) models
- Curated Gemini model list with web search support for Gemini models
- Thinking/extended thinking support for Gemini
- TopP parameter support for Claude models

## v1.4.374 (2026-01-05)

### PR [#1924](https://github.com/danielmiessler/Fabric/pull/1924) by [ksylvan](https://github.com/ksylvan): Rename `code_helper` to `code2context` across documentation and CLI

- Rename `code_helper` command to `code2context` throughout codebase
- Update README.md table of contents and references
- Update installation instructions with new binary name
- Update all usage examples in main.go help text
- Update create_coding_feature pattern documentation

## v1.4.373 (2026-01-04)

### PR [#1914](https://github.com/danielmiessler/Fabric/pull/1914) by [majiayu000](https://github.com/majiayu000): feat(code_helper): add stdin support for piping file lists

- Added stdin support for piping file lists to code_helper, enabling commands like `find . -name '*.go' | code_helper "instructions"` and `git ls-files '*.py' | code_helper "Add type hints"`
- Implemented automatic detection of stdin pipe mode with single argument (instructions) support
- Enhanced tool to read file paths from stdin line by line while maintaining backward compatibility with existing directory scanning functionality

### PR [#1915](https://github.com/danielmiessler/Fabric/pull/1915) by [majiayu000](https://github.com/majiayu000): feat: parallelize audio chunk transcription for improved performance

- Parallelize audio chunk transcription using goroutines for improved performance

## v1.4.372 (2026-01-04)

### PR [#1913](https://github.com/danielmiessler/Fabric/pull/1913) by [majiayu000](https://github.com/majiayu000): fix: REST API /chat endpoint doesn't pass 'search' parameter to ChatOptions

- Fix: REST API /chat endpoint now properly passes Search and SearchLocation parameters to ChatOptions

## v1.4.371 (2026-01-04)

### PR [#1923](https://github.com/danielmiessler/Fabric/pull/1923) by [ksylvan](https://github.com/ksylvan): ChangeLog Generation stability

- Fix: improve date parsing and prevent early return when PR numbers exist
- Add SQLite datetime formats to version date parsing logic
- Loop through multiple date formats until one succeeds
- Include SQLite fractional seconds format support
- Prevent early return when version has PR numbers to output

## v1.4.370 (2026-01-04)

### PR [#1921](https://github.com/danielmiessler/Fabric/pull/1921) by [ksylvan](https://github.com/ksylvan): chore: remove redundant `--sync-db` step from changelog workflow

- Remove redundant `--sync-db` step from changelog workflow
- Remove duplicate database sync command from version workflow
- Simplify changelog generation to single process-prs step
- Clean up `heal_person` pattern by removing duplicate content sections
- Remove duplicate IDENTITY, PURPOSE, STEPS, and OUTPUT INSTRUCTIONS from pattern file

## v1.4.369 (2026-01-04)

### PR [#1919](https://github.com/danielmiessler/Fabric/pull/1919) by [ksylvan](https://github.com/ksylvan): Fix the `last_pr_sync` setting during PR incoming processing

- Fix: update `SetLastPRSync` to use version date instead of current time
- Change last_pr_sync to use versionDate instead of time.Now()
- Ensure future runs fetch PRs merged after the version date
- Add clarifying comments explaining the sync timing logic

## v1.4.368 (2026-01-04)

### PR [#1918](https://github.com/danielmiessler/Fabric/pull/1918) by [ksylvan](https://github.com/ksylvan): Maintenance: Fix  ChangeLog Generation during CI/CD

- Refactor CHANGELOG.md entries with improved formatting and conventional commit prefixes
- Consolidate git worktree fixes into single PR #1917 entry
- Reorder PR entries chronologically within version sections
- Add cache metadata update step before staging release changes
- Update changelog database binary with new entry formatting

## v1.4.367 (2026-01-03)

### PR [#1912](https://github.com/danielmiessler/Fabric/pull/1912) by [berniegreen](https://github.com/berniegreen): refactor: implement structured streaming and metadata support

- Feat: add domain types for structured streaming (Phase 1)
- Refactor: update Vendor interface and Chatter for structured streaming (Phase 2)
- Refactor: implement structured streaming in all AI vendors (Phase 3)
- Feat: implement CLI support for metadata display (Phase 4)
- Feat: implement REST API support for metadata streaming (Phase 5)

## v1.4.366 (2026-01-03)

### PR [#1917](https://github.com/danielmiessler/Fabric/pull/1917) by [ksylvan](https://github.com/ksylvan): Fix: generate_changelog now works in Git Work Trees

- Fix: improve git worktree status detection to ignore staged-only files and check worktree status codes instead of using IsClean method
- Fix: use native git CLI for add/commit in worktrees to resolve go-git issues with shared object databases
- Check filesystem existence of staged files to handle worktree scenarios and ignore files staged in main repo that don't exist in worktree
- Update GetStatusDetails to only include worktree-modified files and ignore unmodified and untracked files in clean check
- Allow staged files that exist in worktree to be committed normally and fix 'cannot create empty commit: clean working tree' errors

### PR [#1909](https://github.com/danielmiessler/Fabric/pull/1909) by [copyleftdev](https://github.com/copyleftdev): feat: add greybeard_secure_prompt_engineer pattern

- Feat: add greybeard_secure_prompt_engineer pattern

### Direct commits

- Feat: implement REST API support for metadata streaming (Phase 5)
- Feat: implement CLI support for metadata display (Phase 4)
- Refactor: implement structured streaming in all AI vendors (Phase 3)

## v1.4.365 (2025-12-30)

### PR [#1908](https://github.com/danielmiessler/Fabric/pull/1908) by [rodaddy](https://github.com/rodaddy): feat(ai): add VertexAI provider for Claude models

- Add support for Google Cloud Vertex AI as a provider to access Claude models using Application Default Credentials (ADC)
- Enable routing of Fabric requests through Google Cloud Platform instead of directly to Anthropic for GCP billing
- Support for Claude models (Sonnet 4.5, Opus 4.5, Haiku 4.5, etc.) via Vertex AI with configurable project ID and region
- Implement full streaming and non-streaming request capabilities with complete ai.Vendor interface
- Extract message conversion logic to dedicated `toMessages` helper method with proper role handling and validation

## v1.4.364 (2025-12-28)

### PR [#1907](https://github.com/danielmiessler/Fabric/pull/1907) by [majiayu000](https://github.com/majiayu000): feat(gui): add Session Name support for multi-turn conversations

- Add Session Name support for multi-turn conversations in GUI chat interface, enabling persistent conversations similar to CLI's --session flag
- Extract session UI into dedicated SessionSelector component with proper Select component integration
- Add session message loading functionality when selecting existing sessions
- Fix session input handling to prevent resetting on each keystroke and improve layout with vertical stacking
- Implement proper error handling for session loading and two-way binding with Select component

## v1.4.363 (2025-12-25)

### PR [#1906](https://github.com/danielmiessler/Fabric/pull/1906) by [ksylvan](https://github.com/ksylvan): Code Quality: Optimize HTTP client reuse + simplify error formatting

- Refactor: optimize HTTP client reuse and simplify error formatting
- Simplify error wrapping by removing redundant Sprintf calls in CLI
- Pass HTTP client to FetchModelsDirectly to enable connection reuse
- Store persistent HTTP client instance inside the OpenAI provider struct
- Update compatible AI providers to match the new function signature

## v1.4.362 (2025-12-25)

### PR [#1904](https://github.com/danielmiessler/Fabric/pull/1904) by [majiayu000](https://github.com/majiayu000): fix: resolve WebUI tooltips not rendering due to overflow clipping

- Fix WebUI tooltips not rendering due to overflow clipping by using position: fixed and getBoundingClientRect() for dynamic positioning
- Extract positioning calculations into dedicated `positioning.ts` module for better code organization
- Add reactive tooltip position updates on scroll and resize events for improved user experience
- Improve accessibility with `aria-describedby` attributes and unique IDs for better screen reader support
- Update unit tests to use extracted functions and add test coverage for style formatting function

## v1.4.361 (2025-12-25)

### PR [#1905](https://github.com/danielmiessler/Fabric/pull/1905) by [majiayu000](https://github.com/majiayu000): fix: optimize oversized logo images reducing package size by 93%

- Fix: optimize oversized logo images reducing package size by 93%
- Replace 42MB favicon.png with proper 64x64 PNG (4.7KB)
- Replace 42MB fabric-logo.png with static PNG from first GIF frame (387KB)
- Optimize animated GIF from 42MB to 5.4MB (half resolution, 12fps, 128 colors)
- Chore: incoming 1905 changelog entry

### Direct commits

- Fix: resolve WebUI tooltips not rendering due to overflow clipping

## v1.4.360 (2025-12-23)

### PR [#1903](https://github.com/danielmiessler/Fabric/pull/1903) by [ksylvan](https://github.com/ksylvan): Update project dependencies and core SDK versions

- Chore: update project dependencies and core SDK versions
- Upgrade AWS SDK v2 components to latest stable versions
- Update Ollama library to version 0.13.5 for improvements
- Bump Google API and GenAI dependencies to newer releases
- Refresh Cobra CLI framework and Pflag to latest versions

## v1.4.359 (2025-12-23)

### PR [#1902](https://github.com/danielmiessler/Fabric/pull/1902) by [ksylvan](https://github.com/ksylvan): Code Cleanup and Simplification

- Chore: simplify error formatting and clean up model assignment logic
- Remove redundant fmt.Sprintf calls from error formatting logic
- Simplify model assignment to always use normalized model names
- Remove unused variadic parameter from the VendorsManager Clear method
- Chore: incoming 1902 changelog entry

## v1.4.358 (2025-12-23)

### PR [#1901](https://github.com/danielmiessler/Fabric/pull/1901) by [orbisai0security](https://github.com/orbisai0security): sexurity fix: Ollama update: CVE-2025-63389

- Chore: incoming 1901 changelog entry
- Fix: resolve critical vulnerability CVE-2025-63389

## v1.4.357 (2025-12-22)

### PR [#1897](https://github.com/danielmiessler/Fabric/pull/1897) by [ksylvan](https://github.com/ksylvan): feat: add MiniMax provider support to OpenAI compatible plugin

- Add MiniMax provider support to OpenAI compatible plugin
- Add MiniMax provider configuration to ProviderMap with base URL set to api.minimaxi.com/v1
- Configure MiniMax with ImplementsResponses as false and add test case for provider validation

### Direct commits

- Add v1.4.356 release note highlighting complete internationalization support across 10 languages
- Highlight full setup prompt i18n and intelligent environment variable handling for consistency

## v1.4.356 (2025-12-22)

### PR [#1895](https://github.com/danielmiessler/Fabric/pull/1895) by [ksylvan](https://github.com/ksylvan): Localize setup process and add funding configuration

- Localize setup prompts and error messages across multiple languages for improved user experience
- Add GitHub and Buy Me a Coffee funding configuration to support project development
- Implement helper for localized questions with static environment keys to streamline internationalization
- Update environment variable builder to handle hyphenated plugin names properly
- Replace hardcoded console output with localized i18n translation strings throughout the application

## v1.4.355 (2025-12-20)

### PR [#1890](https://github.com/danielmiessler/Fabric/pull/1890) by [ksylvan](https://github.com/ksylvan): Bundle yt-dlp with fabric in Nix flake, introduce slim variant

- Added bundled yt-dlp with fabric package in Nix flake configuration
- Introduced fabric-slim variant as a lightweight alternative without yt-dlp
- Renamed original fabric package to fabricSlim for better organization
- Created new fabric package as symlinkJoin of fabricSlim and yt-dlp
- Updated default package to point to the bundled fabric version with yt-dlp

## v1.4.354 (2025-12-19)

### PR [#1889](https://github.com/danielmiessler/Fabric/pull/1889) by [ksylvan](https://github.com/ksylvan): docs: Add a YouTube transcript endpoint to the Swagger UI

- Add `/youtube/transcript` POST endpoint to Swagger docs
- Define `YouTubeRequest` schema with URL, language, timestamps fields
- Define `YouTubeResponse` schema with transcript and metadata fields
- Add API security requirement using ApiKeyAuth
- Document 200, 400, and 500 response codes

## v1.4.353 (2025-12-19)

### PR [#1887](https://github.com/danielmiessler/Fabric/pull/1887) by [bvandevliet](https://github.com/bvandevliet): feat: correct video title and added description to yt transcript api response

- Feat: correct video title (instead of id) and added description to yt transcript api response
- Updated API documentation
- Chore: incoming 1887 changelog entry

## v1.4.352 (2025-12-18)

### PR [#1886](https://github.com/danielmiessler/Fabric/pull/1886) by [ksylvan](https://github.com/ksylvan): Enhanced Onboarding and Setup Experience

- User Experience: implement automated first-time setup and improved configuration validation
- Add automated first-time setup for patterns and strategies
- Implement configuration validation to warn about missing required components
- Update setup menu to group plugins into required and optional
- Provide helpful guidance when no patterns are found in listing

### Direct commits

- Chore: update README with new interactive Swagger available in v.1.4.350

## v1.4.351 (2025-12-18)

### PR [#1882](https://github.com/danielmiessler/Fabric/pull/1882) by [bvandevliet](https://github.com/bvandevliet): Added yt-dlp package to docker image

- Added yt-dlp package to docker image.
- Chore: incoming 1882 changelog entry

## v1.4.350 (2025-12-18)

### PR [#1884](https://github.com/danielmiessler/Fabric/pull/1884) by [ksylvan](https://github.com/ksylvan): Implement interactive Swagger API documentation and automated OpenAPI specification generation

- Add Swagger UI at `/swagger/index.html` endpoint
- Generate OpenAPI spec files (JSON and YAML)
- Document chat, patterns, and models endpoints
- Update contributing guide with Swagger annotation instructions
- Add swaggo dependencies to project

### PR [#1880](https://github.com/danielmiessler/Fabric/pull/1880) by [ksylvan](https://github.com/ksylvan): docs: add REST API server section and new endpoint reference

- Add README table-of-contents link for REST API
- Document REST API server startup and capabilities
- Add endpoint overview for chat, patterns, contexts
- Describe sessions management and model listing endpoints
- Provide curl examples for key API workflows

## v1.4.349 (2025-12-16)

### PR [#1877](https://github.com/danielmiessler/Fabric/pull/1877) by [ksylvan](https://github.com/ksylvan): modernize: update GitHub Actions and modernize Go code

- Modernize: update GitHub Actions and modernize Go code with latest stdlib features
- Upgrade GitHub Actions to latest versions (v6, v21)
- Add modernization check step in CI workflow
- Replace strings manipulation with `strings.CutPrefix` and `strings.CutSuffix`
- Replace manual loops with `slices.Contains` for validation

## v1.4.348 (2025-12-16)

### PR [#1876](https://github.com/danielmiessler/Fabric/pull/1876) by [ksylvan](https://github.com/ksylvan): modernize Go code with TypeFor and range loops

- Replace reflect.TypeOf with TypeFor generic syntax for improved type safety
- Convert traditional for loops to range-based iterations for cleaner code
- Simplify reflection usage in CLI flag handling
- Update test loops to use range over integers
- Refactor string processing loops in template plugin

## v1.4.347 (2025-12-16)

### PR [#1875](https://github.com/danielmiessler/Fabric/pull/1875) by [ksylvan](https://github.com/ksylvan): modernize: update benchmarks to use b.Loop and refactor map copying

- Update benchmark loops to use cleaner `b.Loop()` syntax
- Remove unnecessary `b.ResetTimer()` call in token benchmark
- Use `maps.Copy` for merging variables in patterns handler
- Update benchmarks to use b.Loop and refactor map copying

## v1.4.346 (2025-12-16)

### PR [#1874](https://github.com/danielmiessler/Fabric/pull/1874) by [ksylvan](https://github.com/ksylvan): refactor: replace interface{} with any across codebase

- Replace `interface{}` with `any` in slice type declarations
- Update map types from `map[string]interface{}` to `map[string]any`
- Change variadic function parameters to use `...any` instead of `...interface{}`
- Modernize JSON unmarshaling variables to `any` for consistency
- Update struct fields and method signatures to prefer `any` alias

## v1.4.345 (2025-12-15)

### PR [#1870](https://github.com/danielmiessler/Fabric/pull/1870) by [ksylvan](https://github.com/ksylvan): Web UI: upgrade pdfjs and add SSR-safe dynamic PDF worker init

- Upgrade `pdfjs-dist` to v5 with new engine requirement
- Dynamically import PDF.js to avoid SSR import-time crashes
- Configure PDF worker via CDN using runtime PDF.js version
- Update PDF conversion pipeline to use lazy initialization
- Guard chat message localStorage persistence behind browser checks

## v1.4.344 (2025-12-14)

### PR [#1867](https://github.com/danielmiessler/Fabric/pull/1867) by [jaredmontoya](https://github.com/jaredmontoya): chore: update flake

- Chore: update flake
- Merge branch 'main' into update-flake
- Chore: incoming 1867 changelog entry

## v1.4.343 (2025-12-14)

### PR [#1829](https://github.com/danielmiessler/Fabric/pull/1829) by [dependabot[bot]](https://github.com/apps/dependabot): chore(deps): bump js-yaml from 4.1.0 to 4.1.1 in /web in the npm_and_yarn group across 1 directory

- Updated js-yaml dependency from version 4.1.0 to 4.1.1 in the web directory
- Added changelog entry for incoming PR #1829

### Direct commits

- Updated flake configuration

## v1.4.342 (2025-12-13)

### PR [#1866](https://github.com/danielmiessler/Fabric/pull/1866) by [ksylvan](https://github.com/ksylvan): fix: write CLI and streaming errors to stderr

- Fix: write CLI and streaming errors to stderr
- Route CLI execution errors to standard error output
- Print Anthropic stream errors to stderr consistently
- Add os import to support stderr error writes
- Preserve help-output suppression and exit behavior

## v1.4.341 (2025-12-11)

### PR [#1860](https://github.com/danielmiessler/Fabric/pull/1860) by [ksylvan](https://github.com/ksylvan): fix: allow resetting required settings without validation errors

- Fix: allow resetting required settings without validation errors
- Update `Ask` to detect reset command and bypass validation
- Refactor `OnAnswer` to support new `isReset` parameter logic
- Invoke `ConfigureCustom` in `Setup` to avoid redundant re-validation
- Add unit tests ensuring required fields can be reset

## v1.4.340 (2025-12-08)

### PR [#1856](https://github.com/danielmiessler/Fabric/pull/1856) by [ksylvan](https://github.com/ksylvan): Add support for new ClaudeHaiku 4.5 models

- Added support for new ClaudeHaiku 4.5 models in client
- Added `ModelClaudeHaiku4_5` to supported models list
- Added `ModelClaudeHaiku4_5_20251001` to supported models list

## v1.4.339 (2025-12-08)

### PR [#1855](https://github.com/danielmiessler/Fabric/pull/1855) by [ksylvan](https://github.com/ksylvan): feat: add image attachment support for Ollama vision models

- Add multi-modal image support to Ollama client
- Add base64 and io imports for image handling
- Store httpClient separately in Client struct for reuse
- Convert createChatRequest to return error for validation
- Implement convertMessage to handle multi-content chat messages

## v1.4.338 (2025-12-04)

### PR [#1852](https://github.com/danielmiessler/Fabric/pull/1852) by [ksylvan](https://github.com/ksylvan): Add Abacus vendor for ChatLLM models with static model list

- Add static model support and register Abacus provider
- Detect modelsURL starting with 'static:' and route appropriately
- Implement getStaticModels returning curated Abacus model list
- Register Abacus provider with ModelsURL 'static:abacus'
- Extend provider tests to include Abacus existence

## v1.4.337 (2025-12-04)

### PR [#1851](https://github.com/danielmiessler/Fabric/pull/1851) by [ksylvan](https://github.com/ksylvan): Add Z AI provider and glm model support

- Add Z AI provider configuration to ProviderMap
- Include BaseURL for Z AI API endpoint
- Add test case for Z AI provider existence
- Add glm to OpenAI model prefixes list
- Support new Z AI provider in OpenAI compatible plugins

## v1.4.336 (2025-12-01)

### PR [#1848](https://github.com/danielmiessler/Fabric/pull/1848) by [zeddy303](https://github.com/zeddy303): Fix localStorage SSR error in favorites-store

- Fix localStorage SSR error in favorites-store by using SvelteKit's browser constant instead of typeof localStorage check to properly handle server-side rendering and prevent 'localStorage.getItem is not a function' error when running dev server
- Add changelog entry for incoming PR #1848

## v1.4.335 (2025-11-28)

### PR [#1847](https://github.com/danielmiessler/Fabric/pull/1847) by [ksylvan](https://github.com/ksylvan): Improve model name matching for NeedsRaw in Ollama plugin

- Improved model name matching in Ollama plugin by replacing prefix matching with substring matching
- Enhanced Ollama model name detection by enabling substring-based search instead of prefix-only matching
- Added "conceptmap" to VSCode dictionary settings for better development experience
- Fixed typo in README documentation
- Renamed `ollamaPrefixes` variable to `ollamaSearchStrings` for better code clarity

## v1.4.334 (2025-11-26)

### PR [#1845](https://github.com/danielmiessler/Fabric/pull/1845) by [ksylvan](https://github.com/ksylvan): Add Claude Opus 4.5 Support

- Add Claude Opus 4.5 model variants to Anthropic client
- Upgrade anthropic-sdk-go from v1.16.0 to v1.19.0
- Update golang.org/x/crypto from v0.41.0 to v0.45.0
- Upgrade golang.org/x/net from v0.43.0 to v0.47.0
- Bump golang.org/x/text from v0.28.0 to v0.31.0

## v1.4.333 (2025-11-25)

### PR [#1844](https://github.com/danielmiessler/Fabric/pull/1844) by [ksylvan](https://github.com/ksylvan): Correct directory name from `concall_summery` to `concall_summary`

- Fix: correct directory name from `concall_summery` to `concall_summary`
- Rename pattern directory to fix spelling error
- Update suggest_pattern system with concall_summary references
- Add concall_summary to BUSINESS and SUMMARIZE category listings
- Add user documentation for earnings call analysis

### PR [#1833](https://github.com/danielmiessler/Fabric/pull/1833) by [junaid18183](https://github.com/junaid18183): Added concall_summery

- Added concall_summery

## v1.4.332 (2025-11-24)

### PR [#1843](https://github.com/danielmiessler/Fabric/pull/1843) by [ksylvan](https://github.com/ksylvan): Implement case-insensitive vendor and model name matching

- Fix: implement case-insensitive vendor and model name matching across the application
- Add case-insensitive vendor lookup in VendorsManager
- Implement model name normalization in GetChatter method
- Add FilterByVendor method with case-insensitive matching
- Add FindModelNameCaseInsensitive helper for model queries

## v1.4.331 (2025-11-23)

### PR [#1839](https://github.com/danielmiessler/Fabric/pull/1839) by [ksylvan](https://github.com/ksylvan): Add GitHub Models Provider and Refactor Fetching Fallback Logic

- Feat: add GitHub Models provider and refactor model fetching with direct API fallback
- Add GitHub Models to supported OpenAI-compatible providers list
- Implement direct HTTP fallback for non-standard model responses
- Centralize model fetching logic in openai package
- Upgrade openai-go SDK dependency from v1.8.2 to v1.12.0

## v1.4.330 (2025-11-23)

### PR [#1840](https://github.com/danielmiessler/Fabric/pull/1840) by [ZackaryWelch](https://github.com/ZackaryWelch): Replace deprecated bash function in completion script

- Replace deprecated bash function in completion script to use `_comp_get_words` instead of the removed `__get_comp_words_by_ref` function
- Fix compatibility issues with latest bash version 5.2 and newer distributions like Fedora 42+

## v1.4.329 (2025-11-20)

### PR [#1838](https://github.com/danielmiessler/Fabric/pull/1838) by [ksylvan](https://github.com/ksylvan): refactor: implement i18n support for YouTube tool error messages

- Refactor: implement i18n support for YouTube tool error messages
- Replace hardcoded error strings with i18n translation calls
- Add localization keys for YouTube errors to all locale files
- Introduce `extractAndValidateVideoId` helper to reduce code duplication
- Update timestamp parsing logic to handle localized error formats

## v1.4.328 (2025-11-18)

### PR [#1836](https://github.com/danielmiessler/Fabric/pull/1836) by [ksylvan](https://github.com/ksylvan): docs: clarify `--raw` flag behavior for OpenAI and Anthropic providers

- Updated documentation to clarify `--raw` flag behavior across OpenAI and Anthropic providers
- Documented that Anthropic models use smart parameter selection instead of raw flag behavior
- Updated CLI help text and shell completion descriptions for better clarity
- Translated updated flag descriptions to all supported locales
- Removed outdated references to system/user role changes

### Direct commits

- Added concall_summery

## v1.4.327 (2025-11-16)

### PR [#1832](https://github.com/danielmiessler/Fabric/pull/1832) by [ksylvan](https://github.com/ksylvan): Improve channel management in Gemini provider

- Fix: improve channel management in Gemini streaming method
- Add deferred channel close at function start
- Return error immediately instead of breaking loop
- Remove redundant channel close statements from loop
- Ensure channel closes on all exit paths consistently

### PR [#1831](https://github.com/danielmiessler/Fabric/pull/1831) by [ksylvan](https://github.com/ksylvan): Remove `get_youtube_rss` pattern

- Chore: remove `get_youtube_rss` pattern from multiple files
- Remove `get_youtube_rss` from `pattern_explanations.md`
- Delete `get_youtube_rss` entry in `pattern_descriptions.json`
- Delete `get_youtube_rss` entry in `pattern_extracts.json`
- Remove `get_youtube_rss` from `suggest_pattern/system.md`

## v1.4.326 (2025-11-16)

### PR [#1830](https://github.com/danielmiessler/Fabric/pull/1830) by [ksylvan](https://github.com/ksylvan): Ensure final newline in model generated outputs

- Add newline to `CreateOutputFile` if missing and improve tests with `t.Cleanup` for file removal
- Add test for message with trailing newline and introduce `printedStream` flag in `Chatter.Send`
- Print newline if stream printed without trailing newline

### Direct commits

- Add v1.4.322 release with concept maps and introduce WELLNESS category with psychological analysis
- Upgrade to Claude Sonnet 4.5 and add Portuguese language variants with BCP 47 support
- Migrate to `openai-go/azure` SDK for Azure integration
- Update README with recent features and extensions, including new Extensions section navigation
- General repository maintenance and feature documentation updates

## v1.4.325 (2025-11-15)

### PR [#1828](https://github.com/danielmiessler/Fabric/pull/1828) by [ksylvan](https://github.com/ksylvan): Fix empty string detection in chatter and AI clients

- Chore: improve message handling by trimming whitespace in content checks
- Remove default space in `BuildSession` message content
- Trim whitespace in `anthropic` message content check
- Trim whitespace in `gemini` message content check
- Chore: incoming 1828 changelog entry

## v1.4.324 (2025-11-14)

### PR [#1827](https://github.com/danielmiessler/Fabric/pull/1827) by [ksylvan](https://github.com/ksylvan): Make YouTube API key optional in setup

- Made YouTube API key optional during setup process
- Changed API key setup question to be optional rather than required
- Added test coverage for optional API key behavior
- Ensured plugin configuration works without API key
- Added changelog entry for the changes

## v1.4.323 (2025-11-12)

### PR [#1802](https://github.com/danielmiessler/Fabric/pull/1802) by [nickarino](https://github.com/nickarino): fix: improve template extension handling for {{input}} and add examples

- Fix: improve template extension handling for {{input}} and add examples
- Extract InputSentinel constant to shared constants.go file and remove duplicate inputSentinel definitions from template.go and patterns.go
- Create withTestExtension helper function to reduce test code duplication and refactor 3 test functions to use the helper
- Fix shell script to use $@ instead of $- for proper argument quoting
- Add prominent warning at top of Extensions guide with visual indicators and update main README with brief Extensions section

### PR [#1823](https://github.com/danielmiessler/Fabric/pull/1823) by [ksylvan](https://github.com/ksylvan): Add missing patterns and renumber pattern explanations list

- Add `apply_ul_tags` pattern for content categorization
- Add `extract_mcp_servers` pattern for MCP server identification
- Add `generate_code_rules` pattern for AI coding guardrails
- Add `t_check_dunning_kruger` pattern for competence assessment
- Renumber all patterns from 37-226 to 37-230 and insert new patterns at positions 37, 129, 153, 203

## v1.4.322 (2025-11-05)

### PR [#1816](https://github.com/danielmiessler/Fabric/pull/1816) by [ksylvan](https://github.com/ksylvan): Update `anthropic-sdk-go` to v1.16.0 and update models

- Upgrade `anthropic-sdk-go` to version 1.16.0
- Remove outdated model `ModelClaude3_5SonnetLatest`
- Add new model `ModelClaudeSonnet4_5_20250929`
- Include `ModelClaudeSonnet4_5_20250929` in `modelBetas` map

### PR [#1814](https://github.com/danielmiessler/Fabric/pull/1814) by [ksylvan](https://github.com/ksylvan): Add Concept Map in html

- Add `create_conceptmap` for interactive HTML concept maps using Vis.js
- Add `fix_typos` for proofreading and correcting text errors
- Introduce `model_as_sherlock_freud` for psychological modeling and behavior analysis
- Implement `predict_person_actions` for behavioral response predictions
- Add `recommend_yoga_practice` for personalized yoga guidance

## v1.4.321 (2025-11-03)

### PR [#1803](https://github.com/danielmiessler/Fabric/pull/1803) by [dependabot[bot]](https://github.com/apps/dependabot): chore(deps-dev): bump vite from 5.4.20 to 5.4.21 in /web in the npm_and_yarn group across 1 directory

- Bumped vite dependency from 5.4.20 to 5.4.21 in the /web directory

### PR [#1805](https://github.com/danielmiessler/Fabric/pull/1805) by [OmriH-Elister](https://github.com/OmriH-Elister): Added several new patterns

- Added new WELLNESS category with four patterns including yoga practice recommendations
- Introduced psychological analysis patterns: `model_as_sherlock_freud` and `predict_person_actions`
- Added `fix_typos` pattern for proofreading and text corrections
- Updated ANALYSIS and SELF categories to include new wellness-related patterns

### PR [#1808](https://github.com/danielmiessler/Fabric/pull/1808) by [sluosapher](https://github.com/sluosapher): Updated create_newsletter_entry pattern to generate more factual titles

- Updated title generation style for more factual newsletter entries and added output example

## v1.4.320 (2025-10-28)

### PR [#1810](https://github.com/danielmiessler/Fabric/pull/1810) by [tonymet](https://github.com/tonymet): improve subtitle lang, retry, debugging & error handling

- Improve subtitle lang, retry, debugging & error handling

### PR [#1780](https://github.com/danielmiessler/Fabric/pull/1780) by [marcas756](https://github.com/marcas756): feat: add extract_characters pattern

- Add extract_characters pattern for detailed character analysis and identification
- Define character extraction goals with canonical naming and deduplication rules
- Include output schema with formatting guidelines and positive/negative examples

### PR [#1794](https://github.com/danielmiessler/Fabric/pull/1794) by [productStripesAdmin](https://github.com/productStripesAdmin): Enhance web app docs

- Remove duplicate content from main readme and link to web app readme
- Update table of contents with proper nesting and fix minor formatting issues

### Direct commits

- Add new patterns and update title generation style with output examples
- Fix template extension handling for {{input}} and add examples

## v1.4.319 (2025-09-30)

### PR [#1783](https://github.com/danielmiessler/Fabric/pull/1783) by [ksylvan](https://github.com/ksylvan): Update anthropic-sdk-go and add claude-sonnet-4-5

- Updated `anthropic-sdk-go` to version 1.13.0 for improved compatibility and performance
- Added support for `ModelClaudeSonnet4_5` to the list of available AI models

### Direct commits

- Added new `extract_characters` system definition with comprehensive character extraction capabilities
- Implemented canonical naming and deduplication rules for consistent character identification
- Created structured output schema with detailed formatting guidelines and examples
- Established interaction mapping functionality to track character relationships and narrative importance
- Added fallback handling for scenarios where no characters are found in the content

## v1.4.318 (2025-09-24)

### PR [#1779](https://github.com/danielmiessler/Fabric/pull/1779) by [ksylvan](https://github.com/ksylvan): Improve pt-BR Translation - Thanks to @JuracyAmerico

- Fix: improve PT-BR translation naturalness and fluency
- Replace "dos" with "entre" for better preposition usage
- Add definite articles where natural in Portuguese
- Clarify "configurações padrão" instead of just "padrões"
- Keep technical terms visible like "padrões/patterns"

## v1.4.317 (2025-09-21)

### PR [#1778](https://github.com/danielmiessler/Fabric/pull/1778) by [ksylvan](https://github.com/ksylvan): Add Portuguese Language Variants Support (pt-BR and pt-PT)

- Add Brazilian Portuguese (pt-BR) translation file
- Add European Portuguese (pt-PT) translation file
- Implement BCP 47 locale normalization system
- Create fallback chain for language variants
- Add default variant mapping for Portuguese

## v1.4.316 (2025-09-20)

### PR [#1777](https://github.com/danielmiessler/Fabric/pull/1777) by [ksylvan](https://github.com/ksylvan): chore: remove garble installation from release workflow

- Remove garble installation step from release workflow to simplify the build process
- Add comment with GoReleaser config file reference link for better documentation
- Discontinue failed experiment with garble that was intended to improve Windows package manager virus scanning compatibility

## v1.4.315 (2025-09-20)

### PR [#1776](https://github.com/danielmiessler/Fabric/pull/1776) by [ksylvan](https://github.com/ksylvan): Remove garble from the build process for Windows

- Remove garble obfuscation from windows build
- Standardize ldflags across all build targets
- Inject version info during compilation
- Update CI workflow and simplify goreleaser build configuration
- Add changelog database to git tracking

## v1.4.314 (2025-09-17)

### PR [#1774](https://github.com/danielmiessler/Fabric/pull/1774) by [ksylvan](https://github.com/ksylvan): Migrate Azure client to openai-go/azure and default API version

- Migrated Azure client to openai-go/azure and default API version
- Switched Azure OpenAI config to openai-go azure helpers and now require API key and base URL during configuration
- Set default API version to 2024-05-01-preview when unspecified
- Updated dependencies to support azure client and authentication flow
- Removed latest-tag boundary logic from changelog walker and simplified version assignment by matching commit messages directly

### Direct commits

- Fix: One-time fix for CHANGELOG and changelog cache db

## v1.4.313 (2025-09-16)

### PR [#1773](https://github.com/danielmiessler/Fabric/pull/1773) by [ksylvan](https://github.com/ksylvan): Add Garble Obfuscation for Windows Builds

- Add garble obfuscation for Windows builds and fix changelog generation
- Add garble tool installation to release workflow
- Configure garble obfuscation for Windows builds only
- Fix changelog walker to handle unreleased commits
- Implement boundary detection for released vs unreleased commits

## v1.4.312 (2025-09-14)

### PR [#1769](https://github.com/danielmiessler/Fabric/pull/1769) by [ksylvan](https://github.com/ksylvan): Go 1.25.1 Upgrade & Critical SDK Updates

- Upgrade Go from 1.24 to 1.25.1
- Update Anthropic SDK for web fetch tools
- Upgrade AWS Bedrock SDK 12 versions
- Update Azure Core and Identity SDKs
- Fix Nix config for Go version lag

## v1.4.311 (2025-09-13)

### PR [#1767](https://github.com/danielmiessler/Fabric/pull/1767) by [ksylvan](https://github.com/ksylvan): feat(i18n): add de, fr, ja, pt, zh, fa locales; expand tests

- Add DE, FR, JA, PT, ZH, FA i18n locale files
- Expand i18n tests with table-driven multilingual coverage
- Verify 'html_readability_error' translations across all supported languages
- Update README with release notes for added languages
- Insert blank lines between aggregated PR changelog sections

### Direct commits

- Chore: update changelog formatting and sync changelog database

- Add line breaks to improve changelog readability

- Sync changelog database with latest entries
- Clean up whitespace in version sections

- Maintain consistent formatting across entries
- Chore: add spacing between changelog entries for improved readability

- Add blank lines between PR sections

- Update changelog database with  to correspond with CHANGELOG fix.

## v1.4.310 (2025-09-11)

### PR [#1759](https://github.com/danielmiessler/Fabric/pull/1759) by [ksylvan](https://github.com/ksylvan): Add Windows-style Flag Support for Language Detection

- Feat: add Windows-style forward slash flag support to CLI argument parser
- Add runtime OS detection for Windows platform
- Support `/flag` syntax for Windows command line
- Handle Windows colon delimiter `/flag:value` format
- Maintain backward compatibility with Unix-style flags

### PR [#1762](https://github.com/danielmiessler/Fabric/pull/1762) by [OmriH-Elister](https://github.com/OmriH-Elister): New pattern for writing interaction between two characters

- Feat: add new pattern that creates story simulating interaction between two people
- Chore: add `create_story_about_people_interaction` pattern for persona analysis
- Add `create_story_about_people_interaction` pattern description
- Include pattern in `ANALYSIS` and `WRITING` categories
- Update `suggest_pattern` system and user documentation

### Direct commits

- Chore: update alias creation to use consistent naming

- Remove redundant prefix from `pattern_name` variable

- Add `alias_name` variable for consistent alias creation
- Update alias command to use `alias_name`

- Modify PowerShell function to use `aliasName`
- Docs: add optional prefix support for fabric pattern aliases via FABRIC_ALIAS_PREFIX env var

- Add FABRIC_ALIAS_PREFIX environment variable support

- Update bash/zsh alias generation with prefix
- Update PowerShell alias generation with prefix

- Improve readability of alias setup instructions
- Enable custom prefixing for pattern commands

- Maintain backward compatibility without prefix

## v1.4.309 (2025-09-09)

### PR [#1756](https://github.com/danielmiessler/Fabric/pull/1756) by [ksylvan](https://github.com/ksylvan): Add Internationalization Support with Custom Help System

- Add comprehensive internationalization support with English and Spanish locales
- Replace hardcoded strings with i18n.T translations and add en and es JSON locale files
- Implement custom translated help system with language detection from CLI args
- Add locale download capability and localize error messages throughout codebase
- Support TTS and notification translations

## v1.4.308 (2025-09-05)

### PR [#1755](https://github.com/danielmiessler/Fabric/pull/1755) by [ksylvan](https://github.com/ksylvan): Add i18n Support for Multi-Language Fabric Experience

- Add Spanish localization support with i18n
- Create contexts and sessions tutorial documentation
- Fix broken Warp sponsorship image URL
- Remove solve_with_cot pattern from codebase
- Update pattern descriptions and explanations

### Direct commits

- Update Warp sponsor section with proper formatting

- Replace with correct div structure and styling
- Use proper Warp image URL from brand assets

- Add "Special thanks to:" text and platform availability
- Maintains proper spacing and alignment
- Fix unclosed div tag in README causing display issues

- Close the main div container properly after fabric screenshot
- Fix HTML structure that was causing repetitive content display

- Ensure proper markdown rendering on GitHub
🤖 Generated with [Claude Code](<https://claude.ai/code)>
Co-Authored-By: Claude <noreply@anthropic.com>

- Update Warp sponsor section with new banner and branding

- Replace old banner with new warp-banner-light.png image
- Update styling to use modern p tags with proper centering

- Maintain existing go.warp.dev/fabric redirect URL
- Add descriptive alt text and emphasis text for accessibility
🤖 Generated with [Claude Code](<https://claude.ai/code)>
Co-Authored-By: Claude <noreply@anthropic.com>

## v1.4.307 (2025-09-01)

### PR [#1745](https://github.com/danielmiessler/Fabric/pull/1745) by [ksylvan](https://github.com/ksylvan): Fabric Installation Improvements and Automated Release Updates

- Streamlined install process with one-line installer scripts and updated documentation
- Added bash installer script for Unix systems
- Added PowerShell installer script for Windows
- Created installer documentation with usage examples
- Simplified README installation with one-line installers

## v1.4.306 (2025-09-01)

### PR [#1742](https://github.com/danielmiessler/Fabric/pull/1742) by [ksylvan](https://github.com/ksylvan): Documentation and Pattern Updates

- Add winget installation method for Windows users
- Include Docker Hub and GHCR image references with docker run examples
- Remove deprecated PowerShell download link and unused show_fabric_options_markmap pattern
- Update suggest_pattern with new AI patterns
- Add personal development patterns for storytelling

## v1.4.305 (2025-08-31)

### PR [#1741](https://github.com/danielmiessler/Fabric/pull/1741) by [ksylvan](https://github.com/ksylvan): CI: Fix Release Description Update

- Fix: update release workflow to support manual dispatch with custom tag
- Support custom tag from client payload in workflow
- Fallback to github.ref_name when no custom tag provided
- Enable manual release triggers with specified tag parameter

## v1.4.304 (2025-08-31)

### PR [#1740](https://github.com/danielmiessler/Fabric/pull/1740) by [ksylvan](https://github.com/ksylvan): Restore our custom Changelog Updates in GitHub Actions

- Add changelog generation step to GitHub release workflow
- Create updateReleaseForRepo helper method for release updates
- Add fork detection logic in UpdateReleaseDescription method
- Implement upstream repository release update for forks
- Enhance error handling with detailed repository context

## v1.4.303 (2025-08-28)

### PR [#1736](https://github.com/danielmiessler/Fabric/pull/1736) by [tonymet](https://github.com/tonymet): Winget Publishing and GoReleaser

- Added GoReleaser support for improved package distribution
- Winget and Docker publishing moved to ksylvan/fabric-packager GitHub repo
- Hardened release pipeline by gating workflows to upstream owner only
- Migrated from custom tokens to built-in GITHUB_TOKEN for enhanced security
- Removed docker-publish-on-tag workflow to reduce duplication and complexity
- Added ARM binary release support with updated documentation

## v1.4.302 (2025-08-28)

### PR [#1737](https://github.com/danielmiessler/Fabric/pull/1737) by [ksylvan](https://github.com/ksylvan) and [OmriH-Elister](https://github.com/OmriH-Elister): Add New Psychological Analysis Patterns + devalue version bump

- Add create_story_about_person system pattern with narrative workflow
- Add heal_person system pattern for compassionate healing plans
- Update pattern_explanations to register new patterns and renumber indices
- Extend pattern_descriptions with entries, tags, and concise descriptions
- Bump devalue dependency from 5.1.1 to 5.3.2

## v1.4.301 (2025-08-28)

### PR [#1735](https://github.com/danielmiessler/Fabric/pull/1735) by [ksylvan](https://github.com/ksylvan): Fix Docker Build Path Configuration

- Fix: update Docker workflow to use specific Dockerfile and monitor markdown file changes
- Add explicit Dockerfile path to Docker build action
- Remove markdown files from workflow paths-ignore filter
- Enable CI triggers for documentation file changes
- Specify Docker build context with custom file location

## v1.4.300 (2025-08-28)

### PR [#1732](https://github.com/danielmiessler/Fabric/pull/1732) by [ksylvan](https://github.com/ksylvan): CI Infra: Changelog Generation Tool + Docker Image Pubishing

- Add GitHub Actions workflow to publish Docker images on tags
- Build multi-arch images with Buildx and QEMU across amd64, arm64
- Tag images using semver; push to GHCR and Docker Hub
- Gate patterns workflow steps on detected changes instead of failing
- Auto-detect GitHub owner and repo from git remote URL

## v1.4.299 (2025-08-27)

### PR [#1731](https://github.com/danielmiessler/Fabric/pull/1731) by [ksylvan](https://github.com/ksylvan): chore: upgrade ollama dependency from v0.9.0 to v0.11.7

- Updated ollama package from version 0.9.0 to 0.11.7
- Fixed 8 security vulnerabilities including 5 high-severity CVEs that could cause denial of service attacks
- Patched Ollama server vulnerabilities related to division by zero errors and memory exhaustion
- Resolved security flaws that allowed malicious GGUF model file uploads to crash the server
- Enhanced system stability and security posture through comprehensive dependency upgrade

## v1.4.298 (2025-08-27)

### PR [#1730](https://github.com/danielmiessler/Fabric/pull/1730) by [ksylvan](https://github.com/ksylvan): Modernize Dockerfile with Best Practices Implementation

- Remove docker-test framework and simplify production docker setup by eliminating complex testing infrastructure
- Delete entire docker-test directory including test runner scripts and environment configuration files
- Implement multi-stage build optimization in production Dockerfile to improve build efficiency
- Remove docker-compose.yml and start-docker.sh helper scripts to streamline container workflow
- Update README documentation with cleaner Docker usage instructions and reduced image size benefits

## v1.4.297 (2025-08-26)

### PR [#1729](https://github.com/danielmiessler/Fabric/pull/1729) by [ksylvan](https://github.com/ksylvan): Add GitHub Community Health Documents

- Add CODE_OF_CONDUCT defining respectful, collaborative community behavior
- Add CONTRIBUTING with setup, testing, PR, changelog requirements
- Add SECURITY policy with reporting process and response timelines
- Add SUPPORT guide for bugs, features, discussions, expectations
- Add docs README indexing guides, quick starts, contributor essentials

## v1.4.296 (2025-08-26)

### PR [#1728](https://github.com/danielmiessler/Fabric/pull/1728) by [ksylvan](https://github.com/ksylvan): Refactor Logging System to Use Centralized Debug Logger

- Replace fmt.Fprintf/os.Stderr with centralized debuglog.Log across CLI and add unconditional Log function for important messages
- Improve OAuth flow messaging and token refresh diagnostics with better error handling
- Update tests to capture debuglog output via SetOutput for better test coverage
- Convert Perplexity streaming errors to unified debug logging and emit file write notifications through debuglog
- Standardize extension registry warnings and announce large audio processing steps via centralized logger

## v1.4.295 (2025-08-24)

### PR [#1727](https://github.com/danielmiessler/Fabric/pull/1727) by [ksylvan](https://github.com/ksylvan): Standardize Anthropic Beta Failure Logging

- Refactor: route Anthropic beta failure logs through internal debug logger
- Replace fmt.Fprintf stderr with debuglog.Debug for beta failures
- Import internal log package and remove os dependency
- Standardize logging level to debuglog.Basic for beta errors
- Preserve fallback stream behavior when beta features fail

## v1.4.294 (2025-08-20)

### PR [#1723](https://github.com/danielmiessler/Fabric/pull/1723) by [ksylvan](https://github.com/ksylvan): docs: update README with Venice AI provider and Windows install script

- Add Venice AI provider configuration with API endpoint
- Document Venice AI as privacy-first open-source provider
- Include PowerShell installation script for Windows users
- Add debug levels section to table of contents
- Update recent major features with v1.4.294 release notes

## v1.4.293 (2025-08-19)

### PR [#1718](https://github.com/danielmiessler/Fabric/pull/1718) by [ksylvan](https://github.com/ksylvan): Implement Configurable Debug Logging Levels

- Add --debug flag controlling runtime logging verbosity levels
- Introduce internal/log package with Off, Basic, Detailed, Trace
- Replace ad-hoc Debugf and globals with centralized debug logger
- Wire debug level during early CLI argument parsing
- Add bash, zsh, fish completions for --debug levels

## v1.4.292 (2025-08-18)

### PR [#1717](https://github.com/danielmiessler/Fabric/pull/1717) by [ksylvan](https://github.com/ksylvan): Highlight default vendor/model in model listing

- Update PrintWithVendor signature to accept default vendor and model
- Mark default vendor/model with asterisk in non-shell output
- Compare vendor and model case-insensitively when marking
- Pass registry defaults to PrintWithVendor from CLI
- Add test ensuring default selection appears with asterisk

### Direct commits

- Docs: update version number in README updates section from v1.4.290 to v1.4.291

## v1.4.291 (2025-08-18)

### PR [#1715](https://github.com/danielmiessler/Fabric/pull/1715) by [ksylvan](https://github.com/ksylvan): feat: add speech-to-text via OpenAI with transcription flags and comp…

- Add --transcribe-file flag to transcribe audio or video
- Add --transcribe-model flag with model listing and completion
- Add --split-media-file flag to chunk files over 25MB
- Implement OpenAI transcription using Whisper and GPT-4o Transcribe
- Integrate transcription pipeline into CLI before readability processing

## v1.4.290 (2025-08-17)

### PR [#1714](https://github.com/danielmiessler/Fabric/pull/1714) by [ksylvan](https://github.com/ksylvan): feat: add per-pattern model mapping support via environment variables

- Add per-pattern model mapping support via environment variables
- Implement environment variable lookup for pattern-specific models
- Support vendor|model format in environment variable specification
- Enable shell startup file configuration for patterns
- Transform pattern names to uppercase environment variable format

## v1.4.289 (2025-08-16)

### PR [#1710](https://github.com/danielmiessler/Fabric/pull/1710) by [ksylvan](https://github.com/ksylvan): feat: add --no-variable-replacement flag to disable pattern variable …

- Add --no-variable-replacement flag to disable pattern variable substitution
- Introduce CLI flag to skip pattern variable replacement and wire it into domain request and session builder
- Provide PatternsEntity.GetWithoutVariables for input-only pattern processing support
- Refactor patterns code into reusable load and apply helpers
- Update bash, zsh, fish completions with new flag and document in README and CLI help output

## v1.4.288 (2025-08-16)

### PR [#1709](https://github.com/danielmiessler/Fabric/pull/1709) by [ksylvan](https://github.com/ksylvan): Enhanced YouTube Subtitle Language Fallback Handling

- Fix: improve YouTube subtitle language fallback handling in yt-dlp integration
- Fix typo "Gemmini" to "Gemini" in README
- Add "kballard" and "shellquote" to VSCode dictionary
- Add "YTDLP" to VSCode spell checker
- Enhance subtitle language options with fallback variants

## v1.4.287 (2025-08-14)

### PR [#1706](https://github.com/danielmiessler/Fabric/pull/1706) by [ksylvan](https://github.com/ksylvan): Gemini Thinking Support and README (New Features) automation

- Add comprehensive "Recent Major Features" section to README
- Introduce new readme_updates Python script for automation
- Enable Gemini thinking configuration with token budgets
- Update CLI help text for Gemini thinking support
- Add comprehensive test coverage for Gemini thinking

## v1.4.286 (2025-08-14)

### PR [#1700](https://github.com/danielmiessler/Fabric/pull/1700) by [ksylvan](https://github.com/ksylvan): Introduce Thinking Config Across Anthropic and OpenAI Providers

- Add --thinking CLI flag for configurable reasoning levels across providers
- Implement Anthropic ThinkingConfig with standardized budgets and tokens
- Map OpenAI reasoning effort from thinking levels
- Show thinking level in dry-run formatted options
- Overhaul suggest_pattern docs with categories, workflows, usage examples

## v1.4.285 (2025-08-13)

### PR [#1698](https://github.com/danielmiessler/Fabric/pull/1698) by [ksylvan](https://github.com/ksylvan): Enable One Million Token Context Beta Feature for Sonnet-4

- Chore: upgrade anthropic-sdk-go to v1.9.1 and add beta feature support for context-1m
- Add modelBetas map for beta feature configuration
- Implement context-1m-2025-08-07 beta for Claude Sonnet 4
- Add beta header support with fallback handling
- Preserve existing beta headers in OAuth transport

## v1.4.284 (2025-08-12)

### PR [#1695](https://github.com/danielmiessler/Fabric/pull/1695) by [ksylvan](https://github.com/ksylvan): Introduce One-Liner Curl Install for Completions

- Add one-liner curl install method for shell completions without requiring repository cloning
- Support downloading completions when files are missing locally with dry-run option for previewing changes
- Enable custom download source via environment variable and create temporary directory for downloaded completion files
- Add automatic cleanup of temporary files and validate downloaded files are non-empty and not HTML
- Improve error handling and standardize logging by routing informational messages to stderr to avoid stdout pollution

## v1.4.283 (2025-08-12)

### PR [#1692](https://github.com/danielmiessler/Fabric/pull/1692) by [ksylvan](https://github.com/ksylvan): Add Vendor Selection Support for Models

- Add -V/--vendor flag to specify model vendor
- Implement vendor-aware model resolution and availability validation
- Warn on ambiguous models; suggest --vendor to disambiguate
- Update bash, zsh, fish completions with vendor suggestions
- Extend --listmodels to print vendor|model when interactive

## v1.4.282 (2025-08-11)

### PR [#1689](https://github.com/danielmiessler/Fabric/pull/1689) by [ksylvan](https://github.com/ksylvan): Enhanced Shell Completions for Fabric CLI Binaries

- Add 'fabric-ai' alias support across all shell completions
- Use invoked command name for dynamic completion list queries
- Refactor fish completions into reusable registrar for multiple commands
- Update Bash completion to reference executable via COMP_WORDS[0]
- Install completions automatically with new cross-shell setup script

## v1.4.281 (2025-08-11)

### PR [#1687](https://github.com/danielmiessler/Fabric/pull/1687) by [ksylvan](https://github.com/ksylvan): Add Web Search Tool Support for Gemini Models

- Enable Gemini models to use web search tool with --search flag
- Add validation for search-location timezone and language code formats
- Normalize language codes from underscores to hyphenated form
- Append deduplicated web citations under standardized Sources section
- Improve robustness for nil candidates and content parts

## v1.4.280 (2025-08-10)

### PR [#1686](https://github.com/danielmiessler/Fabric/pull/1686) by [ksylvan](https://github.com/ksylvan): Prevent duplicate text output in OpenAI streaming responses

- Fix: prevent duplicate text output in OpenAI streaming responses
- Skip processing of ResponseOutputTextDone events
- Prevent doubled text in stream output
- Add clarifying comment about API behavior
- Maintain delta chunk streaming functionality

## v1.4.279 (2025-08-10)

### PR [#1685](https://github.com/danielmiessler/Fabric/pull/1685) by [ksylvan](https://github.com/ksylvan): Fix Gemini Role Mapping for API Compatibility

- Fix Gemini role mapping to ensure proper API compatibility by converting chat roles to Gemini's user/model format
- Map assistant role to model role per Gemini API constraints
- Map system, developer, function, and tool roles to user role for proper handling
- Default unrecognized roles to user role to preserve instruction context
- Add comprehensive unit tests to validate convertMessages role mapping logic

## v1.4.278 (2025-08-09)

### PR [#1681](https://github.com/danielmiessler/Fabric/pull/1681) by [ksylvan](https://github.com/ksylvan): Enhance YouTube Support with Custom yt-dlp Arguments

- Add `--yt-dlp-args` flag for custom YouTube downloader options with advanced control capabilities
- Implement smart subtitle language fallback system when requested locale is unavailable
- Add fallback logic for YouTube subtitle language detection with auto-detection of downloaded languages
- Replace custom argument parser with shellquote and precompile regexes for improved performance and safety

## v1.4.277 (2025-08-08)

### PR [#1679](https://github.com/danielmiessler/Fabric/pull/1679) by [ksylvan](https://github.com/ksylvan): Add cross-platform desktop notifications to Fabric CLI

- Add cross-platform desktop notifications with secure custom commands
- Integrate notification sending into chat processing workflow
- Add --notification and --notification-command CLI flags and help
- Provide cross-platform providers: macOS, Linux, Windows with fallbacks
- Escape shell metacharacters to prevent injection vulnerabilities

## v1.4.276 (2025-08-08)

### Direct commits

- Ci: add write permissions to update_release_notes job

- Add contents write permission to release notes job

- Enable GitHub Actions to modify repository contents
- Fix potential permission issues during release process

## v1.4.275 (2025-08-07)

### PR [#1676](https://github.com/danielmiessler/Fabric/pull/1676) by [ksylvan](https://github.com/ksylvan): Refactor authentication to support GITHUB_TOKEN and GH_TOKEN

- Refactor: centralize GitHub token retrieval logic into utility function
- Support both GITHUB_TOKEN and GH_TOKEN environment variables with fallback handling
- Add new util/token.go file for centralized token handling across the application
- Update walker.go and main.go to use the new centralized token utility function
- Feat: add 'gpt-5' to raw-mode models in OpenAI client to bypass structured chat message formatting

## v1.4.274 (2025-08-07)

### PR [#1673](https://github.com/danielmiessler/Fabric/pull/1673) by [ksylvan](https://github.com/ksylvan): Add Support for Claude Opus 4.1 Model

- Add Claude Opus 4.1 model support
- Upgrade anthropic-sdk-go from v1.4.0 to v1.7.0
- Fix temperature/topP parameter conflict for models
- Refactor release workflow to use shared version job and simplify OS handling
- Improve chat parameter defaults handling with domain constants

## v1.4.273 (2025-08-05)

### Direct commits

- Remove redundant words from codebase
- Fix typos in t_ patterns

## v1.4.272 (2025-07-28)

### PR [#1658](https://github.com/danielmiessler/Fabric/pull/1658) by [ksylvan](https://github.com/ksylvan): Update Release Process for Data Consistency

- Add database sync before generating changelog in release workflow
- Ensure changelog generation includes latest database updates
- Update changelog cache database

## v1.4.271 (2025-07-28)

### PR [#1657](https://github.com/danielmiessler/Fabric/pull/1657) by [ksylvan](https://github.com/ksylvan): Add GitHub Release Description Update Feature

- Add GitHub release description update via `--release` flag
- Implement `ReleaseManager` for managing release descriptions
- Create `release.go` for handling release updates
- Update `release.yml` to run changelog generation
- Enable AI summary updates for GitHub releases

## v1.4.270 (2025-07-27)

### PR [#1654](https://github.com/danielmiessler/Fabric/pull/1654) by [ksylvan](https://github.com/ksylvan): Refine Output File Handling for Safety

- Fix: prevent file overwrite and improve output messaging in CreateOutputFile
- Add file existence check before creating output file
- Return error if target file already exists
- Change success message to write to stderr
- Update message format with brackets for clarity

## v1.4.269 (2025-07-26)

### PR [#1653](https://github.com/danielmiessler/Fabric/pull/1653) by [ksylvan](https://github.com/ksylvan): docs: update Gemini TTS model references to gemini-2.5-flash-preview-tts

- Updated Gemini TTS model references from gemini-2.0-flash-tts to gemini-2.5-flash-preview-tts throughout documentation
- Modified documentation examples to use the new gemini-2.5-flash-preview-tts model
- Updated voice selection example commands in Gemini-TTS.md
- Revised CLI help text example commands to reflect model changes
- Updated changelog database binary file

## v1.4.268 (2025-07-26)

### PR [#1652](https://github.com/danielmiessler/Fabric/pull/1652) by [ksylvan](https://github.com/ksylvan): Implement Voice Selection for Gemini Text-to-Speech

- Feat: add Gemini TTS voice selection and listing functionality
- Add `--voice` flag for TTS voice selection
- Add `--list-gemini-voices` command for voice discovery
- Implement voice validation for Gemini TTS models
- Update shell completions for voice options

## v1.4.267 (2025-07-26)

### PR [#1650](https://github.com/danielmiessler/Fabric/pull/1650) by [ksylvan](https://github.com/ksylvan): Update Gemini Plugin to New SDK with TTS Support

- Update Gemini SDK to new genai library and add TTS audio output support
- Replace deprecated generative-ai-go with google.golang.org/genai library
- Add TTS model detection and audio output validation
- Implement WAV file generation for TTS audio responses
- Add audio format checking utilities in CLI output

## v1.4.266 (2025-07-25)

### PR [#1649](https://github.com/danielmiessler/Fabric/pull/1649) by [ksylvan](https://github.com/ksylvan): Fix Conditional API Initialization to Prevent Unnecessary Error Messages

- Prevent unconfigured API initialization and add Docker test suite
- Add BEDROCK_AWS_REGION requirement for Bedrock initialization
- Implement IsConfigured check for Ollama API URL
- Create comprehensive Docker testing environment with 6 scenarios
- Add interactive test runner with shell access

## v1.4.265 (2025-07-25)

### PR [#1647](https://github.com/danielmiessler/Fabric/pull/1647) by [ksylvan](https://github.com/ksylvan): Simplify Workflow with Single Version Retrieval Step

- Replace git tag lookup with version.nix file reading for release workflow
- Remove OS-specific git tag retrieval steps and add unified version extraction from nix file
- Include version format validation with regex check
- Add error handling for missing version file
- Consolidate cross-platform version logic into single step with bash shell for consistent version parsing

## v1.4.264 (2025-07-22)

### PR [#1642](https://github.com/danielmiessler/Fabric/pull/1642) by [ksylvan](https://github.com/ksylvan): Add --sync-db to `generate_changelog`, plus many fixes

- Add database synchronization command with comprehensive validation and sync-db flag for database integrity validation
- Implement version and commit existence checking methods with enhanced time parsing using RFC3339Nano fallback support
- Improve timestamp handling and merge commit detection in changelog generator with comprehensive merge commit detection using parents
- Add email field support to PRCommit struct for author information and improve error logging throughout changelog generation
- Optimize merge pattern matching with lazy initialization and thread-safe pattern compilation for better performance

### Direct commits

- Chore: incoming 1642 changelog entry
- Fix: improve error message formatting in version date parsing

- Add actual error details to date parsing failure message

- Include error variable in stderr output formatting
- Enhance debugging information for invalid date formats
- Docs: Update CHANGELOG after v1.4.263

## v1.4.263 (2025-07-21)

### PR [#1641](https://github.com/danielmiessler/Fabric/pull/1641) by [ksylvan](https://github.com/ksylvan): Fix Fabric Web timeout error

- Chore: extend proxy timeout in `vite.config.ts` to 15 minutes
- Increase `/api` proxy timeout to 900,000 ms
- Increase `/names` proxy timeout to 900,000 ms

## v1.4.262 (2025-07-21)

### PR [#1640](https://github.com/danielmiessler/Fabric/pull/1640) by [ksylvan](https://github.com/ksylvan): Implement Automated Changelog System for CI/CD Integration

- Add automated changelog processing for CI/CD integration with comprehensive test coverage and GitHub client validation methods
- Implement release aggregation for incoming files with git operations for staging changes and support for version detection from nix files
- Change push behavior from opt-out to opt-in with GitHub token authentication and automatic repository detection
- Enhance changelog generation to avoid duplicate commit entries by extracting PR numbers and filtering commits already included via PR files
- Add version parameter requirement for PR processing with commit SHA tracking to prevent duplicate entries and improve formatting consistency

### Direct commits

- Docs: Update CHANGELOG after v1.4.261

## v1.4.261 (2025-07-19)

### PR [#1637](https://github.com/danielmiessler/Fabric/pull/1637) by [ksylvan](https://github.com/ksylvan): chore: update `NeedsRawMode` to include `mistral` prefix for Ollama

- Updated `NeedsRawMode` to include `mistral` prefix for Ollama compatibility
- Added `mistral` to `ollamaPrefixes` list for improved model support

### Direct commits

- Updated CHANGELOG after v1.4.260 release

## v1.4.260 (2025-07-18)

### PR [#1634](https://github.com/danielmiessler/Fabric/pull/1634) by [ksylvan](https://github.com/ksylvan): Fix abort in Exo-Labs provider plugin; with credit to @sakithahSenid

- Fix abort issue in Exo-Labs provider plugin
- Add API key setup question to Exolab AI plugin configuration
- Include API key setup question in Exolab client with required field validation
- Add "openaiapi" to VSCode spell check dictionary
- Maintain existing API base URL configuration order

### Direct commits

- Update CHANGELOG after v1.4.259

## v1.4.259 (2025-07-18)

### PR [#1633](https://github.com/danielmiessler/Fabric/pull/1633) by [ksylvan](https://github.com/ksylvan): YouTube VTT Processing Enhancement

- Fix: prevent duplicate segments in VTT file processing by adding deduplication map to track seen segments
- Feat: enhance VTT duplicate filtering to allow legitimate repeated content with configurable time gap detection
- Feat: improve timestamp parsing to handle fractional seconds and optional seconds/milliseconds formats
- Chore: refactor timestamp regex to global scope and improve performance by avoiding repeated compilation
- Fix: Youtube VTT parsing gap test and extract seconds parsing logic into reusable function

### Direct commits

- Docs: Update CHANGELOG after v1.4.258

## v1.4.258 (2025-07-17)

### PR [#1629](https://github.com/danielmiessler/Fabric/pull/1629) by [ksylvan](https://github.com/ksylvan): Create Default (empty) .env in ~/.config/fabric on Demand

- Add startup check to initialize config and .env file automatically
- Introduce ensureEnvFile function to create ~/.config/fabric/.env if missing
- Add directory creation for config path in ensureEnvFile
- Integrate setup flag in CLI to call ensureEnvFile on demand
- Improve error handling and permissions in ensureEnvFile function

### Direct commits

- Update README and CHANGELOG after v1.4.257

## v1.4.257 (2025-07-17)

### PR [#1628](https://github.com/danielmiessler/Fabric/pull/1628) by [ksylvan](https://github.com/ksylvan): Introduce CLI Flag to Disable OpenAI Responses API

- Add `--disable-responses-api` CLI flag for OpenAI control and llama-server compatibility
- Implement `SetResponsesAPIEnabled` method in OpenAI client with configuration control
- Update default config path to `~/.config/fabric/config.yaml`
- Add CLI completions for new API flag across zsh, bash, and fish shells
- Update CHANGELOG after v1.4.256 release

## v1.4.256 (2025-07-17)

### PR [#1624](https://github.com/danielmiessler/Fabric/pull/1624) by [ksylvan](https://github.com/ksylvan): Feature: Add Automatic ~/.fabric.yaml Config Detection

- Implement default ~/.fabric.yaml config file detection
- Add support for short flag parsing with dashes
- Improve dry run output formatting and config path error handling
- Refactor dry run response construction into helper method
- Extract flag parsing logic into separate extractFlag function

### Direct commits

- Docs: Update CHANGELOG after v1.4.255

## v1.4.255 (2025-07-16)

### Direct commits

- Merge branch 'danielmiessler:main' into main
- Chore: add more paths to update-version-andcreate-tag workflow to reduce unnecessary tagging

## v1.4.254 (2025-07-16)

### PR [#1621](https://github.com/danielmiessler/Fabric/pull/1621) by [robertocarvajal](https://github.com/robertocarvajal): Adds generate code rules pattern

- Adds generate code rules pattern

### Direct commits

- Docs: Update CHANGELOG after v1.4.253

## v1.4.253 (2025-07-16)

### PR [#1620](https://github.com/danielmiessler/Fabric/pull/1620) by [ksylvan](https://github.com/ksylvan): Update Shell Completions for New Think-Block Suppression Options

- Add `--suppress-think` option to suppress 'think' tags
- Introduce `--think-start-tag` and `--think-end-tag` options for text suppression and completion
- Update bash completion with 'think' tag options
- Update fish completion with 'think' tag options
- Update CHANGELOG after v.1.4.252

## v1.4.252 (2025-07-16)

### PR [#1619](https://github.com/danielmiessler/Fabric/pull/1619) by [ksylvan](https://github.com/ksylvan): Feature: Optional Hiding of Model Thinking Process with Configurable Tags

- Add suppress-think flag to hide thinking blocks from AI reasoning output
- Configure customizable start and end thinking tags for content filtering
- Update streaming logic to respect suppress-think setting with YAML configuration support
- Implement StripThinkBlocks utility function with comprehensive testing for thinking suppression
- Performance improvement: add regex caching to StripThinkBlocks function

### Direct commits

- Update CHANGELOG after v1.4.251

## v1.4.251 (2025-07-16)

### PR [#1618](https://github.com/danielmiessler/Fabric/pull/1618) by [ksylvan](https://github.com/ksylvan): Update GitHub Workflow to Ignore Additional File Paths

- Ci: update workflow to ignore additional paths during version updates
- Add `data/strategies/**` to paths-ignore list
- Add `cmd/generate_changelog/*.db` to paths-ignore list
- Prevent workflow triggers from strategy data changes
- Prevent workflow triggers from changelog database files

## v1.4.250 (2025-07-16)

### Direct commits

- Docs: Update changelog with v1.4.249 changes

## v1.4.249 (2025-07-16)

### PR [#1617](https://github.com/danielmiessler/Fabric/pull/1617) by [ksylvan](https://github.com/ksylvan): Improve PR Sync Logic for Changelog Generator

- Preserve PR numbers during version cache merges
- Enhance changelog to associate PR numbers with version tags
- Improve PR number parsing with proper error handling
- Collect all PR numbers for commits between version tags
- Associate aggregated PR numbers with each version entry

## v1.4.248 (2025-07-16)

### PR [#1616](https://github.com/danielmiessler/Fabric/pull/1616) by [ksylvan](https://github.com/ksylvan): Preserve PR Numbers During Version Cache Merges

- Feat: enhance changelog to correctly associate PR numbers with version tags
- Fix: improve PR number parsing with proper error handling
- Collect all PR numbers for commits between version tags
- Associate aggregated PR numbers with each version entry
- Update cached versions with newly found PR numbers

### Direct commits

- Docs: reorganize v1.4.247 changelog to attribute changes to PR #1613

## v1.4.247 (2025-07-15)

### PR [#1613](https://github.com/danielmiessler/Fabric/pull/1613) by [ksylvan](https://github.com/ksylvan): Improve AI Summarization for Consistent Professional Changelog Entries

- Feat: enhance changelog generation with incremental caching and improved AI summarization
- Add incremental processing for new Git tags since cache
- Implement `WalkHistorySinceTag` method for efficient history traversal
- Add custom patterns directory support to plugin registry
- Feat: improve error handling in `plugin_registry` and `patterns_loader`

### Direct commits

- Docs: update README for GraphQL optimization and AI summary features

## v1.4.246 (2025-07-14)

### PR [#1611](https://github.com/danielmiessler/Fabric/pull/1611) by [ksylvan](https://github.com/ksylvan): Changelog Generator: AI-Powered Automation for Fabric Project

- Add AI-powered changelog generation with high-performance Go tool and comprehensive caching
- Implement SQLite-based persistent caching for incremental updates with one-pass git history walking algorithm
- Create comprehensive CLI with cobra framework and tag-based caching integration
- Integrate AI summarization using Fabric CLI with batch PR fetching and GitHub Search API optimization
- Add extensive documentation with PRD and README files, including commit-PR mapping for optimized git operations

## v1.4.245 (2025-07-11)

### PR [#1603](https://github.com/danielmiessler/Fabric/pull/1603) by [ksylvan](https://github.com/ksylvan): Together AI Support with OpenAI Fallback Mechanism Added

- Added direct model fetching support for non-standard providers with fallback mechanism
- Enhanced error messages in OpenAI compatible models endpoint with response body details
- Improved OpenAI compatible models API client with timeout and cleaner parsing
- Added context support to DirectlyGetModels method with proper error handling
- Optimized HTTP request handling and improved error response formatting

### PR [#1599](https://github.com/danielmiessler/Fabric/pull/1599) by [ksylvan](https://github.com/ksylvan): Update file paths to reflect new data directory structure

- Updated file paths to reflect new data directory structure including patterns and strategies locations

### Direct commits

- Fixed broken image link

## v1.4.244 (2025-07-09)

### PR [#1598](https://github.com/danielmiessler/Fabric/pull/1598) by [jaredmontoya](https://github.com/jaredmontoya): flake: fixes and enhancements

- Nix:pkgs:fabric: use self reference
- Shell: rename command
- Update-mod: fix generation path
- Shell: fix typo

## v1.4.243 (2025-07-09)

### PR [#1597](https://github.com/danielmiessler/Fabric/pull/1597) by [ksylvan](https://github.com/ksylvan): CLI Refactoring: Modular Command Processing and Pattern Loading Improvements

- Refactor CLI to modularize command handling with specialized handlers for setup, configuration, listing, management, and extensions
- Improve patterns loader with migration support and better error handling
- Add tool processing for YouTube and web scraping functionality
- Enhance error handling and early returns in CLI to prevent panics
- Improve error handling and temporary file management in patterns loader with secure temporary directory creation

### Direct commits

- Nix:pkgs:fabric: use self reference
- Update-mod: fix generation path
- Shell: rename command

## v1.4.242 (2025-07-09)

### PR [#1596](https://github.com/danielmiessler/Fabric/pull/1596) by [ksylvan](https://github.com/ksylvan): Fix patterns zipping workflow

- Chore: update workflow paths to reflect directory structure change
- Modify trigger path to `data/patterns/**`
- Update `git diff` command to new path
- Change zip command to include `data/patterns/` directory

## v1.4.241 (2025-07-09)

### PR [#1595](https://github.com/danielmiessler/Fabric/pull/1595) by [ksylvan](https://github.com/ksylvan): Restructure project to align with standard Go layout

- Restructure project to align with standard Go layout by introducing `cmd` directory for binaries and moving packages to `internal` directory
- Consolidate patterns and strategies into new `data` directory and group auxiliary scripts into `scripts` directory
- Move documentation and images into `docs` directory and update all Go import paths to reflect new structure
- Rename `restapi` package to `server` for clarity and reorganize OAuth storage functionality into util package
- Add new patterns for content tagging and cognitive bias analysis including apply_ul_tags and t_check_dunning_kruger

### PR [#1594](https://github.com/danielmiessler/Fabric/pull/1594) by [amancioandre](https://github.com/amancioandre): Adds check Dunning-Kruger Telos self-evaluation pattern

- Add pattern telos check dunning kruger for cognitive bias self-evaluation

## v1.4.240 (2025-07-07)

### PR [#1593](https://github.com/danielmiessler/Fabric/pull/1593) by [ksylvan](https://github.com/ksylvan): Refactor: Generalize OAuth flow for improved token handling

- Refactor: replace hardcoded "claude" with configurable `authTokenIdentifier` parameter for improved flexibility
- Update `RunOAuthFlow` and `RefreshToken` functions to accept token identifier parameter instead of hardcoded values
- Add token refresh attempt before full OAuth flow to improve authentication efficiency
- Test: add comprehensive OAuth testing suite with 434 lines coverage including mock token server and PKCE validation
- Chore: refactor token path to use `authTokenIdentifier` for consistent token handling across the system

## v1.4.239 (2025-07-07)

### PR [#1592](https://github.com/danielmiessler/Fabric/pull/1592) by [ksylvan](https://github.com/ksylvan): Fix Streaming Error Handling in Chatter

- Fix: improve error handling in streaming chat functionality
- Add dedicated error channel for stream operations
- Refactor: use select to handle stream and error channels concurrently
- Feat: add test for Chatter's Send method error propagation
- Chore: enhance `Chatter.Send` method with proper goroutine synchronization

## v1.4.238 (2025-07-07)

### PR [#1591](https://github.com/danielmiessler/Fabric/pull/1591) by [ksylvan](https://github.com/ksylvan): Improved Anthropic Plugin Configuration Logic

- Add vendor configuration validation and OAuth auto-authentication
- Implement IsConfigured method for Anthropic client validation with automatic OAuth flow when no valid token
- Add token expiration checking with 5-minute buffer for improved reliability
- Extract vendor token identifier into named constant for better code maintainability
- Remove redundant Configure() call from IsConfigured method to improve performance

## v1.4.237 (2025-07-07)

### PR [#1590](https://github.com/danielmiessler/Fabric/pull/1590) by [ksylvan](https://github.com/ksylvan): Do not pass non-default TopP values

- Fix: add conditional check for TopP parameter in OpenAI client
- Add zero-value check before setting TopP parameter
- Prevent sending TopP when value is zero
- Apply fix to both chat completions method
- Apply fix to response parameters method

## v1.4.236 (2025-07-06)

### PR [#1587](https://github.com/danielmiessler/Fabric/pull/1587) by [ksylvan](https://github.com/ksylvan): Enhance bug report template

- Chore: enhance bug report template with detailed system info and installation method fields
- Add detailed instructions for bug reproduction steps
- Include operating system dropdown with specific architectures
- Add OS version textarea with command examples
- Create installation method dropdown with all options

## v1.4.235 (2025-07-06)

### PR [#1586](https://github.com/danielmiessler/Fabric/pull/1586) by [ksylvan](https://github.com/ksylvan): Fix to persist the CUSTOM_PATTERNS_DIRECTORY variable

- Fix: make custom patterns persist correctly

## v1.4.234 (2025-07-06)

### PR [#1581](https://github.com/danielmiessler/Fabric/pull/1581) by [ksylvan](https://github.com/ksylvan): Fix Custom Patterns Directory Creation Logic

- Chore: improve directory creation logic in `configure` method
- Add `fmt` package for logging errors
- Check directory existence before creating
- Log error without clearing directory value

## v1.4.233 (2025-07-06)

### PR [#1580](https://github.com/danielmiessler/Fabric/pull/1580) by [ksylvan](https://github.com/ksylvan): Alphabetical Pattern Sorting and Configuration Refactor

- Refactor: move custom patterns directory initialization to Configure method
- Add alphabetical sorting to pattern names retrieval
- Improve pattern listing with proper error handling
- Ensure custom patterns loaded after environment configuration

### PR [#1578](https://github.com/danielmiessler/Fabric/pull/1578) by [ksylvan](https://github.com/ksylvan): Document Custom Patterns Directory Support

- Add comprehensive custom patterns setup and usage guide

## v1.4.232 (2025-07-06)

### PR [#1577](https://github.com/danielmiessler/Fabric/pull/1577) by [ksylvan](https://github.com/ksylvan): Add Custom Patterns Directory Support

- Add custom patterns directory support via environment variable configuration
- Implement custom patterns plugin with registry integration and pattern precedence
- Override main patterns with custom directory patterns for enhanced flexibility
- Expand home directory paths in custom patterns config for better usability
- Add comprehensive test coverage for custom patterns functionality

## v1.4.231 (2025-07-05)

### PR [#1565](https://github.com/danielmiessler/Fabric/pull/1565) by [ksylvan](https://github.com/ksylvan): OAuth Authentication Support for Anthropic

- Feat: add OAuth authentication support for Anthropic Claude
- Implement PKCE OAuth flow with browser integration
- Add automatic OAuth token refresh when expired
- Implement persistent token storage using common OAuth storage
- Refactor: extract OAuth functionality from anthropic client to separate module

## v1.4.230 (2025-07-05)

### PR [#1575](https://github.com/danielmiessler/Fabric/pull/1575) by [ksylvan](https://github.com/ksylvan): Advanced image generation parameters for OpenAI models

- Add advanced image generation parameters for OpenAI models with four new CLI flags
- Implement validation for image parameter combinations with size, quality, compression, and background controls
- Add comprehensive test coverage for new image generation parameters
- Update shell completions to support new image options
- Enhance README with detailed image generation examples and fix PowerShell code block formatting issues

## v1.4.229 (2025-07-05)

### PR [#1574](https://github.com/danielmiessler/Fabric/pull/1574) by [ksylvan](https://github.com/ksylvan): Add Model Validation for Image Generation and Fix CLI Flag Mapping

- Add model validation for image generation support with new `supportsImageGeneration` function
- Implement model field in `BuildChatOptions` method for proper CLI flag mapping
- Refactor model validation logic by extracting supported models list to shared constant `ImageGenerationSupportedModels`
- Add comprehensive tests for model validation logic in `TestModelValidationLogic`
- Remove unused `mars-colony.png` file from repository

## v1.4.228 (2025-07-05)

### PR [#1573](https://github.com/danielmiessler/Fabric/pull/1573) by [ksylvan](https://github.com/ksylvan): Add Image File Validation and Dynamic Format Support

- Add image file path validation with extension checking
- Implement dynamic output format detection from file extensions
- Update BuildChatOptions method to return error for validation
- Add comprehensive test coverage for image file validation
- Upgrade YAML library from v2 to v3

### Direct commits

- Added tutorial as a tag

## v1.4.227 (2025-07-04)

### PR [#1572](https://github.com/danielmiessler/Fabric/pull/1572) by [ksylvan](https://github.com/ksylvan): Add Image Generation Support to Fabric

- Add image generation support with OpenAI image generation model and `--image-file` flag for saving generated images
- Implement web search tool for Anthropic and OpenAI models with search location parameter support
- Add comprehensive test coverage for image features and update documentation with image generation examples
- Support multiple image formats (PNG, JPG, JPEG, GIF, BMP) and image editing with attachment input files
- Refactor image generation constants for clarity and reuse with defined response type and tool type constants

### Direct commits

- Fixed ul tag applier and updated ul tag prompt
- Added the UL tags pattern

## v1.4.226 (2025-07-04)

### PR [#1569](https://github.com/danielmiessler/Fabric/pull/1569) by [ksylvan](https://github.com/ksylvan): OpenAI Plugin Now Supports Web Search Functionality

- Feat: add web search tool support for OpenAI models with citation formatting
- Enable web search tool for OpenAI models
- Add location parameter support for search results
- Extract and format citations from search responses
- Implement citation deduplication to avoid duplicates

## v1.4.225 (2025-07-04)

### PR [#1568](https://github.com/danielmiessler/Fabric/pull/1568) by [ksylvan](https://github.com/ksylvan): Runtime Web Search Control via Command-Line Flag

- Add web search tool support for Anthropic models with --search flag to enable web search functionality
- Add --search-location flag for timezone-based search results and pass search options through ChatOptions struct
- Implement web search tool in Anthropic client with formatted search citations and sources section
- Add comprehensive tests for search functionality and remove plugin-level web search configuration
- Refactor web search tool constants in anthropic plugin to improve code maintainability through constant extraction

### Direct commits

- Fix: sections as heading 1, typos
- Feat: adds pattern telos check dunning kruger

## v1.4.224 (2025-07-01)

### PR [#1564](https://github.com/danielmiessler/Fabric/pull/1564) by [ksylvan](https://github.com/ksylvan): Add code_review pattern and updates in Pattern_Descriptions

- Added comprehensive code review pattern with systematic analysis framework and principal engineer reviewer role
- Introduced new patterns for code review, alpha extraction, and server analysis (`review_code`, `extract_alpha`, `extract_mcp_servers`)
- Enhanced pattern extraction script with improved clarity, docstrings, and specific error handling
- Implemented graceful JSONDecodeError handling in `load_existing_file` function with warning messages
- Fixed typo in `analyze_bill_short` pattern description and improved formatting in pattern management README

## v1.4.223 (2025-07-01)

### PR [#1563](https://github.com/danielmiessler/Fabric/pull/1563) by [ksylvan](https://github.com/ksylvan): Fix Cross-Platform Compatibility in Release Workflow

- Chore: update GitHub Actions to use bash shell in release job
- Adjust repository_dispatch type spacing for consistency
- Use bash shell for creating release if absent

## v1.4.222 (2025-07-01)

### PR [#1559](https://github.com/danielmiessler/Fabric/pull/1559) by [ksylvan](https://github.com/ksylvan): OpenAI Plugin Migrates to New Responses API

- Migrate OpenAI plugin to use new responses API instead of chat completions
- Add chat completions API fallback for non-Responses API providers
- Fix channel close handling in OpenAI streaming methods to prevent potential leaks
- Extract common message conversion logic to reduce code duplication
- Add support for multi-content user messages including image URLs in chat completions

## v1.4.221 (2025-06-28)

### PR [#1556](https://github.com/danielmiessler/Fabric/pull/1556) by [ksylvan](https://github.com/ksylvan): feat: Migrate to official openai-go SDK

- Refactor: abstract chat message structs and migrate to official openai-go SDK
- Introduce local `chat` package for message abstraction
- Replace sashabaranov/go-openai with official openai-go SDK
- Update OpenAI, Azure, and Exolab plugins for new client
- Refactor all AI providers to use internal chat types

## v1.4.220 (2025-06-28)

### PR [#1555](https://github.com/danielmiessler/Fabric/pull/1555) by [ksylvan](https://github.com/ksylvan): fix: Race condition in GitHub actions release flow

- Chore: improve release creation to gracefully handle pre-existing tags.
- Check if a release exists before attempting creation.
- Suppress error output from `gh release view` command.
- Add an informative log when release already exists.

## v1.4.219 (2025-06-28)

### PR [#1553](https://github.com/danielmiessler/Fabric/pull/1553) by [ksylvan](https://github.com/ksylvan): docs: add DeepWiki badge and fix minor typos in README

- Add DeepWiki badge to README header
- Fix typo "chatbots" to "chat-bots"
- Correct "Perlexity" to "Perplexity"
- Fix "distro" to "Linux distribution"
- Add alt text to contributor images

### PR [#1552](https://github.com/danielmiessler/Fabric/pull/1552) by [nawarajshahi](https://github.com/nawarajshahi): Fix typos in README.md

- Fix typos on README.md

## v1.4.218 (2025-06-27)

### PR [#1550](https://github.com/danielmiessler/Fabric/pull/1550) by [ksylvan](https://github.com/ksylvan): Add Support for OpenAI Search and Research Model Variants

- Add support for new OpenAI search and research model variants
- Define new search preview model names and mini search preview variants
- Include deep research model support with June 2025 dated model versions
- Replace hardcoded check with slices.Contains for better array operations
- Support both prefix and exact model matching functionality

## v1.4.217 (2025-06-26)

### PR [#1546](https://github.com/danielmiessler/Fabric/pull/1546) by [ksylvan](https://github.com/ksylvan): New YouTube Transcript Endpoint Added to REST API

- Added dedicated YouTube transcript API endpoint with `/youtube/transcript` POST route
- Implemented YouTube handler for transcript requests with language and timestamp options
- Updated frontend to use new endpoint and removed chat endpoint dependency for transcripts
- Added proper validation for video vs playlist URLs
- Fixed endpoint calls from frontend

### Direct commits

- Added extract_mcp_servers pattern to identify MCP (Model Context Protocol) servers from content, including server names, features, capabilities, and usage examples

## v1.4.216 (2025-06-26)

### PR [#1545](https://github.com/danielmiessler/Fabric/pull/1545) by [ksylvan](https://github.com/ksylvan): Update Message Handling for Attachments and Multi-Modal content

- Allow combining user messages and attachments with patterns
- Enhance dryrun client to display multi-content user messages including image URLs
- Prevent duplicate user message when applying patterns while ensuring multi-part content is included
- Extract message and option formatting logic into reusable methods to reduce code duplication
- Add MultiContent support to chat message construction in raw mode with proper text and attachment combination

## v1.4.215 (2025-06-25)

### PR [#1543](https://github.com/danielmiessler/Fabric/pull/1543) by [ksylvan](https://github.com/ksylvan): fix: Revert multiline tags in generated json files

- Chore: reformat `pattern_descriptions.json` to improve readability
- Reformat JSON `tags` array to display on new lines
- Update `write_essay` pattern description for clarity
- Apply consistent formatting to both data files

## v1.4.214 (2025-06-25)

### PR [#1542](https://github.com/danielmiessler/Fabric/pull/1542) by [ksylvan](https://github.com/ksylvan): Add `write_essay_by_author` and update Pattern metadata

- Refactor ProviderMap for dynamic URL template handling with environment variables
- Add new pattern `write_essay_by_author` for stylistic writing with author variable usage
- Introduce `analyze_terraform_plan` pattern for infrastructure review
- Add `summarize_board_meeting` pattern for corporate notes
- Rename `write_essay` to `write_essay_pg` for Paul Graham style clarity

## v1.4.213 (2025-06-23)

### PR [#1538](https://github.com/danielmiessler/Fabric/pull/1538) by [andrewsjg](https://github.com/andrewsjg): Bug/bedrock region handling

- Updated hasAWSCredentials to also check for AWS_DEFAULT_REGION when access keys are configured in the environment
- Fixed bedrock region handling with corrected pointer reference and proper region value setting
- Refactored Bedrock client to improve error handling and add interface compliance
- Added AWS region validation logic and enhanced error handling with wrapped errors
- Improved resource cleanup in SendStream with nil checks for response parsing

## v1.4.212 (2025-06-23)

### PR [#1540](https://github.com/danielmiessler/Fabric/pull/1540) by [ksylvan](https://github.com/ksylvan): Add Langdock AI and enhance generic OpenAI compatible support

- Implement dynamic URL handling with environment variables for provider configuration
- Refactor ProviderMap to support URL templates with template variable parsing
- Extract and parse template variables from BaseURL with fallback to default values
- Add `os` and `strings` packages to imports for enhanced functionality
- Reorder providers for consistent key order in ProviderMap

### Direct commits

- Improve Bedrock client error handling with wrapped errors and AWS region validation
- Add ai.Vendor interface implementation check for better compliance
- Fix resource cleanup in SendStream with proper nil checks for response parsing
- Update AWS credentials checking to include AWS_DEFAULT_REGION environment variable
- Update paper analyzer functionality

## v1.4.211 (2025-06-19)

### PR [#1533](https://github.com/danielmiessler/Fabric/pull/1533) by [ksylvan](https://github.com/ksylvan): REST API and Web UI Now Support Dynamic Pattern Variables

- Added pattern variables support to REST API chat endpoint with Variables field in PromptRequest struct
- Implemented pattern variables UI in web interface with JSON textarea for variable input and dedicated Svelte store
- Created new `ApplyPattern` route for POST /patterns/:name/apply with `PatternApplyRequest` struct for request body parsing
- Refactored chat service to clean up message stream and pattern output methods with improved stream readability
- Merged query parameters with request body variables in `ApplyPattern` method using `StorageHandler` for pattern operations

## v1.4.210 (2025-06-18)

### PR [#1530](https://github.com/danielmiessler/Fabric/pull/1530) by [ksylvan](https://github.com/ksylvan): Add Citation Support to Perplexity Response

- Add citation support to Perplexity AI responses with automatic extraction from API responses
- Append citations section to response content formatted as numbered markdown list
- Handle citations in streaming responses while maintaining backward compatibility
- Store last response for citation access and add citations after stream completion

### Direct commits

- Update README.md with improved intro text describing Fabric's utility to most people

## v1.4.208 (2025-06-17)

### PR [#1527](https://github.com/danielmiessler/Fabric/pull/1527) by [ksylvan](https://github.com/ksylvan): Add Perplexity AI Provider with Token Limits Support

- Add Perplexity AI provider support with token limits and streaming capabilities
- Add `MaxTokens` field to `ChatOptions` struct for response control
- Integrate Perplexity client into core plugin registry initialization
- Implement stream handling in Perplexity client using sync.WaitGroup
- Update README with Perplexity AI support instructions and configuration examples

### PR [#1526](https://github.com/danielmiessler/Fabric/pull/1526) by [ConnorKirk](https://github.com/ConnorKirk): Check for AWS_PROFILE or AWS_ROLE_SESSION_NAME environment variables

- Check for AWS_PROFILE or AWS_ROLE_SESSION_NAME environment variables

## v1.4.207 (2025-06-17)

### PR [#1525](https://github.com/danielmiessler/Fabric/pull/1525) by [ksylvan](https://github.com/ksylvan): Refactor yt-dlp Transcript Logic and Fix Language Bug

- Refactored yt-dlp logic to reduce code duplication in YouTube plugin by extracting shared logic into tryMethodYtDlpInternal helper
- Added processVTTFileFunc parameter for flexible VTT processing and implemented language matching for 2-character language codes
- Improved transcript methods structure while maintaining existing functionality
- Updated extract insights functionality

## v1.4.206 (2025-06-16)

### PR [#1523](https://github.com/danielmiessler/Fabric/pull/1523) by [ksylvan](https://github.com/ksylvan): Conditional AWS Bedrock Plugin Initialization

- Add AWS credential detection for Bedrock client initialization
- Check for AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY environment variables
- Look for AWS shared credentials file with support for custom AWS_SHARED_CREDENTIALS_FILE path
- Only initialize Bedrock client if credentials exist to prevent AWS SDK credential search failures
- Updated prompt

## v1.4.205 (2025-06-16)

### PR [#1519](https://github.com/danielmiessler/Fabric/pull/1519) by [ConnorKirk](https://github.com/ConnorKirk): feat: Dynamically list AWS Bedrock models

- Dynamically fetch and list available foundation models and inference profiles

### PR [#1518](https://github.com/danielmiessler/Fabric/pull/1518) by [ksylvan](https://github.com/ksylvan): chore: remove duplicate/outdated patterns

- Chore: remove duplicate/outdated patterns

### Direct commits

- Updated markdown sanitizer
- Updated markdown cleaner

## v1.4.204 (2025-06-15)

### PR [#1517](https://github.com/danielmiessler/Fabric/pull/1517) by [ksylvan](https://github.com/ksylvan): Fix: Prevent race conditions in versioning workflow

- Ci: improve version update workflow to prevent race conditions
- Add concurrency control to prevent simultaneous runs
- Pull latest main branch changes before tagging
- Fetch all remote tags before calculating version

## v1.4.203 (2025-06-14)

### PR [#1512](https://github.com/danielmiessler/Fabric/pull/1512) by [ConnorKirk](https://github.com/ConnorKirk): feat:Add support for Amazon Bedrock

- Add Bedrock plugin for using Amazon Bedrock within fabric

### PR [#1513](https://github.com/danielmiessler/Fabric/pull/1513) by [marcas756](https://github.com/marcas756): feat: create mnemonic phrase pattern

- Add new pattern for generating mnemonic phrases from diceware words with user guide and system implementation details

### PR [#1516](https://github.com/danielmiessler/Fabric/pull/1516) by [ksylvan](https://github.com/ksylvan): Fix REST API pattern creation

- Add Save method to PatternsEntity for persisting patterns to filesystem
- Create pattern directory with proper permissions and write pattern content to system pattern file
- Add comprehensive test for Save functionality with directory creation and file contents verification
- Handle errors for directory and file operations

## v1.4.202 (2025-06-12)

### PR [#1510](https://github.com/danielmiessler/Fabric/pull/1510) by [ksylvan](https://github.com/ksylvan): Cross-Platform fix for Youtube Transcript extraction

- Replace hardcoded `/tmp` with `os.TempDir()` for cross-platform temporary directory handling
- Use `filepath.Join()` instead of string concatenation for proper path construction
- Remove Unix `find` command dependency and replace with native Go `filepath.Walk()` method
- Add new `findVTTFiles()` method to make VTT file discovery work on Windows
- Improve error handling for file operations while maintaining backward compatibility

## v1.4.201 (2025-06-12)

### PR [#1503](https://github.com/danielmiessler/Fabric/pull/1503) by [dependabot[bot]](https://github.com/apps/dependabot): chore(deps): bump brace-expansion from 1.1.11 to 1.1.12 in /web in the npm_and_yarn group across 1 directory

- Updated brace-expansion dependency from version 1.1.11 to 1.1.12 in the web directory

### PR [#1508](https://github.com/danielmiessler/Fabric/pull/1508) by [ksylvan](https://github.com/ksylvan): feat: cleanup after `yt-dlp` addition

- Updated README documentation to include yt-dlp requirement for transcripts
- Improved error messages to be clearer and more actionable

## v1.4.200 (2025-06-11)

### PR [#1507](https://github.com/danielmiessler/Fabric/pull/1507) by [ksylvan](https://github.com/ksylvan): Refactor: No more web scraping, just use yt-dlp

- Refactor: replace web scraping with yt-dlp for YouTube transcript extraction
- Remove unreliable YouTube API scraping methods
- Add yt-dlp integration for transcript extraction
- Implement VTT subtitle parsing functionality
- Add timestamp preservation for transcripts

## v1.4.199 (2025-06-11)

### PR [#1506](https://github.com/danielmiessler/Fabric/pull/1506) by [eugeis](https://github.com/eugeis): fix: fix web search tool location

- Fix: fix web search tool location

## v1.4.198 (2025-06-11)

### PR [#1504](https://github.com/danielmiessler/Fabric/pull/1504) by [marcas756](https://github.com/marcas756): fix: Add configurable HTTP timeout for Ollama client

- Fix: Add configurable HTTP timeout for Ollama client with default value set to 20 minutes

## v1.4.197 (2025-06-11)

### PR [#1502](https://github.com/danielmiessler/Fabric/pull/1502) by [eugeis](https://github.com/eugeis): Feat/antropic tool

- Feat: search tool working
- Feat: search tool result collection

### PR [#1499](https://github.com/danielmiessler/Fabric/pull/1499) by [noamsiegel](https://github.com/noamsiegel): feat: Enhance the PRD Generator's identity and purpose

- Feat: Enhance the PRD Generator's identity and purpose with expanded role definition and structured output format
- Add comprehensive PRD sections including Overview, Objectives, Target Audience, Features, User Stories, and Success Metrics
- Provide detailed instructions for Markdown formatting with labeled sections, bullet points, and priority highlighting

### PR [#1497](https://github.com/danielmiessler/Fabric/pull/1497) by [ksylvan](https://github.com/ksylvan): feat: add Terraform plan analyzer pattern for infrastructure changes

- Feat: add Terraform plan analyzer pattern for infrastructure change assessment
- Create expert plan analyzer role with focus on security, cost, and compliance evaluation
- Include structured output format with 20-word summaries, critical changes list, and key takeaways section

### Direct commits

- Fix: Add configurable HTTP timeout for Ollama client with default 20-minute duration
- Chore(deps): bump brace-expansion from 1.1.11 to 1.1.12 in npm_and_yarn group

## v1.4.196 (2025-06-07)

### PR [#1495](https://github.com/danielmiessler/Fabric/pull/1495) by [ksylvan](https://github.com/ksylvan): Add AIML provider configuration

- Add AIML provider to OpenAI compatible providers configuration
- Set AIML base URL to api.aimlapi.com/v1 and expand supported providers list
- Enable AIML API integration support

### Direct commits

- Add simpler paper analyzer functionality
- Update output formatting across multiple components

## v1.4.195 (2025-05-24)

### PR [#1487](https://github.com/danielmiessler/Fabric/pull/1487) by [ksylvan](https://github.com/ksylvan): Dependency Updates and PDF Worker Refactoring

- Feat: upgrade PDF.js to v4.2 and refactor worker initialization
- Add `.browserslistrc` to define target browser versions
- Upgrade `pdfjs-dist` dependency from v2.16 to v4.2.67
- Upgrade `nanoid` dependency from v4.0.2 to v5.0.9
- Introduce `pdf-config.ts` for centralized PDF.js worker setup

## v1.4.194 (2025-05-24)

### PR [#1485](https://github.com/danielmiessler/Fabric/pull/1485) by [ksylvan](https://github.com/ksylvan): Web UI: Centralize Environment Configuration and Make Fabric Base URL Configurable

- Feat: add centralized environment configuration for Fabric base URL
- Create environment config module for URL handling
- Add getFabricBaseUrl() function with server/client support
- Add getFabricApiUrl() helper for API endpoints
- Configure Vite to inject FABRIC_BASE_URL client-side

## v1.4.193 (2025-05-24)

### PR [#1484](https://github.com/danielmiessler/Fabric/pull/1484) by [ksylvan](https://github.com/ksylvan): Web UI update all packages, reorganize docs, add install scripts

- Reorganize web documentation and add installation scripts
- Update all package dependencies to latest versions
- Add PDF-to-Markdown installation steps to README
- Move legacy documentation files to web/legacy/
- Add convenience scripts for npm and pnpm installation

### PR [#1481](https://github.com/danielmiessler/Fabric/pull/1481) by [skibum1869](https://github.com/skibum1869): Add board meeting summary pattern template

- Add board meeting summary pattern template
- Update meeting summary template with word count requirement
- Add minimum word count for context section in board summary

### Direct commits

- Add centralized environment configuration for Fabric base URL
- Create environment config module for URL handling with server/client support
- Configure Vite to inject FABRIC_BASE_URL client-side
- Update proxy targets to use environment variable
- Add TypeScript definitions for window config

## v1.4.192 (2025-05-23)

### PR [#1480](https://github.com/danielmiessler/Fabric/pull/1480) by [ksylvan](https://github.com/ksylvan): Automatic setting of "raw mode" for some models

- Added NeedsRawMode method to AI vendor interface to support model-specific raw mode detection
- Implemented automatic raw mode detection for specific AI models including Ollama llama2/llama3 and OpenAI o1/o3/o4 models
- Enhanced vendor interface with NeedsRawMode implementation across all AI clients
- Added model-specific raw mode detection logic with prefix matching capabilities
- Enabled automatic raw mode activation when vendor requirements are detected

## v1.4.191 (2025-05-22)

### PR [#1478](https://github.com/danielmiessler/Fabric/pull/1478) by [ksylvan](https://github.com/ksylvan): Claude 4 Integration and README Updates

- Add support for Anthropic Claude 4 models and update SDK to v1.2.0
- Upgrade `anthropic-sdk-go` dependency to version `v1.2.0`
- Integrate new Anthropic Claude 4 Opus and Sonnet models
- Remove deprecated Claude 2.0 and 2.1 models from list
- Adjust model type casting for `anthropic-sdk-go v1.2.0` compatibility

## v1.4.190 (2025-05-20)

### PR [#1475](https://github.com/danielmiessler/Fabric/pull/1475) by [ksylvan](https://github.com/ksylvan): refactor: improve raw mode handling in BuildSession

- Refactor: improve raw mode handling in BuildSession
- Fix system message handling with patterns in raw mode
- Prevent duplicate inputs when using patterns
- Add conditional logic for pattern vs non-pattern scenarios
- Simplify message construction with clearer variable names

## v1.4.189 (2025-05-19)

### PR [#1473](https://github.com/danielmiessler/Fabric/pull/1473) by [roumy](https://github.com/roumy): add authentification for ollama instance

- Add authentification for ollama instance

## v1.4.188 (2025-05-19)

### PR [#1474](https://github.com/danielmiessler/Fabric/pull/1474) by [ksylvan](https://github.com/ksylvan): feat: update `BuildSession` to handle message appending logic

- Refactor message handling for raw mode and Anthropic client with improved logic
- Add proper handling for empty message arrays and user/assistant message alternation
- Implement safeguards for message sequence validation and preserve system messages
- Fix pattern-based message handling in non-raw mode with better normalization

### PR [#1467](https://github.com/danielmiessler/Fabric/pull/1467) by [joshuafuller](https://github.com/joshuafuller): Typos, spelling, grammar and other minor updates

- Fix spelling and grammar issues across documentation including pattern management guide, PR notes, and web README

### PR [#1468](https://github.com/danielmiessler/Fabric/pull/1468) by [NavNab](https://github.com/NavNab): Refactor content structure in create_hormozi_offer system.md for clarity and readability

- Improve formatting and content structure in system.md for better flow and readability
- Consolidate repetitive sentences and enhance overall text coherence with consistent bullet points

### Direct commits

- Add authentication for Ollama instance

## v1.4.187 (2025-05-10)

### PR [#1463](https://github.com/danielmiessler/Fabric/pull/1463) by [CodeCorrupt](https://github.com/CodeCorrupt): Add completion to the build output for Nix

- Add completion files to the build output for Nix

## v1.4.186 (2025-05-06)

### PR [#1459](https://github.com/danielmiessler/Fabric/pull/1459) by [ksylvan](https://github.com/ksylvan): chore: Repository cleanup and .gitignore Update

- Add `coverage.out` to `.gitignore` for ignoring coverage output
- Remove `Alma.md` documentation file from the repository
- Delete `rate_ai_result.txt` stitch script from `stitches` folder
- Remove `readme.md` for `rate_ai_result` stitch documentation

## v1.4.185 (2025-04-28)

### PR [#1453](https://github.com/danielmiessler/Fabric/pull/1453) by [ksylvan](https://github.com/ksylvan): Fix for default model setting

- Refactor: introduce `getSortedGroupsItems` for consistent sorting logic
- Add `getSortedGroupsItems` to centralize sorting logic
- Sort groups and items alphabetically, case-insensitive
- Replace inline sorting in `Print` with new method
- Update `GetGroupAndItemByItemNumber` to use sorted data

## v1.4.184 (2025-04-25)

### PR [#1447](https://github.com/danielmiessler/Fabric/pull/1447) by [ksylvan](https://github.com/ksylvan): More shell completion scripts: Zsh, Bash, and Fish

- Add shell completion support for three major shells (Zsh, Bash, and Fish)
- Create standardized completion scripts in completions/ directory
- Add --shell-complete-list flag for machine-readable output
- Update Print() methods to support plain output format
- Replace old fish completion script with improved version

## v1.4.183 (2025-04-23)

### PR [#1431](https://github.com/danielmiessler/Fabric/pull/1431) by [KenMacD](https://github.com/KenMacD): Add a completion script for fish

- Add a completion script for fish

## v1.4.182 (2025-04-23)

### PR [#1441](https://github.com/danielmiessler/Fabric/pull/1441) by [ksylvan](https://github.com/ksylvan): Update go toolchain and go module packages to latest versions

- Updated Go version to 1.24.2 across Dockerfile, Nix configurations, and Go modules
- Refreshed Go module dependencies and updated go.mod and go.sum files
- Updated Nix flake lock file inputs and configured Nix environment for Go 1.24
- Centralized Go version definition by creating `getGoVersion` function in flake.nix for consistent version management
- Fixed "nix flake check" errors and removed redundant Go version definitions

## v1.4.181 (2025-04-22)

### PR [#1433](https://github.com/danielmiessler/Fabric/pull/1433) by [ksylvan](https://github.com/ksylvan): chore: update Anthropic SDK to v0.2.0-beta.3 and migrate to V2 API

- Upgrade Anthropic SDK from alpha.11 to beta.3
- Update API endpoint from v1 to v2
- Replace anthropic.F() with direct assignment for required parameters
- Replace anthropic.F() with anthropic.Opt() for optional parameters
- Simplify event delta handling in streaming responses

## v1.4.180 (2025-04-22)

### PR [#1435](https://github.com/danielmiessler/Fabric/pull/1435) by [ksylvan](https://github.com/ksylvan): chore: Fix user input handling when using raw mode and `--strategy` flag

- Fixed user input handling when using raw mode and `--strategy` flag by unifying raw mode message handling and preserving environment variables in extension executor
- Refactored BuildSession raw mode to prepend system to user content and ensure raw mode messages always have User role
- Improved session handling by appending systemMessage separately in non-raw mode sessions and storing original command environment before context-based execution
- Added comments clarifying raw vs non-raw handling behavior for better code maintainability

### Direct commits

- Updated Anthropic SDK to v0.2.0-beta.3 and migrated to V2 API, including endpoint changes from v1 to v2 and replacement of anthropic.F() with direct assignment and anthropic.Opt() for optional parameters

## v1.4.179 (2025-04-21)

### PR [#1432](https://github.com/danielmiessler/Fabric/pull/1432) by [ksylvan](https://github.com/ksylvan): chore: fix fabric setup mess-up introduced by sorting lists (tools and models)

- Chore: alphabetize the order of plugin tools
- Chore: sort AI models alphabetically for consistent listing
- Import `sort` and `strings` packages for sorting functionality
- Sort retrieved AI model names alphabetically, ignoring case
- Add a completion script for fish

## v1.4.178 (2025-04-21)

### PR [#1427](https://github.com/danielmiessler/Fabric/pull/1427) by [ksylvan](https://github.com/ksylvan): Refactor OpenAI-compatible AI providers and add `--listvendors` flag

- Add `--listvendors` command to list all available AI vendors
- Refactor OpenAI-compatible providers into a unified configuration system
- Remove individual vendor packages for streamlined management
- Add sorting functionality for consistent vendor listing output
- Update documentation to include new `--listvendors` option

## v1.4.177 (2025-04-21)

### PR [#1428](https://github.com/danielmiessler/Fabric/pull/1428) by [ksylvan](https://github.com/ksylvan): feat: Alphabetical case-insensitive sorting for groups and items

- Added alphabetical case-insensitive sorting for groups and items in Print method
- Imported `sort` and `strings` packages to enable sorting functionality
- Implemented stable sorting by creating copies of groups and items before sorting
- Enhanced display organization by sorting both groups and their contained items alphabetically
- Improved user experience through consistent case-insensitive alphabetical ordering

## v1.4.176 (2025-04-21)

### PR [#1429](https://github.com/danielmiessler/Fabric/pull/1429) by [ksylvan](https://github.com/ksylvan): feat: enhance StrategyMeta with Prompt field and dynamic naming

- Add `Prompt` field to `StrategyMeta` struct for storing JSON prompt data
- Implement dynamic strategy naming by deriving names from filenames using `strings.TrimSuffix`
- Include `strings` package for enhanced filename processing capabilities

### Direct commits

- Add alphabetical sorting to groups and items in Print method with case-insensitive ordering
- Introduce `--listvendors` command to display all available AI vendors with sorted output
- Refactor OpenAI-compatible providers into unified configuration and remove individual vendor packages
- Import `sort` and `strings` packages to enable sorting functionality across the application
- Update documentation to include the new `--listvendors` option for improved user guidance

## v1.4.175 (2025-04-19)

### PR [#1418](https://github.com/danielmiessler/Fabric/pull/1418) by [dependabot[bot]](https://github.com/apps/dependabot): chore(deps): bump golang.org/x/net from 0.36.0 to 0.38.0 in the go_modules group across 1 directory

- Updated golang.org/x/net dependency from version 0.36.0 to 0.38.0

## v1.4.174 (2025-04-19)

### PR [#1425](https://github.com/danielmiessler/Fabric/pull/1425) by [ksylvan](https://github.com/ksylvan): feat: add Cerebras AI plugin to plugin registry

- Add Cerebras AI plugin to plugin registry
- Introduce Cerebras AI plugin import in plugin registry
- Register Cerebras client in the NewPluginRegistry function

## v1.4.173 (2025-04-18)

### PR [#1420](https://github.com/danielmiessler/Fabric/pull/1420) by [sherif-fanous](https://github.com/sherif-fanous): Fix error in deleting patterns due to non empty directory

- Fix error in deleting patterns due to non empty directory

### PR [#1421](https://github.com/danielmiessler/Fabric/pull/1421) by [ksylvan](https://github.com/ksylvan): feat: add Atom-of-Thought (AoT) strategy and prompt definition

- Add new Atom-of-Thought (AoT) strategy and prompt definition
- Add new aot.json for Atom-of-Thought (AoT) prompting
- Define AoT strategy description and detailed prompt instructions
- Update strategies.json to include AoT in available strategies list
- Ensure AoT strategy appears alongside CoD, CoT, and LTM options

### Direct commits

- Bump golang.org/x/net from 0.36.0 to 0.38.0

## v1.4.172 (2025-04-16)

### PR [#1415](https://github.com/danielmiessler/Fabric/pull/1415) by [ksylvan](https://github.com/ksylvan): feat: add Grok AI provider support

- Add Grok AI provider support to integrate with the Fabric system for AI model interactions
- Add Grok AI client to the plugin registry
- Include Grok AI API key in REST API configuration endpoints
- Update README with documentation about Grok integration

### PR [#1411](https://github.com/danielmiessler/Fabric/pull/1411) by [ksylvan](https://github.com/ksylvan): docs: add contributors section to README with contrib.rocks image

- Add contributors section to README with visual representation using contrib.rocks image

## v1.4.171 (2025-04-15)

### PR [#1407](https://github.com/danielmiessler/Fabric/pull/1407) by [sherif-fanous](https://github.com/sherif-fanous): Update Dockerfile so that Go image version matches go.mod version

- Bump golang version to match go.mod

### Direct commits

- Update README.md

## v1.4.170 (2025-04-13)

### PR [#1406](https://github.com/danielmiessler/Fabric/pull/1406) by [jmd1010](https://github.com/jmd1010): Fix chat history LLM response sequence in ChatInput.svelte

- Fix chat history LLM response sequence in ChatInput.svelte
- Finalize WEB UI V2 loose ends fixes
- Update pattern_descriptions.json

### Direct commits

- Bump golang version to match go.mod

## v1.4.169 (2025-04-11)

### PR [#1403](https://github.com/danielmiessler/Fabric/pull/1403) by [jmd1010](https://github.com/jmd1010): Strategy flag enhancement - Web UI implementation

- Integrate in web ui the strategy flag enhancement first developed in fabric cli
- Update strategies.json

### Direct commits

- Added excalidraw pattern
- Added bill analyzer
- Shorter version of analyze bill
- Updated ed

## v1.4.168 (2025-04-02)

### PR [#1399](https://github.com/danielmiessler/Fabric/pull/1399) by [HaroldFinchIFT](https://github.com/HaroldFinchIFT): feat: add simple optional api key management for protect routes in --serve mode

- Added optional API key management for protecting routes in --serve mode
- Fixed formatting issues
- Refactored API key middleware based on code review feedback

## v1.4.167 (2025-03-31)

### PR [#1397](https://github.com/danielmiessler/Fabric/pull/1397) by [HaroldFinchIFT](https://github.com/HaroldFinchIFT): feat: add it lang to the chat drop down menu lang in web gui

- Feat: add it lang to the chat drop down menu lang in web gui

## v1.4.166 (2025-03-29)

### PR [#1392](https://github.com/danielmiessler/Fabric/pull/1392) by [ksylvan](https://github.com/ksylvan): chore: enhance argument validation in `code_helper` tool

- Refactor: streamline code_helper CLI interface and require explicit instructions
- Require exactly two arguments: directory and instructions
- Remove dedicated help flag, use flag.Usage instead
- Improve directory validation to check if it's a directory
- Inline pattern parsing, removing separate function

### PR [#1390](https://github.com/danielmiessler/Fabric/pull/1390) by [PatrickCLee](https://github.com/PatrickCLee): docs: improve README link

- Fix broken what-and-why link reference

## v1.4.165 (2025-03-26)

### PR [#1389](https://github.com/danielmiessler/Fabric/pull/1389) by [ksylvan](https://github.com/ksylvan): Create Coding Feature

- Feat: add `fabric_code` tool and `create_coding_feature` pattern allowing Fabric to modify existing codebases
- Add file management system for AI-driven code changes with secure file application mechanism
- Fix: improve JSON parsing in ParseFileChanges to handle invalid escape sequences and control characters
- Refactor: rename `fabric_code` tool to `code_helper` for clarity and update all documentation references
- Update chatter to process AI file changes and improve create_coding_feature pattern documentation

### Direct commits

- Docs: improve README link by fixing broken what-and-why link reference

## v1.4.164 (2025-03-22)

### PR [#1380](https://github.com/danielmiessler/Fabric/pull/1380) by [jmd1010](https://github.com/jmd1010): Add flex windows sizing to web interface + raw text input fix

- Add flex windows sizing to web interface
- Fixed processing message not stopping after pattern output completion

### PR [#1379](https://github.com/danielmiessler/Fabric/pull/1379) by [guilhermechapiewski](https://github.com/guilhermechapiewski): Fix typo on fallacies instruction

- Fix typo on fallacies instruction

### PR [#1382](https://github.com/danielmiessler/Fabric/pull/1382) by [ksylvan](https://github.com/ksylvan): docs: improve README formatting and fix some broken links

- Improve README formatting and add clipboard support section
- Fix broken installation link reference and environment variables link
- Improve code block formatting with indentation and clarify package manager alias requirements

### PR [#1376](https://github.com/danielmiessler/Fabric/pull/1376) by [vaygr](https://github.com/vaygr): Add installation instructions for OS package managers

- Add installation instructions for OS package managers

### Direct commits

- Added find_female_life_partner pattern

## v1.4.163 (2025-03-19)

### PR [#1362](https://github.com/danielmiessler/Fabric/pull/1362) by [dependabot[bot]](https://github.com/apps/dependabot): Bump golang.org/x/net from 0.35.0 to 0.36.0 in the go_modules group across 1 directory

- Bump golang.org/x/net from 0.35.0 to 0.36.0 in the go_modules group

### PR [#1372](https://github.com/danielmiessler/Fabric/pull/1372) by [rube-de](https://github.com/rube-de): fix: set percentEncoded to false

- Fix: set percentEncoded to false to prevent YouTube link encoding errors

### PR [#1373](https://github.com/danielmiessler/Fabric/pull/1373) by [ksylvan](https://github.com/ksylvan): Remove unnecessary `system.md` file at top level

- Remove redundant system.md file at top level of the fabric repository

## v1.4.162 (2025-03-19)

### PR [#1374](https://github.com/danielmiessler/Fabric/pull/1374) by [ksylvan](https://github.com/ksylvan): Fix Default Model Change Functionality

- Fix: improve error handling in ChangeDefaultModel flow and save environment file
- Add early return on setup error and save environment file after successful setup
- Maintain proper error propagation

### Direct commits

- Chore: Remove redundant file system.md at top level
- Fix: set percentEncoded to false to prevent YouTube link encoding errors that break fabric functionality

## v1.4.161 (2025-03-17)

### PR [#1363](https://github.com/danielmiessler/Fabric/pull/1363) by [garkpit](https://github.com/garkpit): clipboard operations now work on Mac and PC

- Clipboard operations now work on Mac and PC

## v1.4.160 (2025-03-17)

### PR [#1368](https://github.com/danielmiessler/Fabric/pull/1368) by [vaygr](https://github.com/vaygr): Standardize sections for no repeat guidelines

- Standardize sections for no repeat guidelines

### Direct commits

- Moved system file to proper directory
- Added activity extractor

## v1.4.159 (2025-03-16)

### Direct commits

- Added flashcard generator.

## v1.4.158 (2025-03-16)

### PR [#1367](https://github.com/danielmiessler/Fabric/pull/1367) by [ksylvan](https://github.com/ksylvan): Remove Generic Type Parameters from StorageHandler Initialization

- Refactor: remove generic type parameters from NewStorageHandler calls
- Remove explicit type parameters from StorageHandler initialization
- Update contexts handler constructor implementation
- Update patterns handler constructor implementation
- Update sessions handler constructor implementation

## v1.4.157 (2025-03-16)

### PR [#1365](https://github.com/danielmiessler/Fabric/pull/1365) by [ksylvan](https://github.com/ksylvan): Implement Prompt Strategies in Fabric

- Add prompt strategies like Chain of Thought (CoT) with `--strategy` flag for strategy selection
- Implement `--liststrategies` command to view available strategies and support applying strategies to system prompts
- Improve README with platform-specific installation instructions and fix web interface documentation link
- Refactor git operations with new githelper package and improve error handling in session management
- Fix YouTube configuration check and handling of the installed strategies directory

### Direct commits

- Clipboard operations now work on Mac and PC
- Bump golang.org/x/net from 0.35.0 to 0.36.0 in the go_modules group

## v1.4.156 (2025-03-11)

### PR [#1356](https://github.com/danielmiessler/Fabric/pull/1356) by [ksylvan](https://github.com/ksylvan): chore: add .vscode to `.gitignore` and fix typos and markdown linting  in `Alma.md`

- Add .vscode to `.gitignore` and fix typos and markdown linting in `Alma.md`

### PR [#1352](https://github.com/danielmiessler/Fabric/pull/1352) by [matmilbury](https://github.com/matmilbury): pattern_explanations.md: fix typo

- Fix typo in pattern_explanations.md

### PR [#1354](https://github.com/danielmiessler/Fabric/pull/1354) by [jmd1010](https://github.com/jmd1010): Fix Chat history window scrolling behavior

- Fix chat history window sizing
- Update Web V2 Install Guide with improved instructions

## v1.4.155 (2025-03-09)

### PR [#1350](https://github.com/danielmiessler/Fabric/pull/1350) by [jmd1010](https://github.com/jmd1010): Implement Pattern Tile search functionality

- Implement Pattern Tile search functionality
- Implement  column resize functionnality

## v1.4.154 (2025-03-09)

### PR [#1349](https://github.com/danielmiessler/Fabric/pull/1349) by [ksylvan](https://github.com/ksylvan): Fix: v1.4.153 does not compile because of extra version declaration

- Chore: remove unnecessary `version` variable from `main.go`
- Fix: update Azure client API version access path in tests

### Direct commits

- Implement column resize functionality
- Implement Pattern Tile search functionality

## v1.4.153 (2025-03-08)

### PR [#1348](https://github.com/danielmiessler/Fabric/pull/1348) by [liyuankui](https://github.com/liyuankui): feat: Add LiteLLM AI plugin support with local endpoint configuration

- Feat: Add LiteLLM AI plugin support with local endpoint configuration

## v1.4.152 (2025-03-07)

### Direct commits

- Fix: Fix pipe handling

## v1.4.151 (2025-03-07)

### PR [#1339](https://github.com/danielmiessler/Fabric/pull/1339) by [Eckii24](https://github.com/Eckii24): Feature/add azure api version

- Update azure.go
- Update azure_test.go
- Update openai.go

## v1.4.150 (2025-03-07)

### PR [#1343](https://github.com/danielmiessler/Fabric/pull/1343) by [jmd1010](https://github.com/jmd1010): Rename input.svelte to Input.svelte for proper component naming convention

- Rename input.svelte to Input.svelte for proper component naming convention

## v1.4.149 (2025-03-05)

### PR [#1340](https://github.com/danielmiessler/Fabric/pull/1340) by [ksylvan](https://github.com/ksylvan): Fix for youtube live links plus new youtube_summary pattern

- Update YouTube regex to support live URLs and add timestamped transcript functionality
- Add argument validation to yt command for usage errors and enable -t flag for transcript with timestamps
- Refactor PowerShell yt function with parameter switch and update README for dynamic transcript selection
- Document youtube_summary feature in pattern explanations and introduce new youtube_summary pattern
- Update version

### PR [#1338](https://github.com/danielmiessler/Fabric/pull/1338) by [jmd1010](https://github.com/jmd1010): Update Web V2 Install Guide layout

- Update Web V2 Install Guide layout with improved formatting and structure

### PR [#1330](https://github.com/danielmiessler/Fabric/pull/1330) by [jmd1010](https://github.com/jmd1010): Fixed ALL CAP DIR as requested and processed minor updates to documentation

- Reorganize documentation with consistent directory naming and updated installation guides

### PR [#1333](https://github.com/danielmiessler/Fabric/pull/1333) by [asasidh](https://github.com/asasidh): Update QUOTES section to include speaker names for clarity

- Update QUOTES section to include speaker names for improved clarity

### Direct commits

- Update Azure and OpenAI Go modules with bug fixes and improvements

## v1.4.148 (2025-03-03)

- Fix: Rework LM Studio plugin
- Update QUOTES section to include speaker names for clarity
- Update Web V2 Install Guide with improved instructions V2
- Update Web V2 Install Guide with improved instructions
- Reorganize documentation with consistent directory naming and updated guides

## v1.4.147 (2025-02-28)

### PR [#1326](https://github.com/danielmiessler/Fabric/pull/1326) by [pavdmyt](https://github.com/pavdmyt): fix: continue fetching models even if some vendors fail

- Fix: continue fetching models even if some vendors fail by removing cancellation of remaining goroutines when a vendor collection fails
- Ensure other vendor collections continue even if one fails
- Fix listing models via `fabric -L` and using non-default models via `fabric -m custom_model` when localhost models are not listening

### PR [#1329](https://github.com/danielmiessler/Fabric/pull/1329) by [jmd1010](https://github.com/jmd1010): Svelte Web V2 Installation Guide

- Add Web V2 Installation Guide
- Update install guide with Plain Text instructions

## v1.4.146 (2025-02-27)

### PR [#1319](https://github.com/danielmiessler/Fabric/pull/1319) by [jmd1010](https://github.com/jmd1010): Enhancement: PDF to Markdown Conversion Functionality to the Web Svelte Chat Interface

- Add PDF to Markdown conversion functionality to the web svelte chat interface
- Add PDF to Markdown integration documentation
- Add Svelte implementation files for PDF integration
- Update README files directory structure and naming convention
- Add required UI image assets for feature implementation

## v1.4.145 (2025-02-26)

### PR [#1324](https://github.com/danielmiessler/Fabric/pull/1324) by [jaredmontoya](https://github.com/jaredmontoya): flake: fix/update and enhance

- Flake: fix/update

## v1.4.144 (2025-02-26)

### Direct commits

- Upgrade upload artifacts to v4

## v1.4.143 (2025-02-26)

### PR [#1264](https://github.com/danielmiessler/Fabric/pull/1264) by [eugeis](https://github.com/eugeis): feat: implement support for exolab

- Feat: implement support for <https://github.com/exo-explore/exo>
- Merge branch 'main' into feat/exolab

## v1.4.142 (2025-02-25)

### Direct commits

- Fix: build problems

## v1.4.141 (2025-02-25)

### PR [#1260](https://github.com/danielmiessler/Fabric/pull/1260) by [bluPhy](https://github.com/bluPhy): Fixing typo

- Typos correction
- Update version to v1.4.80 and commit

## v1.4.140 (2025-02-25)

### PR [#1313](https://github.com/danielmiessler/Fabric/pull/1313) by [cx-ken-swain](https://github.com/cx-ken-swain): Updated ollama.go to fix a couple of potential DoS issues

- Updated ollama.go to fix security issues and resolve potential DoS vulnerabilities
- Resolved additional medium severity vulnerabilities in the codebase
- Updated application version and committed changes
- Cleaned up version-related files including pkgs/fabric/version.nix and version.go

## v1.4.139 (2025-02-25)

### PR [#1321](https://github.com/danielmiessler/Fabric/pull/1321) by [jmd1010](https://github.com/jmd1010): Update demo video link in PR-1309 documentation

- Update demo video link in PR-1284 documentation

### Direct commits

- Add complete PDF to Markdown documentation
- Add Svelte implementation files for PDF integration
- Add PDF to Markdown integration documentation
- Add PDF to Markdown conversion functionality to the web svelte chat interface
- Update version to v..1 and commit

## v1.4.138 (2025-02-24)

### PR [#1317](https://github.com/danielmiessler/Fabric/pull/1317) by [ksylvan](https://github.com/ksylvan): chore: update Anthropic SDK and add Claude 3.7 Sonnet model support

- Updated anthropic-sdk-go from v0.2.0-alpha.4 to v0.2.0-alpha.11
- Added Claude 3.7 Sonnet models to available model list
- Added ModelClaude3_7SonnetLatest to model options
- Added ModelClaude3_7Sonnet20250219 to model options
- Removed ModelClaude_Instant_1_2 from available models

## v1.4.80 (2025-02-24)

### Direct commits

- Feat: impl. multi-model / attachments, images

## v1.4.79 (2025-02-24)

### PR [#1257](https://github.com/danielmiessler/Fabric/pull/1257) by [jessefmoore](https://github.com/jessefmoore): Create analyze_threat_report_cmds

- Create system.md pattern to extract commands from videos and threat reports for pentesters, red teams, and threat hunters to simulate threat actors

### PR [#1256](https://github.com/danielmiessler/Fabric/pull/1256) by [JOduMonT](https://github.com/JOduMonT): Update README.md

- Update README.md with Windows Command improvements and syntax enhancements for easier copy-paste functionality

### PR [#1247](https://github.com/danielmiessler/Fabric/pull/1247) by [kevnk](https://github.com/kevnk): Update suggest_pattern: refine summaries and add recently added patterns

- Update summaries and add recently added patterns to suggest_pattern

### PR [#1252](https://github.com/danielmiessler/Fabric/pull/1252) by [jeffmcjunkin](https://github.com/jeffmcjunkin): Update README.md: Add PowerShell aliases

- Add PowerShell aliases to README.md

### PR [#1253](https://github.com/danielmiessler/Fabric/pull/1253) by [abassel](https://github.com/abassel): Fixed few typos that I could find

- Fixed multiple typos throughout the codebase

## v1.4.137 (2025-02-24)

### PR [#1296](https://github.com/danielmiessler/Fabric/pull/1296) by [dependabot[bot]](https://github.com/apps/dependabot): Bump github.com/go-git/go-git/v5 from 5.12.0 to 5.13.0 in the go_modules group across 1 directory

- Updated github.com/go-git/go-git/v5 dependency from version 5.12.0 to 5.13.0

## v1.4.136 (2025-02-24)

- Update to upload-artifact@v4 because upload-artifact@v3 is deprecated
- Merge branch 'danielmiessler:main' into main
- Updated anthropic-sdk-go from v0.2.0-alpha.4 to v0.2.0-alpha.11
- Added Claude 3.7 Sonnet models to available model list
- Removed ModelClaude_Instant_1_2 from available models

## v1.4.135 (2025-02-24)

### PR [#1309](https://github.com/danielmiessler/Fabric/pull/1309) by [jmd1010](https://github.com/jmd1010): Feature/Web Svelte GUI Enhancements: Pattern Descriptions, Tags, Favorites, Search Bar, Language Integration, PDF file conversion, etc

- Enhanced pattern handling and chat interface improvements
- Updated .gitignore to exclude sensitive and generated files
- Setup backup configuration and update dependencies

### PR [#1312](https://github.com/danielmiessler/Fabric/pull/1312) by [junaid18183](https://github.com/junaid18183): Added Create LOE Document Prompt

- Added create_loe_document prompt

### PR [#1302](https://github.com/danielmiessler/Fabric/pull/1302) by [verebes1](https://github.com/verebes1): feat: Add LM Studio compatibility

- Added LM Studio as a new plugin, now it can be used with Fabric
- Updated the plugin registry with the new plugin name

### PR [#1297](https://github.com/danielmiessler/Fabric/pull/1297) by [Perchycs](https://github.com/Perchycs): Create pattern_explanations.md

- Create pattern_explanations.md

### Direct commits

- Added extract_domains functionality
- Resolved security vulnerabilities in ollama.go

## v1.4.134 (2025-02-11)

### PR [#1289](https://github.com/danielmiessler/Fabric/pull/1289) by [thevops](https://github.com/thevops): Add the ability to grab YouTube video transcript with timestamps

- Add the ability to grab YouTube video transcript with timestamps using the new `--transcript-with-timestamps` flag
- Format timestamps as HH:MM:SS and prepend them to each line of the transcript
- Enable quick navigation to specific parts of videos when creating summaries

## v1.4.133 (2025-02-11)

### PR [#1294](https://github.com/danielmiessler/Fabric/pull/1294) by [TvisharajiK](https://github.com/TvisharajiK): Improved unit-test coverage from 0 to 100 (AI module) using Keploy's agent

- Feat: Increase unit test coverage from 0 to 100% in the AI module using Keploy's Agent

### Direct commits

- Bump github.com/go-git/go-git/v5 from 5.12.0 to 5.13.0 in the go_modules group
- Add the ability to grab YouTube video transcript with timestamps using the new `--transcript-with-timestamps` flag
- Added multiple TELOS patterns including h3 TELOS pattern, challenge handling pattern, year in review pattern, and additional Telos patterns
- Added panel topic extractor for improved content analysis
- Added intro sentences pattern for better content structuring

## v1.4.132 (2025-02-02)

### PR [#1278](https://github.com/danielmiessler/Fabric/pull/1278) by [aicharles](https://github.com/aicharles): feat(anthropic): enable custom API base URL support

- Enable custom API base URL configuration for Anthropic integration
- Add proper handling of v1 endpoint for UUID-containing URLs
- Implement URL formatting logic for consistent endpoint structure
- Clean up commented code and improve configuration flow

## v1.4.131 (2025-01-30)

### PR [#1270](https://github.com/danielmiessler/Fabric/pull/1270) by [wmahfoudh](https://github.com/wmahfoudh): Added output filename support for to_pdf

- Added output filename support for to_pdf

### PR [#1271](https://github.com/danielmiessler/Fabric/pull/1271) by [wmahfoudh](https://github.com/wmahfoudh): Adding deepseek support

- Feat: Added Deepseek AI integration

### PR [#1258](https://github.com/danielmiessler/Fabric/pull/1258) by [tuergeist](https://github.com/tuergeist): Minor README fix and additional Example

- Doc: Custom patterns also work with Claude models
- Doc: Add scrape URL example. Fix Example 4

### Direct commits

- Feat: implement support for <https://github.com/exo-explore/exo>

## v1.4.130 (2025-01-03)

### PR [#1240](https://github.com/danielmiessler/Fabric/pull/1240) by [johnconnor-sec](https://github.com/johnconnor-sec): Updates: ./web

- Moved pattern loader to ModelConfig and added page fly transitions with improved responsive layout
- Updated UI components and chat layout display with reordered columns and improved Header buttons
- Added NotesDrawer component to header that saves notes to lib/content/inbox
- Centered chat interface in viewport and improved Post page styling and layout
- Updated project structure by moving and renaming components from lib/types to lib/interfaces and lib/api

## v1.4.129 (2025-01-03)

### PR [#1242](https://github.com/danielmiessler/Fabric/pull/1242) by [CuriouslyCory](https://github.com/CuriouslyCory): Adding youtube --metadata flag

- Added metadata lookup to youtube helper
- Better metadata

### PR [#1230](https://github.com/danielmiessler/Fabric/pull/1230) by [iqbalabd](https://github.com/iqbalabd): Update translate pattern to use curly braces

- Update translate pattern to use curly braces

### Direct commits

- Added enrich_blog_post pattern for enhanced blog post processing
- Enhanced enrich pattern with improved functionality
- Centered chat and note drawer components in viewport for better user experience
- Updated post page styling and layout with improved visual design
- Added templates for posts and improved content management structure

## v1.4.128 (2024-12-26)

### PR [#1227](https://github.com/danielmiessler/Fabric/pull/1227) by [mattjoyce](https://github.com/mattjoyce): Feature/template extensions

- Implemented stdout template extensions with path-based registry storage and proper hash verification for both configs and executables
- Successfully implemented file-based output handling with clean interface requiring only path output and proper cleanup of temporary files
- Fixed pattern file usage without stdin by initializing empty message when Message is nil, allowing patterns like `./fabric -p pattern.txt -v=name:value` to work without requiring stdin input
- Added comprehensive tests for extension manager, registration and execution with validation for extension names and timeout values
- Enhanced extension functionality with example files, tutorial documentation, and improved error handling for hash verification failures

### Direct commits

- Updated story to be shorter bullets and improved formatting
- Updated POSTS to make main 24-12-08 and refreshed imports
- WIP: Notes Drawer text color improvements and updated default theme to rocket

## v1.4.127 (2024-12-23)

### PR [#1218](https://github.com/danielmiessler/Fabric/pull/1218) by [sosacrazy126](https://github.com/sosacrazy126): streamlit ui

- Add Streamlit application for managing and executing patterns with comprehensive pattern creation, execution, and analysis capabilities
- Refactor pattern management and enhance error handling with improved logging configuration for better debugging and user feedback
- Improve pattern creation, editing, and deletion functionalities with streamlined session state initialization for enhanced performance
- Update input validation and sanitization processes to ensure safe pattern processing
- Add new UI components for better user experience in pattern management and output analysis

### PR [#1225](https://github.com/danielmiessler/Fabric/pull/1225) by [wmahfoudh](https://github.com/wmahfoudh): Added Humanize Pattern

- Added Humanize Pattern

## v1.4.126 (2024-12-22)

### PR [#1212](https://github.com/danielmiessler/Fabric/pull/1212) by [wrochow](https://github.com/wrochow): Significant updates to Duke and Socrates

- Significant thematic rewrite incorporating classical philosophical texts including Plato's Apology, Phaedrus, Symposium, and The Republic, plus Xenophon's works on Socrates
- Added specific steps for research, analysis, and code reviews
- Updated version to v1.1 with associated code changes

## v1.4.125 (2024-12-22)

### PR [#1222](https://github.com/danielmiessler/Fabric/pull/1222) by [wmahfoudh](https://github.com/wmahfoudh): Fix cross-filesystem file move in to_pdf plugin (issue 1221)

- Fix cross-filesystem file move in to_pdf plugin (issue 1221)

### Direct commits

- Update version to v..1 and commit

## v1.4.124 (2024-12-21)

### PR [#1215](https://github.com/danielmiessler/Fabric/pull/1215) by [infosecwatchman](https://github.com/infosecwatchman): Add Endpoints to facilitate Ollama based chats

- Add Endpoints to facilitate Ollama based chats

### PR [#1214](https://github.com/danielmiessler/Fabric/pull/1214) by [iliaross](https://github.com/iliaross): Fix the typo in the sentence

- Fix the typo in the sentence

### PR [#1213](https://github.com/danielmiessler/Fabric/pull/1213) by [AnirudhG07](https://github.com/AnirudhG07): Spelling Fixes

- Spelling fixes in patterns

- Refactor pattern management and enhance error handling
- Improved pattern creation, editing, and deletion functionalities

## v1.4.123 (2024-12-20)

### PR [#1208](https://github.com/danielmiessler/Fabric/pull/1208) by [mattjoyce](https://github.com/mattjoyce): Fix: Issue with the custom message and added example config file

- Fix: Issue with the custom message and added example config file

### Direct commits

- Add comprehensive Streamlit application for managing and executing patterns with pattern creation, execution, analysis, and robust logging capabilities
- Add endpoints to facilitate Ollama based chats for integration with Open WebUI
- Significant thematic rewrite incorporating Socratic interaction themes from classical texts including Plato's Apology, Phaedrus, Symposium, and The Republic
- Add XML-based Markdown converter pattern for improved document processing
- Update version to v1.1 and fix various spelling errors across patterns and documentation

## v1.4.122 (2024-12-14)

### PR [#1201](https://github.com/danielmiessler/Fabric/pull/1201) by [mattjoyce](https://github.com/mattjoyce): feat: Add YAML configuration support

- Add support for persistent configuration via YAML files with ability to override using CLI flags
- Add --config flag for specifying YAML configuration file path
- Implement standard option precedence system (CLI > YAML > defaults)
- Add type-safe YAML parsing with reflection for robust configuration handling
- Add comprehensive tests for YAML configuration functionality

## v1.4.121 (2024-12-13)

### PR [#1200](https://github.com/danielmiessler/Fabric/pull/1200) by [mattjoyce](https://github.com/mattjoyce): Fix: Mask input token to prevent var substitution in patterns

- Fix: Mask input token to prevent var substitution in patterns

### Direct commits

- Added new instruction trick.

## v1.4.120 (2024-12-10)

### PR [#1189](https://github.com/danielmiessler/Fabric/pull/1189) by [mattjoyce](https://github.com/mattjoyce): Add --input-has-vars flag to control variable substitution in input

- Add --input-has-vars flag to control variable substitution in input
- Add InputHasVars field to ChatRequest struct
- Only process template variables in user input when flag is set
- Fixes issue with Ansible/Jekyll templates that use {{var}} syntax

### PR [#1182](https://github.com/danielmiessler/Fabric/pull/1182) by [jessefmoore](https://github.com/jessefmoore): analyze_risk pattern

- Created a pattern to analyze 3rd party vendor risk

## v1.4.119 (2024-12-07)

### PR [#1181](https://github.com/danielmiessler/Fabric/pull/1181) by [mattjoyce](https://github.com/mattjoyce): Bugfix/1169 symlinks

- Fix #1169: Add robust handling for paths and symlinks in GetAbsolutePath

### Direct commits

- Added tutorial with example files
- Add cards component
- Update: packages, main page, styles
- Check extension names don't have spaces
- Added test pattern

## v1.4.118 (2024-12-05)

### PR [#1174](https://github.com/danielmiessler/Fabric/pull/1174) by [mattjoyce](https://github.com/mattjoyce): Curly brace templates

- Fix pattern file usage without stdin by initializing empty message when Message is nil, allowing patterns to work with variables but no stdin input
- Remove redundant template processing of message content and let pattern processing handle all template resolution
- Simplify template processing flow while supporting both stdin and non-stdin use cases

### PR [#1179](https://github.com/danielmiessler/Fabric/pull/1179) by [sluosapher](https://github.com/sluosapher): added a new pattern create_newsletter_entry

- Added a new pattern create_newsletter_entry

### Direct commits

- Update @sveltejs/kit dependency from version 2.8.4 to 2.9.0 in web directory
- Implement extension registry refinement with path-based storage and proper hash verification for configurations and executables
- Add file-based output implementation with clean interface and proper cleanup of temporary files

## v1.4.117 (2024-11-30)

### Direct commits

- Fix: close #1173

## v1.4.116 (2024-11-28)

### Direct commits

- Chore: cleanup style

## v1.4.115 (2024-11-28)

### PR [#1168](https://github.com/danielmiessler/Fabric/pull/1168) by [johnconnor-sec](https://github.com/johnconnor-sec): Update README.md

- Update README.md

### Direct commits

- Chore: cleanup style
- Updated readme
- Fix: use the custom message and then piped one

## v1.4.114 (2024-11-26)

### PR [#1164](https://github.com/danielmiessler/Fabric/pull/1164) by [MegaGrindStone](https://github.com/MegaGrindStone): fix: provide default message content to avoid nil pointer dereference

- Fix: provide default message content to avoid nil pointer dereference

## v1.4.113 (2024-11-26)

### PR [#1166](https://github.com/danielmiessler/Fabric/pull/1166) by [dependabot[bot]](https://github.com/apps/dependabot): build(deps-dev): bump @sveltejs/kit from 2.6.1 to 2.8.4 in /web in the npm_and_yarn group across 1 directory

- Updated @sveltejs/kit dependency from version 2.6.1 to 2.8.4 in the web directory

## v1.4.112 (2024-11-26)

### PR [#1165](https://github.com/danielmiessler/Fabric/pull/1165) by [johnconnor-sec](https://github.com/johnconnor-sec): feat: Fabric Web UI

- Added new Fabric Web UI feature
- Updated version to v1.1 and committed changes
- Updated Obsidian.md documentation
- Updated README.md with new information

### Direct commits

- Fixed nil pointer dereference by providing default message content

## v1.4.111 (2024-11-26)

### Direct commits

- Ci: Integrate code formating

## v1.4.110 (2024-11-26)

### PR [#1135](https://github.com/danielmiessler/Fabric/pull/1135) by [mrtnrdl](https://github.com/mrtnrdl): Add `extract_recipe`

- Update version to v..1 and commit
- Add extract_recipe to easily extract the necessary information from cooking-videos
- Merge branch 'main' into main

## v1.4.109 (2024-11-24)

### PR [#1157](https://github.com/danielmiessler/Fabric/pull/1157) by [mattjoyce](https://github.com/mattjoyce): fix: process template variables in raw input

- Fix: process template variables in raw input - Process template variables ({{var}}) consistently in both pattern files and raw input messages, as variables were previously only processed when using pattern files
- Add template variable processing for raw input in BuildSession with explicit messageContent initialization
- Remove errantly committed build artifact (fabric binary from previous commit)
- Fix template.go to handle missing variables in stdin input with proper error messaging
- Fix raw mode doubling user input issue by streamlining context staging since input is now already embedded in pattern

### Direct commits

- Added analyze_mistakes

## v1.4.108 (2024-11-21)

### PR [#1155](https://github.com/danielmiessler/Fabric/pull/1155) by [mattjoyce](https://github.com/mattjoyce): Curly brace templates and plugins

- Introduced new template package for variable substitution with {{variable}} syntax
- Moved substitution logic from patterns to centralized template system for better organization
- Updated patterns.go to use template package for variable processing with special {{input}} handling
- Implemented core plugin system with utility plugins including datetime, fetch, file, sys, and text operations
- Added comprehensive test coverage and markdown documentation for all plugins

## v1.4.107 (2024-11-19)

### PR [#1149](https://github.com/danielmiessler/Fabric/pull/1149) by [mathisto](https://github.com/mathisto): Fix typo in md_callout

- Fix typo in md_callout pattern

### Direct commits

- Update patterns zip workflow in CI
- Remove patterns zip workflow from CI

## v1.4.106 (2024-11-19)

### Direct commits

- Feat: migrate to official anthropics Go SDK

## v1.4.105 (2024-11-19)

### PR [#1147](https://github.com/danielmiessler/Fabric/pull/1147) by [mattjoyce](https://github.com/mattjoyce): refactor: unify pattern loading and variable handling

- Refactored pattern loading and variable handling to improve separation of concerns between chatter.go and patterns.go
- Consolidated pattern loading logic into unified GetPattern method supporting both file and database patterns
- Implemented single interface for pattern handling while maintaining API compatibility with Storage interface
- Centralized variable substitution processing to maintain backward compatibility for REST API
- Enhanced pattern handling architecture while preserving existing interfaces and adding file-based pattern support

### PR [#1146](https://github.com/danielmiessler/Fabric/pull/1146) by [mrwadams](https://github.com/mrwadams): Add summarize_meeting

- Added new summarize_meeting pattern for creating meeting summaries from audio transcripts with structured output including Key Points, Tasks, Decisions, and Next Steps sections

### Direct commits

- Introduced new template package for variable substitution with {{variable}} syntax and centralized substitution logic
- Updated patterns.go to use template package for variable processing with special {{input}} handling for pattern content
- Enhanced chatter.go and REST API to support input parameter passing and multiple passes for nested variables
- Implemented error reporting for missing required variables to establish foundation for future templating features

## v1.4.104 (2024-11-18)

### PR [#1142](https://github.com/danielmiessler/Fabric/pull/1142) by [mattjoyce](https://github.com/mattjoyce): feat: add file-based pattern support

- Add file-based pattern support allowing patterns to be loaded directly from files using explicit path prefixes (~/, ./, /, or \)
- Support relative paths (./pattern.txt, ../pattern.txt) and home directory expansion (~/patterns/test.txt)
- Support absolute paths while maintaining backwards compatibility with named patterns
- Require explicit path markers to distinguish from pattern names

### Direct commits

- Add summarize_meeting pattern to create meeting summaries from audio transcripts with sections for Key Points, Tasks, Decisions, and Next Steps

## v1.4.103 (2024-11-18)

### PR [#1133](https://github.com/danielmiessler/Fabric/pull/1133) by [igophper](https://github.com/igophper): fix: fix default gin

- Fix: fix default gin

### PR [#1129](https://github.com/danielmiessler/Fabric/pull/1129) by [xyb](https://github.com/xyb): add a screenshot of fabric

- Add a screenshot of fabric

## v1.4.102 (2024-11-18)

### PR [#1143](https://github.com/danielmiessler/Fabric/pull/1143) by [mariozig](https://github.com/mariozig): Update docker image

- Update docker image

### Direct commits

- Add file-based pattern support allowing patterns to be loaded directly from files using explicit path prefixes (~/, ./, /, or \)
- Support relative paths (./pattern.txt, ../pattern.txt) for easier pattern testing and iteration
- Support home directory expansion (~/patterns/test.txt) for user-specific pattern locations
- Support absolute paths for system-wide pattern access
- Maintain backwards compatibility with existing named patterns while requiring explicit path markers to distinguish from pattern names

## v1.4.101 (2024-11-15)

### Direct commits

- Improve logging for missing setup steps
- Add extract_recipe to easily extract the necessary information from cooking-videos
- Fix: fix default gin
- Update version to v..1 and commit
- Add a screenshot of fabric

## v1.4.100 (2024-11-13)

- Added our first formal stitch.
- Upgraded AI result rater.

## v1.4.99 (2024-11-10)

### PR [#1126](https://github.com/danielmiessler/Fabric/pull/1126) by [jaredmontoya](https://github.com/jaredmontoya): flake: add gomod2nix auto-update

- Flake: add gomod2nix auto-update

### Direct commits

- Upgraded AI result rater

## v1.4.98 (2024-11-09)

### Direct commits

- Ci: zip patterns

## v1.4.97 (2024-11-09)

### Direct commits

- Feat: update dependencies; improve vendors setup/default model

## v1.4.96 (2024-11-09)

### PR [#1060](https://github.com/danielmiessler/Fabric/pull/1060) by [noamsiegel](https://github.com/noamsiegel): Analyze Candidates Pattern

- Added system and user prompts

### Direct commits

- Feat: add claude-3-5-haiku-latest model

## v1.4.95 (2024-11-09)

### PR [#1123](https://github.com/danielmiessler/Fabric/pull/1123) by [polyglotdev](https://github.com/polyglotdev): :sparkles: Added unaliasing to pattern setup

- Added unaliasing functionality to pattern setup process to prevent conflicts between dynamically defined functions and pre-existing aliases

### PR [#1119](https://github.com/danielmiessler/Fabric/pull/1119) by [verebes1](https://github.com/verebes1): Add auto save functionality

- Added auto save functionality to aliases for integration with tools like Obsidian
- Updated README with information about autogenerating aliases that support auto-saving features
- Updated table of contents in documentation

### Direct commits

- Updated README documentation
- Created Selemela07 devcontainer.json configuration file

## v1.4.94 (2024-11-06)

### PR [#1108](https://github.com/danielmiessler/Fabric/pull/1108) by [butterflyx](https://github.com/butterflyx): [add] RegEx for YT shorts

- Added VideoID support for YouTube shorts

### PR [#1117](https://github.com/danielmiessler/Fabric/pull/1117) by [verebes1](https://github.com/verebes1): Add alias generation information

- Added alias generation information to README including YouTube transcript aliases
- Updated table of contents

### PR [#1115](https://github.com/danielmiessler/Fabric/pull/1115) by [ignacio-arce](https://github.com/ignacio-arce): Added create_diy

- Added create_diy functionality

## v1.4.93 (2024-11-06)

## PR #123: Fix YouTube URL Pattern and Add Alias Generation

- Fix: short YouTube URL pattern
- Add alias generation information
- Updated the readme with information about generating aliases for each prompt including one for YouTube transcripts
- Updated the table of contents
- Added create_diy feature
- [add] VideoID for YT shorts

## v1.4.92 (2024-11-05)

### PR [#1109](https://github.com/danielmiessler/Fabric/pull/1109) by [leonsgithub](https://github.com/leonsgithub): Add docker

- Add docker

## v1.4.91 (2024-11-05)

### Direct commits

- Fix: bufio.Scanner message too long
- Add docker

## v1.4.90 (2024-11-04)

### Direct commits

- Feat: impl. Youtube PlayList support
- Fix: close #1103, Update Readme hpt to install to_pdf

## v1.4.89 (2024-11-04)

### PR [#1102](https://github.com/danielmiessler/Fabric/pull/1102) by [jholsgrove](https://github.com/jholsgrove): Create user story pattern

- Create user story pattern

### Direct commits

- Fix: close #1106, fix pipe reading
- Feat: YouTube PlayList support

## v1.4.88 (2024-10-30)

### PR [#1098](https://github.com/danielmiessler/Fabric/pull/1098) by [jaredmontoya](https://github.com/jaredmontoya): Fix nix package update workflow

- Fix nix package version auto update workflow

## v1.4.87 (2024-10-30)

### PR [#1096](https://github.com/danielmiessler/Fabric/pull/1096) by [jaredmontoya](https://github.com/jaredmontoya): Implement automated ci nix package version update

- Modularize nix flake
- Automate nix package version update

## v1.4.86 (2024-10-30)

### PR [#1088](https://github.com/danielmiessler/Fabric/pull/1088) by [jaredmontoya](https://github.com/jaredmontoya): feat: add DEFAULT_CONTEXT_LENGTH setting

- Add model context length setting

## v1.4.85 (2024-10-30)

### Direct commits

- Feat: write tools output also to output file if defined; fix XouTube transcript &#39; character

## v1.4.84 (2024-10-30)

### Direct commits

- Ci: deactivate build triggering at changes of patterns or docu

## v1.4.83 (2024-10-30)

### PR [#1089](https://github.com/danielmiessler/Fabric/pull/1089) by [jaredmontoya](https://github.com/jaredmontoya): Introduce Nix to the project

- Add trailing newline
- Add Nix Flake

## v1.4.82 (2024-10-30)

### PR [#1094](https://github.com/danielmiessler/Fabric/pull/1094) by [joshmedeski](https://github.com/joshmedeski): feat: add md_callout pattern

- Feat: add md_callout pattern
Add a pattern that can convert text into an appropriate markdown callout

## v1.4.81 (2024-10-29)

### Direct commits

- Feat: split tools messages from use message

## v1.4.78 (2024-10-28)

### PR [#1059](https://github.com/danielmiessler/Fabric/pull/1059) by [noamsiegel](https://github.com/noamsiegel): Analyze Proposition Pattern

- Added system and user prompts

## v1.4.77 (2024-10-28)

### PR [#1073](https://github.com/danielmiessler/Fabric/pull/1073) by [mattjoyce](https://github.com/mattjoyce): Five patterns to explore a project, opportunity or brief

- Added five new DSRP (Distinctions, Systems, Relationships, Perspectives) patterns for project exploration with enhanced divergent thinking capabilities
- Implemented identify_job_stories pattern for user story identification and analysis
- Created S7 Strategy profiling pattern with structured approach for strategic analysis
- Added headwinds and tailwinds analysis functionality for comprehensive project assessment
- Enhanced all DSRP prompts with improved metadata and style guide compliance

### Direct commits

- Add Nix Flake

## v1.4.76 (2024-10-28)

### Direct commits

- Chore: simplify isChatRequest

## v1.4.75 (2024-10-28)

### PR [#1090](https://github.com/danielmiessler/Fabric/pull/1090) by [wrochow](https://github.com/wrochow): A couple of patterns

- Added "Dialog with Socrates" pattern for engaging in deep, meaningful conversations with a modern day philosopher
- Added "Ask uncle Duke" pattern for Java software development expertise, particularly with Spring Framework and Maven

### Direct commits

- Add trailing newline

## v1.4.74 (2024-10-27)

### PR [#1077](https://github.com/danielmiessler/Fabric/pull/1077) by [xvnpw](https://github.com/xvnpw): feat: add pattern refine_design_document

- Feat: add pattern refine_design_document

## v1.4.73 (2024-10-27)

### PR [#1086](https://github.com/danielmiessler/Fabric/pull/1086) by [NuCl34R](https://github.com/NuCl34R): Create a basic translator pattern, edit file to add desired language

- Create system.md

### Direct commits

- Added metadata and styleguide
- Added structure to prompt
- Added headwinds and tailwinds
- Initial draft of s7 Strategy profiling

## v1.4.72 (2024-10-25)

### PR [#1070](https://github.com/danielmiessler/Fabric/pull/1070) by [xvnpw](https://github.com/xvnpw): feat: create create_design_document pattern

- Feat: create create_design_document pattern

## v1.4.71 (2024-10-25)

### PR [#1072](https://github.com/danielmiessler/Fabric/pull/1072) by [xvnpw](https://github.com/xvnpw): feat: add review_design pattern

- Feat: add review_design pattern

## v1.4.70 (2024-10-25)

### PR [#1064](https://github.com/danielmiessler/Fabric/pull/1064) by [rprouse](https://github.com/rprouse): Update README.md with pbpaste section

- Update README.md with pbpaste section

### Direct commits

- Added new pattern: refine_design_document for improving design documentation
- Added identify_job_stories pattern for user story identification
- Added review_design pattern for design review processes
- Added create_design_document pattern for generating design documentation
- Added system and user prompts for enhanced functionality

## v1.4.69 (2024-10-21)

### Direct commits

- Updated the Alma.md file.

## v1.4.68 (2024-10-21)

### Direct commits

- Fix: setup does not overwrites old values

## v1.4.67 (2024-10-19)

### Direct commits

- Merge remote-tracking branch 'origin/main'
- Feat: plugins arch., new setup procedure

## v1.4.66 (2024-10-19)

### Direct commits

- Feat: plugins arch., new setup procedure

## v1.4.65 (2024-10-16)

### PR [#1045](https://github.com/danielmiessler/Fabric/pull/1045) by [Fenicio](https://github.com/Fenicio): Update patterns/analyze_answers/system.md - Fixed a bunch of typos

- Update patterns/analyze_answers/system.md - Fixed a bunch of typos

## v1.4.64 (2024-10-14)

### Direct commits

- Updated readme

## v1.4.63 (2024-10-13)

### PR [#862](https://github.com/danielmiessler/Fabric/pull/862) by [Thepathakarpit](https://github.com/Thepathakarpit): Create setup_fabric.bat, a batch script to automate setup and running…

- Create setup_fabric.bat, a batch script to automate setup and running fabric on windows.
- Merge branch 'main' into patch-1

## v1.4.62 (2024-10-13)

### PR [#1044](https://github.com/danielmiessler/Fabric/pull/1044) by [eugeis](https://github.com/eugeis): Feat/rest api

- Feat: work on Rest API
- Feat: restructure for better reuse
- Merge branch 'main' into feat/rest-api

## v1.4.61 (2024-10-13)

### Direct commits

- Updated extract sponsors.
- Merge branch 'main' into feat/rest-api
- Feat: restructure for better reuse
- Feat: restructure for better reuse
- Feat: restructure for better reuse

## v1.4.60 (2024-10-12)

### Direct commits

- Fix: IsChatRequest rule; Close #1042 is

## v1.4.59 (2024-10-11)

### Direct commits

- Added ctw to Raycast.

## v1.4.58 (2024-10-11)

### Direct commits

- Chore: we don't need tp configure DryRun vendor
- Fix: Close #1040. Configure vendors separately that were not configured yet

## v1.4.57 (2024-10-11)

### Direct commits

- Docs: Close #1035, provide better example for pattern variables

## v1.4.56 (2024-10-11)

### PR [#1039](https://github.com/danielmiessler/Fabric/pull/1039) by [hallelujah-shih](https://github.com/hallelujah-shih): Feature/set default lang

- Support set default output language

### Direct commits

- Updated all dsrp prompts to increase divergent thinking
- Fixed mix up with system
- Initial dsrp prompts

## v1.4.55 (2024-10-09)

### Direct commits

- Fix: Close #1036

## v1.4.54 (2024-10-07)

### PR [#1021](https://github.com/danielmiessler/Fabric/pull/1021) by [joshuafuller](https://github.com/joshuafuller): Corrected spelling and grammatical errors for consistency and clarity for transcribe_minutes

- Fixed spelling errors including "highliting" to "highlighting" and "exxactly" to "exactly"
- Improved grammatical accuracy by changing "agreed within the meeting" to "agreed upon within the meeting"
- Added missing periods to ensure consistency across list items
- Updated phrasing from "Write NEXT STEPS a 2-3 sentences" to "Write NEXT STEPS as 2-3 sentences" for grammatical correctness
- Enhanced overall readability and consistency of the transcribe_minutes document

## v1.4.53 (2024-10-07)

### Direct commits

- Fix: fix NP if response is empty, close #1026, #1027

## v1.4.52 (2024-10-06)

### Direct commits

- Added extract_core_message functionality
- Feat: Enhanced Rest API development with multiple improvements
- Corrected spelling and grammatical errors for consistency and clarity, including fixes to "agreed upon within the meeting", "highlighting", "exactly", and "Write NEXT STEPS as 2-3 sentences"
- Merged latest changes from main branch

## v1.4.51 (2024-10-05)

### Direct commits

- Fix: tests

## v1.4.50 (2024-10-05)

### Direct commits

- Fix: windows release

## v1.4.49 (2024-10-05)

### Direct commits

- Fix: windows release

## v1.4.48 (2024-10-05)

### Direct commits

- Feat: Add 'meta' role to store meta info to session, like source of input content.

## v1.4.47 (2024-10-05)

### Direct commits

- Feat: Add 'meta' role to store meta info to session, like source of input content.
- Feat: Add 'meta' role to store meta info to session, like source of input content.

## v1.4.46 (2024-10-04)

### Direct commits

- Feat: Close #1018
- Feat: implement print session and context
- Feat: implement print session and context

## v1.4.45 (2024-10-04)

### Direct commits

- Feat: Setup for specific vendor, e.g. --setup-vendor=OpenAI

## v1.4.44 (2024-10-03)

### Direct commits

- Ci: use the latest tag by date

## v1.4.43 (2024-10-03)

### Direct commits

- Ci: use the latest tag by date

## v1.4.42 (2024-10-03)

### Direct commits

- Ci: use the latest tag by date
- Ci: use the latest tag by date

## v1.4.41 (2024-10-03)

### Direct commits

- Ci: trigger release workflow ony tag_created

## v1.4.40 (2024-10-03)

### Direct commits

- Ci: create repo dispatch

## v1.4.39 (2024-10-03)

### Direct commits

- Ci: test tag creation

## v1.4.38 (2024-10-03)

- Ci: test tag creation
- Ci: commit version changes only if it changed
- Ci: use TAG_PAT instead of secrets.GITHUB_TOKEN for tag push
- Updated predictions pattern

## v1.4.36 (2024-10-03)

### Direct commits

- Merge branch 'main' of github.com:danielmiessler/fabric
- Added redeeming thing.

## v1.4.35 (2024-10-02)

### Direct commits

- Feat: clean up html readability; add autm. tag creation

## v1.4.34 (2024-10-02)

### Direct commits

- Feat: clean up html readability; add autm. tag creation

## v1.4.33 (2024-10-02)

### Direct commits

- Feat: clean up html readability; add autm. tag creation
- Feat: clean up html readability; add autm. tag creation
- Feat: clean up html readability; add autm. tag creation

## v1.5.0 (2024-10-02)

### Direct commits

- Feat: clean up html readability; add autm. tag creation

## v1.4.32 (2024-10-02)

### PR [#1007](https://github.com/danielmiessler/Fabric/pull/1007) by [hallelujah-shih](https://github.com/hallelujah-shih): support turn any web page into clean view content

- Support turn any web page into clean view content

### PR [#1005](https://github.com/danielmiessler/Fabric/pull/1005) by [fn5](https://github.com/fn5): Update patterns/solve_with_cot/system.md typos

- Update patterns/solve_with_cot/system.md typos

### PR [#962](https://github.com/danielmiessler/Fabric/pull/962) by [alucarded](https://github.com/alucarded): Update prompt in agility_story

- Update system.md

### PR [#994](https://github.com/danielmiessler/Fabric/pull/994) by [OddDuck11](https://github.com/OddDuck11): Add pattern analyze_military_strategy

- Add pattern analyze_military_strategy

### PR [#1008](https://github.com/danielmiessler/Fabric/pull/1008) by [MattBash17](https://github.com/MattBash17): Update system.md in transcribe_minutes

- Update system.md in transcribe_minutes

## v1.4.31 (2024-10-01)

### PR [#987](https://github.com/danielmiessler/Fabric/pull/987) by [joshmedeski](https://github.com/joshmedeski): feat: remove cli list label and indentation

- Remove CLI list label and indentation for cleaner interface

### PR [#1011](https://github.com/danielmiessler/Fabric/pull/1011) by [fooman[org]](https://github.com/fooman): Grab transcript from youtube matching the user's language

- Grab transcript from YouTube matching the user's language instead of the first one

### Direct commits

- Add version updater bot functionality
- Add create_story_explanation pattern
- Support turning any web page into clean view content
- Update system.md in transcribe_minutes pattern
- Add epp pattern

## v1.4.30 (2024-09-29)

### Direct commits

- Feat: add version updater bot

## v1.4.29 (2024-09-29)

### PR [#996](https://github.com/danielmiessler/Fabric/pull/996) by [hallelujah-shih](https://github.com/hallelujah-shih): add wipe flag for ctx and session

- Add wipe flag for ctx and session

### PR [#967](https://github.com/danielmiessler/Fabric/pull/967) by [akashkankariya](https://github.com/akashkankariya): Updated Path to install to_pdf in readme[Bug Fix]

- Updated Path to install to_pdf [Bug Fix]

### PR [#984](https://github.com/danielmiessler/Fabric/pull/984) by [riccardo1980](https://github.com/riccardo1980): adding flag for pinning seed in openai and compatible APIs

- Adding flag for pinning seed in openai and compatible APIs

### PR [#991](https://github.com/danielmiessler/Fabric/pull/991) by [aculich](https://github.com/aculich): Fix GOROOT path for Apple Silicon Macs

- Fix GOROOT path for Apple Silicon Macs in setup instructions

### PR [#976](https://github.com/danielmiessler/Fabric/pull/976) by [pavdmyt](https://github.com/pavdmyt): fix: correct changeDefaultModel flag description

- Fix: correct changeDefaultModel flag description
