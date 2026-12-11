# D9. The command is the package cli, which another program can run

Status: Decided. Amended on 2026-12-12 by W94.

Before this decision, the code of the command usql was in package main, so
no other program could import it. W84 left one question open: whether the
hail shell links usql into one binary in the browser, or loads usql as a
second WebAssembly module. On 2026-12-11, the maintainer asked for a demo of
usql on usql.app that runs in the browser, inside the hail shell, with only
the sqlite3wasm driver and two databases that the page loads.

The maintainer decided on 2026-12-11:

1. hail links usql into one Go build of its browser shell, as a command. A
   browser cannot start a process, so usql runs in the process of the shell.
   This answers the open question of W84.
2. The code of the command moves from package main to the package
   `github.com/xo/usql/cli`. `main.go` calls `cli.Main` and exits with its
   status. The command line, the output and the exit status of the binary
   stay the same.
3. `cli` exports only `Main` and `Config`. `Config` gives a run its command
   line, its standard input, output and error, a terminal, its working
   directory and its environment. A field that is not set takes the value of
   the process. A terminal of the caller, an `rline.Terminal`, takes the
   place of standard input and output, where no file descriptor reaches a
   terminal.
4. usql keeps its settings, its variables and its environment in the
   process, so only one call of `Main` runs at a time. When `Config` gives
   an environment, `Main` puts it in the process while usql runs, and puts
   the old one back when usql ends.
5. The program that joins hail and usql lives in usql-site, so neither
   repository imports the other. It adapts the invocation of a hail applet
   to a `Config`.

The first version of `Config` does not give usql the files of the shell or
a way to run a program. In the browser, `\i`, `\o`, `\w`, `\copy`, `\!`,
the pager and the editor report an error, the history and `config.yaml` stay
in memory, and usql reads no `init.sql`. W84 holds that work.

On 2026-12-12, W94 added the fields `Files` and `Runner` to `Config`.
`Files` is the file system that usql reads and writes. `Runner` runs the
shell of `\!`, the editor and the other programs of usql. A field that is
not set gives the files or the programs of the process. The history file
and the pager still use the process.

Where the system cannot name the user, usql takes the user from `USER` and
`HOME`. In a browser, `os/user` keeps the answer of its first call in the
process, and the shell can make that call before `Main` puts the environment
of the caller in place.

`TestMainOnATerminalOfTheCaller` runs `Main` on a terminal in memory, as the
browser does. It also passes as WebAssembly under Node, built with
`-tags 'no_drivers sqlite3wasm'`.
