import { useContext } from "react";
import { loader } from "@monaco-editor/react";
import * as monaco from "monaco-editor/esm/vs/editor/editor.api";
import EditorWorker from "monaco-editor/esm/vs/editor/editor.worker?worker";
import CodeEditor from "../CodeEditor";
import { FileContext } from "../Workspace";

self.MonacoEnvironment = { getWorker: () => new EditorWorker() };
loader.config({ monaco });

export default function DBMLEditor() {
  const { source, changeSource, sourceError } = useContext(FileContext);

  if (sourceError) return <p role="alert">{sourceError}</p>;

  return (
    <CodeEditor
      language="dbml"
      height="100%"
      value={source.replace(/^\uFEFF/, "")}
      formatOnMount={false}
      onChange={changeSource}
      onEditorMount={(editor, api) =>
        editor.addCommand(api.KeyMod.CtrlCmd | api.KeyCode.KeyS, () =>
          window.dispatchEvent(new Event("filebro-save")),
        )
      }
      options={{
        minimap: { enabled: false },
        automaticLayout: true,
        scrollBeyondLastLine: false,
      }}
    />
  );
}
