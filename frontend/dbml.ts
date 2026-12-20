import {Compiler, MemoryProjectLayout, Filepath} from "@dbml/parse";
function add(parent: Element, tag: string, text = "") {
  const child = document.createElement(tag);
  child.textContent = text;
  parent.append(child);
  return child;
}
const diagram = document.getElementById("diagram")!;
const source = document.querySelector<HTMLTextAreaElement>("#schema-source")!;
const save = document.querySelector<HTMLButtonElement>("#save-schema")!;
const newTable = document.querySelector<HTMLButtonElement>("#new-table")!;
const status = document.getElementById("schema-status")!;
const url = document.querySelector("main")!.dataset.file!;
let revision = "";
let baseline = "";
let newline = "\n";
let bom = "";
let saving = false;

function edit(start: number, end: number, replacement: string) {
  source.setRangeText(replacement, start, end, "end");
  source.dispatchEvent(new Event("input"));
  source.focus();
}

const dialog = document.querySelector<HTMLDialogElement>("#schema-dialog")!;
const definition = document.querySelector<HTMLTextAreaElement>("#definition")!;
const fromColumn = document.querySelector<HTMLSelectElement>("#ref-from")!;
const toColumn = document.querySelector<HTMLSelectElement>("#ref-to")!;
const relation = document.querySelector<HTMLSelectElement>("#ref-kind")!;
const newRef = document.querySelector<HTMLButtonElement>("#new-ref")!;
let columnNames: string[] = [];

function openEditor(title: string, start: number, end: number, initial: string,
                    replacement: () => string, relationship = false) {
  document.getElementById("edit-title")!.textContent = title;
  dialog.setAttribute("aria-labelledby", "edit-title");
  document.getElementById("definition-label")!.hidden = relationship;
  document.getElementById("ref-controls")!.hidden = !relationship;
  const error = document.getElementById("edit-error")!;
  error.textContent = "";
  definition.value = initial;
  dialog.querySelector("form")!.onsubmit = event => {
    if (event.submitter?.getAttribute("value") !== "apply") return;
    event.preventDefault();
    const value = replacement();
    if (!relationship && !definition.value.trim()) {
      error.textContent = "Enter a DBML definition.";
      return;
    }
    const candidate = source.value.slice(0, start) + value + source.value.slice(end);
    try { parse(candidate); }
    catch (issue) { error.textContent = issue.message; return; }
    dialog.close();
    edit(start, end, value);
  };
  dialog.showModal();
  (relationship ? fromColumn : definition).focus();
}

function parse(content: string) {
  const name = "/schema.dbml";
  const compiler = new Compiler(new MemoryProjectLayout({[name]:content}));
  const file = Filepath.from(name);
  const errors = compiler.parse.errors(file);
  if (errors.length) throw new Error(errors.map(error => error.message).join("\n"));
  return compiler.parse.rawDb(file);
}

type Point = {x: number; y: number};
const positions = new Map<string, Point>();

function render() {
  diagram.replaceChildren();
  newRef.disabled = true;
  columnNames = [];
  const db = parse(source.value);
  if (!db?.tables.length) {add(diagram, "p", "No tables in this schema."); return;}
  const grid = add(diagram, "div");
  grid.className = "schema-canvas";
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("aria-hidden", "true");
  grid.append(svg);
  const fields = new Map<string, HTMLElement>();
  const edges: Array<{from: HTMLElement; to: HTMLElement; path: SVGPathElement}> = [];
  const cards: HTMLElement[] = [];
  const columns = Math.max(2, Math.floor(diagram.clientWidth / 264));
  let rowY = 16, rowHeight = 0;
  function redraw() {
    grid.style.width = Math.max(...cards.map(card => card.offsetLeft + card.offsetWidth + 32)) + "px";
    grid.style.height = Math.max(...cards.map(card => card.offsetTop + card.offsetHeight + 32)) + "px";
    const origin = grid.getBoundingClientRect();
    for (const {from, to, path} of edges) {
      const a = from.getBoundingClientRect(), b = to.getBoundingClientRect();
      const direction = b.left >= a.left ? 1 : -1;
      const x = (direction > 0 ? a.right : a.left) - origin.left;
      const y = a.top + a.height / 2 - origin.top;
      const sameColumn = Math.abs(b.left - a.left) < 10;
      const endX = (sameColumn || direction < 0 ? b.right : b.left) - origin.left;
      const endY = b.top + b.height / 2 - origin.top;
      const bend = sameColumn ? Math.max(x,endX) + 32 : (x + endX) / 2;
      path.setAttribute("d", `M ${x} ${y} C ${bend} ${y}, ${bend} ${endY}, ${endX} ${endY}`);
    }
  }
  const qualified = (schema: string | null, table: string) => [schema, table].filter(Boolean).join(".");
  for (const table of db.tables) {
    const card = add(grid, "section");
    card.className = "entity";
    const index = cards.length;
    cards.push(card);
    if (index && index % columns === 0) { rowY += rowHeight + 48; rowHeight = 0; }
    const key = JSON.stringify([table.schemaName, table.name]);
    const point = positions.get(key) || {x: 16 + (index % columns) * 264, y: rowY};
    function place(x: number, y: number) {
      card.style.left = Math.max(0, x) + "px";
      card.style.top = Math.max(0, y) + "px";
    }
    place(point.x, point.y);
    const heading = add(card, "h2");
    const select = add(heading, "button", qualified(table.schemaName, table.name));
    function editDefinition(title: string, token: typeof table.token) {
      const start = token.start.offset, end = token.end.offset;
      openEditor(title, start, end, source.value.slice(start, end), () => definition.value);
    }
    select.title = "Edit table definition";
    select.onclick = () => editDefinition("Edit table", table.token);
    heading.addEventListener("pointerdown", event => {
      if (event.button !== 0 || event.target === select) return;
      heading.setPointerCapture(event.pointerId);
      const dx = event.clientX - card.offsetLeft, dy = event.clientY - card.offsetTop;
      heading.onpointermove = move => {
        place(move.clientX - dx, move.clientY - dy);
        positions.set(key, {x: card.offsetLeft, y: card.offsetTop});
        redraw();
      };
      heading.onlostpointercapture = () => { heading.onpointermove = null; };
    });
    for (const field of table.fields) {
      const row = add(card, "p");
      const button = add(row, "button", [field.name, field.type.type_name + (field.type.args || ""), field.pk ? "PK" : ""].filter(Boolean).join("  "));
      button.title = "Edit column definition";
      button.onclick = () => editDefinition("Edit column", field.token);
      const identifier = (part: string) => /^[A-Za-z_][A-Za-z_0-9]*$/.test(part) ? part : JSON.stringify(part);
      columnNames.push([table.schemaName, table.name, field.name].filter(Boolean).map(identifier).join("."));
      fields.set(JSON.stringify([table.schemaName || "public", table.name, field.name]), row);
    }
    add(card, "button", "Add column").addEventListener("click", () => {
      const end = table.token.end.offset - 1;
      openEditor("Add column", end, end, "new_column varchar", () => "\n  " + definition.value.trim() + "\n");
    });
    rowHeight = Math.max(rowHeight, card.offsetHeight);
  }
  if (db.refs.length) {
    add(diagram, "h2", "Relationships");
    const list = add(diagram, "ul");
    for (const ref of db.refs) {
      const [left,right] = ref.endpoints;
      const endpoint = (end: typeof left) => fields.get(JSON.stringify([end.schemaName || "public", end.tableName, end.fieldNames[0]]));
      const from = endpoint(left), to = endpoint(right);
      if (from && to) {
        const path = document.createElementNS(svg.namespaceURI!, "path") as SVGPathElement;
        svg.append(path);
        edges.push({from, to, path});
      }
      const label = (end: typeof left) => qualified(end.schemaName,end.tableName) + "." + end.fieldNames.join(", ");
      add(list, "li", label(left) + "  (" + left.relation + " ↔ " + right.relation + ")  " + label(right));
    }
  }
  newRef.disabled = columnNames.length === 0;
  redraw();
}
function refresh() {
  let valid = true;
  try { render(); }
  catch (error) {
    valid = false;
    add(diagram, "pre", error.message);
  }
  const dirty = source.value !== baseline;
  save.disabled = saving || !dirty || !valid || !revision;
  status.textContent = saving ? "Saving…" : dirty ? "Unsaved changes" : "Saved on disk";
}
source.addEventListener("input", refresh);
newTable.addEventListener("click", () => {
  const end = source.value.length;
  openEditor("Add table", end, end, "Table new_table {\n  id int [pk]\n}", () =>
    (end ? "\n\n" : "") + definition.value.trim() + "\n");
});
newRef.onclick = () => {
  for (const select of [fromColumn, toColumn]) {
    select.replaceChildren(...columnNames.map(name => new Option(name, name)));
  }
  toColumn.selectedIndex = Math.min(1, columnNames.length - 1);
  const end = source.value.length;
  openEditor("Add relationship", end, end, "", () =>
    `\nRef: ${fromColumn.value} ${relation.value} ${toColumn.value}\n`, true);
};
save.addEventListener("click", async () => {
  const snapshot = source.value;
  saving = true;
  refresh();
  let failure = "";
  try {
    const response = await fetch(url, {method: "PUT", headers: {"If-Match": revision}, body: bom + snapshot.replace(/\n/g, newline)});
    if (!response.ok) throw new Error(await response.text());
    revision = response.headers.get("ETag") || "";
    baseline = snapshot;
  } catch (error) { failure = error.message; }
  finally {
    saving = false;
    refresh();
    if (failure) status.textContent = failure;
  }
});
document.addEventListener("keydown", event => {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
    event.preventDefault();
    save.click();
  }
});
window.addEventListener("beforeunload", event => {
  if (source.value !== baseline) event.preventDefault();
});
async function load() {
  const response = await fetch(url);
  if (!response.ok) throw new Error("Cannot load DBML file.");
  const content = new TextDecoder("utf-8", {fatal:true, ignoreBOM:true}).decode(await response.arrayBuffer());
  bom = content.startsWith("\uFEFF") ? "\uFEFF" : "";
  newline = content.match(/\r\n|\r|\n/)?.[0] || "\n";
  source.value = content.slice(bom.length);
  baseline = source.value;
  revision = response.headers.get("ETag") || "";
  source.disabled = newTable.disabled = false;
  refresh();
}
load().catch(error => { status.textContent = error.message; });
