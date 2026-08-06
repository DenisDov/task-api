// Converts the swaggo-generated Swagger 2.0 spec into the OpenAPI 3 document
// that Blume renders at /api.
//
// swaggo emits Swagger 2.0, which the Blume/Scalar renderers don't read natively,
// so `make swagger` output is converted here rather than in the Go pipeline.
// Run via `npm run spec` (also wired into predev/prebuild).

import { readFile, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { convertObj } from "swagger2openapi";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const source = resolve(root, "../docs/swagger.json");
const target = resolve(root, "openapi.json");

// The spec's basePath is /v1, so the converted `servers` entry is the relative
// "/v1". Prepending an absolute origin is what makes Scalar's request playground
// actually reach a running API.
const origin = process.env.DOCS_API_ORIGIN ?? "http://localhost:8080";

let swagger;
try {
  swagger = JSON.parse(await readFile(source, "utf8"));
} catch (err) {
  if (err.code === "ENOENT") {
    console.error(
      `[spec] ${source} not found — run \`make swagger\` in the repo root first.`,
    );
    process.exit(1);
  }
  throw err;
}

const { openapi } = await convertObj(swagger, { patch: true, warnOnly: true });

const basePath = swagger.basePath ?? "";
openapi.servers = [
  { url: `${origin}${basePath}`, description: "Local development" },
  { url: basePath || "/", description: "Relative to the deployed host" },
];

await writeFile(target, `${JSON.stringify(openapi, null, 2)}\n`);
console.log(`[spec] wrote ${target} (OpenAPI ${openapi.openapi})`);
