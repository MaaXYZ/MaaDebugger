#!/usr/bin/env node

/**
 * Generate the OpenAPI 3.1.0 document from swag annotations.
 *
 * The result is a build artifact and is ignored by Git. It is used by the
 * go:embed directive in server/internal/apidocs/embed.go.
 */

import { execFileSync } from "node:child_process";
import {
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const SERVER_DIR = path.join(ROOT, "server");
const OUTPUT_PATH = path.join(SERVER_DIR, "internal", "apidocs", "openapi.json");

// swag resolves referenced local types from the packages listed in -d.
const PARSE_DIRS = [
  "cmd/server",
  "./internal/httpapi",
  "./internal/response",
  "./internal/maaservice",
  "./internal/state",
  "./internal/updater",
].join(",");

const tempDir = mkdtempSync(path.join(tmpdir(), "maadbg-openapi-"));

try {
  execFileSync(
    "go",
    [
      "tool",
      "swag",
      "init",
      "-g",
      "main.go",
      "-d",
      PARSE_DIRS,
      "--parseInternal",
      "--v3.1",
      "--output",
      tempDir,
      "--outputTypes",
      "json",
    ],
    { cwd: SERVER_DIR, stdio: "inherit" },
  );

  const spec = JSON.parse(readFileSync(path.join(tempDir, "swagger.json"), "utf8"));
  if (spec.openapi !== "3.1.0") {
    throw new Error(`unexpected OpenAPI version: ${spec.openapi}`);
  }

  const output = `${JSON.stringify(spec, null, 2)}\n`;

  mkdirSync(path.dirname(OUTPUT_PATH), { recursive: true });
  writeFileSync(OUTPUT_PATH, output);
  console.log(
    `Generated ${path.relative(ROOT, OUTPUT_PATH)} (OpenAPI ${spec.openapi}, ${Object.keys(spec.paths).length} paths).`,
  );
} finally {
  rmSync(tempDir, { recursive: true, force: true });
}
