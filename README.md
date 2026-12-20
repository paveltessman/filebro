# Filebro

Browse a local project in one tab and open its Markdown documents, DBML diagrams,
OpenAPI descriptions, and draw.io files directly from the listing.

## Install and run

From the repository root, run `make install` with Go 1.25 or newer. This builds Filebro
with its bundled browser assets and installs it at `~/.local/bin/filebro`. If your shell
cannot find it, add `export PATH="$HOME/.local/bin:$PATH"` to your shell configuration.

For a system-wide installation at `/usr/local/bin/filebro`, run:

```sh
make build
sudo make install PREFIX=/usr/local
```

Start Filebro from any directory:

```sh
filebro ~/work/my-project
```

Open the loopback URL printed in your terminal. Omit the directory argument to browse
the current directory. Use `-port 0` to choose an available port.

For draw.io editing, point Filebro at your own draw.io editor before starting it. The
editor must allow embedding from the local Filebro origin.

```sh
export FILEBRO_DRAWIO_URL=http://localhost:8080/
filebro .
```

Open a diagram and use the embedded editor’s Save button to update the original file.
Filebro checks the loaded revision and reports conflicts in the tab. Open a standalone DBML file to edit its source beside a live relationship diagram.
Click a table name or column to edit its DBML definition. Use **Add table** or
**Add column** to extend the schema. Choose **Add relationship**, pick both columns
and their cardinality, then click **Apply**. Drag a table header beside its name
to arrange the diagram for this session. Save with **Save** or Ctrl/Cmd+S. The DBML editor runs entirely locally.
Markdown and OpenAPI are read-only viewers. Git links
show file status and separate staged and unstaged diffs when the system Git executable
is available.

## Develop

Run `go test ./...` for the server tests. After changing a TypeScript adapter, run
`npm ci`, `npm run build`, and rebuild the executable. Include the regenerated assets
with the source change.

See [requirements](docs/about.md) and [stack and architecture](docs/stack.md).
