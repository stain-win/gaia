# Journal ledger

This ledger is what the user reviews before the untracked journal folder of the main checkout is deleted. The deletion cannot be undone, and it does not happen without that approval. There is one line for each file of the folder.

- **moved**: the page holds what was worth keeping, taken from this file and checked against the code.
- **covered**: the site already held it.
- **dropped**: nothing of the file goes to the site. The reason says why.

| Outcome | Files |
|---------|-------|
| moved | 26 |
| covered | 20 |
| dropped | 54 |
| total | 100 |

Approved by the user on 2026-12-30, after this ledger was shown. Archive: `gaia-journal-2026-12-30.tar.gz`, 100 files, SHA-256 `a988dc2fe0d669c9f59545046ad437d6653ee0be00057c76a96512a8f568bf56`. The archive was extracted and compared with the folder, without a difference, and the folder was deleted the same day.

## How far this was checked

For the lines that name a page, what the line says about the page was compared with the page. The journal files behind those lines were compared by their headings and some of their sections, not read in full again. The dropped lines were not checked again after the pass that wrote them. So the list below holds what these checks found, and may not be complete.

## What is not on the site

These exist only in the archive now.

- Encrypting an export with gpg, and importing such a file again (`BULK_IMPORT_EXPORT_FEATURE.md`, `IMPORT_EXPORT_QUICK_REF.md`). Not tried against the code.
- Publishing a client library by hand when the release workflow cannot (`NPM_PUBLISHING_SETUP.md`, `RUST_CRATE_PUBLISHING_SETUP.md`).
- Running `gaia exec` as a Docker entrypoint or a systemd service (`GAIA_EXEC_GUIDE.md`, `EXEC_COMMAND_COMPLETE_SUMMARY.md`). Left out on purpose: the command passes no signals on.
- The findings of two reviews of the code (`PROJECT_CHECKUP_2026_01_31.md`, `code_review.md`). Both are dropped as work on the code. Their findings were not checked against the current code here.

## Files

| File | Outcome | Page | Reason |
|------|---------|------|--------|
| `BUGFIX_TUI_CLIENT_LIST.md` | dropped | - | A bug report and fix note about the client list showing internal identifiers, with nothing a user has to do. |
| `BULK_IMPORT_EXPORT_FEATURE.md` | moved | /operations/secrets | A guide to import and export; the file shape, overwrite behaviour, export selection and the clear-text warning are on the page, corrected against the code; its recipe for encrypting an export with gpg is not on the site. |
| `BULK_IMPORT_EXPORT_SUMMARY.md` | dropped | - | A completion report for the same work as the guide, with nothing further for a user. |
| `CERTIFICATE_ECDSA_STANDARDIZATION.md` | moved | /concepts | A report on the change of client keys to ECDSA; the key types of the authority, the server and the clients are on the page as the code has them, and its migration steps are not, because they move an application to a new certificate name without its secrets and policy. |
| `CERTS_POST_PLAYGROUND_FIX.md` | covered | /concepts | A list of certificate fixes; what a user sees of them, the names in the server certificate and the file modes, was already on the page. |
| `CERTS_TEST_COVERAGE.md` | dropped | - | A test report for the certificate package, with nothing for a user. |
| `CERTS_TEST_COVERAGE_COMPLETE.md` | dropped | - | A later test coverage report for the same package, with nothing for a user. |
| `CI_LINT_FIXES.md` | dropped | - | A report of removing unused interface code and changing the lint job's cache setting, which is finished work. |
| `CI_LINT_FIXES_FINAL.md` | dropped | - | A longer report of the same lint cleanup, with a deprecation workaround that a later change replaced, which is finished work. |
| `CLIENT_LIBRARIES_COMPLETE.md` | covered | /reference/clients | An overview of the three libraries whose feature table lists removed calls for daemon status, lock checks, namespace listing and common secrets; what still holds about installing and connecting is on the client pages, and its daemon unlock command and its commands to list a client's namespaces and records do not exist. |
| `CLIENT_LIBS_LISTSECRETS.md` | covered | /reference/clients | A report on adding the listing call to all three libraries, which is on each client page with its policy rules; the report still treats the removed common secrets and namespace calls as available. |
| `CLIENT_LIBS_README_UPDATE.md` | dropped | - | A change report on edits to the three library READMEs with nothing further for a user, and a migration example built on the removed common secrets call. |
| `CMD_FIXES_AFTER_PLAYGROUND.md` | dropped | - | A change list of command-line bug fixes; the commands as they are now are in the generated reference. |
| `COMMIT_MESSAGE.md` | dropped | - | A draft commit message for a change to the terminal interface, with nothing about releasing. |
| `COMPREHENSIVE_DOCS.md` | moved | /concepts | An overview of the product; the encryption algorithms and the passphrase rule were added to the page, the data model and identity were there, and statements the code contradicts were left out. |
| `CONFIG_FLAG_FIX_SUMMARY.md` | covered | /reference/config | A report that the configuration flag now works on every command; the reference lists it as the first place Gaia looks. |
| `CONFIG_FLAG_INIT_FIX.md` | covered | /reference/config | The long form of the same report; where Gaia looks for its file is in the reference, and its systemd setup is superseded by the deployment guide. |
| `CONFIG_REFACTOR_ALL_FILES_UPDATED.md` | covered | /reference/config | A change report on the nested configuration format; the reference maps every old key to its current one and says the old format is still read, against what the report says. |
| `CONFIG_REFACTOR_COMPLETE.md` | covered | /reference/config | The full report of the same refactor; keys, defaults and environment variables are generated into the reference, which also says that the key type settings are not read. |
| `COPILOT_CLI_VS_IDE_PLUGIN.md` | dropped | - | A comparison of two forms of a third-party coding assistant, which says nothing about Gaia. |
| `DIALCONTEXT_DEPRECATION_FIX.md` | dropped | - | A note on replacing a deprecated dial function in a Go test, with nothing for a user of the library, whose test output names removed methods for daemon status, namespaces and common secrets. |
| `ECDSA_MIGRATION.md` | moved | /concepts | A migration note for client keys; the key types are on the page, and its advice to register a client again does not work. |
| `ERROR_HANDLING_GUIDE.md` | dropped | - | A coding guide for contributors on Go error types; the messages a user meets are in the error table, and the wrapping convention is in the repository's agent instructions. |
| `EXEC_COMMAND_COMPLETE_SUMMARY.md` | covered | /operations/secrets | A summary of later changes that also holds usage, variable naming and namespace precedence notes; what the code confirms of those is on the page, its Docker entrypoint recipe is left out because the command passes no signals on, and the rest reports work or is contradicted. |
| `EXEC_LISTSECRETS_FIX.md` | dropped | - | A fix report whose table of what each namespace filter returns the code contradicts. |
| `FINAL_LINT_FIXES_COMPLETE.md` | dropped | - | A report of the last round of lint warnings in the command code, which is finished work. |
| `GAIA_EXEC_ARCHITECTURE_FIX.md` | dropped | - | A fix report for an internal dependency that describes an implementation since replaced. |
| `GAIA_EXEC_GUIDE.md` | moved | /operations/secrets | The user guide to `gaia exec`; the variable names, the way to run a program and the warning about the process environment are on the page; its setup commands are not, because several do not exist, and its Docker and systemd recipes are left out because the command passes no signals on. |
| `GAIA_EXEC_IMPLEMENTATION_SUMMARY.md` | dropped | - | An implementation report on the first version of `gaia exec`, which the code has since replaced. |
| `GAIA_EXEC_QUICK_REF.md` | covered | /operations/secrets | A short form of the guide; its naming rules are on the page, the flags are in the generated reference, and several of its commands do not exist. |
| `GAIA_PLAYGROUND.md` | dropped | - | A report on setting up a demo, whose way of passing the passphrase is accepted only in local development now. |
| `GETSECRET_POLICY_INTEGRATION.md` | moved | /operations/secrets | A design note for the policy check on secret reads; the three-part path it describes is on the page as the code has it, and its examples are not, because most grant nothing. |
| `GETSECRET_POLICY_SUMMARY.md` | dropped | - | A change report for the same work as the design note, with nothing further for a user. |
| `GITHUB_ACTIONS_SETUP_COMPLETE.md` | covered | /contributing/releasing | A report on setting up the release pipeline, whose jobs and artifacts the page describes from the workflow as it is now. |
| `GORELEASER_FIX_COMPLETE.md` | dropped | - | A report of adding the protocol compiler to the release job and renaming deprecated settings, both of which the configuration files now show. |
| `GORELEASER_MODULE_PATH_FIX.md` | dropped | - | A report of pointing the release build at the module folder of the daemon, which is finished work. |
| `GORELEASER_WINDOWS_FIX.md` | dropped | - | A report of a type conversion that made the Windows build compile, which is finished work. |
| `GRPC_CLIENT_REFACTORING.md` | dropped | - | A change report on merging the connection code of the command line tool and the terminal interface, which is internal and not part of any client library. |
| `HUH_V0.8.0_MIGRATION.md` | dropped | - | A dependency upgrade note for developers, with no change in what a user sees. |
| `IMPLEMENTATION_SUMMARY.md` | dropped | - | A build report for the first JavaScript client that lists methods since removed; connecting the client is in the Next.js guide. |
| `IMPORT_EXPORT_QUICK_REF.md` | covered | /operations/secrets | A short form of the import and export guide; its commands are on the page and in the generated reference; its backup recipes are not, the plain ones because they keep clear-text files, and the one that encrypts an export with gpg is not on the site at all, while the deployment guides back up the database instead. |
| `IMPROVED_INIT_EXPERIENCE.md` | moved | /quickstart | A report on the init wizard; that init neither overwrites a database nor, run unattended, replaces a certificate authority is now in the quickstart, and several commands it suggests do not exist. |
| `INTERNAL_POST_PLAYGROUND.md` | covered | /concepts | A change list of internal fixes; the one rule a user sees, that the shared namespace name cannot be a client name, was already on the page. |
| `JS_CLIENT_LIBRARY_COMPLETE.md` | covered | /reference/clients/javascript | A completion report with a wrong package name and an API that includes removed status, namespace and common secrets methods; installing, connecting, reading and loading into the environment are on the page as the code has them. |
| `NPM_PUBLISHING_SETUP.md` | moved | /contributing/releasing | A guide to publishing the JavaScript client, rewritten from the workflow because it now publishes only when the libraries changed and uses no stored npm token; its steps for publishing by hand are left out. |
| `POLICY_AUTHORIZATION_SYSTEM.md` | moved | /operations/secrets | The system overview; policy structure, capabilities, path matching and deny without a policy are on the page, corrected against the code. |
| `POLICY_CLI_PHASE2.md` | moved | /operations/secrets | The CLI report; the policy file format and the client name check are on the page, the commands are in the generated reference, and several of its workflows do not work. |
| `POLICY_COMPLETE_SUMMARY.md` | dropped | - | A progress summary of the implementation phases that repeats the other policy reports. |
| `POLICY_PHASE2_SUMMARY.md` | dropped | - | A progress summary of the CLI phase that repeats the CLI report. |
| `POLICY_PHASE4_COMPLETE.md` | moved | /operations/secrets | A progress report on the TUI policy screens; the one fact the page needs, that the TUI exports a policy as a JSON file, was checked in the code. |
| `POLICY_PHASE4_PROGRESS.md` | dropped | - | An interim status report on unfinished TUI work, superseded by the completion report. |
| `POLICY_SYSTEM_SUMMARY.md` | dropped | - | A short summary of the first phase whose statements about the default policy and an admin exception the code contradicts. |
| `POLICY_TUI_PHASE3.md` | dropped | - | A progress report on the first TUI policy menu, which describes screens that were still placeholders. |
| `PROJECT_CHECKUP_2026_01_31.md` | dropped | - | A point-in-time review of the code; its items are work on the code, not user documentation. |
| `README_UPDATE_IMPORT_EXPORT.md` | dropped | - | A report of an edit to the root README. |
| `README_UPDATE_SUMMARY.md` | dropped | - | A report on a README rewrite, with nothing beyond the README itself, which has its own cutover. |
| `RELEASE_OPTIMIZATION_SUMMARY.md` | covered | /contributing/releasing | A summary of skipping library publishing when the libraries did not change, a rule the page states. |
| `RELEASE_PIPELINE_OPTIMIZATION.md` | moved | /contributing/releasing | The full report on skipping library publishing, whose rule is on the page together with the cases it did not mention. |
| `RELEASE_VERSION_FIX_SUMMARY.md` | covered | /contributing/releasing | A summary of taking package versions from the tag, which the page states. |
| `RELEASE_VERSION_MANAGEMENT_FIX.md` | moved | /contributing/releasing | The full report on the same change, whose rule is on the page while its advice to try it with a test tag is not, since such a tag publishes. |
| `RELEASING.md` | moved | /contributing/releasing | The release procedure, rewritten from the workflow with today's steps before the tag and what to do when a job fails. |
| `RUST_ACTIX_BEST_PRACTICES_UPDATE.md` | dropped | - | A change report on splitting an application into a library crate with database and route modules, which is general Rust structure and says nothing about Gaia. |
| `RUST_ACTIX_GAIA_INTEGRATION_GUIDE.md` | moved | /integrations/rust-actix | A long walkthrough whose advice never to commit the certificate bundle and to mount it read-only is now on the page; its layout with the bundle inside the project was not kept because the example's build copies that folder, its lock check uses a removed method, its commands to add and list secrets do not exist, and its retry loop and fallback lookup need code the tested example does not have. |
| `RUST_CI_PROTO_AUTOMATION.md` | moved | /contributing/building | A report on adding code regeneration to the publishing job; how to regenerate is on the page as the script does it now, and what the release job does is on the releasing page. |
| `RUST_CLIENT_LIBRARY_COMPLETE.md` | covered | /reference/clients/rust | A completion report whose method list includes removed status, lock check, namespace and common secrets methods; configuration and reading a secret are on the page, and publishing of the crate is on the releasing page. |
| `RUST_CRATE_PUBLISHING_SETUP.md` | moved | /contributing/releasing | A guide to publishing the crate; the page states the token, the publishing job and yanking from the release workflow, under which publishing happens only when the libraries changed; its steps for publishing by hand are left out. |
| `RUST_IMPLEMENTATION_COMPLETE.md` | dropped | - | A completion report for the first version of the crate, whose feature and quality claims a reader does not need; the crate's API is on the generated Rust client page. |
| `RUST_NO_PROTOC_SUMMARY.md` | covered | /reference/clients/rust | A change report whose one fact for a user, that building the crate needs no protoc, is already on the Rust client page. |
| `RUST_PREGENERATED_PROTO.md` | moved | /contributing/building | A design note on committing the generated code; that rule and the way to regenerate are on the page, without the copy steps the script no longer uses. |
| `RUST_PROTO_BUILD_SETUP.md` | dropped | - | A setup report for code generation during every build, which the crate no longer does. |
| `RUST_PROTO_FIX_SUMMARY.md` | dropped | - | A report on a packaging fix for code generation during every build, which a user of the crate no longer runs. |
| `RUST_PROTO_PATH_FIX.md` | dropped | - | A second report on the same packaging fix, with nothing further. |
| `RUST_RELEASE_CHECKLIST.md` | moved | /contributing/releasing | A checklist for the first crate release; the steps that still apply, the repository secret, tagging and checking what was published, are on the page as the release workflow has them. |
| `SECURE_PASSPHRASE_HANDLING.md` | moved | /concepts | A report on passphrase handling in memory; the ways to give a passphrase and what lock does to the key are on the page, limited to what was checked in the code. |
| `TEST_FIXES_CONFIG_STRUCTURE.md` | dropped | - | A report of updating tests after the configuration structure changed, which is finished work. |
| `TUI_ACTUAL_WORKING_FIXES.md` | moved | /operations/tui | A fix report for the daemon status polling; that the status and the menu follow the daemon without a restart is on the page. |
| `TUI_CERT_PATH_FIX.md` | moved | /operations/tui | A fix note whose one user fact, that the TUI takes its admin certificate and key names from the configuration, is on the page, with the default names as the code has them. |
| `TUI_CLEANUP.md` | moved | /operations/tui | A change report; the status indicator, the back keys and what client registration saves are on the page as the code has them now. |
| `TUI_CLEANUP_CHECKLIST.md` | dropped | - | A completion checklist for the same change, with no statement of its own for a user. |
| `TUI_CLEANUP_QUICK_REF.md` | covered | /operations/tui | A short key and status reference from the same change; the keys and states that still hold are on the page. |
| `TUI_CLEANUP_REPORT.md` | dropped | - | A completion report for the same change, whose list of missing features is out of date. |
| `TUI_CLEANUP_VISUAL.md` | dropped | - | Before and after mock-ups of a screen layout that no longer exists. |
| `TUI_MENU_DISPLAY_FIX.md` | dropped | - | A fix note for a menu that did not draw, which is a defect and not behaviour. |
| `TUI_OFFLINE_STATE_HANDLING.md` | moved | /operations/tui | A fix report that describes the locked and offline menus; both are on the page, checked in the code and on a running daemon. |
| `TUI_REFACTORING_COMPLETE.md` | dropped | - | A code refactoring report for developers. |
| `TUI_REFACTORING_SUMMARY.md` | dropped | - | Code review notes with a list of internal clean-ups. |
| `TUI_STATE_ACTUAL_FIXES.md` | covered | /operations/tui | A fix report for the locked menu; how the menu behaves on a locked daemon is on the page. |
| `TUI_STATE_FINAL_FIXES.md` | covered | /operations/tui | A later fix report for the same states; the three states are on the page. |
| `TUI_STATE_UNLOCK_CHECKLIST.md` | dropped | - | A manual test checklist for the unlock screen. |
| `TUI_STATE_UNLOCK_FEATURE.md` | moved | /operations/tui | A feature note for unlocking from the TUI; the unlock screen is on the page, and where the note sends the user after a refused menu entry was corrected against the code. |
| `TUI_VIEW_FIXES.md` | dropped | - | A styling change note about alignment and the status bar. |
| `WINDOWS_EXEC_COMPATIBILITY.md` | moved | /operations/secrets | A fix report; that the command runs as a child of `gaia` and that its exit status is passed on are on the page, and its claim about signals is contradicted by a run on a scratch daemon. |
| `client_libs_fix_plan.md` | dropped | - | A plan to remove the status, namespace, lock check and common secrets methods that the daemon does not serve; it has been carried out, and no library snapshot lists them. |
| `client_libs_review.md` | dropped | - | The review behind that plan, which reports the status, namespace, lock check and common secrets methods as broken; the libraries and the client protocol no longer have them. |
| `code_review.md` | dropped | - | A point-in-time code review with recommendations for contributors, with nothing that tells a user how to use Gaia. |
| `docker-compose.yaml` | dropped | - | A Compose file for an unrelated database service, which is not part of Gaia. |
| `stream_export_plan.md` | dropped | - | An implementation plan for streaming export, which the code now does, with nothing for a user. |
| `tui_cleanup_summary.sh` | dropped | - | A script that only prints a summary of the clean-up change. |
| `tui_state_unlock_summary.sh` | dropped | - | A script that only prints a summary of the unlock feature. |
| `walkthrough.md` | dropped | - | A change report on streaming export and a client library cleanup; the export call is in the generated reference, and several of its commands no longer exist. |
