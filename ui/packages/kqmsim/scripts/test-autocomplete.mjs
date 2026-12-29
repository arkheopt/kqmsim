import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import "../public/wasm_exec.js";
import { shortHint } from "../src/autocomplete/hint.ts";
import { indexNames } from "../src/autocomplete/catalog.ts";
import {
	commandsFor,
	loadPredictor,
	sections,
} from "../src/autocomplete/predictor.ts";

const read = (relative) => readFile(new URL(relative, import.meta.url));
const model = loadPredictor(
	JSON.parse(await read("../src/autocomplete/model.json")),
);
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(
	await read("../public/main.wasm"),
	go.importObject,
);
void go.run(instance);

const header = [
	"bennett char lvl=90/90 cons=6 talent=9,9,9;",
	'bennett add weapon="alleyflash" refine=1 lvl=90/90;',
	"xingqiu char lvl=90/90 cons=6 talent=9,9,9;",
	'xingqiu add weapon="favoniussword" refine=1 lvl=90/90;',
	"target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;",
	"active bennett;",
	"",
].join("\n");

function batch(tail) {
	const suggestions = model.suggest(header + tail, undefined, 32);
	assert.ok(suggestions.length > 0, tail);
	const head = suggestions[0].probe.head;
	const candidates = [...new Set(suggestions.map((x) => x.probe.command))];
	const result = JSON.parse(
		globalThis.autocompleteBatch(JSON.stringify({ head, candidates })),
	);
	assert.ok(!result.error, result.error);
	return result;
}

test("config completions and cursor boundaries", () => {
	const list = model.suggest("ben");
	assert.equal(list[0].kind, "Full build");
	assert.match(list[0].label, /talent=10,10,10;/);
	assert.match(list[0].label, /weapon="alleyflash"/);
	assert.ok(list[0].insert.includes("add weapon"));
	assert.ok(model.suggest("options it")[0].insert.includes("eration"));
	assert.deepEqual(model.suggest(header + "# comment"), []);
	assert.deepEqual(
		model.suggest(header + "bennett skill;", header.length + 3),
		[],
	);
});

test("missing builds use a template only for catalog characters", () => {
	const lookup = indexNames(JSON.parse(globalThis.autocompleteCatalog()));
	const suggest = (text) =>
		model.suggest(text, text.length, 5, lookup.character);
	const block = suggest("iansan")[0];
	assert.equal(block.kind, "Full build");
	assert.equal(
		"iansan" + block.insert,
		[
			"iansan char lvl=90/90 cons=0 talent=10,10,10;",
			'iansan add weapon="dullblade" refine=1 lvl=1/20;',
			'iansan add set="braveheart" count=4;',
		].join("\n"),
	);
	assert.ok(!suggest("iansanxyz").some((x) => x.kind === "Full build"));
	assert.ok(!suggest(header + "iansan").some((x) => x.kind === "Full build"));
	assert.equal(
		suggest(block.label.split("\n")[0] + "\niansan")[0].kind,
		"Equipment",
	);
});

test("batched preview with the shipped WASM", () => {
	const initial = batch("bennett sk");
	assert.equal(initial.Mode, "reset");
	assert.ok(initial.Allowed.includes("bennett skill;"));
	const used = batch("bennett skill;\nbennett sk");
	assert.equal(used.Mode, "advance");
	assert.deepEqual(used.Allowed, []);
	const again = batch("bennett skill;\nbennett bu");
	assert.equal(again.Mode, "cached");
	assert.equal(again.Frame, used.Frame);
	assert.ok(again.Allowed.includes("bennett burst;"));
	const combo = batch("bennett skill, bu");
	assert.equal(combo.Mode, "cached");
	assert.equal(combo.Frame, used.Frame);
	const burst = batch("bennett skill, burst;\n");
	assert.equal(burst.Mode, "advance");
	assert.ok(burst.Frame > used.Frame);
	const empty = batch("bennett skill, burst; wait(1100);\nbennett bu");
	assert.equal(empty.Mode, "advance");
	assert.deepEqual(empty.Allowed, []);
	const other = batch("bennett skill, burst; wait(1100);\nxingqiu bu");
	assert.equal(other.Mode, "cached");
	assert.ok(other.Allowed.includes("xingqiu burst;"));
	assert.equal(batch("bennett bu").Mode, "reset");
});

test("sections skip existing setup and equipment", () => {
	const full = model.suggest("ben")[0].label;
	assert.ok(full.split("\n").length >= 4);
	const [character, weapon] = full.split("\n");
	const equipment = model.suggest(
		[character, weapon, "bennett add"].join("\n"),
	)[0];
	assert.ok(!equipment.label.includes("weapon="));
	assert.ok(
		equipment.label.includes("set=") && equipment.label.includes("add stats"),
	);
	const setup = model.suggest("options it")[0].label;
	assert.match(setup, /^options .+;\ntarget .+;\nenergy .+;$/);
	const partial = model.suggest("target lvl=100;\noptions it")[0];
	assert.ok(!partial.label.includes("target "));
	assert.ok(partial.label.includes("energy "));
});

test("rotation preview is bounded, checks the entire batch and stops at a blocked action", () => {
	const items = model.suggest(header + "  bennett sk", undefined, 32);
	const candidates = commandsFor(items);
	const head = items[0].probe.head;
	const state = JSON.parse(
		globalThis.autocompleteBatch(JSON.stringify({ head, candidates })),
	);
	const available = new Map(state.Allowed.map((x) => [x, true]));
	const segment = sections(items, available)[0];
	const lines = segment.label.split("\n");
	assert.ok(lines.length >= 2 && lines.length <= 4);
	assert.ok(lines.slice(1).every((line) => line.startsWith("  ")));
	assert.ok(lines.every((line) => available.get(line.trim())));
	available.set(lines[1].trim(), false);
	assert.equal(sections(items, available)[0].label, lines[0]);
	const after = batch("  " + segment.label + "\n");
	assert.equal(after.Mode, "advance");
	assert.ok(after.Frame > state.Frame);
});

test("catalog covers every unique key in this WASM and includes the parser aliases", () => {
	const catalog = JSON.parse(globalThis.autocompleteCatalog());
	const lookup = indexNames(catalog);
	for (const [kind, context] of [
		["character", ""],
		["artifact", 'actor add set="'],
		["weapon", 'actor add weapon="'],
	]) {
		const unique = new Set(Object.values(catalog[kind]).map((e) => e.key));
		const entries = lookup(context, context.length).items;
		assert.ok(entries.length > 0);
		assert.deepEqual(
			new Set(entries.map((i) => i.insert.replace(/"$/, ""))),
			unique,
		);
		for (const [alias, { key }] of Object.entries(catalog[kind])) {
			if (alias === key) continue;
			const typed = context + alias;
			const choices = lookup(typed, typed.length).items;
			if (kind !== "character")
				assert.ok(
					choices.some((i) => i.insert === '"' && i.label.includes(key)),
					alias,
				);
			else
				assert.ok(
					lookup("if ." + alias.slice(0, -1), 3 + alias.length).items.some(
						(i) => i.label.includes(key) || i.label.startsWith(alias),
					),
					alias,
				);
		}
	}
});

test("name replacement uses the live weapon class and preserves adjacent config", () => {
	const catalog = JSON.parse(globalThis.autocompleteCatalog());
	const lookup = indexNames(catalog, [
		{ weapon_names: { favoniussword: "Espada de Favonius" } },
	]);
	function complete(pattern) {
		const cursor = pattern.indexOf("|");
		const text = pattern.replace("|", "");
		const item = lookup(text, cursor)?.items[0];
		if (!item) return;
		return (
			text.slice(0, cursor - (item.replace?.before ?? 0)) +
			item.insert +
			text.slice(cursor + (item.replace?.after ?? 0))
		);
	}
	assert.equal(
		complete('bennett add weapon="espada de fav|" refine=2;'),
		'bennett add weapon="favoniussword" refine=2;',
	);
	assert.equal(
		complete('bennett add weapon="favon|trash" lvl=90/90;'),
		'bennett add weapon="favoniussword" lvl=90/90;',
	);
	assert.equal(
		complete("bennett add weapon=favon|"),
		'bennett add weapon="favoniussword"',
	);
	assert.equal(complete('bennett add weapon="amos|'), undefined);
	assert.equal(complete('bennett add set="eos|'), 'bennett add set="eosf"');
	assert.equal(complete('# bennett add set="eos|'), undefined);
	assert.equal(complete("bennett char lvl=90/90;\nactive xing|"), undefined);
	assert.equal(complete("if .ben|.burst.ready {"), "if .bennett.burst.ready {");
});

test("automatic hints only append a word ending", () => {
	for (const [typed, expected] of [
		["b", undefined],
		["ben", "nett"],
		["options it", "eration"],
		["bennett ", undefined],
		["", undefined],
	]) {
		const list = model.suggest(typed);
		assert.equal(shortHint(typed, typed.length, list)[0]?.insert, expected);
	}
	const typed = header + "bennett sk";
	const items = model.suggest(typed);
	const ready = new Map(commandsFor(items).map((c) => [c, true]));
	const choices = sections(items, ready);
	assert.ok(choices[0].insert.includes("\n"));
	assert.equal(shortHint(typed, typed.length, choices)[0].insert, "ill");
	assert.deepEqual(
		shortHint(typed, typed.length, [
			{ ...choices[0], replace: { before: 2, after: 0 } },
		]),
		[],
	);
});
