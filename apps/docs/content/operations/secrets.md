---
title: "Working with secrets"
description: "Decide with a policy what each service can read, move secrets in and out with a JSON file, and run a program with secrets in its environment."
---

# Working with secrets

This page is for the person who decides what each service can read, puts the secrets in, and starts programs that need them.

## Policies

A policy is the list of rules the daemon stores for one client. Each rule has a `path`, a list of `capabilities` and an optional `description`. The daemon checks the policy on every call an application makes, so a change applies from the next call, without a restart and without a new certificate. Rules only grant: there is no deny rule, so one rule cannot take back what another allows.

This policy lets the client `my-app` read its own `production` secrets and nothing else:

```json
{
  "client_name": "my-app",
  "rules": [
    {
      "path": "my-app/production/*",
      "capabilities": ["read", "list"],
      "description": "Read my-app's own production secrets"
    }
  ]
}
```

> [!WARNING]
>
> **A path starts with a client name, not with a namespace.** `production/*` grants nothing. The daemon accepts such a rule without a message, and the reads it was meant to allow are refused.

A client that was just registered has a default policy: `read` and `list` on `common/*` and on its own `my-app/*`. A client that has no policy can read nothing.

Policies limit applications. The admin API checks no policy, so whoever holds an admin certificate can read and change every secret.

### Capabilities

| Capability | What it allows |
| --- | --- |
| `read` | Reading a matching secret with `GetSecret`. |
| `list` | Together with `read`, returning the secret from `ListSecrets`, which [`gaia exec`](/reference/cli/exec) and the list calls of the client libraries use. `list` alone returns nothing. |
| `write` | Nothing today. The API that applications call only reads. |
| `delete` | Nothing today, for the same reason. |

A rule with `read` alone is enough for a service that only calls `GetSecret`. The example also grants `list`, so that the service can load its secrets as a set, and because the `gaia doctor` check [`policy.access`](/troubleshooting/policy.access) fails for a policy that grants `list` nowhere.

### How a path matches

The daemon checks a path of the form `client/namespace/id`, where `client` is the client that owns the secret.

| Rule path | What it matches |
| --- | --- |
| `my-app/production/database_url` | That one secret. |
| `my-app/production/*` | Every secret in the namespace `production` of `my-app`. |
| `my-app/production/db-*` | The secrets there whose id starts with `db-`. |
| `my-app/*/database_url` | `database_url` in every namespace of `my-app`. |

A `*` at the very end behaves in two ways. After a `/` it matches everything below that point. Directly after other characters, as in `db-*`, it completes one part of the path and never crosses a `/`. A `*` in the middle of a path stays within one part too.

If a path ends in `*`, that last `*` is its only wildcard: a `*` earlier in the same path is read as an ordinary character. Each of these rules therefore matches no secret:

| Rule path | Why it matches nothing |
| --- | --- |
| `my-app/production` | It names a namespace, not a secret, and has no wildcard. |
| `my-app*`, `my-app/prod*` | The final `*` cannot cross the `/` that follows. |
| `*/production/*`, `my-app/*/*` | The earlier `*` is read as an ordinary character. |

Neither [`gaia policy validate`](/reference/cli/policy-validate) nor `gaia policy set` checks whether a path can match anything. See [Test a policy](#test-a-policy).

### Shared secrets in `common`

Secrets stored for the client `common` are shared. Their paths have the same three parts, so the secret `log_level` in its namespace `common` has the path `common/common/log_level`.

- `GetSecret` reaches shared secrets only in the namespace `common`. To read `log_level` there, a client needs a rule that matches `common/common/log_level`. A rule for `common/log_level` matches nothing.
- Shared secrets in any other namespace are returned by `ListSecrets` and `gaia exec` only.
- A client's own namespace hides the shared namespace of the same name. If `my-app` has its own `production`, the shared `production` secrets are neither read nor listed for it.

### Other clients' secrets

In general, no rule gives a service the secrets of another client. `GetSecret` takes a namespace and an id, not a client name, and `ListSecrets` returns only the caller's own secrets and the shared ones. So a rule for `user-service/production/*` in the policy of `my-app` grants nothing. The one exception is a namespace named like the client that owns it, as [Concepts](/concepts#when-a-fetch-fails) describes. To share a value between services, store it under `common`.

### Set a policy and read it back

Save the policy as `my-app-policy.json`, apply it, and print what the daemon stored. Run these commands where you run your other admin commands. In the [Docker Compose setup](/deployment/docker-compose) they run in the `admin` container, so the policy file must be in a folder that the container mounts.

```sh
gaia policy set my-app my-app-policy.json
gaia policy get my-app
```

> [!WARNING]
>
> `gaia policy set` replaces the whole policy. Rules that are not in the file are removed, and the service loses that access on its next call. [`gaia policy delete`](/reference/cli/policy-delete) removes every rule, so the client can read nothing until you set a policy again.

The `client_name` in the file must be the name you give on the command line. The command does not check that such a client is registered, so check the spelling: registering a client later replaces a policy stored under its name with the default one.

[`gaia policy get`](/reference/cli/policy-get) prints readable text, not a policy file, so keep the file you applied. The **Export Policy** action of the TUI writes a stored policy as a JSON file that `set` accepts.

### Set a policy at registration

`--policy` applies the file in the same step that creates the client and writes its certificate bundle:

```sh
gaia clients register my-app -o ./certs/my-app --policy my-app-policy.json
```

Here the policy is stored for the client being registered, whatever `client_name` the file has. If the file is refused, the command fails but the client is already registered and keeps the default policy, which is wider than the example above. Correct the file and run `gaia policy set`. See [`gaia clients register`](/reference/cli/clients-register) for the flags.

### Test a policy

A policy can pass every check and still grant nothing, so test what it does:

1. `gaia policy validate my-app-policy.json` checks the form of the file before you set it: valid JSON, a client name, at least one rule, and a path and known capabilities in each rule.
2. After `set`, run the service and let it read one secret that it needs. Then make it ask for one that it must not get, and expect `PERMISSION_DENIED`. The [integration guides](/integrations) show how a service reads a secret with its own bundle.

`gaia doctor --client my-app` is not this test. Its check `policy.access` passes as soon as any rule grants `list`, whatever its path.

### When a read is refused

A refused `GetSecret` returns `PERMISSION_DENIED`, and the message names the path that the daemon checked. The Go client library reports it like this:

```text
rpc error: code = PermissionDenied desc = permission denied: client my-app cannot read my-app/staging/database_url
```

Compare that path with the rules in `gaia policy get my-app`. The daemon refuses before it looks for the secret, so the same answer comes back whether or not the secret exists. `NOT_FOUND` means that the policy allows the path and nothing is stored there.

A listing does not fail for a secret that the policy does not allow: it leaves the secret out, and the daemon log says how many were left out. For a client that has no policy at all, the listing itself is refused with `client my-app has no policy`, and the Go client library reports this as soon as it connects.

The daemon log records a read that succeeded, as `secret accessed`, but has no line for a refused `GetSecret`. With [audit logging](/operations/audit-logging) on, refused calls are recorded. For the other status codes, see [When a fetch fails](/concepts#when-a-fetch-fails) and the [policy.access](/troubleshooting/policy.access) check.

## Import and export

[`gaia secrets import`](/reference/cli/secrets-import) puts the secrets of a JSON file into the daemon, and [`gaia secrets export`](/reference/cli/secrets-export) writes stored secrets back out. Both need the admin certificate and an unlocked daemon. The CLI has no command for a single secret: to add one from the command line, import a file with one entry. In the [Docker Compose setup](/deployment/docker-compose) these commands run in the `admin` container, so a file to import must be in a folder that the container mounts.

### The file

A file has three levels: the client that owns the secrets, the namespace, and the secret ids with their values. This one holds two secrets of `my-app` and one shared secret.

> [!WARNING]
>
> A file to import holds its secrets in the clear. Make it readable by you only, keep it out of version control, and delete it after the import.

Save this as `secrets.json`:

```json
{
  "my-app": {
    "production": {
      "database_url": "postgres://my-app:made-up@db.example.com/my_app",
      "api_key": "made-up-api-key"
    }
  },
  "common": {
    "common": {
      "log_level": "info"
    }
  }
}
```

- Every client in the file must already be [registered](/reference/cli/clients-register). `common`, for [shared secrets](#shared-secrets-in-common), always exists.
- Client names, namespaces and ids are 1-63 lowercase letters, digits, hyphens or underscores, and start and end with a letter or a digit.
- Every value is a string. Write `"5432"`, not `5432`.

### Import a file

```sh
chmod 600 secrets.json
gaia secrets import secrets.json
```

An import is all or nothing. If one name breaks the rule, one client is not registered or one secret already exists, the command fails and writes nothing.

To change secrets that exist, add `--overwrite`. It replaces the secrets that are in the file and leaves all others as they are. An import never removes a secret.

```sh
gaia secrets import --overwrite secrets.json
```

Once the import has succeeded, delete the file:

```sh
rm secrets.json
```

### Export secrets

| Flags | What is exported |
| --- | --- |
| none | Every secret of every client, `common` included. |
| `--client my-app` | The secrets that `my-app` owns. Shared secrets are not added. |
| `--client my-app --namespace production` | One namespace of that client. `--namespace` needs `--client`. |

The result has the same shape as the file above. It holds secrets only: no clients, certificates or policies.

A secret that the daemon cannot decrypt, for example in a damaged database, is not in the file. The command names each one on standard error and ends with the error `the export is incomplete`, so do not take that file for a full backup.

Version 0.0.2 does not tell you about such secrets, and it drops every null character (U+0000) from a value. In YAML it also writes values such as `true` or `0123` without quotes, so another program may not read them as text. Use JSON with that version.

> [!WARNING]
>
> An export is every selected secret in the clear. Write it to a new file that only you can read, and delete it as soon as you have used it.

`mktemp` creates such a file. A `umask` is not enough for a file that already exists, because the file keeps its old permissions.

```sh
export_file=$(mktemp)
gaia secrets export --client my-app > "$export_file"
```

Check that the export succeeded. When it fails, for a client that does not exist or a daemon that is locked, the file is not empty: it holds a partial result and the error message. A namespace that does not exist is not an error: the result holds no secrets.

`--format yaml` writes YAML for reading only. `gaia secrets import` reads JSON, and the YAML output does not quote every value that needs it, so a YAML parser can change a value such as `true` or `0123`.

### Change secrets through a file

A round trip changes many values at once:

1. Export to a new file, as above.
2. Edit the values in `"$export_file"`.
3. Import it over the stored secrets:

   ```sh
   gaia secrets import --overwrite "$export_file"
   ```

4. Delete the file:

   ```sh
   rm "$export_file"
   ```

To copy secrets into another Gaia daemon, register the same client names there first. The import does not create clients.

## Run a command with secrets

[`gaia exec`](/reference/cli/exec) reads secrets from the daemon, adds them to the environment as variables, and runs your command as a child process. It suits a program that takes its configuration from environment variables.

### Which secrets it gets

`gaia exec` asks with the certificate that its configuration names:

| Certificate | Secrets |
| --- | --- |
| The admin certificate, which the configuration on your admin machine names | The shared secrets of `common` only. No client's own secrets. |
| A client's bundle | That client's own secrets and the shared ones, where its policy grants both `read` and `list`. |

To run a program as `my-app`, give `gaia exec` a configuration that names the bundle of that client. For a bundle in `./certs/my-app` and a daemon on the same machine, save this as `my-app-client.yaml`:

```yaml
daemon:
  listen_addr: 127.0.0.1:50051
tls:
  certs_directory: ./certs/my-app
gaia_client_cert_file: my-app.crt
gaia_client_key_file: my-app.key
```

Then list what the program would get. `--dry-run` prints the names of the variables, never the values, and runs nothing:

```sh
gaia -c my-app-client.yaml exec --dry-run
```

`-n production` keeps one namespace. It narrows the shared secrets too: they come only with `-n common`, and then only those in the shared namespace `common`. So with the admin certificate, any other `-n` gives nothing.

### Variable names

A variable is named `GAIA_`, the namespace, `_` and the id, in upper case. Any character that is not a letter, a digit or `_` becomes `_`. For the secret `production/database_url`:

| Flags | Variable |
| --- | --- |
| none | `GAIA_PRODUCTION_DATABASE_URL` |
| `--strip-prefix` | `PRODUCTION_DATABASE_URL` |
| `--no-namespace` | `GAIA_DATABASE_URL` |
| `--strip-prefix --no-namespace` | `DATABASE_URL` |

A secret replaces an inherited variable of the same name.

Two secrets can end up with one name, such as `api-key` and `api_key` in one namespace. With `--no-namespace` the command then does not run, and the error names both secrets. Without it, one of the two wins, and not always the same one.

### Run the command

Put `--` before the command. Without it, `gaia` reads the command's flags as its own.

```sh
gaia -c my-app-client.yaml exec -n production --strip-prefix --no-namespace -- sh -c 'echo "DATABASE_URL has ${#DATABASE_URL} characters"'
```

Replace the `sh -c` part with your program, for example `node server.js`. To use a variable on the command line itself, keep the single quotes: in double quotes your own shell fills the variable in before `gaia` runs.

- When the daemon is locked or cannot be reached, the command is not started and `gaia exec` exits with 1.
- When the command runs, `gaia exec` exits with its exit status. A command that is ended by a signal gives 255, and a command that cannot be started gives 1.
- Finding no secrets is not an error. The command starts anyway, so read the `Injected` line that `gaia exec` prints to standard error.
- The values are read once, before the command starts. After you change a secret, restart the command.

### Stop the command

`gaia exec` does not pass signals on to the command.

- Ctrl+C in a terminal reaches both. `gaia` ends at once, while your program may still be shutting down.
- A signal sent only to the `gaia` process ends `gaia` and leaves your program running. To stop the program, signal it, or signal the whole process group.

This matters for a service manager or a container that has to stop your program cleanly. There, let the program read its secrets itself, with a [client library](/integrations).

### Who can see the values

> [!WARNING]
>
> Environment variables are not private. Other processes of the same user, and the root user, can read the environment of your command, and every program that the command starts inherits it.

Where that matters, do not use `gaia exec`. The services in the [integration guides](/integrations) read their secret over the API and keep it in memory.
