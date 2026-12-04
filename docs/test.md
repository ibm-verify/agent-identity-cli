# ibm-agentid test

Tests a definition against its live target, without storing it. The data is the same as for [`create`](create.md).

```text
ibm-agentid test <resource> -d <file|->
ibm-agentid test <resource> --template
```

Only `server-connections` (alias `sc`) can be tested. See [`resources.md`](resources.md). A resource that cannot be tested has no `test` subcommand.

## Flags

| Flag | Meaning |
| :--- | :--- |
| `-d`, `--data` | The data: a path, or `-` for stdin. YAML or JSON. |
| `--template` | Print a skeleton of the data and exit. No sign-in is needed. |
| `-o`, `--output` | `yaml` (the default) or `json`. The format of the template and of the result. |

## Behavior

* The data is the definition of the object, as for `create`. It is checked before any sign-in, so a malformed file fails quickly and nothing is sent.
* Nothing is stored. The name is checked but not looked up, so the definition may or may not exist already.
* For a server connection, four checks run in order: `dns`, `transport`, `tls_handshake` and `auth`. When a check fails, the checks after it are skipped. `tls_handshake` runs only for `https` and for LDAP with `use_ssl`.
* The checks are printed on stdout, with the overall `result` (`pass` or `fail`). A failed check has a `code` and a `message`. The message names configuration fields, never secret values.
* The `auth` check is a real login attempt. The credentials are sent to the target, and repeated calls with wrong credentials can lock the account there. A note about this goes to stderr before each test.
* The command exits with status 0 when the result is `pass`. When it is `fail`, the checks are still printed and the command exits with an error, so that scripts can rely on the exit status.
* A request the server rejects, for example bad data, or `429` while too many tests are running, is an error shown as received. Nothing is printed on stdout.
* The call takes up to the `timeout_seconds` of the definition (30 seconds when it has none), plus a margin of 10 seconds.
* A secret in the data comes only from the file or stdin, never from the command line.

## Examples

```sh
ibm-agentid test server-connections --template > server-connection.yaml
# edit server-connection.yaml
ibm-agentid test server-connections -d server-connection.yaml
ibm-agentid test sc -d server-connection.yaml -o json
```
