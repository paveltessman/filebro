import {Compiler, MemoryProjectLayout, Filepath} from "@dbml/parse";
function add(parent: Element, tag: string, text = "") {
  const child = document.createElement(tag);
  child.textContent = text;
  parent.append(child);
  return child;
}
const diagram = document.getElementById("diagram")!;
async function render() {
  const response = await fetch(document.querySelector("main")!.dataset.file!);
  if (!response.ok) throw new Error("Cannot load DBML file.");
  const name = "/schema.dbml";
  const compiler = new Compiler(new MemoryProjectLayout({[name]:await response.text()}));
  const file = Filepath.from(name);
  const errors = compiler.parse.errors(file);
  if (errors.length) throw new Error(errors.map(error => error.message).join("\n"));
  const db = compiler.parse.rawDb(file);
  if (!db?.tables.length) {add(diagram, "p", "No tables in this schema."); return;}
  const grid = add(diagram, "div");
  grid.className = "tables";
  const qualified = (schema: string | null, table: string) => [schema, table].filter(Boolean).join(".");
  for (const table of db.tables) {
    const card = add(grid, "section");
    card.className = "entity";
    add(card, "h2", qualified(table.schemaName, table.name));
    for (const field of table.fields) {
      add(card, "p", [field.name, field.type.type_name + (field.type.args || ""), field.pk ? "PK" : ""].filter(Boolean).join("  "));
    }
  }
  if (db.refs.length) {
    add(diagram, "h2", "Relationships");
    const list = add(diagram, "ul");
    for (const ref of db.refs) {
      const [left,right] = ref.endpoints;
      const label = (end: typeof left) => qualified(end.schemaName,end.tableName) + "." + end.fieldNames.join(", ");
      add(list, "li", label(left) + "  (" + left.relation + " ↔ " + right.relation + ")  " + label(right));
    }
  }
}
render().catch(error => add(diagram, "pre", error.message));
