# Journal ledger: exec and import

| File | Outcome | Page | Reason |
|------|---------|------|--------|
| `BULK_IMPORT_EXPORT_FEATURE.md` | moved | /operations/secrets | A guide to import and export; the file shape, overwrite behaviour, export selection and the clear-text warning are on the page, corrected against the code. |
| `BULK_IMPORT_EXPORT_SUMMARY.md` | dropped | - | A completion report for the same work as the guide, with nothing further for a user. |
| `EXEC_COMMAND_COMPLETE_SUMMARY.md` | covered | /operations/secrets | A summary of later changes that also holds usage, variable naming and namespace precedence notes; what the code confirms of them is on the page, and the rest reports work or is contradicted. |
| `EXEC_LISTSECRETS_FIX.md` | dropped | - | A fix report whose table of what each namespace filter returns the code contradicts. |
| `GAIA_EXEC_ARCHITECTURE_FIX.md` | dropped | - | A fix report for an internal dependency that describes an implementation since replaced. |
| `GAIA_EXEC_GUIDE.md` | moved | /operations/secrets | The user guide to `gaia exec`; the variable names, the way to run a program and the warning about the process environment are on the page, and its setup commands are not, because several do not exist. |
| `GAIA_EXEC_IMPLEMENTATION_SUMMARY.md` | dropped | - | An implementation report on the first version of `gaia exec`, which the code has since replaced. |
| `GAIA_EXEC_QUICK_REF.md` | covered | /operations/secrets | A short form of the guide; its naming rules are on the page, the flags are in the generated reference, and several of its commands do not exist. |
| `IMPORT_EXPORT_QUICK_REF.md` | covered | /operations/secrets | A short form of the import and export guide; its commands are on the page and in the generated reference, and its backup recipes are left out on purpose because they keep clear-text files. |
| `README_UPDATE_IMPORT_EXPORT.md` | dropped | - | A report of an edit to the root README. |
| `WINDOWS_EXEC_COMPATIBILITY.md` | moved | /operations/secrets | A fix report; that the command runs as a child of `gaia` and that its exit status is passed on are on the page, and its claim about signals is contradicted by a run on a scratch daemon. |
| `stream_export_plan.md` | dropped | - | An implementation plan for streaming export, which the code now does, with nothing for a user. |
