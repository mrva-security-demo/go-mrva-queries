# go-mrva-queries

A collection of custom [CodeQL](https://codeql.github.com/) queries for Go, designed to demonstrate the use **Multi-Repository Variant Analysis (MRVA)** via the GitHub API.

## What is MRVA?

Multi-Repository Variant Analysis (MRVA) allows you to run a CodeQL query against multiple repositories at once. This is useful for:

- Identifying the prevalence of a code pattern or vulnerability across an organization's codebase
- Validating that a custom query produces meaningful results before rolling it out as a code scanning rule
- Performing security research across open-source repositories on GitHub

You can trigger MRVA runs from the CodeQL extension for VS Code or through the GitHub code scanning API.

## Queries

The queries included in this repository can be found below.

| Query | ID | Severity | Kind | Description |
|---|---|---|---|---|
| [ErrorFlowsToPanic](src/error-flows-to-panic/ErrorFlowsToPanic.ql) | `go/error-flows-to-panic` | warning | path-problem | Detects when an error value flows into a `panic()` call instead of being handled gracefully. |
| [ErrorStringComparison](src/error-string-comparison/ErrorStringComparison.ql) | `go/error-string-comparison` | warning | path-problem | Flags fragile error checks that compare error strings with `==` or `strings.Contains` instead of using `errors.Is`/`errors.As`. |
| [FunctionReturnsInterface](src/function-returns-interface/FunctionReturnsInterface.ql) | `go/interface-returned` | warning | problem | Highlights functions whose return type is an interface, which can reduce API clarity. |
| [IntegerOverflow](src/integer-overflow/IntegerOverflow.ql) | `go/integer-overflow` | warning | problem | Identifies arithmetic expressions that may overflow or underflow, using custom range analysis. |
| [SensitiveDataLeaked](src/sensitive-data-leaked/SensitiveDataLeaked.ql) | `go/sensitive-data-leaked` | error | path-problem | Detects sensitive data (passwords, tokens, API keys) flowing to logging functions. |
| [UnwrappedError](src/unwrapped-error/UnwrappedError.ql) | `go/unwrapped-error` | warning | path-problem | Finds errors returned from functions without wrapping, which loses context for debugging. |
| [UseOfAnyType](src/use-of-any-type/UseOfAnyType.ql) | `go/any-type-used` | warning | problem | Flags usage of the `any` type, which bypasses static type checking. |
| [UseOfEmbeddedType](src/use-of-embedded-type/UseOfEmbeddedType.ql) | `embedded-type` | recommendation | problem | Flags struct fields that use type embedding. |

## Repository Structure

```
├── codeql-workspace.yml          # CodeQL workspace configuration
├── src/                          # Query source pack (ghas-projects/go-mrva-queries)
│   ├── qlpack.yml
│   └── <query-name>/
│       └── <QueryName>.ql
└── test/                         # Test pack (ghas-projects/go-mrva-queries-tests)
    ├── qlpack.yml
    ├── go.mod
    └── <query-name>/
        ├── test.go               # Go code exercising the query
        ├── <QueryName>.expected  # Expected query results
        └── <QueryName>.qlref    # Reference to the query under test
```

## Prerequisites

- [CodeQL CLI](https://github.com/github/codeql-cli-binaries) installed and on your `PATH`
- [VS Code](https://code.visualstudio.com/) with the [CodeQL extension](https://marketplace.visualstudio.com/items?itemName=GitHub.vscode-codeql) (for MRVA and local development)
- Go extractor pack (`codeql/go-all`)

## Running Queries Locally

1. **Install pack dependencies:**

   ```bash
   codeql pack install src/
   codeql pack install test/
   ```

2. **Run a single query against a database:**

   ```bash
   codeql query run src/error-flows-to-panic/ErrorFlowsToPanic.ql -d <path-to-go-database>
   ```

## Running Tests

Each query has a corresponding test under `test/`. The test suite uses CodeQL's built-in test framework:

```bash
codeql test run test/
```

To run tests for a specific query:

```bash
codeql test run test/error-flows-to-panic/
```

Each test directory contains:

- **`test.go`** — Go source code with examples that should (and should not) trigger the query.
- **`<QueryName>.expected`** — The expected output from running the query against `test.go`.
- **`<QueryName>.qlref`** — A reference pointing to the query source file in `src/`.

If the query results differ from the `.expected` file, the test fails. To accept new results after updating a query:

```bash
codeql test accept test/<query-name>/
```

## Adding a New Query

1. Create a new directory under `src/` with a descriptive name.
2. Add your `.ql` file with proper metadata (`@id`, `@name`, `@kind`, etc.).
3. Create a matching test directory under `test/` with:
   - `test.go` — sample Go code
   - `<QueryName>.qlref` — pointing to your query (e.g., `<query-name>/<QueryName>.ql`)
   - `<QueryName>.expected` — initially empty; run `codeql test accept` after verifying results
4. Run `codeql test run test/<your-query>/` to validate.

## License

See repository license for details.
