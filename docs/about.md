# Filebro

Filebro is a local file server for people who work in a terminal and use graphical tools for diagrams, schemas, and formatted documents. It gives those tools a shared file browser. A user can start Filebro in a project directory, select a file, and go directly to its editor or viewer. When the user saves an edit, the change goes back to the original file on disk.

## Core workflow

1. Start the Filebro executable from the terminal. It serves the current directory by default and prints a local URL.
2. Visit that URL to browse files and navigate directories within the served tree.
3. Select a supported file. Filebro opens it in a new browser tab, already loaded in the appropriate tool. The directory listing stays open so the user can launch more files from the same place.
4. For editable files, save from the editor tab. Filebro writes the file in its original format without a manual export or download. The tab reports whether the save succeeded and preserves unsaved work if it failed.

## Initial file support

| File type | Required behavior |
| --- | --- |
| Markdown (`.md`, `.markdown`) | Show the rendered document. Resolve relative links and images against the document’s directory within the served tree. |
| draw.io (`.drawio`) | Open the diagram for graphical editing and save the result back to the same `.drawio` file. |
| DBML (`.dbml`) | Display the schema as a diagram. An editing integration must preserve the DBML source, including constructs the tool cannot represent, or decline the save and explain why. |
| OpenAPI (`.yaml`, `.yml`, `.json`) | Recognize an API description by its top-level `openapi` version field. Open it in an API documentation viewer where the user can browse endpoints, operations, and schemas. |

The DBML tool is an open choice. A graphical viewer satisfies the initial display requirement.

## Local operation and distribution

- Distribute Filebro as a single Linux executable with its file browser and server assets embedded.
- Listen on the loopback interface by default. Limit file reads and writes to the directory the user chose to serve, including when resolving symbolic links.
- Allow integrations to use an existing self-hosted tool. Document any separately running service a file type requires and how to configure its URL.

## Extensibility

Keep directory browsing, file access, and save handling independent of the tools used to display files. Each file-type integration declares which files it handles, how to open them, and whether it supports saving. Adding a new viewer should require registering an integration without changing directory navigation or existing integrations.

## Optional Git integration

When the selected file belongs to a Git working tree, show its status and offer file-scoped diffs. Distinguish staged changes from unstaged changes so a user can tell what is ready to commit. Browsing, opening, and saving files must also work outside Git repositories.
