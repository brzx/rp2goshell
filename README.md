# RP2040 / RP2350 Pure-Go LittleFS Shell (`rp2goshell`)

A zero-CGo, interactive embedded serial shell written in pure Go for **Raspberry Pi Pico / Pico W (RP2040)** and **Raspberry Pi Pico 2 (RP2350)** using [TinyGo](https://tinygo.org/) and [`github.com/soypat/lfs`](https://github.com/soypat/lfs).

It mounts the unused tail region of the onboard QSPI NOR Flash as a persistent LittleFS filesystem, providing POSIX-like directory navigation, file CRUD operations, disk space reporting, and ANSI escape-sequence command history over USB CDC serial.

---

## Features

* **100% Pure Go (No CGo):** Uses `soypat/lfs` directly on top of TinyGo's `machine.Flash` interface.
* **Multi-Board Support via Build Tags:** Seamlessly targets **RP2040** (`pico`, `pico-w` — 2MB total Flash, 1MB LittleFS partition) and **RP2350** (`pico2` — 4MB total Flash, 3MB LittleFS partition) by skipping the first 1MB reserved for firmware.
* **Host-Side Unit Testing:** Hardware dependencies are isolated with Go build constraints (`//go:build`), allowing full filesystem and shell logic tests to run natively on macOS/Linux via `go test` or `tinygo test` using an in-memory NOR Flash simulator.
* **Interactive Serial Terminal:**
  * Relative and absolute path resolution (`pwd`, `cd ..`, `cd /dir`).
  * Up/Down arrow key command history navigation (up to 10 entries) and backspace handling.
  * Safe filesystem formatting with confirmation flag (`format -y`).

---

## Project Structure

```text
rpgoshell/
├── adapter.go          # Hardware BlockDevice adapter wrapping machine.Flash (256B page / 4KB erase block)
├── board_pico2.go      # Hardware initialization, USB serial loop, and main() entry point
├── shell.go            # Core shell state (cwd, history, filesystem instance)
├── command.go          # Built-in shell command implementations (ls, cd, write, cat, rm, df, format, etc.)
├── tool.go             # Path normalization and history helper functions
├── shell_test.go       # Host-side unit tests with simulated NOR Flash bit-AND write behavior
├── build.sh            # Helper build/flash script
├── go.mod              # Go module definition
└── .vscode/
    └── settings.json   # VS Code TinyGo build tag configuration
```

---

## Supported Commands

| Command | Usage | Description |
| :--- | :--- | :--- |
| `help` | `help` | Display available shell commands. |
| `pwd` | `pwd` | Print the current working directory. |
| `cd` | `cd [dir]` | Change directory (defaults to `/` if no argument is given). |
| `ls` | `ls [dir]` | List files and subdirectories with byte sizes. |
| `mkdir` | `mkdir <dir>` | Create a new directory. |
| `write` | `write <file> <text>` | Create or overwrite a file with text content (automatically syncs on close). |
| `cat` | `cat <file>` | Print file contents to the serial console. |
| `rm` | `rm <path>` | Remove a file or empty directory (root `/` is protected). |
| `df` | `df` | Display total, used, and available Flash partition space. |
| `format` | `format -y` | Erase and reformat the LittleFS Flash partition (`-y` required for safety). |

---

## Getting Started

### Prerequisites

* [Go](https://go.dev/) (1.21+)
* [TinyGo](https://tinygo.org/getting-started/install/) (0.33+ recommended for RP2350 / Pico 2 support)

### 1. Run Host-Side Unit Tests

Because hardware-specific files are guarded by build tags (`//go:build`), you can verify all shell commands, path resolution, and persistence logic directly on your development machine without connected hardware:

```bash
go test -v .
# or using TinyGo's host compiler:
tinygo test -v .
```

### 2. Build & Flash to Hardware

Hold down the **BOOTSEL** button on your board while plugging it into USB, then run:

* **For Raspberry Pi Pico 2 (RP2350):**
  ```bash
  CGO_ENABLED=0 tinygo flash -target=pico2 -monitor .
  ```
* **For Raspberry Pi Pico / Pico W (RP2040):**
  ```bash
  CGO_ENABLED=0 tinygo flash -target=pico-w -monitor .
  ```

*(Note: Ensure `flashOffset` and `blockCount` match your target board's Flash capacity—e.g., 1MB offset + 3MB partition for RP2350, or 1MB offset + 1MB partition for RP2040.)*

---

## Example Serial Session

```text
Booting RP2040 Pure-Go Shell...
soypat/lfs mounted. Type 'help' for commands.
rp2040:/> df
Filesystem     Total      Used     Avail   Use%
rp2040-lfs   1024 KB     16 KB   1008 KB     1%
Entries: 0 files, 0 dirs (logical data: 0 B)
rp2040:/> mkdir test
rp2040:/> write a.txt hello
rp2040:/> write test/c.bin wlslidje==
rp2040:/> cd test
rp2040:/test> ls
[FILE] c.bin (11 B)
rp2040:/test> cat ../a.txt
hello
rp2040:/test> cd
rp2040:/>
```

---

## Technical Notes & Pitfalls

1. **Page-Based Addressing in `soypat/lfs`:**
   In `soypat/lfs`, `ReadBlocks`, `WriteBlocks`, and `EraseBlocks` all pass `startBlock` and `numBlocks` indexed by **`pageSize` (256 bytes)** rather than the 4096-byte erase sector size. `adapter.go` converts page indices into byte offsets for `ReadAt`/`WriteAt` and into 4KB sector indices for `EraseBlocks`.
2. **Explicit `Close()` Required:**
   `soypat/lfs` commits file metadata and CTZ skip-lists to Flash upon `f.Close()`. Failing to close a written file will result in a `0 B` entry after reboot.
3. **Firmware Partition Protection:**
   Always keep `flashOffset` (default `1MB`) larger than your compiled binary size. Check your firmware footprint anytime with:
   ```bash
   tinygo build -target=pico2 -size=short .
   ```
