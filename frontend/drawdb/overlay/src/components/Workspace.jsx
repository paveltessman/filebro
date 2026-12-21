import { createContext, useEffect, useMemo, useRef, useState } from "react";
import Canvas from "./EditorCanvas/Canvas";
import ControlPanel from "./EditorHeader/ControlPanel";
import SidePanel from "./EditorSidePanel/SidePanel";
import FloatingControls from "./FloatingControls";
import { reconcileDbml } from "../utils/dbml/reconcile";
import { parseDbml } from "../utils/dbml/parse";
import { CanvasContextProvider } from "../context/CanvasContext";
import { useDiagram, useEnums, useLayout, useNotes, useAreas, useViews, useTypes, useUndoRedo } from "../hooks";
import { fromDBML } from "../utils/importFrom/dbml";
import { refBlock, toDBML } from "../utils/exportAs/dbml";
import { mergeSchema } from "../utils/filebroMerge";

export const IdContext = createContext({});
export const FileContext = createContext(null);

function snapshot(source, diagram, database) {
  return {
    source,
    printed: toDBML({...diagram,database}),
    tableIds: new Set(diagram.tables.map(table => table.id)),
    refIds: new Set(diagram.relationships.map(ref => ref.id))
  };
}

function diagnostic(error) {
  return error?.diags?.map(({ location, message }) => {
    const start = location?.start;
    return start ? `[Ln ${start.line}, Col ${start.column}]: ${message}` : message;
  }).join("\n") || error?.message || "Invalid DBML.";
}

export default function Workspace() {
  const {
    database,
    tables,
    relationships,
    sqlHeader,
    setTables,
    setRelationships,
  } = useDiagram();
  const { enums, setEnums } = useEnums();
  const baseline = useRef(null);
  const busy = useRef(false);
  const [message, setMessage] = useState("Opening DBML…");
  const [ready, setReady] = useState(false);
  const {layout, setLayout} = useLayout();
  const {areas} = useAreas();
  const {notes} = useNotes();
  const {views} = useViews();
  const {types} = useTypes();
  const {setUndoStack,setRedoStack} = useUndoRedo();
  const disk = useRef(null);
  const [draft,setDraft] = useState(null);
  const [toolbar,setToolbar] = useState(null);
  const [resize,setResize] = useState(false);
  const [width,setWidth] = useState(374);
  const file = new URLSearchParams(location.search).get("file");

  useEffect(() => {
    async function open() {
      if (
        !file?.startsWith("/raw/") ||
        new URL(file, location.origin).origin !== location.origin
      )
        throw Error("Invalid file path");
      const response = await fetch(file);
      if (!response.ok) throw Error(await response.text());
      const source = new TextDecoder("utf-8", {
        fatal: true,
        ignoreBOM: true,
      }).decode(await response.arrayBuffer());
      disk.current = {source, revision:response.headers.get("ETag")};
      try {
        const diagram = fromDBML(source.replace(/^\uFEFF/, ""), database);
        baseline.current = snapshot(source, diagram, database);
        setTables(diagram.tables);
        setRelationships(diagram.relationships);
        setEnums(diagram.enums);
        setMessage("");
      } catch (error) {
        setDraft(source);
        setMessage(diagnostic(error));
        setLayout(prev => ({...prev, sidebar:true, dbmlEditor:true}));
      }
      setReady(true);
    }
    open().catch((error) => setMessage(diagnostic(error)));
  }, [file]);

  function serialize() {
    const current = baseline.current;
    if (tables.some((table) => !table.fields.length))
        throw Error("Add a column to each table before saving DBML.");
    if (
      tables.some((table) =>
          table.fields.some((field) => field.check || field.isArray),
        )
      )
        throw Error(
          "This field constraint cannot be exported faithfully to DBML.",
        );
    const printed = toDBML({ tables, relationships, enums, database });
    const existing = tables.filter((table) => current.tableIds.has(table.id));
    const added = tables.filter((table) => !current.tableIds.has(table.id));
    const retainedRefs = relationships.filter((ref) =>
        current.refIds.has(ref.id),
      );
    const newRefs = relationships.filter(
        (ref) => !current.refIds.has(ref.id),
      );
    const retained = toDBML({
        tables: existing,
        relationships: retainedRefs,
        enums,
        database,
      });
    let source;
    try {
      source = mergeSchema(current.source, current.printed, retained);
    } catch (error) {
      // A merge conflict can hide a more specific error in the Structure edit.
      try {
        parseDbml(printed);
      } catch (invalid) {
        throw Object.assign(new Error(diagnostic(invalid) +
          "\nShowing generated Structure DBML. Review it before saving because original formatting and unsupported clauses may be missing."), {source: printed});
      }
      throw Error(error.message + " Code shows the source before the conflicting Structure edits.");
    }
    if (added.length || newRefs.length) {
        const separator = source.includes("\r\n") ? "\r\n" : "\n";
        const append = [
          toDBML({ tables: added, database }),
          ...newRefs.map((ref) => refBlock(ref, tables)),
        ]
          .filter(Boolean)
          .join("\n\n")
          .replaceAll("\n", separator);
        source += separator + append + separator;
      }
    let diagram;
    try {
      diagram = fromDBML(source.replace(/^\uFEFF/, ""), database);
    } catch (error) {
      throw Object.assign(new Error(diagnostic(error)), {source});
    }
    if (
      toDBML({
          ...diagram,
          database,
        }) !== printed
      )
        throw Error(
          "This edit cannot be written back faithfully as DBML. The original file is intact.",
        );
    return source;
  }

  const preview = useMemo(() => {
    if (!ready || !layout.dbmlEditor) return {};
    if (draft !== null) return {source:draft, sourceError:message};
    try { return {source:serialize()}; }
    catch (error) { return {source:error.source ?? baseline.current.source, sourceError:diagnostic(error)}; }
  }, [ready,layout.dbmlEditor,draft,message,tables,relationships,enums,database]);

  function changeSource(text) {
    if (text == null) return;
    const source = ((baseline.current?.source ?? disk.current.source).startsWith("\uFEFF") ? "\uFEFF" : "") + text;
    try {
      const diagram = reconcileDbml(parseDbml(text), {tables,relationships,enums}, database);
      baseline.current = snapshot(source, diagram, database);
      setTables(diagram.tables);
      setRelationships(diagram.relationships);
      setEnums(diagram.enums);
      setUndoStack([]);
      setRedoStack([]);
      setDraft(null);
      setMessage("Unsaved changes");
    } catch (error) {
      setDraft(source);
      setMessage(diagnostic(error));
    }
  }

  async function save() {
    if (!ready || busy.current) return;
    busy.current = true;
    try {
      if (draft !== null) return;
      if (areas.length || notes.length || views.length || types.length || sqlHeader)
        throw Error(
          "This diagram contains drawDB objects that cannot be saved as DBML. Export the diagram or remove those objects before saving.",
        );
      const source = serialize();
      const current = baseline.current;
      if (source === disk.current.source) {
        const response = await fetch(file, {method: "HEAD"});
        if (!response.ok || response.headers.get("ETag") !== disk.current.revision)
          throw Error("File changed on disk. Reload to see the current version.");
      } else {
        const response = await fetch(file, {
          method: "PUT",
          headers: { "If-Match": disk.current.revision },
          body: source,
        });
        if (!response.ok) throw Error(await response.text());
        disk.current = {source, revision:response.headers.get("ETag")};
        if (baseline.current === current)
          baseline.current = snapshot(source, {tables,relationships,enums}, database);
      }
      setMessage("Saved to disk");
    window.setTimeout(() => setMessage(current => current === "Saved to disk" ? "" : current), 2500);
    } catch (error) {
      setMessage(diagnostic(error));
    } finally {
      busy.current = false;
    }
  }

  useEffect(() => {
    function keydown(event) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
        event.preventDefault();
        save();
      }
    }
    window.addEventListener("filebro-save", save);
    window.addEventListener("keydown", keydown);
    return () => {
      window.removeEventListener("keydown", keydown);
      window.removeEventListener("filebro-save", save);
    };
  });
  useEffect(() => {
    if (!resize) return;
    const move = event => setWidth(Math.min(Math.max(320,event.clientX), window.innerWidth * 0.8));
    const stop = () => setResize(false);
    window.addEventListener("pointermove",move);
    window.addEventListener("pointerup",stop);
    return () => {window.removeEventListener("pointermove",move); window.removeEventListener("pointerup",stop);};
  }, [resize]);

  if (!ready) return <p role="status">{message}</p>;
  return <FileContext.Provider value={{...preview,changeSource}}>
    <div className="theme h-full flex flex-col overflow-hidden">
      <ControlPanel title={decodeURIComponent(file.split("/").pop())} saveFile={save} fileStatus={message} toolbarContainer={toolbar}/>
      <div className="flex flex-1 min-h-0">
        {layout.sidebar && <SidePanel width={width} resize={resize} setResize={setResize}/>}
        <div className="relative flex-1 min-w-0 h-full overflow-hidden">
          <CanvasContextProvider className="h-full w-full"><Canvas /></CanvasContextProvider>
          {layout.toolbar && <div ref={setToolbar} className="absolute bottom-4 left-1/2 -translate-x-1/2 z-20"/>}
          {!(layout.toolbar || layout.header || layout.sidebar) && <div className="absolute right-5 bottom-4"><FloatingControls/></div>}
        </div>
      </div>
    </div>
  </FileContext.Provider>;
}
