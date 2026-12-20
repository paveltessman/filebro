const main = document.querySelector("main")!;
const frame = document.querySelector("iframe")!;
const status = document.querySelector("#status")!;
const editor = new URL(main.dataset.editor!);
for (const [key, value] of Object.entries({embed:"1", proto:"json", spin:"1", saveAndExit:"0", noExitBtn:"1"})) {
  editor.searchParams.set(key, value);
}
const file = main.dataset.file!;
let revision: string | null = null;
const send = (payload: object) => frame.contentWindow?.postMessage(JSON.stringify(payload), editor.origin);
async function handle(message: {event: string; xml?: string}) {
  if (message.event === "init") {
    const response = await fetch(file);
    if (!response.ok) throw new Error("Cannot load diagram.");
    revision = response.headers.get("ETag");
    send({action:"load", xml:await response.text(), title:document.querySelector("h1")!.textContent});
    status.textContent = "Diagram loaded";
  } else if (message.event === "save" && typeof message.xml === "string" && revision) {
    const response = await fetch(file, {method:"PUT", headers:{"If-Match":revision}, body:message.xml});
    if (!response.ok) throw new Error(await response.text());
    revision = response.headers.get("ETag");
    send({action:"status", message:"Saved", modified:false});
    status.textContent = "Saved to disk";
  }
}
let pending = Promise.resolve();
window.addEventListener("message", event => {
  if (event.origin !== editor.origin || event.source !== frame.contentWindow || typeof event.data !== "string") return;
  let message;
  try { message = JSON.parse(event.data); } catch { return; }
  if (!message?.event) return;
  pending = pending.then(() => handle(message)).catch(error => {
    status.textContent = error.message;
    send({action:"status", message:error.message, modified:true});
  });
});
frame.src = editor.href;
