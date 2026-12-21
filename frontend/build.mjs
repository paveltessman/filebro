import { build } from "esbuild";
import { copyFile } from "node:fs/promises";
const outdir = "web/assets";
await build({entryPoints:["frontend/openapi.ts","frontend/drawio.ts"], bundle:true, format:"esm", minify:true, outdir});
for (const name of ["swagger-ui-bundle.js","swagger-ui.css","LICENSE","NOTICE"]) {
  const dest = ["LICENSE","NOTICE"].includes(name) ? "swagger-" + name : name;
  await copyFile("node_modules/swagger-ui-dist/" + name, outdir + "/" + dest);
}
