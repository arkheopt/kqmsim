import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import "../public/wasm_exec.js";

const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(
	await readFile(new URL("../public/main.wasm", import.meta.url)),
	go.importObject,
);
void go.run(instance);

const config = [
	"# Rotación de prueba",
	"hutao char lvl=90/90 cons=1 talent=10,10,10;",
	'hutao add weapon="blacktassel" refine=1 lvl=1/20;',
	"target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;",
	"active hutao;",
	"",
].join("\n");
const loop = "wait(50); for let i=0; i<3; i=i+1 { wait(120);";
const time = (before, block, after) =>
	JSON.parse(globalThis.comboTiming(before, block, after));

test("rotation excludes setup, nested repeats and trailing wait", () => {
	assert.deepEqual(
		time(
			config + loop,
			"for let j=0; j<2; j=j+1 { wait(30); }",
			"} wait(100);",
		),
		{ block: 180, rotation: 540, count: 3 },
	);
});

test("unfinished rotations are ignored", () => {
	const fixed = config.replace(" hp=999999999", "") + "options duration=8;";
	assert.deepEqual(time(fixed + loop, "wait(60);", "}"), {
		block: 120,
		rotation: 360,
		count: 2,
	});
});

test("selection inside an action chain and invalid edits", () => {
	assert.ok(time(config, "hutao invalid;", "").error);
	const result = time(config + "hutao attack, ", "attack, charge", ", dash;");
	assert.equal(result.count, 1);
	assert.ok(result.block > 0 && result.rotation > result.block);
});

test("walk cancels use simulated frames", () => {
	const run = (walk) =>
		time(
			config + loop,
			"hutao attack:2, " + walk + ", attack:2, charge, dash;",
			"}",
		);
	const normal = run("walk");
	const delayed = run("walk[f=5]");
	assert.equal(normal.count, 3);
	assert.equal(delayed.block - normal.block, 15);
	assert.equal(delayed.rotation - normal.rotation, 15);
});
