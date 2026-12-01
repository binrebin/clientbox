// MapLibre looks for its worker next to its own code, but the bundler does not
// put a copy there. This copies it into public/, where ShopMap points MapLibre.
// The folder is named by version, so a browser never mixes two releases.
// Runs before `npm run dev` and `npm run build`; the output is not committed.
import { copyFileSync, mkdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const FILE = "maplibre-gl-worker.mjs";
const packageJson = createRequire(import.meta.url).resolve("maplibre-gl/package.json");
const { version } = JSON.parse(readFileSync(packageJson, "utf8"));
const target = join(dirname(fileURLToPath(import.meta.url)), "..", "public", "maplibre", version);

mkdirSync(target, { recursive: true });
copyFileSync(join(dirname(packageJson), "dist", FILE), join(target, FILE));
