import { cpSync, existsSync, mkdirSync, readdirSync, rmSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..");
const source = path.join(root, "ui", "dist");
const target = path.join(root, "modules", "server", "internal", "web", "dist");
const keep = "PLACEHOLDER";

if (!existsSync(path.join(source, "index.html"))) {
  throw new Error("build:prod: ui/dist/index.html is missing; run `pnpm build:web` first.");
}

mkdirSync(target, { recursive: true });

for (const entry of readdirSync(target)) {
  if (entry !== keep) {
    rmSync(path.join(target, entry), { recursive: true, force: true });
  }
}

cpSync(source, target, { recursive: true });