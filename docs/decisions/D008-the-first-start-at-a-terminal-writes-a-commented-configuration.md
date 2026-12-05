# D8. The first start at a terminal writes a commented configuration

Status: Decided.

Before this decision, usql made no configuration directory. A new user had
to find where `config.yaml` and `init.sql` go, and `_samples/config.yaml`
holds example connections with passwords, so it cannot be copied as it is.
On 2026-12-06, the maintainer asked that usql write the two files when the
directory does not exist.

The maintainer decided on 2026-12-06:

1. When the configuration directory of usql does not exist, usql makes it
   and writes `config.yaml` and `init.sql` in it. When the directory exists,
   usql writes nothing, even when a file is missing. So a user who removes a
   file does not get it back.
2. usql does this only when it starts at a terminal. A run with `-c`, `-f`,
   `--dump`, or from a pipe, writes nothing, so that a script or a CI job
   does not change the home directory.
3. `config.yaml` is a template in the binary, `env/defaults/config.yaml`.
   Each key is commented out and shows its default, so the file changes no
   setting. A later change of a default in usql still reaches a user who has
   the file. A default that comes from the environment, such as the pager,
   has a comment that says where it comes from.
4. `init.sql` holds only comments, which say when usql runs it and what it
   can hold.

The directory and the files can come to hold passwords, so only the user
can read them. `TestDefaultConfigShowsDefaults` removes the `#` of each key
of the template, and fails when a key of the sections usql, print, charts,
history and editor is missing, or when a value is not its default.
