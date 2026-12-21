# Stack and architecture

Filebro ships as one Linux executable. The Go server binds to loopback, serves
directories through an OS-rooted filesystem handle, and uses the standard HTTP and HTML
template libraries. Browser pages and generated assets are compiled into the binary with
Go embed. Node.js and esbuild are development tools used to rebuild the TypeScript
adapters.

| Component         | Choice and responsibility                                                                                                                                                 |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Directory browser | Go templates and CSS render ordinary links. Files open in the current tab and keep stable URLs.                                                                             |
| Markdown          | Goldmark renders GitHub Flavored Markdown. Document URLs preserve the directory hierarchy for relative links and images.                                                  |
| draw.io           | A configured self-hosted editor runs in an iframe. A TypeScript adapter handles its embed protocol, loads XML, and sends saves with the loaded revision to the Go server. |
| DBML              | A vendored drawDB canvas and schema panels edit the file in a local iframe. The adapter merges graphical edits into the original DBML and checks the result before saving.            |
| OpenAPI           | A YAML decoder identifies JSON and YAML descriptions. Bundled Swagger UI loads the original file through the raw-file route so local relative references have a base URL. |
| Git               | The server invokes the installed Git executable for file-scoped status and diffs. Git is optional.                                                                        |

## Extending Filebro

Register the format in the format list in `files.go`, including a content detector when
an extension is ambiguous. Add its viewer to `web/page.html`. Interactive viewers can
load an adapter from `frontend/` through the asset build in `frontend/build.mjs`.
Viewers read through the shared raw-file route. The save endpoint currently accepts only
draw.io and DBML files. Each future editable format needs an explicit write policy and conflict
handling.
