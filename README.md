# go-coreutils

GNU coreutils reimplemented in Go. Each command lives in its own package and is
wired to a thin `cmd/<name>` entrypoint with [cobra](https://github.com/spf13/cobra).

## Requirements

- Go 1.24 or newer
- A C toolchain for `hostid` and `tty` (they call libc through cgo)

## Build and install

```sh
make build          # binaries are written to ./bin
make install        # or: go install ./cmd/...
make test           # run the test suite
make check          # gofmt + go vet + go test
```

Run a single command without installing it:

```sh
make run CMD=rev ARGS=README.md
# or
go run ./cmd/rev README.md
```

## Project layout

```
cmd/<name>/main.go        Thin entrypoint; builds the command and exits.
internal/<name>/          One package per command: flags, help text, logic.
internal/cli/             Shared cobra bootstrap.
internal/errors/          GNU-style diagnostics for file errors.
internal/fileutil/        Standard-input/file iteration and buffer sizing.
internal/version/         Version string shared by all commands.
```


## Implemented

- [x] `arch`
- [x] `basename`
- [x] `cat`
- [x] `cut`
- [x] `false`
- [x] `head`
- [x] `hostid`
- [x] `id`
- [x] `rev`
- [x] `sleep`
- [x] `true`
- [x] `tty`
- [x] `whoami`
- [x] `yes`

## Not yet implemented

- [ ] base32
- [ ] base64
- [ ] chcon
- [ ] chgrp
- [ ] chmod
- [ ] chown
- [ ] cksum
- [ ] comm
- [ ] cp
- [ ] csplit
- [ ] date
- [ ] dd
- [ ] df
- [ ] dir
- [ ] dircolors
- [ ] dirname
- [ ] du
- [ ] echo
- [ ] env
- [ ] expand
- [ ] expr
- [ ] factor
- [ ] groups
- [ ] hostname
- [ ] install
- [ ] join
- [ ] link
- [ ] ln
- [ ] logname
- [ ] ls
- [ ] md5sum
- [ ] mkdir
- [ ] mkfifo
- [ ] mknod
- [ ] mktemp
- [ ] mv
- [ ] nice
- [ ] nl
- [ ] nohup
- [ ] nproc
- [ ] numfmt
- [ ] od
- [ ] paste
- [ ] pathchk
- [ ] pinky
- [ ] pr
- [ ] printenv
- [ ] printf
- [ ] ptx
- [ ] pwd
- [ ] readlink
- [ ] realpath
- [ ] rm
- [ ] rmdir
- [ ] runcon
- [ ] seq
- [ ] sha1sum
- [ ] sha224sum
- [ ] sha256sum
- [ ] sha384sum
- [ ] sha512sum
- [ ] shred
- [ ] shuf
- [ ] sort
- [ ] split
- [ ] stat
- [ ] stdbuf
- [ ] stty
- [ ] sum
- [ ] sync
- [ ] tac
- [ ] tail
- [ ] tee
- [ ] test
- [ ] timeout
- [ ] touch
- [ ] tr
- [ ] truncate
- [ ] tsort
- [ ] uname
- [ ] unexpand
- [ ] uniq
- [ ] unlink
- [ ] uptime
- [ ] users
- [ ] vdir
- [ ] wc
- [ ] who

## License

See [LICENSE](LICENSE).
