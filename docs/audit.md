> Historical assessment. For current architecture and measurements, see [the overhaul work log](overhaul.md).

# Audit of b75f52f

The tracked tree was one Go module, one entry point and six internal packages.
The only local reference was Crush at 46995314c5553e96f72e73a48e8d2ab1cc8feb34.
Its license is FSL-1.1-MIT with a separate MIT notice for Kujtim Hoxha.
The earlier MIT-only description was incorrect. See [NOTICE](../NOTICE)
and the [publication audit](licensing.md). The ignored local executable
and configuration are runtime artifacts.

* main owned both terminal signals and child lifetimes. Shutdown killed all
  children on every normal exit. No startup path ever connected to a socket.
* supervisor had two concurrent PTY readers, synchronous client writes on the
  pump, no listener shutdown, no terminal sizing and no escape parser. A read
  boundary was treated as a newline, even inside UTF-8. Restart signalled twice
  then raced Wait. Deleting a session orphaned its process.
* session copied the entire history on each line, launched a goroutine per
  notification, let events reorder and shared a mutable creation pointer.
  The UI dropped events, appended an unbounded second transcript and could
  echo a prompt three times. PID samples remained after exit.
* discovery discarded every directory it enumerated, keyed aliases by filename
  and synchronously executed version probes without timeouts. Launch preferred
  registry templates over resolved executables. Generic --cwd and --model
  flags were assumed everywhere. Permission callbacks were unused.
* tui joined unconstrained content, with no alternate buffer, scroll viewport,
  height budget or width budget for the sidebar. It sliced titles and command
  input by byte. The unfocused input lost printable keys to global shortcuts.
  Slash search swallowed arguments. Help and pickers were footer strings,
  detach only returned text and all short IDs shared a timestamp prefix.
  Some commands mutated UI state off the event loop. No rendering tests existed.
* README advertised unsupported capabilities, authentication interactions,
  configuration flags, screenshots and persistence. The working-directory
  config was unsuitable as a trust boundary for a process control socket.

## Reference decisions

Crush internal/cmd/root.go and internal/ui/model/ui.go delegate terminal state
to Bubble Tea, keep mutations on Update and draw into rectangles. Reuse its
frameRenderer from model/framecache.go, list and focus/filter components used
by completions and dialogs, styles/grad.go and anim. Adapt the textarea,
landing, chat following, mouse routing and overlay layers to independent
process screens. Keep Glamour and Chroma for structured assistant text.
Crush chat, permissions and workspace types depend on its own agent,
database and tools. Agentic needs a separate protocol boundary for these.
Keep PTY terminal grids intact, including their native approval UI.

## Adaptive frontend follow-up

The earlier shared composer reduced the PTY size and intercepted slash
commands. Native focus now routes key, paste and pointer events into CVT.
F2 provides a separate dashboard command path. The adapter catalog carries
protocol and model capabilities into setup and presentation.

The earlier offset belonged to the client as a whole. Switching sessions
lost the viewport, and counting retained rows could not track output when
a full buffer rolled over. Each client now has a position per session.
The supervisor drains primary rows into a bounded ring, advances anchored
positions on pushes and tracks new output. CVT mode callbacks distinguish
mouse capture from local scrolling. An alternate grid never contributes
synthetic rows to primary history. Shrinking a primary grid moves displaced
rows into history before resizing so the cursor and most recent output survive.

Crush's shared animation clock now coordinates decorative and activity
updates. Generation checks invalidate old ticks when preferences change.
Startup no longer waits for discovery and supervisor negotiation before
drawing the first frame.
