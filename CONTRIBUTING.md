# Contributing to Photo-To-WebP

Thank you for considering contributing to Photo-To-WebP.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/<your-username>/Photo-To-WebP.git`
3. Create a branch: `git checkout -b my-feature`
4. Make your changes
5. Run tests: `make test`
6. Commit your changes: `git commit -m "Add my feature"`
7. Push to your fork: `git push origin my-feature`
8. Open a Pull Request

## Development

The project uses Docker for building and testing, so you don't need Go or CGO installed locally.

```bash
make run    # start the app
make test   # run tests
make lint   # run linter
```

If you prefer native Go development (requires Go 1.22+ and a C compiler):

```bash
go run .                    # start the server
go test -v ./...            # run tests
go vet ./...                # lint
```

## Guidelines

- Keep changes focused. One feature or fix per PR.
- Add tests for new functionality.
- Follow existing code style.
- Update documentation if your change affects the public API or user-facing behavior.

## Reporting Bugs

Open an issue using the [bug report template](https://github.com/siasalar/Photo-To-WebP/issues/new?template=bug_report.md).

## Suggesting Features

Open an issue using the [feature request template](https://github.com/siasalar/Photo-To-WebP/issues/new?template=feature_request.md).

## Code of Conduct

This project follows the [Contributor Covenant Code of Conduct](CODE_OF_CONDUCT.md).
