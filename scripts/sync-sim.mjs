#!/usr/bin/env node
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
const stateFile = "sync-state.json";
const wasmDir = "ui/packages/kqmsim/public/";
const readJSON = file => JSON.parse(readFileSync(join(root, file), "utf8"));
const sha = /^[0-9a-f]{40}$/;
const engine = /^(cmd\/wasm\/|internal\/(artifacts|characters|frames|template|tests|weapons)\/|pkg\/|go\.(mod|sum)$)/;
const matches = (file, rules) => rules.some(rule =>
	file === rule || file.startsWith(rule.endsWith("/") ? rule : rule + "/"));

function run(program, args, options = {}) {
	const result = spawnSync(program, args, {
		cwd: root, encoding: "utf8", maxBuffer: 64 * 1024 * 1024, ...options,
	});
	if (result.error) throw result.error;
	if (result.status !== 0) {
		throw new Error(result.stderr?.trim() || result.stdout?.trim() ||
			program + " " + args[0] + " failed (" + result.status + ")");
	}
	return result.stdout?.trimEnd();
}
const git = (...args) => run("git", args);

function validate(config, state) {
	if (!Array.isArray(config.include) || !config.include.length || !Array.isArray(config.preserve)) {
		throw new Error("Expected include and preserve arrays in sync-config.json.");
	}
	for (const rule of [...config.include, ...config.preserve]) {
		if (typeof rule !== "string" || !engine.test(rule) || /[\\*?[\]:\0]|\/\/|(^|\/)\.{1,2}(\/|$)/.test(rule)) {
			throw new Error("Invalid engine path (use literal paths and /): " + rule);
		}
	}
	if (!sha.test(state.lastSynced) || !state.deferred || Array.isArray(state.deferred) ||
		typeof state.deferred !== "object" || Object.values(state.deferred).some(id => !sha.test(id))) {
		throw new Error("Invalid sync-state.json.");
	}
	git("check-ref-format", "refs/heads/" + config.branch);
}

function fetchTip({ upstream, branch }) {
	const remote = git("remote").split("\n").includes("upstream") &&
		git("remote", "get-url", "upstream") === upstream ? "upstream" : upstream;
	const opts = process.platform === "win32" ? ["-c", "http.sslBackend=schannel"] : [];
	git(...opts, "fetch", "--no-tags", "--no-recurse-submodules", "--", remote, "refs/heads/" + branch);
	return git("rev-parse", "--verify", "FETCH_HEAD^{commit}");
}

// Compare Git blobs, including executable bits. No checkout of upstream code.
function entries(ref) {
	const files = new Map();
	const output = git("ls-tree", "-rz", ref, "--", "cmd/wasm", "internal", "pkg", "go.mod", "go.sum");
	for (const line of output.split("\0")) {
		if (!line) continue;
		const tab = line.indexOf("\t");
		const file = line.slice(tab + 1);
		if (engine.test(file)) files.set(file, line.slice(0, tab));
	}
	return files;
}

function plan(config, state, tip) {
	const old = entries(state.lastSynced);
	// A held path keeps its own merge base until it is explicitly released.
	for (const rev of new Set(Object.values(state.deferred))) {
		const previous = entries(rev);
		for (const [file, base] of Object.entries(state.deferred)) {
			if (base !== rev || !engine.test(file)) continue;
			if (previous.has(file)) old.set(file, previous.get(file));
			else old.delete(file);
		}
	}
	const incoming = entries(tip);
	const selected = [];
	const deferred = {};
	const newCharacters = new Set();
	const known = new Set([...old.keys()].filter(file => file.startsWith("internal/characters/")).map(file => file.split("/")[2]));
	for (const file of [...new Set([...old.keys(), ...incoming.keys()])].sort()) {
		const before = old.get(file);
		const after = incoming.get(file);
		if (before === after) continue;
		if (!matches(file, config.include) || matches(file, config.preserve)) {
			deferred[file] = state.deferred[file] ?? state.lastSynced;
			console.log("KEEP", file);
			continue;
		}
		if ([before, after].some(entry => entry && !/^100(644|755) blob /.test(entry))) {
			throw new Error("Unsupported file type in engine: " + file);
		}
		console.log(!before ? "ADD" : !after ? "DELETE" : "UPDATE", file);
		selected.push(file);
		const character = file.match(/^internal\/characters\/([^/]+)\//)?.[1];
		if (character && after && !known.has(character)) newCharacters.add(character);
	}
	if (newCharacters.size) {
		console.log("Review UI names in ui/packages/kqmsim/src/characters.ts:", [...newCharacters].join(", "));
	}
	console.log("Selected:", selected.length, "Deferred:", Object.keys(deferred).length);
	return { old, incoming, selected, next: { lastSynced: tip, deferred } };
}

// Overlay just the selected paths on HEAD twice. Their difference is a
// standalone commit suitable for a native three-way cherry-pick, even after
// earlier selective imports that are not ancestors of upstream.
function projection(files, selected, parent) {
	const dir = mkdtempSync(join(tmpdir(), "sync-sim-"));
	const env = { ...process.env, GIT_INDEX_FILE: join(dir, "index") };
	try {
		run("git", ["read-tree", "HEAD"], { env });
		const input = selected.map(file => {
			const entry = files.get(file) ?? "0 " + "0".repeat(40);
			return entry + "\t" + file + "\0";
		}).join("");
		run("git", ["update-index", "-z", "--index-info"], { env, input });
		const tree = run("git", ["write-tree"], { env });
		return git("-c", "user.name=sync-sim", "-c", "user.email=sync-sim@localhost",
			"commit-tree", tree, ...(parent ? ["-p", parent] : []), "-m", "Engine snapshot");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
}

function build() {
	console.log("Testing engine...");
	// Developers may have persisted GOOS=js and GOARCH=wasm in go env.
	const { GOHOSTOS, GOHOSTARCH } = JSON.parse(run("go", ["env", "-json", "GOHOSTOS", "GOHOSTARCH"]));
	run("go", ["test", "./internal/characters/...", "./internal/artifacts/...", "./internal/weapons/...",
		"./internal/tests/...", "./pkg/..."], {
		stdio: "inherit", env: { ...process.env, GOOS: GOHOSTOS, GOARCH: GOHOSTARCH },
	});
	if (git("status", "--porcelain")) throw new Error("Tests changed the working tree. Review changes before compiling.");
	console.log("Building WASM...");
	run(process.execPath, ["ui/packages/kqmsim/scripts/build-wasm.mjs"], { stdio: "inherit" });
	git("add", "--", wasmDir + "main.wasm", wasmDir + "wasm_exec.js");
	if (git("diff", "--cached", "--name-only")) git("commit", "-m", "Rebuild simulator WASM and Go runtime");
}

function main() {
	const args = process.argv.slice(2);
	if (args.includes("--help")) {
		console.log(`node scripts/sync-sim.mjs [--check | --build]

  --check      Consulta upstream y anticipa conflictos sin cambiar tus archivos.
  Sin opciones Importa solo el motor y crea un commit en una rama sync-sim/.
  --build      Además ejecuta las pruebas de Go, genera el WASM y guarda el resultado.

Editá sync-config.json y guardá tus cambios en un commit antes de importar.
Usá rutas literales desde la raíz, con / y sin comodines. Ejemplo:
  "preserve": ["internal/characters/sandrone/", "pkg/reactable/overload.go"]

Las rutas protegidas tienen prioridad sobre include. Al quitar una protección,
el script vuelve a comparar desde la última versión aplicada de esa ruta.
sync-state.json se actualiza automáticamente. Incluilo al resolver conflictos.
Revisá la rama antes de integrarla. El script no hace push.`);
		return;
	}
	if (args.length > 1 || args.some(arg => !["--check", "--build"].includes(arg))) {
		throw new Error("Use --check, --build or no arguments.");
	}
	const check = args.includes("--check");
	const config = readJSON("sync-config.json");
	const state = readJSON(stateFile);
	validate(config, state);
	const branch = git("branch", "--show-current");
	const dirty = git("status", "--porcelain");
	if (!check && (!branch || dirty)) {
		throw new Error("Start from a clean branch. Commit local edits, including sync-config.json, first.");
	}
	if (dirty) console.log("Preview uses committed engine files from HEAD and the current sync-config.json.");
	const tip = fetchTip(config);
	console.log(config.upstream, config.branch, state.lastSynced, "->", tip);
	try {
		git("merge-base", "--is-ancestor", state.lastSynced, tip);
	} catch {
		throw new Error("Upstream history diverged or the baseline is missing. Check sync-state.json and fetch full history.");
	}
	const { old, incoming, selected, next } = plan(config, state, tip);
	const changed = selected.length || JSON.stringify(next.deferred) !== JSON.stringify(state.deferred);
	if (!changed && !args.includes("--build")) {
		console.log("No pending engine updates.");
		return;
	}

	let patch;
	if (selected.length) {
		const base = projection(old, selected);
		patch = projection(incoming, selected, base);
		if (check) {
			git("merge-tree", "--write-tree", "--name-only", "-Xno-renames", "--merge-base=" + base, "HEAD", patch);
			console.log("Three-way merge is clean.");
		}
	}
	if (check) return;

	const review = "sync-sim/" + tip.slice(0, 10) + "-" + Date.now();
	git("switch", "-c", review);
	console.log("Review branch:", review, "Original branch:", branch);
	if (changed) {
		if (patch) {
			try {
				git("cherry-pick", "--no-commit", "-Xno-renames", patch);
			} catch (error) {
				const conflicts = git("diff", "--name-only", "--diff-filter=U");
				if (!conflicts) throw error;
				console.error("Conflicts:\n" + conflicts);
				console.error("Resolve on the review branch, git add the resolved files and commit. Then rerun with --build.");
				process.exitCode = 1;
			}
		}
		writeFileSync(join(root, stateFile), JSON.stringify(next, null, 2) + "\n");
		git("add", "--", stateFile);
		if (process.exitCode) return;
		git("commit", "-m", "Sync simulator engine from " + tip.slice(0, 12));
	}
	if (args.includes("--build")) build();
	console.log("Review with git diff " + branch + "...HEAD");
	console.log("After review: git switch " + branch + " && git merge --ff-only " + review);
}

try {
	main();
} catch (error) {
	console.error(error.message);
	process.exitCode = 1;
}
