import { spawnSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";

// shadcn only builds a registry whose includes stay inside its working
// directory, and the registry sources live in ../ui-lib. Run it from the
// repository root so ui/ui-lib is in scope, and emit the JSON into
// ui/ui-example/public, where the dev server serves it as /r/*.json.
const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const projectDir = path.resolve(scriptDir, "..");
const repositoryRoot = path.resolve(projectDir, "../..");
const shadcn = path.join(
  projectDir,
  "node_modules",
  ".bin",
  process.platform === "win32" ? "shadcn.cmd" : "shadcn",
);

const result = spawnSync(
  shadcn,
  ["build", "ui/ui-lib/registry.json", "--output", "ui/ui-example/public/r"],
  {
    cwd: repositoryRoot,
    stdio: "inherit",
    shell: process.platform === "win32",
  },
);

if (result.error !== undefined) {
  throw result.error;
}

process.exit(result.status ?? 1);
