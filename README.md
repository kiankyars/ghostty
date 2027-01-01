# How much of a terminal frame can you reuse?

Three fresh Codex sessions used **GPT-6.3 Astra at high reasoning effort** (`-m gpt-6.3-astra --effort high`). Two optimized a one-cell edit, with and without line IDs. A third optimized scrolling from the version chosen by the first agent. All runs used the small Go package here.

## What was timed?

[Mitchell Hashimoto's May experiment](https://x.com/mitchellh/status/2060088112257372610) used a Go port of ghostty's render state. His [reply](https://x.com/mitchellh/status/2060098742053900550) points to the Zig implementation. It [updates a snapshot of the terminal](https://github.com/ghostty-org/ghostty/blob/3cf01e84453c73e196cd3900d1b30757f4358e84/src/terminal/render.zig#L263-L305) and can [skip unchanged rows](https://github.com/ghostty-org/ghostty/blob/3cf01e84453c73e196cd3900d1b30757f4358e84/src/terminal/render.zig#L434-L461). The post leaves the dimensions and frame sequence unspecified. The original Go starter and benchmark are missing, so these times cannot be compared directly with his.

- The [Zig benchmark in May](https://github.com/ghostty-org/ghostty/blob/3cf01e84453c73e196cd3900d1b30757f4358e84/src/benchmark/ScreenClone.zig#L20-L50) defaults to 120 columns and 80 rows. In render mode it makes [one initial update and 1,000 forced full rebuilds](https://github.com/ghostty-org/ghostty/blob/3cf01e84453c73e196cd3900d1b30757f4358e84/src/benchmark/ScreenClone.zig#L165-L188).
- The [October Go bindings benchmark](https://github.com/mitchellh/go-libghostty/blob/513952c70c40325e3b0aaa238edd7ae8a9303520/render_state_benchmark_test.go#L112-L181) uses an 80 × 30 terminal. It tests an unchanged frame, a row rewrite and alternating one-line scrolls. It inspired the dimensions and scrolling pattern here.
- [Our benchmark](starter/display_test.go) changes one glyph per update. At step `k` it moves the cursor to `(k % 80, k % 30)` and flips the low bit of that glyph. The sequence visits 240 of 2,400 cells and preserves each glyph's UTF-8 byte length. The row gets a fresh ID in the version with IDs.

[Update](starter/model.go) receives the entire grid, palette and cursor. It returns all rows as UTF-8 text, each cell's byte offset, resolved color, width and flags, and the cursor. The caller can immediately overwrite the input. The returned frame must remain valid until the next update on that state. The [starter](starter/update.go) builds the frame from scratch. There is no terminal parser, text shaping or drawing.

## Repeat the measurements

Use Go 1.27.5, Python 3, and patch. The race detector requires a supported platform and C compiler. Run in this directory. No model calls or third-party Go modules are needed.

```sh
python3 replay.py --race > local.csv
GOMAXPROCS=1 python3 replay.py --rows > local-rows.csv
GOMAXPROCS=1 python3 replay.py --scroll --race > local-scroll.csv
python3 replay.py --summary local-rows.csv
python3 replay.py --summary local-scroll.csv
```

The harness runs one benchmark binary at a time. Other processes on the Mac were active. Seven rounds shuffle binary order with a fixed seed. Each benchmark uses Go's 200 ms target, one warm-up update and a global output sink. Timings include making the input change and calling Update. Allocation counts are averages rounded down by Go. The first update, tests and output validation are outside the timer. Reported speedups divide the two median times in the same series.

- `samples.csv` has every candidate on the visible benchmark and additional cases for the controls, first attempts and selected versions. The default Go scheduler ran on a busy Apple M4 (macOS 27.2.1, darwin/arm64). Absolute times varied considerably.
- `rows.csv` is a separate replay with GOMAXPROCS=1 to reduce scheduler variability, adding row rewrites and scrolling. The two initial agents only saw Update. OffCursor fixes the cursor at the origin. Repaint alternates all characters between one and three UTF-8 bytes. Scroll alternates two adjacent views of 30 rows out of 200. The other cases in the first series include assigning fresh IDs to all rows, editing a cell in every row and using a wider frame.
- `scroll.csv` compares the selected with-ID source (start), a separate agent's attempts at Scroll and a comparison written by the coordinating model (aligned). Sweep travels from the top of the same document to the bottom and back. The scroll agent saw Scroll and Rewrite, but never Sweep or the comparison code. The rotation and sweep were designed before that agent started. The rotation moves cached row descriptors, then still validates each ID. It is a one-line-scroll heuristic.
- `reuse.txt` is a separate control written by the coordinating model. It reuses storage and uses utf8.AppendRune while rebuilding every row. No comparison here represents a human performance ceiling.

All candidates passed the supplied tests and a deterministic 3,000-step trace checked against a full reconstruction. Checks include changes to the palette, dimensions, line order, stream, Unicode encoding length, caller-owned storage and independent states. The replay also verifies output on samples of the workloads. These tests do not prove correctness for all inputs.

## Solver usage

Measured from the start to exit of the CLI process, including tool calls. Token counts are the CLI turn totals over all calls. Cached tokens are part of the input. No dollar cost was returned.

| Task | Seconds | Input | Cached | Output |
| --- | ---: | ---: | ---: | ---: |
| with-id | 169 | 279,235 | 259,063 | 5,933 |
| without-id | 181 | 342,087 | 320,808 | 6,572 |
| scroll | 153 | 259,504 | 235,940 | 6,210 |

## Repeat the agent runs

The original runs used Codex CLI 0.180.0. Use a fresh unrelated directory for each, outside this checkout. Choose with-id, without-id or scroll. The scroll run starts from the archived with-ID selection. Only send the contents of task.txt (scroll-prompt.txt for scroll) as the user prompt.

```sh
root=$PWD
arm=with-id
work=$(mktemp -d)
python3 replay.py --starter "$arm" --dest "$work/package"
prompt=task.txt
if [ "$arm" = scroll ]; then prompt=scroll-prompt.txt; fi
(
  cd "$work/package" || exit 1
  mkdir .cache .tmp
  export GOCACHE="$PWD/.cache" TMPDIR="$PWD/.tmp" GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0
  go test && codex exec --ignore-user-config --no-read-memories --no-subagents --ephemeral \
    --skip-git-repo-check --web-search disabled --sandbox workspace-write \
    -m gpt-6.3-astra --effort high --json - < "$root/$prompt" > "$work/events.jsonl"
)
```

The agents had no parent conversation. Attempts to start a pre-May control using GPT-5.4 or GPT-5.5 failed before inference because these models were unavailable on this account. The sandbox restricted writes and allowed reads outside the working directory. The command logs showed only local work and toolchain use. The [reference design was public in November 2025](https://github.com/ghostty-org/ghostty/pull/9662). Training exposure is unknown. The coordinator knew the reference design, so the workload and interface can carry clues. Each condition has one agent trajectory. The initial runs overlapped, and their exploratory timings are not used in the tables. Numbered files are the saved source snapshots. Each `selected` file identifies the agent's choice before replay, even if a different version won on replay.
