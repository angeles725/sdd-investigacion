# Driving PowerShell on a Windows host through an SSH tunnel

How to run **non-interactive PowerShell** on a live Windows host reached through a Cloudflare Access
tunnel, get its output back intact, and not lose an hour to the five failure modes below.

Written from a real `live-install` session (Hilton Cancún, 2026-08-01) where every one of these
failures happened in sequence. Evidence:
`corpus/sources/probes/trend-readrange/window-20260801T0430Z.txt` in that target.

**Scope.** This is the transport layer — how to make a remote command run and report truthfully. It
says nothing about what to run. Pair it with the target's own wrappers (`connect-ssh.sh`, `fetch.sh`
or equivalents) and with `SECRETS DISCIPLINE` (METHODOLOGY §12) when the host is a client production
machine: enumerate structure, never read credential files.

---

## 1. The transport

A target that ships an SSH-over-Access wrapper usually exposes two entry points:

| Wrapper | Shape | Use it for |
|---|---|---|
| `connect-ssh.sh "<cmd>"` | opens a local TCP forward, runs one command, exits | any command whose output is TEXT |
| `fetch.sh '<remote path>' [dest]` | forward + `scp` on a **different** local port | pulling BINARY files back |

Two ports exist on purpose: a binary stream through the interactive path gets mangled by PowerShell.
Do not fetch binaries through `connect-ssh.sh`.

## 2. Always use `-EncodedCommand`, never a quoted string

The wrapper passes your command to the remote default shell, which re-parses it. Quotes, `$`, `|`
and `:` do not survive. A plain `powershell -c "(Get-Date).ToString('s')"` comes back as:

```
At line:1 char:9
+ 2026-07-31T23:13:47
+         ~
You must provide a value expression following the '-' operator.
```

That output is not an error in your script — it is the shell **evaluating your script's own output**
as a new command. The value is right there; it just came back as a parse error.

**The fix** — base64 the script as UTF-16LE and hand it to `-EncodedCommand`:

```bash
PS='Write-Output ("RES " + (Get-Date).ToString("s"))'
B64=$(python3 -c "import sys,base64;print(base64.b64encode(sys.argv[1].encode('utf-16-le')).decode())" "$PS")
./connect-ssh.sh "powershell -NoProfile -EncodedCommand $B64"
```

On the remote hop nothing is re-parsed: the payload is plain base64, so it contains no quote, `$` or
`|` for the remote shell to touch.

<!-- SENTINEL-REMOTE-PS-LOCAL-QUOTING -->
**Where quoting still breaks: the LOCAL bash layer, before encoding.** Encoding protects the remote
hop only. The PowerShell text first has to get into a bash variable, and a bash single-quoted string
cannot contain a single quote. The example above is safe only because its source has none (it uses
`"s"`). Write the `.ToString('s')` form into `PS='...'` and bash silently drops the inner quotes
before encoding; `-EncodedCommand` then ships the already-damaged text and the failure surfaces on the
remote host (e.g. `Get-CimInstance : Consulta no válida`, 0x80041017), not as a local error. Measured
locally (bash + `python3` UTF-16LE base64 encode/decode round-trip, no remote host):

```
PS='Write-Output ((Get-Date).ToString('s'))'        # inner quotes end and restart the string
decoded payload: [Write-Output ((Get-Date).ToString(s))]       # quotes gone before encoding
```

**Rule:** never type PowerShell that contains `'` into a bash single-quoted string. Take the source from
a quoted heredoc (`<<'EOF'`, which disables all local expansion) or from a script file:

```bash
PS=$(cat <<'EOF'
Write-Output ((Get-Date).ToString('s'))
EOF
)
B64=$(python3 -c "import sys,base64;print(base64.b64encode(sys.argv[1].encode('utf-16-le')).decode())" "$PS")
# or, from a file: PS=$(cat remote-script.ps1)
```

The same demonstration with the heredoc decodes to `Write-Output ((Get-Date).ToString('s'))`, intact.
Safe forms: a quoted heredoc, or a file read with `cat`/`<`. Unsafe forms: a `'...'` assignment or
argument containing `'`, and an unquoted heredoc (`<<EOF`), which still expands `$` and backticks
locally.

<!-- SENTINEL-REMOTE-PS-LENGTH-CAVEAT -->
**Length caveat for file-sourced scripts.** UTF-16LE doubles the byte count and base64 adds a third,
so the payload is about 2.67x the source character count (4/3 x 2). Windows OpenSSH's default command
shell is `cmd.exe`, which caps a command line at 8191 characters. 8191 / 2.67 is about 3070, and the
`powershell -NoProfile -EncodedCommand ` prefix takes about 40 more, so keep the source under roughly
3 KB. A larger script does not fit: copy it to the remote with `scp` and run it there with `powershell -File <path>`.
(The kit ships no wrapper that does this for you; the encoding step is the one-liner above.)

<!-- SENTINEL-REMOTE-PS-NESTED-HOP -->
**Second hop: a nested `powershell -Command "…"` re-introduces the problem.** `-EncodedCommand`
covers the SSH-to-remote-shell hop only. If your script, once running inside the remote PowerShell
session, itself launches `powershell -Command "…"` (or `-c`), that inner string is parsed by the OUTER
interpreter first: `$_`, `$LASTEXITCODE` and other variables expand in the outer scope before they reach
the inner `-Command`, so they arrive empty. Same defect, one hop deeper. Fix: do not nest; run the code
in-process (`& { … }` or a script block). If a child process is required, pass it a nested
`-EncodedCommand` (encode the inner source as UTF-16LE base64 inside the outer script) or write it to a
remote script file and run `powershell -File`.

## 3. Tag your output lines and filter for the tag

Remote PowerShell interleaves your stdout with a **CLIXML** envelope (progress records, verbose
streams, error records) that can run to hundreds of lines. Prefix every line you actually want and
filter on the prefix:

```bash
PS='... Write-Output ("RES " + $x.Name + " " + $x.Length) ...'
./connect-ssh.sh "powershell -NoProfile -EncodedCommand $B64" | rg "^RES"
```

Without the tag you will `tail` the output, see CLIXML, and conclude the command failed when it
succeeded.

---

## 4. The five failure modes, in the order they will bite you

### 4.1 `.ToString(<format>)` on a value that is already a String

The single most expensive one, because **it fails silently in a loop**. Many helper scripts return
`PSCustomObject`s whose date-like field is already a **String**. Calling
`$x.Ts.ToString('yyyy-MM-dd')` then raises:

```
Cannot find an overload for "ToString" and the argument count: "1".
CategoryInfo: NotSpecified: (:) [], MethodException
FullyQualifiedErrorId: MethodCountCouldNotFindBest
```

With `$ErrorActionPreference='Continue'` the loop keeps going, **your counters keep incrementing**,
and not one line is written. The run reports `1403 rows` and the file holds only its header.

**Fix**: coerce, then slice — `('' + $x.Ts).Substring(0,19)`. Check the type before formatting:
`$x.Ts.GetType().Name`.

### 4.2 A called script overwrites your variables

Invoking another script with `&` runs it in a scope that can clobber the caller's common variable
names. A run that used `$out` for its destination path lost it to the callee's own `$out`, and wrote
nothing.

**Fix**: prefix driver variables so they cannot collide (`$zzOut`, `$zzAcum`), and prefer building
the whole result in memory, writing **once** at the end:

```powershell
$zzAcum = New-Object System.Collections.Generic.List[string]
# ... $zzAcum.Add(...) ...
Set-Content -Path $zzRuta -Value $zzAcum -Encoding ASCII
```

This is also an order of magnitude faster than `Add-Content` per row.

### 4.3 Chained invocations of the same script in one process return nothing

Calling a socket-owning script 22 times in a row inside a single PowerShell process yielded **0
rows**, while the same call in isolation returned all of them. Assume any script that binds a UDP or
TCP port is **not** re-entrant within a process.

**Fix**: one invocation per connection. Batch by grouping at the *script's own* parameter level (a
range list, a multi-instance argument) rather than by looping the invocation:

```bash
# 11 connections for 22 objects, not 22 connections and not one 22-iteration loop
... -Ranges '1,41' ...
```

### 4.4 `ssh` eats the stdin of your `while read` loop

A `while read ... done < list.txt` loop that calls the wrapper inside consumes the rest of the list
on the first iteration, so the loop runs exactly once. This looks like "only the first host
answered".

**Fix**: `... | rg ... < /dev/null` on the wrapper call, or `ssh -n`.

### 4.5 `set -- $spec` inside a `for` loop (zsh)

Splitting a spec line into positional parameters inside `for spec in "a b c"` did not split under
zsh: `$1` kept the whole line, and the output file was literally named `rr60-2004 2000 7f00... .txt`.

**Fix**: use a shell function with real parameters, and quote nothing you intend to split:

```bash
cosecha () {  # $1=dev $2=net $3=addr $4=ranges $5=count
  ...
}
cosecha 6005 6000 7f000001b4c5 "1,41" 60
```

---

## 5. Clean up what you created on a client host

Anything staged on the host (a zip to pull, a CSV) must be removed in the same window, and the
removal recorded in the probe file:

```powershell
Remove-Item $zzRuta -Force -ErrorAction SilentlyContinue
Write-Output ("RES limpio=" + (-not (Test-Path $zzRuta)))
```

A probe window that created files and does not show their deletion is unfinished.

## 6. Pulling many files: stage one archive, fetch once, delete

22 files over 22 `scp` sessions is 22 tunnel setups. Compress on the host, fetch the single archive,
then delete it:

```powershell
Compress-Archive -Path ($dst + '\*.mdb') -DestinationPath $zip -Force
```

Measured: 13.2 MB of source files → a 4 MB archive → one `fetch.sh` call.

## 7. Force text output with `-OutputFormat Text` (complements §3's CLIXML tagging)

_Source: pancaddia-leon-tunnel (TARGETS #32) corpus/retros/2026-09-22-monitor-jace-y-diagnostico-datos.md_

Without an explicit output format, PowerShell over SSH returns **CLIXML** (`#< CLIXML` +
`<Objs>...</Objs>` XML), and the progress stream adds noise to it. §3's tagged lines still survive; to get plain
text and silence progress at the source instead:

```bash
./connect-ssh.sh "powershell -NoProfile -OutputFormat Text -EncodedCommand $B64"
```

and prepend, inside the PowerShell source itself (before it runs anything that reports progress):

```powershell
$ProgressPreference = 'SilentlyContinue'
```

This adds `-OutputFormat Text` and `$ProgressPreference='SilentlyContinue'` on top of the
`-EncodedCommand` (base64 UTF-16LE) transport already documented in §2 — it does not replace it.

## 8. A machine-wide env var and a per-version JVM rule do not coexist by default `[#1900]`

When a lab posture sets a **machine-wide** environment variable such as `JAVA_TOOL_OPTIONS`
(`setx /M`), that variable is inherited by **every** JVM launch on the box — including JVMs the
bench is trying to run under a different, per-version configuration. A bench that needs one JVM
option set for version A and a different (or absent) one for version B cannot rely on the
machine-wide var alone: the two rules collide.

**Coexistence rule:**
- Every tooling invocation that cares about per-version JVM behavior must clear the machine-wide
  var for its own process first: `$env:JAVA_TOOL_OPTIONS=''` (PowerShell) before launching the JVM,
  so the process-level environment wins over the inherited machine-wide value for that invocation.
- A brand/version switch must explicitly **add or remove** the var as part of the switch, not
  assume the previous value still applies.

**The `setx /M ""` invalid-syntax trap.** `setx /M "JAVA_TOOL_OPTIONS" ""` does not clear the
variable — `setx` rejects (or silently no-ops) an empty-string value depending on the exact
invocation shape, so a script that assumes this clears the machine-wide var can leave the old
value in place while believing it removed it. Verify the clear by reading the value back
(`[Environment]::GetEnvironmentVariable('JAVA_TOOL_OPTIONS','Machine')`) rather than trusting the
`setx` exit code.

**Registry-vs-live-session distinction.** `setx /M` writes the machine environment to the
registry (`HKLM\...\Environment`). A session (interactive or SSH) already running when the
registry write happens does **not** see the new value until that session (or the service hosting
it) restarts — `[Environment]::GetEnvironmentVariable(...,'Machine')` reads the registry directly
and reflects the write immediately, but `$env:JAVA_TOOL_OPTIONS` in an already-open shell does not.
Treat "I wrote the registry" and "the live process sees the new value" as two different facts, and
verify against the live process (e.g. a fresh `powershell -EncodedCommand` invocation) rather than
the registry read alone.

Evidence: kit issue #1900 (niagara-reflow-block1.md §R1.6; `n4-boot-stderr.txt`).

**Same-named user-scope variable shadows the machine-scope one `[#2031]`.** The collision is not
limited to `JAVA_TOOL_OPTIONS`: for any variable except `Path` (which Windows concatenates, machine
value first, rather than shadowing), a user-scope value with the same name takes
precedence over the machine-scope value in that user's processes (a second OEM installer can leave one
behind), so a script that sets only the Machine scope can be silently defeated. A version-switch script
must set the variable at BOTH Machine and User scope, mirror it into the live process environment
(`$env:NAME = ...`; registry writes never reach an already-running process), and verify by the
tool's own behaviour rather than by service state. A service running as LocalSystem never sees an
interactive user's user-scope value, so the shadow affects CLI/interactive launches, not the daemon,
which is why the check must exercise the CLI. Niagara instance: `docs/howto/NIAGARA-N4-FRAMEWORK.md §7`.

## 9. Live-install: JNI dependent-DLL resolution needs `PATH`, not just `-Djava.library.path` `[#1580]`

When driving a live-install Windows lab over SSH to run a Java process that loads a JNI provider,
setting `-Djava.library.path` alone is not enough if that native library has its own **dependent**
DLLs (a DLL the JNI library itself links against). `-Djava.library.path` controls where the JVM's
classloader looks for the library you load directly; it does not change how Windows resolves that
library's *own* transitive DLL dependencies at OS load time — that resolution still follows the
process `PATH`.

**Fix:** set `PATH` alongside `-Djava.library.path` in the same remote invocation so the
dependent-DLL search succeeds:

```
set PATH=%PATH%;<bin>
```

Evidence: kit issue #1580 (B1212 §1212.2, wall 5).
