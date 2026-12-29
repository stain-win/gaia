# Journal ledger: config-misc

| File | Outcome | Page | Reason |
|------|---------|------|--------|
| `CERTIFICATE_ECDSA_STANDARDIZATION.md` | moved | /concepts | A report on the change of client keys to ECDSA; the key types of the authority, the server and the clients are on the page as the code has them, and the migration steps are not, because a registered name cannot be registered again. |
| `CERTS_POST_PLAYGROUND_FIX.md` | covered | /concepts | A list of certificate fixes; what a user sees of them, the names in the server certificate and the file modes, was already on the page. |
| `CERTS_TEST_COVERAGE.md` | dropped | - | A test report for the certificate package, with nothing for a user. |
| `CERTS_TEST_COVERAGE_COMPLETE.md` | dropped | - | A later test coverage report for the same package, with nothing for a user. |
| `CMD_FIXES_AFTER_PLAYGROUND.md` | dropped | - | A change list of command-line bug fixes; the commands as they are now are in the generated reference. |
| `COMPREHENSIVE_DOCS.md` | moved | /concepts | An overview of the product; the encryption algorithms and the passphrase rule were added to the page, the data model and identity were there, and statements the code contradicts were left out. |
| `CONFIG_FLAG_FIX_SUMMARY.md` | covered | /reference/config | A report that the configuration flag now works on every command; the reference lists it as the first place Gaia looks. |
| `CONFIG_FLAG_INIT_FIX.md` | covered | /reference/config | The long form of the same report; where Gaia looks for its file is in the reference, and its systemd setup is superseded by the deployment guide. |
| `CONFIG_REFACTOR_ALL_FILES_UPDATED.md` | covered | /reference/config | A change report on the nested configuration format; the reference maps every old key to its current one and says the old format is still read, against what the report says. |
| `CONFIG_REFACTOR_COMPLETE.md` | covered | /reference/config | The full report of the same refactor; keys, defaults and environment variables are generated into the reference, which also says that the key type settings are not read. |
| `ECDSA_MIGRATION.md` | moved | /concepts | A migration note for client keys; the key types are on the page, and its advice to register a client again does not work. |
| `ERROR_HANDLING_GUIDE.md` | dropped | - | A coding guide for contributors on Go error types; the messages a user meets are in the error table, and the wrapping convention is in the repository's agent instructions. |
| `GAIA_PLAYGROUND.md` | dropped | - | A report on setting up a demo, whose way of passing the passphrase is accepted only in local development now. |
| `IMPLEMENTATION_SUMMARY.md` | dropped | - | A build report for the first JavaScript client that lists methods since removed; connecting the client is in the Next.js guide. |
| `IMPROVED_INIT_EXPERIENCE.md` | moved | /quickstart | A report on the init wizard; that init neither overwrites a database nor, run unattended, replaces a certificate authority is now in the quickstart, and several commands it suggests do not exist. |
| `INTERNAL_POST_PLAYGROUND.md` | covered | /concepts | A change list of internal fixes; the one rule a user sees, that the shared namespace name cannot be a client name, was already on the page. |
| `PROJECT_CHECKUP_2026_01_31.md` | dropped | - | A point-in-time review of the code; its items are work on the code, not user documentation. |
| `README_UPDATE_SUMMARY.md` | dropped | - | A report on a README rewrite, with nothing beyond the README itself, which has its own cutover. |
| `SECURE_PASSPHRASE_HANDLING.md` | moved | /concepts | A report on passphrase handling in memory; the ways to give a passphrase and what lock does to the key are on the page, limited to what was checked in the code. |
| `code_review.md` | dropped | - | A point-in-time code review with recommendations for contributors, with nothing that tells a user how to use Gaia. |
| `docker-compose.yaml` | dropped | - | A Compose file for an unrelated database service, which is not part of Gaia. |
| `walkthrough.md` | dropped | - | A change report on streaming export and a client library cleanup; the export call is in the generated reference, and several of its commands no longer exist. |
