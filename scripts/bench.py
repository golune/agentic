"""Compare two Agentic binaries in a 96x24 Linux PTY. No real providers."""

import fcntl
import os
import pty
import select
import statistics
import struct
import subprocess
import sys
import tempfile
import termios
import time
from pathlib import Path

binary = os.path.abspath(sys.argv[1])
sandbox = tempfile.TemporaryDirectory(prefix="b")
home = Path(sandbox.name)
mock = home / "kilo"
mock.write_text("""#!/usr/bin/env python3
import json,os,sys,time
for line in sys.stdin:
    v=json.loads(line)
    m=v.get('method')
    result={}
    if m=='initialize':result={'protocolVersion':1}
    if m=='session/new':result={'sessionId':'s'}
    if m=='session/prompt':
        if os.getenv("TEST_CHAT"):
            print(json.dumps(dict(id='check',method='session/request_permission',
                params=dict(sessionId='s',toolCall=dict(title='ReviewLocalTest'),
                options=[dict(kind='allow_once',optionId='once'),dict(kind='reject_once',optionId='no')]))),flush=True)
            answer=json.loads(sys.stdin.readline())
            assert answer['result']['outcome']==dict(outcome='selected',optionId='once')
        with open('calls','a') as f: f.write('x')
        for i in range(60):
            print(json.dumps(dict(method='session/update',params=dict(sessionId='s',update=dict(sessionUpdate='agent_message_chunk',content=dict(type='text',text='word '))))),flush=True)
            time.sleep(.05)
        result={'stopReason':'end_turn','usage':{'totalTokens':200}}
    print(json.dumps(dict(id=v.get('id'),result=result)),flush=True)
""")
mock.chmod(0o700)
if "--attach" in sys.argv:
    shell = home / "codex"
    shell.write_text("#!/bin/sh\necho PTY_READY\nexec cat\n")
    shell.chmod(0o700)
fd, slave = pty.openpty()
fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 96, 0, 0))
env = dict(XDG_RUNTIME_DIR=str(home), HOME=str(home), TERM="xterm-256color", COLORTERM="truecolor",
           LANG="C.UTF-8", PATH=str(home) + ":/usr/bin:/bin")


if "--chat" in sys.argv:
    env["TEST_CHAT"] = "1"


def read(seconds, target=None):
    end = time.monotonic() + seconds
    buf = bytearray()
    while time.monotonic() < end:
        if select.select([fd], [], [], max(0, end - time.monotonic()))[0]:
            chunk = os.read(fd, 65536)
            if target:
                buf.extend(chunk)
                if target in buf:
                    return
    if target:
        raise RuntimeError((target, buf[-300:]))


def send(data, seconds=.28):
    os.write(fd, data)
    read(seconds)


def stats():
    ticks = rss = 0
    for pid in [proc.pid, supervisor]:
        fields = Path(f"/proc/{pid}/stat").read_text().split()
        ticks += int(fields[13]) + int(fields[14])
        rss += int(fields[23]) * os.sysconf("SC_PAGE_SIZE")
    return ticks / os.sysconf("SC_CLK_TCK"), rss / 1048576


def measure(label):
    begin = time.monotonic()
    cpu, _ = stats()
    read(4)
    end, rss = stats()
    percent = 100 * (end - cpu) / (time.monotonic() - begin)
    print(label, "CPU%", round(percent, 2), "RSS MiB", round(rss, 2), flush=True)


start = time.monotonic()
proc = subprocess.Popen([binary], stdin=slave, stdout=slave, stderr=slave,
                        cwd=home, env=env)
try:
    read(4, b"Any key")
    print("intro ms", round(1000 * (time.monotonic() - start), 1))
    read(.4)
    send(b" ", 1.3)
    supervisor = next(int(child)
                      for f in Path(f"/proc/{proc.pid}/task").glob("*/children")
                      for child in f.read_text().split())
    if "--attach" in sys.argv:
        send(b"/room Bench\r")
        send(b"/add codex-pty\r\rShell\x13", .8)
        attach, detach = [], []
        for _ in range(10):
            for samples, marker in ((attach, b"PTY_READY"), (detach, b"collaborative")):
                start = time.monotonic()
                os.write(fd, b"\x1b[18~")
                read(2, marker)
                samples.append((time.monotonic() - start) * 1000)
                read(.12)
        print("F7 attach / detach median ms", round(statistics.median(attach), 2),
              round(statistics.median(detach), 2))
        sys.exit()
    if "--chat" in sys.argv:
        # Chat library, new, project context, integration, current directory.
        send(b"/chat\r")
        send(b"\r")
        send(b"\x1b[B\r")
        send(b"\r")
        send(b"\x13", .8)
        os.write(fd, b"Check the release\r")
        read(3, b"pending")
        os.write(fd, b"\x1b[1;2C")
        read(3, b"ReviewLocalTest")
        send(b"\r")
        send(b"\x1b[B\r")
        measure("chat stream")
        assert (home / "calls").read_text() == "x"
        sys.exit()
    measure("dashboard")
    send(b"/room Bench\r")
    for name in (b"Alpha", b"Beta"):
        send(b"/add kilo\r\r" + name + b"\r\r", .55)
    read(1.2)
    measure("room")
    latency = []
    # Distinct non-ASCII glyphs avoid matching ANSI control bytes.
    for char in "αβγδεζηθικλμνξοπρστυ":
        start = time.monotonic()
        os.write(fd, char.encode())
        read(2, char.encode())
        latency.append((time.monotonic() - start) * 1000)
        read(.07)
    print("key ms median", round(statistics.median(latency), 2))
    send(b"\r")
    measure("stream")
    read(2.5)
    assert (home / "calls").read_text() == "xx"
    send(b"/disband confirm\r")
    send(b"/new kilo-acp\r", .8)
    send(b"single\r")
    measure("single stream")
    assert (home / "calls").read_text() == "xxx"
    send(b"/stop\r")
finally:
    if "--attach" in sys.argv:
        send(b"/disband confirm\r")
    if "--chat" in sys.argv:
        send(b"\x1b")
        send(b"/stop\r")
    send(b"\x11")
    try:
        proc.wait(timeout=5)
    except subprocess.TimeoutExpired:
        proc.terminate()
        proc.wait(timeout=5)
        raise
    os.close(fd)
    os.close(slave)
    sandbox.cleanup()
