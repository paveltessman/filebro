# Filebro

Browse a local project in one tab and open its Markdown documents, DBML diagrams,
OpenAPI descriptions, and draw.io files directly from the listing.

## Run

Build with Go 1.25 or newer. The browser assets are included in the repository.

```sh
CGO_ENABLED=0 go build -o filebro .
./filebro ~/work/my-project
```

Open the loopback URL printed in your terminal. Omit the directory argument to browse
the current directory. Use `-port 0` to choose an available port. Copy the executable
onto your PATH to run it from any project.

For diagram editing, point Filebro at your own draw.io editor before starting it. The
editor must allow embedding from the local Filebro origin.

```sh
export FILEBRO_DRAWIO_URL=http://localhost:8080/
filebro .
```

Open a diagram and use the embedded editor’s Save button to update the original file.
Filebro checks the loaded revision and reports conflicts in the tab. Markdown, DBML, and
OpenAPI are read-only viewers. The DBML viewer handles standalone schemas. Git links
show file status and separate staged and unstaged diffs when the system Git executable
is available.

## Develop

Run `go test ./...` for the server tests. After changing a TypeScript adapter, run
`npm ci`, `npm run build`, and rebuild the executable. Include the regenerated assets
with the source change.

See [requirements](docs/about.md) and [stack and architecture](docs/stack.md).
