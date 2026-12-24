// Validates ui/ui-lib/registry against the entry contract in docs/ui-lib.md.
//
// The registry has no version and no upgrade command: consumers copy these
// sources, so a broken manifest or a drifted dependency only shows up at
// install time. This script fails fast instead:
//
//   - every include resolves and item names are unique
//   - files exist, targets follow the install convention and never collide
//   - registryDependencies name real entries (`@devbase/<name>` or `utils`)
//   - npm imports are declared, and declared npm dependencies are imported
//   - component sources use theme tokens, not literal colors
//
// Run with `pnpm -C ui/ui-lib check`; both apps run it before building.

import { existsSync, readFileSync } from "node:fs";
import { basename, dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const failures = [];

function fail(message) {
  failures.push(message);
}

function readText(path) {
  return readFileSync(path, "utf8");
}

function packageOf(specifier) {
  const segments = specifier.split("/");
  return specifier.startsWith("@") ? segments.slice(0, 2).join("/") : segments[0];
}

// Import specifiers from `import ... from "x"`, `import "x"` and
// `export ... from "x"`. The `from` keyword is required for the first form so
// that `export const variants = cva("...")` is not mistaken for an import;
// multi-line import blocks still match because `[^"'`;]` may span lines.
function importSpecifiers(code) {
  const specs = new Set();
  const pattern =
    /(?:^|\n)\s*(?:import|export)\b[^"'`;]*?\bfrom\s*["']([^"']+)["']|(?:^|\n)\s*import\s*["']([^"']+)["']/g;
  for (const match of code.matchAll(pattern)) {
    specs.add(match[1] ?? match[2]);
  }
  return [...specs];
}

const LITERAL_COLOR = /#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|oklch|oklab|lab|lch)\(\s*[0-9.]+/g;
// Tailwind palette utilities bypass the theme (`bg-blue-500`); theme tokens are
// the only colors a component may use. `black` / `white` are left alone because
// the dialog backdrop is the documented neutral-scrim exception.
const PALETTE_UTILITY =
  /\b(?:bg|text|border|ring|fill|stroke|from|via|to|outline|divide|placeholder|decoration|shadow)-(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-(?:50|[1-9]00|950)\b/g;

const SOURCE_EXTENSIONS = /\.(?:ts|tsx)$/;
const SOURCE_PREFIX = {
  "registry:ui": "src/components/ui/",
  "registry:lib": "src/lib/",
};
// React is the consumer's own dependency; every other npm import must be
// declared by the entry so `shadcn add` installs it.
const RUNTIME_PACKAGES = new Set(["react", "react-dom"]);

let registry;
try {
  registry = JSON.parse(readText(join(root, "registry.json")));
} catch (error) {
  console.error(`registry.json 读取失败：${error.message}`);
  process.exit(1);
}

const entries = [];
for (const include of registry.include ?? []) {
  const manifestPath = join(root, include);
  if (!existsSync(manifestPath)) {
    fail(`${include}：include 指向的文件不存在`);
    continue;
  }
  const manifest = JSON.parse(readText(manifestPath));
  if (!Array.isArray(manifest.items) || manifest.items.length === 0) {
    fail(`${include}：没有 items`);
  }
  for (const item of manifest.items ?? []) {
    entries.push({ item, dir: dirname(manifestPath), manifest: include });
  }
}

const byName = new Map();
for (const { item, manifest } of entries) {
  if (byName.has(item.name)) {
    fail(`${manifest}：条目名重复 ${item.name}`);
  }
  byName.set(item.name, item);
}

const packageJson = JSON.parse(readText(join(root, "package.json")));
const declaredPackages = new Set(Object.keys(packageJson.dependencies ?? {}));
const targets = new Map();

for (const { item, dir, manifest } of entries) {
  const where = `${manifest}#${item.name}`;

  if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(item.name ?? "")) {
    fail(`${where}：name 必须是小写短横线`);
  }
  if (!Object.hasOwn(SOURCE_PREFIX, item.type)) {
    fail(`${where}：type 必须是 registry:ui 或 registry:lib`);
  }
  if (!item.title || !item.description) {
    fail(`${where}：title / description 不能为空`);
  }

  const files = item.files ?? [];
  if (files.length === 0) {
    fail(`${where}：files 不能为空`);
  }

  const imported = new Set();
  for (const file of files) {
    if (file.type !== item.type) {
      fail(`${where}：files[].type 必须与条目 type 一致`);
    }
    const sourcePath = resolve(dir, file.path);
    if (!existsSync(sourcePath)) {
      fail(`${where}：文件不存在 ${file.path}`);
      continue;
    }

    const expectedTarget = `${SOURCE_PREFIX[item.type] ?? ""}${basename(file.path)}`;
    if (file.target !== expectedTarget) {
      fail(`${where}：target 应为 ${expectedTarget}，实际 ${file.target}`);
    }
    if (targets.has(file.target)) {
      fail(`${where}：target 与 ${targets.get(file.target)} 冲突`);
    }
    targets.set(file.target, where);

    if (!SOURCE_EXTENSIONS.test(sourcePath)) {
      continue;
    }
    const code = readText(sourcePath);
    for (const specifier of importSpecifiers(code)) {
      imported.add(specifier);
    }
    for (const color of code.match(LITERAL_COLOR) ?? []) {
      fail(`${where}：${file.path} 写死了颜色 ${color}，组件只能用主题 token`);
    }
    for (const utility of code.match(PALETTE_UTILITY) ?? []) {
      fail(`${where}：${file.path} 用了调色板类 ${utility}，请改用主题 token`);
    }
  }

  const registryDependencies = new Set(item.registryDependencies ?? []);
  for (const dependency of registryDependencies) {
    if (dependency === "utils") {
      // shadcn 的内置 utils 条目，保留裸名。
      continue;
    }
    if (!dependency.startsWith("@devbase/")) {
      fail(`${where}：registryDependencies 里的 ${dependency} 必须写成 @devbase/<name>`);
      continue;
    }
    const name = dependency.slice("@devbase/".length);
    if (!byName.has(name)) {
      fail(`${where}：registryDependencies 指向不存在的条目 ${name}`);
    }
  }

  for (const dependency of item.dependencies ?? []) {
    if (!declaredPackages.has(dependency)) {
      fail(`${where}：dependencies 里的 ${dependency} 未在 ui/ui-lib/package.json 声明`);
    }
  }

  const usedPackages = new Set();
  for (const specifier of imported) {
    if (specifier.startsWith(".")) {
      const local = basename(specifier).replace(SOURCE_EXTENSIONS, "");
      if (!byName.has(local)) {
        fail(`${where}：本地 import ${specifier} 没有对应的 registry 条目`);
      } else if (!registryDependencies.has(`@devbase/${local}`)) {
        fail(`${where}：导入 ${specifier}，registryDependencies 缺少 @devbase/${local}`);
      }
    } else if (specifier === "@/lib/utils") {
      if (item.type !== "registry:lib" && !registryDependencies.has("utils")) {
        fail(`${where}：导入 @/lib/utils，registryDependencies 缺少 utils`);
      }
    } else if (specifier.startsWith("@/")) {
      fail(`${where}：registry 源码只能用 @/lib/utils 别名，不能用 ${specifier}`);
    } else if (specifier.startsWith("@devbase/")) {
      if (!registryDependencies.has(specifier)) {
        fail(`${where}：导入 ${specifier}，registryDependencies 缺少该条目`);
      }
    } else {
      const name = packageOf(specifier);
      if (!RUNTIME_PACKAGES.has(name) && !(item.dependencies ?? []).includes(name)) {
        fail(`${where}：import 了未在 dependencies 声明的 ${name}`);
      }
      usedPackages.add(name);
    }
  }

  for (const dependency of item.dependencies ?? []) {
    if (!usedPackages.has(dependency)) {
      fail(`${where}：dependencies 声明了未被 import 的 ${dependency}`);
    }
  }
}

if (failures.length > 0) {
  console.error(`registry check 失败（${failures.length} 项）：`);
  for (const failure of failures) {
    console.error(`- ${failure}`);
  }
  process.exit(1);
}

console.log(
  `registry check 通过：${entries.length} 个条目，${targets.size} 个文件，${declaredPackages.size} 个已声明依赖`,
);