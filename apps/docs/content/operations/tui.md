---
title: "Using the TUI"
description: "Start Gaia's terminal interface, what each of its screens does, and the keys that work there."
---

# Using the TUI

The TUI is the terminal interface for the administrator of Gaia. With it you unlock the daemon, manage records, clients, certificates and policies, and see the configuration.

**Read these before you use it:**

- The [Records](#records) screen shows secret values in clear text.
- In version 0.0.2, saving a value there turns it into one line, even if you changed nothing.
- In version 0.0.2, [Create Policy](#create-policy) replaces a client's policy without asking.

## Start the TUI

Run `gaia` with no command:

```bash
gaia
```

To use another configuration file, pass it with `--config`. A [`gaia dev`](/reference/cli/dev) daemon prints the path of its file:

```bash
gaia --config ./gaia-dev/gaia-config.yaml
```

On a [systemd install](/deployment/systemd), run it as the service user, `sudo -u gaia gaia`.

The TUI does not start the daemon. It connects to a running one as an administrator, with `ca.crt`, `gaia_client.crt` and `gaia_client.key` from the certificates directory. The configuration keys `gaia_client_cert_file` and `gaia_client_key_file` set other file names.

The right end of the header shows the daemon's state. It is checked every two seconds, or as often as `gaia_tui_tick_interval` says. The main menu changes with it, without a restart of the TUI.

| State | Meaning |
|-------|---------|
| `UNLOCKED` | The daemon answers and holds the key. Everything works |
| `LOCKED` | The daemon answers, but cannot read or write secrets until it is unlocked |
| `OFFLINE` | The TUI got no status: the daemon is not running, or the TUI cannot connect to it. [`gaia doctor`](/reference/cli/doctor) says which |

The TUI needs a real terminal of at least 30 by 8 characters. Set `NO_MOTION=1` or `REDUCE_MOTION=1` to skip the splash and turn the animations off.

## Messages

A colored bar above the key help at the bottom shows the result of what you did. The message goes away when another one replaces it, when you go back and when you open some of the screens.

| Sign | Meaning |
|------|---------|
| `●` | Information |
| `✓` | It worked |
| `▲` | A warning: read it before you go on |
| `✕` | An error. Look up its text in [Error messages](/troubleshooting/errors) |

While the TUI waits for the daemon, a spinner takes the place of the sign. A line in bold is a command to copy. When a message does not fit, its last line says how many lines are hidden: enlarge the terminal to read them.

## Screens

### Splash

A short animation at start. Any key skips it, except `q` and `Ctrl+C`, which quit. It looks the same in every daemon state.

### Main Menu

Choose **Manage Data**, **Manage Access**, **Settings** or **Quit**. **`Esc` on this screen quits the TUI.**

- Locked: **Unlock Gaia** appears first, and **Manage Data (Locked)** answers with a warning.
- Offline: **Manage Data (Offline)** answers with a warning. Start the daemon with [`gaia start`](/reference/cli/start).

### Unlock Gaia

Type the master passphrase and press `Enter`. `Esc` cancels. The entry is shown as `*`. After five wrong passphrases the daemon refuses further attempts for five minutes.

This screen is in the menu only while the daemon is locked. The command is [`gaia unlock`](/reference/cli/unlock).

### Data

The menu for records: **Add New Record** and **List All Records**. It opens only when the daemon is unlocked. If the daemon locks or stops while you are here, the next choice returns you to the main menu with a warning.

### Add Record

Fill in four fields and press `Enter` on the last one. `Tab` or `Enter` goes to the next field, `Shift+Tab` goes back, and `Esc` cancels.

| Field | What to enter |
|-------|---------------|
| Client | Choose with `↑` and `↓`. `common` holds [shared secrets](/operations/secrets#shared-secrets-in-common) |
| Namespace | A name. `common` is refused here |
| Key | A name |
| Value | Kept exactly as you enter it, and shown as you type. `Enter` submits, `Alt+Enter` or `Ctrl+J` starts a new line |

A name is 1 to 63 lowercase letters, digits, hyphens or underscores, and starts and ends with a letter or digit.

- **A record with the same client, namespace and key is overwritten without a question.** The old value is lost.
- You can paste a value of several lines, such as a PEM key. A pasted tab or control character shows as a sign, such as `␉`, and is stored as it was. The line break at the end of a single pasted line is left out.
- A paste that the field cannot hold exactly, for example one of more than 10,000 lines, is left out with a warning. Store such a value with [`gaia secrets import`](/reference/cli/secrets-import).
- Version 0.0.2 turns a pasted line break or tab into a space. With it, use [`gaia secrets import`](/reference/cli/secrets-import) for such a value.
- Applications can fetch a single shared secret only from the namespace `common`, which this form refuses. Write it with `gaia secrets import`.

If the daemon locks or stops while the form is open, submitting it shows the error.

To script this, use [`gaia secrets import`](/reference/cli/secrets-import).

### Records

The screen opened by **List All Records**. The clients are at the top left, the chosen client's secrets below them, and the chosen secret with its **value in clear text** on the right. A value too long for that side is cut off. To read it whole, use [`gaia secrets export`](/reference/cli/secrets-export).

| Key | Does |
|-----|------|
| `↑`, `↓` | Choose a secret, or a client when the client list has the focus |
| `Tab`, `Shift+Tab` | Switch between the two lists |
| `/` | Filter the list. `↓` or `↑` keeps the filter, `Esc` while typing clears it |
| `Enter` | Edit the value of the chosen secret |
| `d`, `Delete` | Delete the chosen secret, after a question |
| `b`, `Esc` | Back to **Data**. From the client list, back to the secrets |

While you type a filter, `Enter` opens the highlighted secret for editing. Press `Esc` to leave the editor without saving.

**Editing** replaces the value as soon as you press `Enter`, with no further question, and the old value is lost. `Esc` cancels, and `Enter` without a change saves nothing. `Alt+Enter` or `Ctrl+J` starts a new line. A tab or control character shows as a sign, such as `␉`. Keep the sign to keep the character. If the editor cannot hold a value exactly, it does not open: change that value with `gaia secrets import --overwrite`.

In version 0.0.2 the editor holds one line: **a value with line breaks or tabs, such as a PEM key, is shown with spaces in their place and saved that way, even if you changed nothing.** With that version, leave such a value with `Esc`, and change it with `gaia secrets import --overwrite`.

**Deleting** asks first, and the answer starts on **No, cancel**. `y` deletes, `n` or `Esc` keeps the secret. A deleted value cannot be brought back. No `gaia` command deletes a single record.

This screen opens only when the daemon is unlocked. Values already loaded stay on screen if the daemon locks afterwards.

### Access

The menu for **Manage Certificates** and **Manage Policies**. It opens in every daemon state.

### Certificates

The menu for **Create New Certificates**, **Register Client** and **List Existing Certificates**. It opens in every daemon state. **List Existing Certificates** answers with a warning while the daemon is locked or offline.

### Create Certificates

Creates a new certificate authority, a server certificate and an administrator's client certificate. Enter the three common names and the output directory. The directory is required: the `./certs` in the empty field is only an example.

It never replaces an authority: if the directory already has one, nothing is written. It works on files only, so it works while the daemon is locked or offline.

The form works once in each run of the TUI. Opening it again submits the same answers at once, so quit and start `gaia` again for a second set. To script this, use [`gaia certs generate`](/reference/cli/certs-generate).

### Register Client

Enter a name for the application and press `Enter`. The daemon registers the client and gives it the default policy: `read` and `list` on `common/*` and on its own names. The TUI writes `<name>.crt` and `<name>.key` into the certificates directory. The application also needs `ca.crt` from that directory.

The TUI refuses a name whose `.crt` or `.key` file already exists in that directory, before it asks the daemon. `ca` and `server` are therefore refused where the daemon keeps its own certificates. The message is `already exists; choose another client name`, with the path of the file in front.

A name that is already registered is refused, and so are `common`, `gaia`, `gaia_client` and the configured admin names. If the TUI cannot write the two files, the client is registered all the same and its key is lost, and the name cannot be registered again.

The form opens in every state, but registering works only while the daemon is unlocked. To get all three files in a directory of their own, use [`gaia clients register`](/reference/cli/clients-register).

### Registered Clients

The screen opened by **List Existing Certificates**. It lists each client's name and when it was registered, in UTC. `common` is in the list. **A revoked client stays in the list with no mark.** A list longer than the screen ends with the number of clients not shown.

It opens only when the daemon is unlocked. The TUI cannot revoke a client; the command for that is [`gaia clients revoke`](/reference/cli/clients-revoke).

### Policies

The menu for the policy actions below. [Working with secrets](/operations/secrets) explains what a rule grants. The menu opens in every daemon state, but while the daemon is locked or offline every action answers with a warning.

### Select Client

**View**, **Create New**, **Edit**, **Delete** and **Export Policy** first ask for the client. Choose with `↑` and `↓`, then `Enter`. `b` or `Esc` goes back.

`common` is in the list, but it is not an application. It can have no policy, so every action on it ends with an error. Version 0.0.2 lets you create one, and then cannot open, edit, delete or export it.

### All Policies

The screen opened by **List All Policies**: each client that has a policy, with its number of rules. `Enter` opens one, `/` filters, `b` or `Esc` goes back. The command is [`gaia policy list`](/reference/cli/policy-list).

### Policy

The rules of one policy: path, capabilities and description. `↑` and `↓` scroll. `b` or `Esc` goes to **All Policies**. If you came from **View Policy**, that list can be empty or out of date; press `b` again. The command is [`gaia policy get`](/reference/cli/policy-get).

### Create Policy

A client gets a policy when it is registered. If the chosen client has one, the TUI asks first:

| Choice | Does |
|--------|------|
| **Edit the existing policy** | Opens it in [Edit Policy](#edit-policy), with its rules |
| **Replace it with a new policy** | Starts from a template. The old rules are lost when you save. [Export](#export-policy) them first if you may want them back |
| **Cancel** | Goes back to the menu |

Version 0.0.2 does not ask, and **replaces the client's policy** when you save.

Start from a template:

| Template | Rules it writes |
|----------|-----------------|
| Default | `read` and `list` on `common/*` and on `<client>/*`. The text on screen says full access to the client's own names; that is wrong |
| Read-Only Monitoring | `read` and `list` on `*/production/*`. **This rule grants nothing**: `*` works only at the end of a path. Do not use it |
| Microservices | `read` on `common/*`, and all four capabilities on `<client>/*`. `write` and `delete` [grant nothing today](/operations/secrets#capabilities) |
| Custom | None |

Then add rules one at a time. `Tab` or `Enter` moves between path, capabilities and description, `x` ticks a capability, and `Enter` on the description adds the rule and empties the form.

**`Esc` saves the policy here, it does not cancel.** A rule still in the form is saved with it. To leave without saving, press `Ctrl+C`, which quits the TUI.

- A policy needs at least one rule. With none, `Esc` shows an error until you add one.
- A rule needs a path and at least one capability. If you press `Esc` with a path and nothing ticked, the editor can no longer save. Press `Ctrl+C` and start again.

The command is [`gaia policy set`](/reference/cli/policy-set), which reads the policy from a file.

### Edit Policy

Adds rules to a client's policy. It opens on an empty rule form, as in **Create Policy**, and `Esc` saves.

It cannot change or remove an existing rule, and it does not show them: look at **View Policy** first. To change a rule, write the whole policy with [`gaia policy set`](/reference/cli/policy-set).

### Delete Policy

Asks first, and the answer starts on **No, cancel**. `y` deletes, `n` or `Esc` keeps the policy. **Deleting removes every rule, so the client can read nothing until it has a new policy.** It cannot be undone. The command is [`gaia policy delete`](/reference/cli/policy-delete).

### Export Policy

Press `j` for JSON or `y` for YAML (`1` and `2` work too), or `Esc` to cancel. The file is named after the client and the time, and goes into the directory you started `gaia` in, which you must be able to write to. [`gaia policy set`](/reference/cli/policy-set) reads the JSON file, not the YAML one.

### Settings

Each setting with its value and where the value comes from: `default`, `file` (the configuration file) or `env` (a `GAIA_*` variable). It shows the configuration of the terminal you run it in, so it works while the daemon is locked or offline. A daemon started with other flags or variables can differ.

`↑` and `↓` choose a setting, `Enter` edits it, and `b` or `Esc` goes back. These can be edited, and are marked `›`:

- **Refresh interval** and **Request timeout**, which take effect at once.
- **Log level** and **Certificate validity**, which the daemon reads when it next starts. It then starts locked unless it reads a passphrase file.
- **CA validity**, which applies to the next authority you create.

On any other setting, `Enter` says why it is read-only. A value set by a variable cannot be edited, and without a configuration file nothing can. [`gaia config paths`](/reference/cli/config-paths) shows which files are in use, and the [configuration reference](/reference/config) documents every key.

## Keys

These work on every screen. Each screen's own keys are listed with it above.

| Key | Does |
|-----|------|
| `↑`, `↓` or `k`, `j` | Move in a menu or a list |
| `Enter` | Select or submit |
| `b`, `Esc` | Go back from a menu or a list. In a form only `Esc` leaves, and `b` is typed. On the main menu `Esc` quits |
| `q` | Quit, except while you type in a field or a filter |
| `Ctrl+C` | Quit at once |
