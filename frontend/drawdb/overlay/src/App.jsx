import { MemoryRouter } from "react-router-dom";
import Editor from "./pages/Editor";
export default function App() {
  return (
    <MemoryRouter>
      <Editor />
    </MemoryRouter>
  );
}
