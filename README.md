# Filebro

Browse a local project in one tab and open its Markdown documents, DBML diagrams,
OpenAPI descriptions, and draw.io files directly from the listing.

## Install and run

From the repository root, run `make install` with Go 1.25 or newer. This builds Filebro
with its bundled browser assets and installs it at `~/.local/bin/filebro`. If your shell
cannot find it, add `export PATH="$HOME/.local/bin:$PATH"` to your shell configuration.

The default install also enables and starts a systemd user service that serves
`~/workspace` at <http://127.0.0.1:7331/>. Run it as your login user with
`~/workspace` present. Running `make install` again updates the unit and restarts
Filebro. Check its status with `systemctl --user status filebro.service`.

For a binary-only system-wide installation at `/usr/local/bin/filebro`, run:

```sh
make build
sudo make install PREFIX=/usr/local
```

To browse another directory alongside the service, choose a different port:

```sh
filebro -port 0 ~/work/my-project
```

Open the loopback URL printed in your terminal. Omit the directory argument to browse
the current directory. Use `-port 0` to choose an available port.

For draw.io editing, point Filebro at your own draw.io editor before starting it. The
editor must allow embedding from the local Filebro origin.

```sh
export FILEBRO_DRAWIO_URL=http://localhost:8080/
filebro -port 0 .
```

Open a diagram and use the embedded editor’s Save button to update the original file.
Filebro checks the loaded revision and reports conflicts in the tab.

Open a `.dbml` file in the bundled drawDB editor. It includes drawDB’s header menus, canvas toolbar, view settings, structure panel, and DBML code editor. Switch between **Structure** and **Code** in the sidebar.
Use **Save** or **Ctrl/Cmd+S** to write back to the same file. Filebro preserves the
original source on a no-edit save. If a graphical edit conflicts with existing DBML
syntax or an external file change, the editor shows an error and keeps the edits open.
Canvas positions last for the editing session. drawDB runs locally from the Filebro binary.

Markdown and OpenAPI are read-only viewers. Git links
show file status and separate staged and unstaged diffs when the system Git executable
is available.

## Develop

Run `go test ./...` for the server tests. After changing a TypeScript adapter, run
`npm ci`, `npm run build`, and rebuild the executable. Include the regenerated assets
with the source change.

See [requirements](docs/about.md) and [stack and architecture](docs/stack.md).

To rebuild drawDB after editing `frontend/drawdb/overlay`, run
`sh frontend/drawdb/build.sh`, then `make`. The script overlays Filebro’s changes
on the pinned upstream source and bundles the editor and its downloadable source.
