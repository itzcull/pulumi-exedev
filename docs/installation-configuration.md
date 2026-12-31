---
title: exe.dev Installation & Configuration
meta_desc: How to install and configure the exe.dev Pulumi provider.
layout: installation
---

## Installation

From a reviewed checkout of [itzcull/pulumi-exedev](https://github.com/itzcull/pulumi-exedev),
build and install the plugin:

```bash
make install
```

From the consuming Pulumi project, generate the SDK from the same binary:

```bash
pulumi package add /path/to/pulumi-exedev/bin/pulumi-resource-exedev
```

The TypeScript package is `@itzcull/exedev`. The Go import path is
`github.com/itzcull/pulumi-exedev/sdk/go/exedev`. Until the fork publishes a release,
install the same build on each machine that runs Pulumi.

## Configuration

| Config | Environment variable | Secret | Description |
|--------|----------------------|--------|-------------|
| `exedev:token` | `EXEDEV_TOKEN` | yes | Bearer API token. |
| `exedev:endpoint` | `EXEDEV_ENDPOINT` | no | Exec endpoint override (default `https://exe.dev/exec`). |

### API token

Generate a token scoped to the commands the resource lifecycle needs. A default
token only permits create/read; the full lifecycle requires `rm`, `resize`, `tag`,
`comment` and `rename`:

```bash
ssh exe.dev 'ssh-key generate-api-key --label=pulumi --exp=30d --cmds="new,ls,rm,resize,rename,tag,comment,share set-public,share set-private,share port,share receive-email,share access allow,share access disallow,domain add,domain rm,domain ls,ssh-key add,ssh-key remove,ssh-key list"'
```

`cmds` grants per subcommand, so multi-verb commands (`domain`, `share`,
`ssh-key`) list each subcommand; the outer single quotes preserve the spaces
in those subcommand strings through `ssh`.

Set it as a secret on the stack:

```bash
pulumi config set --secret exedev:token exe1.YOURTOKEN
```

or export it in the environment:

```bash
export EXEDEV_TOKEN=exe1.YOURTOKEN
```
