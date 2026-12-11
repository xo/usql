# Decisions

Every decision this project made is a file in this folder, one per decision,
named by its number and its title. This table is the index. Find the number
here, then open the file.

Each file opens with its status. "Decided" means a maintainer chose it.
"Proposed" means an agent or a peer session suggested it and no maintainer has
confirmed it.
"Open" means nobody has chosen yet. A decision that changes an earlier one
says so in its status, as "Amends D1", and the earlier one says it back, as
"Amended by D3". Read the status before the decision.

A new decision gets the next number and a file of its own. Add its row here.
`TestTheDecisionIndexIsComplete` fails when a decision has no row or a row is
wrong, and it prints the row to add. D2 holds the layout.

`dburl` and `dbmeta` keep their own decision logs with the same numbering. A
reference to one of theirs names the repository, as in "dburl's D22".

| # | Decision | Status |
| --- | --- | --- |
| [D1](D001-every-xo-repository-is-set-up-for-coding-agents-the-same-way.md) | Every xo repository is set up for coding agents the same way | Decided |
| [D2](D002-a-large-project-keeps-one-file-per-decision.md) | A large project keeps one file per decision | Decided |
| [D3](D003-no-metadata-reader-is-written-in-usql.md) | No metadata reader is written in usql | Decided |
| [D4](D004-usql-reads-all-metadata-from-dbmeta-at-once.md) | usql reads all metadata from dbmeta, at once | Decided |
| [D5](D005-a-driver-field-that-describes-the-database-moves-to-dbmeta.md) | A driver field that describes the database moves to dbmeta | Decided |
| [D6](D006-every-setting-has-a-section-and-one-way-to-set-it.md) | Every setting has a section, and one way to set it | Decided. Amended on 2026-11-30 by W90 |
| [D7](D007-a-release-builds-only-for-a-version-tag.md) | A release builds only for a version tag | Decided |
| [D8](D008-the-first-start-at-a-terminal-writes-a-commented-configuration.md) | The first start at a terminal writes a commented configuration | Decided |
| [D9](D009-the-command-is-the-package-cli-which-another-program-can-run.md) | The command is the package cli, which another program can run | Decided. Amended on 2026-12-12 by W94 |
