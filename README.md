# hostfacts-rpm

hostfacts-rpm prints the packages rpm has installed on the local host as one
record of the form [hostfacts](https://github.com/zinrai/hostfacts) prints,
so that it can be concatenated with hostfacts' records.

The packages are those `rpm -qa` reports, the interface rpm offers to
scripts. hostfacts-rpm reports facts only: it does not judge whether a
package is outdated or vulnerable, and does not send or store its output.

## Requirements

- A system that uses rpm, on amd64, whose rpm knows the tag
  `MODULARITYLABEL` (`rpm --querytags` lists it). Checked on AlmaLinux 8, 9
  and 10; the rpm of CentOS 7 and of openSUSE Leap 15.6 does not know it,
  and hostfacts-rpm stops there.
- `/etc/machine-id`, which systemd maintains

Root privileges are not needed.

## Installation

Download a package or the binary from
[Releases](https://github.com/zinrai/hostfacts-rpm/releases).

## Usage

```bash
$ hostfacts-rpm
```

Print the version:
```bash
$ hostfacts-rpm -version
```

- `-output FILE`: write to FILE instead of stdout. FILE is replaced in one
  rename, so a reader sees the previous run or this one, never a part; when
  the run fails, FILE is left as it was. It is created with mode 0644.

Merged with hostfacts' records, the examples here use `jq`:

```bash
$ { sudo hostfacts; hostfacts-rpm; } > "$(hostname).jsonl"
$ jq -r 'select(.kind == "rpm") | .data.packages[] | select(.name == "openssl-libs") | .version + "-" + .release' "$(hostname).jsonl"
```

## Output

One line, a record:

```
{"kind":"rpm","kind_version":1,"host":"node01","machine_id":"0123456789abcdef0123456789abcdef","generated_at":"2026-12-01T10:26:31Z","producer":"hostfacts-rpm","producer_version":"1.2.3","data":{"packages":[...]}}
```

Two schemas (JSON Schema 2020-12) define it, and the tests check the record
against both.

- record.schema.json of [facts-record](https://github.com/zinrai/facts-record):
  the form of a record, which every producer prints.
- [hostfacts-rpm.schema.json](hostfacts-rpm.schema.json): what
  hostfacts-rpm decides of it, the kind `rpm` with its `data`.

Every package rpm has installed is listed, a name once for each version and
architecture installed, such as several kernels. Each value is as rpm
reports it. Where rpm reports none, which it writes as `(none)`, the
property is left out: the epoch of most packages, the architecture and
source package of `gpg-pubkey`, the module stream of a package from none. The source package is its file name, such as
`openssl-3.2.2-6.el9_5.1.src.rpm`; how to read it is the consumer's
decision.

`host` and `machine_id` are read as facts-record says, so the record joins
with the records other producers print of the same host.

Within `kind_version` 1, properties of `rpm` are only added; removing or
renaming one, or changing what it means, raises it. How to read records over
the years is described in
[facts-record](https://github.com/zinrai/facts-record).

## License

This project is licensed under the [MIT License](./LICENSE).
