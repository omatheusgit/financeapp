// Package referencecases runs the MVP verification cases of the approved plan (section 10)
// against a real ezBookkeeping instance on a temporary SQLite database, with the finance
// modules wired as in production. The cases and their expected results are listed in
// docs/domain/reference-cases.md; fixtures live in testdata/finance/. Test files only.
package referencecases
