---
title: "Working with secrets"
description: "Write a client policy that lets one service read exactly the secrets it needs, set it, and see why a read is refused."
---

# Working with secrets

This page is for the person who decides what each service can read.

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
