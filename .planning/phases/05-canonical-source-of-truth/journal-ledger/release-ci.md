# Journal ledger: release-ci

| File | Outcome | Page | Reason |
|------|---------|------|--------|
| `CI_LINT_FIXES.md` | dropped | - | A report of removing unused interface code and changing the lint job's cache setting, which is finished work. |
| `CI_LINT_FIXES_FINAL.md` | dropped | - | A longer report of the same lint cleanup, with a deprecation workaround that a later change replaced, which is finished work. |
| `COMMIT_MESSAGE.md` | dropped | - | A draft commit message for a change to the terminal interface, with nothing about releasing. |
| `COPILOT_CLI_VS_IDE_PLUGIN.md` | dropped | - | A comparison of two forms of a third-party coding assistant, which says nothing about Gaia. |
| `FINAL_LINT_FIXES_COMPLETE.md` | dropped | - | A report of the last round of lint warnings in the command code, which is finished work. |
| `GITHUB_ACTIONS_SETUP_COMPLETE.md` | covered | /contributing/releasing | A report on setting up the release pipeline, whose jobs and artifacts the page describes from the workflow as it is now. |
| `GORELEASER_FIX_COMPLETE.md` | dropped | - | A report of adding the protocol compiler to the release job and renaming deprecated settings, both of which the configuration files now show. |
| `GORELEASER_MODULE_PATH_FIX.md` | dropped | - | A report of pointing the release build at the module folder of the daemon, which is finished work. |
| `GORELEASER_WINDOWS_FIX.md` | dropped | - | A report of a type conversion that made the Windows build compile, which is finished work. |
| `NPM_PUBLISHING_SETUP.md` | moved | /contributing/releasing | A guide to publishing the JavaScript client, rewritten from the workflow because it now publishes only when the libraries changed and uses no stored npm token. |
| `RELEASE_OPTIMIZATION_SUMMARY.md` | covered | /contributing/releasing | A summary of skipping library publishing when the libraries did not change, a rule the page states. |
| `RELEASE_PIPELINE_OPTIMIZATION.md` | moved | /contributing/releasing | The full report on skipping library publishing, whose rule is on the page together with the cases it did not mention. |
| `RELEASE_VERSION_FIX_SUMMARY.md` | covered | /contributing/releasing | A summary of taking package versions from the tag, which the page states. |
| `RELEASE_VERSION_MANAGEMENT_FIX.md` | moved | /contributing/releasing | The full report on the same change, whose rule is on the page while its advice to try it with a test tag is not, since such a tag publishes. |
| `RELEASING.md` | moved | /contributing/releasing | The release procedure, rewritten from the workflow with today's steps before the tag and what to do when a job fails. |
| `TEST_FIXES_CONFIG_STRUCTURE.md` | dropped | - | A report of updating tests after the configuration structure changed, which is finished work. |
