import { diff3Merge } from "node-diff3";

// Keep quoted values and comments indivisible. A DBML token's original
// spelling and every whitespace character survive unchanged regions.
function tokens(source) {
  return (
    source.match(
      /\/\/[^\r\n]*|\/\*[\s\S]*?\*\/|'''[\s\S]*?'''|'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|`[^`]*`|[\p{L}\p{N}_]+|\r?\n|[^\S\r\n]+|[^]/gu,
    ) ?? []
  );
}

export function mergeSchema(source, before, after) {
  if (before === after) return source;
  const newline = source.includes("\r\n") ? "\r\n" : "\n";
  // Prefix keys because node-diff3 indexes token values in a plain object.
  const keys = (text) => tokens(text).map((token) => "@" + token);
  const regions = diff3Merge(
    keys(source),
    keys(before.replaceAll("\n", newline)),
    keys(after.replaceAll("\n", newline)),
  );
  return regions.flatMap(region => {
    if (region.ok) return region.ok;
    // Resolve a rename next to differing indentation without reformatting it.
    const {a: original, o: base, b: edited} = region.conflict;
    const significant = key => key.slice(1).trim().length > 0;
    const from = base.filter(significant);
    const to = edited.filter(significant);
    const actual = original.filter(significant);
    if (from.length !== actual.length || from.length !== to.length ||
        from.some((token, index) => token !== actual[index])) {
      throw Error("This edit overlaps DBML that drawDB reformats or cannot represent. The original file is intact.");
    }
    let index = 0;
    return original.map(token => significant(token) ? to[index++] : token);
  }).map(key => key.slice(1)).join("");
}
