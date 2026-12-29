import fs from "node:fs";
import { spawnSync } from "node:child_process";
import path from "node:path";
import { fileURLToPath } from "node:url";

const dir = path.dirname(fileURLToPath(import.meta.url));
process.chdir(path.resolve(dir, "../.."));
const out = path.resolve(process.env.ANA_WORK || ".cache/work/ana-c6");
fs.mkdirSync(out, { recursive: true });
const read = (f) => fs.readFileSync(path.join(out, f), "utf8");
const save = (f, v) => fs.writeFileSync(path.join(out, f), JSON.stringify(v));
if (process.argv.includes("--help")) {
	console.log(
		"node scripts/anastasya/generate.mjs [screen|rank|controls|book]\nSin modo ejecuta el flujo completo. ANA_SECONDS=13.75, ANA_MARGIN=6 (frames por lado), ANA_WORKERS=9. ANA_OUTPUT cambia el destino del Excel. ANA_NODE_HOME indica el runtime de Node con @oai/artifact-tool.",
	);
	process.exit(0);
}
const teams = ["yae", "mitya"];
const get = (t) => fs.readFileSync(path.join(dir, t + ".gcsl"), "utf8").trim();
const refs = fs
	.readFileSync(path.join(dir, "patterns.txt"), "utf8")
	.trim()
	.split(/\r?\n/)
	.map((l) => [+l.split(" ")[0], l.slice(l.indexOf(" ") + 1)]);
const op = refs.filter(([id]) => id);
const orders = ["234", "243", "324", "342", "423", "432"];
export function code(combo, order = "234") {
	let k = 0;
	const moves = ["skill[hold=1]"];
	for (const token of combo.split(" ").slice(1)) {
		const m = /^(?:N([1-5]))?(Q|D|W|E|C6)?$/.exec(token);
		if (!m || !token) throw Error(token);
		if (m[1]) moves.push(m[1] == 1 ? "attack" : "attack:" + m[1]);
		if (m[2])
			moves.push(
				m[2] === "E"
					? "skill[unseal=" + order[k++] + "]"
					: { Q: "burst", D: "dash", W: "walk", C6: "skill" }[m[2]],
			);
	}
	if (k > 3) throw Error(combo);
	return "tsaritsa " + moves.join(", ") + ";";
}

const list = new Map();
function add(parts, source = 0) {
	const combo = parts.join(" ");
	if (!list.has(combo)) list.set(combo, source);
}
function generate() {
	for (const [id, s] of refs) {
		const p = s.split(" "),
			q = p.findIndex((b) => b.endsWith("Q"));
		for (const pos of [1, q + 1]) add(p.toSpliced(pos, 0, "C6"), id);
		for (let i = 1; i < p.length - 1; i++) {
			if (p[i].endsWith("E")) break;
			if (/[DW]$/.test(p[i])) add(p.with(i, p[i].slice(0, -1) + "C6"), id);
		}
	}
	for (const prefix of [
		"Q",
		"N1Q",
		"N3Q",
		"N1D N1Q",
		"N1D N1D N1Q",
		"N3D N3Q",
	]) {
		for (const pre of [
			"N3D N3D",
			"N5D",
			"N1D N1D N3W",
			"N1D N3D",
			"N3D N1D",
			"N1D N1D N3D",
		]) {
			for (const end of [
				"N3E N3E N3E N3",
				"N3E N3E N3E N1",
				"N3E N1D N3E N3E N3",
				"N3E N3D N3E N3E N3",
				"N3E N5E N3E N1",
				"N5E N3E N3E N3",
				"N3E N3E N3D N3",
				"N3E N1E N1D N3E N3",
				"N3E N3E N5E N3",
				"N1E N3E N3E N3",
				"N3E N3E N3E N5",
			]) {
				const a = prefix.split(" "),
					b = pre.split(" "),
					z = end.split(" ");
				for (const i of [0, b.length - 1])
					add(["hE", ...a, ...b.with(i, b[i].slice(0, -1) + "C6"), ...z]);
				add(["hE", ...a, "C6", ...b, ...z]);
				add(["hE", "N1C6", ...a, ...b, ...z]);
			}
		}
	}
}
generate();
function jobs(combos, n, all) {
	return combos.flatMap((Combo) =>
		teams.flatMap((Team) => {
			const count = Combo.split(" ")
				.slice(1)
				.filter((x) => x.endsWith("E")).length;
			return [
				...new Set((all ? orders : [orders[0]]).map((p) => p.slice(0, count))),
			].map((Order) => ({
				Team,
				Combo,
				Code: code(Combo, Order),
				Order,
				N: n,
			}));
		}),
	);
}
function run(stage, tasks) {
	save(stage + ".json", tasks);
	const file = path.join(out, stage + ".jsonl");
	{
		const fd = fs.openSync(file, "w");
		const r = spawnSync(
			path.join(out, process.platform === "win32" ? "sim.exe" : "sim"),
			[
				"-jobs",
				path.join(out, stage + ".json"),
				"-workers",
				process.env.ANA_WORKERS || "9",
			],
			{ stdio: ["ignore", fd, "inherit"] },
		);
		fs.closeSync(fd);
		if (r.status !== 0) throw r.error || Error("gcsim failed");
	}
	const data = read(stage + ".jsonl")
		.trim()
		.split(/\r?\n/)
		.map(JSON.parse);
	if (data.length !== tasks.length) throw Error("Incomplete " + stage);
	return data;
}
function group(rows) {
	const m = new Map();
	for (const r of rows.filter((r) => !r.Error)) {
		if (!m.has(r.Combo))
			m.set(r.Combo, { Combo: r.Combo, Ref: list.get(r.Combo) || 0 });
		const x = m.get(r.Combo);
		if (!x[r.Team] || x[r.Team].DPS < r.DPS) x[r.Team] = r;
	}
	return [...m.values()]
		.filter((x) => teams.every((t) => x[t]))
		.sort((a, b) => a.Combo.localeCompare(b.Combo));
}
function build() {
	const windows = process.platform === "win32";
	const env = {
		...process.env,
		GOOS: windows ? "windows" : process.platform,
		GOARCH: process.arch === "x64" ? "amd64" : process.arch,
	};
	const r = spawnSync(
		"go",
		[
			"build",
			"-o",
			path.join(out, windows ? "sim.exe" : "sim"),
			"./scripts/anastasya",
		],
		{ env, stdio: "inherit" },
	);
	if (r.status !== 0) throw r.error || Error("go build failed");
}
if (process.argv[2] === "screen" || !process.argv[2]) {
	build();
	const data = run("screen", jobs([...list.keys()], 1, false));
	console.log("screen", list.size, group(data).length);
}

function difficulty(x) {
	const tokens = x
		.split(" ")
		.slice(1, -1)
		.filter((b) => !b.endsWith("Q"));
	const n = tokens.filter((v) => v === "N1D").length,
		w = tokens.filter((v) => v === "N3W").length;
	const k = new Set(tokens.filter((b) => !b.endsWith("C6"))).size;
	return !n && !w && k <= 3
		? "Easy"
		: n <= 2 && w <= 1 && k <= 4
			? "Medium"
			: "Hard";
}
function readRun(name) {
	return read(name + ".jsonl")
		.trim()
		.split(/\r?\n/)
		.map(JSON.parse);
}
const target = Number(process.env.ANA_SECONDS || 13.75);
const margin = Number(process.env.ANA_MARGIN || 6);
function inWindow(x) {
	return teams.every(
		(t) =>
			Math.abs(x[t].Time * 60 - target * 60) <= margin + 1e-6 &&
			x[t].MinStam >= 0,
	);
}
if (!process.argv[2] || process.argv[2] === "rank") {
	const keep = group(readRun("screen"))
		.filter(inWindow)
		.map((x) => x.Combo);
	if (!keep.length) throw Error("No combos in time window");
	const variants = run("permutations", jobs(keep, 8, true));
	const selected = group(variants)
		.filter(inWindow)
		.flatMap((x) =>
			teams.map((t) => {
				const { Team, Combo, Code, Order } = x[t];
				return { Team, Combo, Code, Order, N: 100 };
			}),
		);
	if (selected.length !== 2 * keep.length)
		throw Error("Failed permutation search");
	const final = run("timed", selected);
	console.log("final", group(final).length);
}

if (!process.argv[2] || process.argv[2] === "controls") {
	const cases = [...new Set(op.map((x) => x[1]))];
	run("controls", jobs(cases, 100, false));
}

function pack(x) {
	const p = x.Combo.split(" "),
		blocks = p.slice(1, -1);
	const d = blocks.filter((b) => b.endsWith("D")).length,
		w = blocks.filter((b) => b.endsWith("W")).length;
	const n1 = blocks.filter((b) => b === "N1D").length,
		n3 = blocks.filter((b) => b === "N3D").length;
	const style = x.Combo.includes("N5")
		? "N5"
		: w >= 2
			? "Walk cancel"
			: n1 >= 2 && n1 > n3
				? "N1D spam"
				: n3 >= 2
					? "N3D spam"
					: "Otro";
	const type = difficulty(x.Combo);
	const elements = blocks.filter((b) => b.endsWith("E")).length + " / 3";
	for (const t of teams) {
		const r = x[t];
		r.names =
			r.Order.split("")
				.map((i) => ["", "", "odette", "danica", t][i])
				.join(">") || "—";
		r.gcsl =
			get(t)
				.replace(/\r?\n\s*\r?\n/g, "\n")
				.replace("#COMBO", r.Code) + (r.Wait ? "\nwait(" + r.Wait + ");" : "");
	}
	return {
		...x,
		style,
		type,
		elements,
		d,
		w,
		cancels: blocks.length,
		start: p.slice(0, 4).join(" "),
		end: p.slice(-3).join(" "),
		signature: p.slice().sort().join(" "),
		cluster: [
			blocks.length,
			elements,
			p[1].endsWith("Q") ? "temprana" : "tardía",
		].join("|"),
		code: code(x.Combo),
		origin: x.Ref ? "OP " + x.Ref + " + C6" : "NEW",
	};
}
if (!process.argv[2] || process.argv[2] === "book") {
	const final = readRun("timed"),
		controls = readRun("controls");
	for (const r of [...final, ...controls]) {
		if (
			r.Error ||
			r.N !== 100 ||
			!(r.DPS >= r.Ana && r.Ana > 0 && r.WaitDPS >= r.DPS)
		)
			throw Error(r.Combo + " " + r.Error);
	}
	const rows = group(final).map(pack);
	if (
		!rows.length ||
		rows.length * 2 !== final.length ||
		!rows.every(inWindow) ||
		!rows.every(
			(x) =>
				Math.abs(x.yae.Time - x.mitya.Time) < 1e-6 &&
				Math.abs(x.yae.MV - x.mitya.MV) < 1e-6,
		)
	)
		throw Error("Inconsistent team results or time window");
	const base = group(controls);
	const reference = JSON.parse(
		fs.readFileSync(path.join(dir, "reference.json"), "utf8"),
	).map((o) => {
		const c = base.find((x) => x.Combo === op.find(([i]) => i === o.id)[1]);
		if (!c) throw Error("Missing reference " + o.id);
		return { o, c: pack(c) };
	});
	save("report.json", { target, margin, rows, reference });
	const deps =
		process.env.ANA_NODE_HOME ||
		path.join(
			process.env.USERPROFILE || process.env.HOME,
			".cache/codex-runtimes/codex-primary-runtime/dependencies/node",
		);
	if (!fs.existsSync(path.join(out, "node_modules")))
		fs.symlinkSync(
			path.resolve(deps, "node_modules"),
			path.join(out, "node_modules"),
			process.platform === "win32" ? "junction" : "dir",
		);
	fs.copyFileSync(path.join(dir, "book.mjs"), path.join(out, "book.mjs"));
	const node = path.join(
		deps,
		"bin",
		process.platform === "win32" ? "node.exe" : "node",
	);
	const dest = path.resolve(
		process.env.ANA_OUTPUT ||
			"outputs/01a285f5-0348-7491-951d-c315e53054cd/Anastasya C6.xlsx",
	);
	const result = spawnSync(node, ["book.mjs", dest], {
		cwd: out,
		stdio: "inherit",
	});
	if (result.status !== 0) throw result.error || Error("XLSX export failed");
}
