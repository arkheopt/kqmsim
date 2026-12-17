import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, statSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../../../../", import.meta.url));
const output = fileURLToPath(new URL("../public/", import.meta.url));
const wasm = resolve(output, "main.wasm");
const runtime = resolve(output, "wasm_exec.js");

// Both commands must use the toolchain selected by the repository's go.mod.
const goRoot = execFileSync("go", ["env", "GOROOT"], {
	cwd: root,
	encoding: "utf8",
}).trim();

execFileSync(
	"go",
	["build", "-trimpath", "-ldflags=-s -w", "-o", wasm, "./cmd/wasm"],
	{
		cwd: root,
		env: { ...process.env, GOOS: "js", GOARCH: "wasm" },
		stdio: "inherit",
	},
);
copyFileSync(resolve(goRoot, "lib/wasm/wasm_exec.js"), runtime);
chmodSync(runtime, 0o644);
console.log(`Updated ${wasm} (${statSync(wasm).size} bytes) and ${runtime}`);
