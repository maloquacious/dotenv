# dotenv

[![Go Reference](https://pkg.go.dev/badge/github.com/maloquacious/dotenv.svg)](https://pkg.go.dev/github.com/maloquacious/dotenv)

Package `dotenv` loads `.env` files into the process environment, choosing
the files and their order from the environment you name. It wraps the
[joho/godotenv](https://github.com/joho/godotenv) parser.

```sh
go get github.com/maloquacious/dotenv
```

Requires Go 1.25 or later.

## Usage

```go
package main

import (
	"errors"
	"log"
	"os"

	"github.com/maloquacious/dotenv"
)

func main() {
	env := os.Getenv("APP_ENV") // "development", "test", "production", or "agent"
	if err := dotenv.Load(env); err != nil && !errors.Is(err, dotenv.ErrClosedDirectory) {
		log.Fatal(err)
	}
	// ...
}
```

`dotenv.Load` reads files from the working directory. To read them from
somewhere else, or from an embedded or in-memory filesystem, give a loader
any `fs.FS`:

```go
err := dotenv.New(os.DirFS("/etc/myapp")).Load("production")
```

## Environments and files

The environment must be one of `development`, `test`, `production`, or
`agent`; the match is case-sensitive. The `agent` environment is for a coding
agent's local work, so that it can have settings of its own.

`Load` reads up to four files. A file higher in the table wins over the ones
below it:

| Priority | File                 | Commit it? | Secrets? | Use for                               |
| -------- | -------------------- | ---------- | -------- | ------------------------------------- |
| Highest  | `.env.{env}.local`   | No         | Yes      | Environment-specific local overrides  |
| 2nd      | `.env.local`         | No         | Yes      | Local overrides                       |
| 3rd      | `.env.{env}`         | Yes        | Never    | Shared environment-specific variables |
| Lowest   | `.env`               | Yes        | Never    | Shared for all environments           |

Add the `.local` files to `.gitignore`:

```gitignore
.env.local
.env.*.local
```

Rules:

- **The process environment always wins.** `Load` never overwrites a variable
  that is already set, even one set to the empty string.
- **Missing files are skipped**, and so are names that are not regular files,
  such as a directory. Symbolic links to regular files are followed.
- **`.env.local` is loaded in `test` too.** This differs from
  [bkeepers/dotenv](https://github.com/bkeepers/dotenv), which skips it there;
  see [bkeepers/dotenv#418](https://github.com/bkeepers/dotenv/issues/418)
  for the history.

### Variable expansion

godotenv expands references such as `${NAME}`, but only to keys defined
earlier in the same file. A reference to a key in another file, or in the
process environment, expands to the empty string:

```sh
# .env
BASE_URL=http://localhost:8080
HEALTH_URL=${BASE_URL}/health   # http://localhost:8080/health

# .env.local
API_URL=${BASE_URL}/api         # "/api": BASE_URL is in another file
DATA_DIR=${HOME}/data           # "/data": HOME is in the process environment
```

## Errors

| Error                   | When                                                                                                    |
| ----------------------- | ------------------------------------------------------------------------------------------------------- |
| `ErrMissingEnvironment` | The environment is the empty string.                                                                    |
| `ErrUnknownEnvironment` | The environment is not one of the four above.                                                           |
| `ErrClosedDirectory`    | The directory that holds the files may not be searched. Nothing has been loaded.                        |
| any other error         | A file that is there could not be stat'd, read, parsed, or set. The message starts with the file name. |

`ErrClosedDirectory` happens when, for example, root runs a command as another
user from `/root`. A program that can run without its files, taking its
settings from the process environment and its flags, can ignore it, as in the
example above.

`ErrClosedDirectory` also matches `fs.ErrPermission`, so test for it first.
Testing for `fs.ErrPermission` alone would also swallow a single file that may
not be read, which is usually a mistake worth reporting.

When a file fails, loading stops there: the files with higher priority have
already been applied, and the ones with lower priority have not.

## License

MIT. See [LICENSE](LICENSE).
