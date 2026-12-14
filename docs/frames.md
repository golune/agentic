# Terminal captures

Captured at 100 × 28 using a Linux PTY and Charm CVT. These fixtures simulate agent responses and a permission request. Plain text omits colors and the cursor.

## Welcome

```text
  ◆ Agentic                                                                        Local workspace



                   ▄▀█ █▀▀ █▀▀ █▄░█ ▀█▀ █ █▀▀
                   █▀█ █▄█ ██▄ █░▀█ ░█░ █ █▄▄

                   ~

                   Start a session   /refresh to scan
                    › Freebuff                  freebuff
                      Kilo Code                 kilo
                      Kilo Code · structured    ACP
                      OpenAI Codex              codex
                      Codex · structured        app-server









 ▌
 ▌› Enter to launch  ·  / for commands
 ▌
  ↑↓ choose   Enter open   / commands   Ctrl+N new   Ctrl+Q quit
```

## Structured turn

```text
  ◆ Agentic                                                                    2 sessions · 2 live
                          Codex · structured  ~                                             running
  SESSIONS                You
                          Check the new width helper
 ! Codex · structured
   agxsrxp51c             Command
 ● Docs                   go test ./...
   agxsrxp51c
                          Result
                          Exit 0

                          Codex
                            All tests passed. The new helper handles Unicode text.

                              func width(s string) int {
                                  return ansi.StringWidth(s)
                              }







                          ▌
                          ▌› Send a message…
                          ▌
  Approval pending   Ctrl+P review
```

## Review

```text
  ◆ Agentic                                                                    2 sessions · 2 live
                          Codex · structured  ~                                             running
  SESSIONS                You
                          Check the new width helper
 ! Codex · structured
   agxsrxp51c             Command
 ● Docs                   go test ./...
   agxsrxp51c
                          Result
                          Exit 0

                              Permission request · ↑↓ inspect
                              item/commandExecution/requestApproval
                              {
                                "command": "go vet ./...",
                                "reason": "Check the package"
                              }
                              y approve   n decline   Esc back






                          ▌
                          ▌› Send a message…
                          ▌
  Approval pending   Ctrl+P review
```

## Completions

```text
  ◆ Agentic                                                                    2 sessions · 2 live
                          Codex · structured  ~                                             running
  SESSIONS                You
                          Check the new width helper
 ● Codex · structured
   agxsrxp51c             Command
 ● Docs                   go test ./...
   agxsrxp51c
                          Result
                          Exit 0

                          Codex
                            All tests passed. The new helper handles Unicode text.

                              func width(s string) int {
                                  return ansi.StringWidth(s)
                              }


                           /rename       Edit session title
                           /resume       Attach or relaunch
                           /restart      Start a fresh process
                           /refresh      Scan for agents
                           /resources    Sample CPU and memory
                          ▌
                          ▌› /re
                          ▌
  ↑↓ choose   Tab complete   Enter run   Esc cancel   // forward
```
