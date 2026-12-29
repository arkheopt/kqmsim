/// <reference path="../../executors/src/Workers/wasmTypes.d.ts" />

declare function comboTiming(
	before: string,
	block: string,
	after: string,
): string;

export type Timing =
	| {
			block: number;
			rotation: number;
			count: number;
	  }
	| { error: string };

let ready: Promise<void> | undefined;
async function start(url: string) {
	importScripts("/wasm_exec.js");
	const go = new Go();
	const { instance } = await WebAssembly.instantiateStreaming(
		fetch(url),
		go.importObject,
	);
	void go.run(instance);
}

self.onmessage = async ({ data }) => {
	try {
		ready ??= start(data.wasm);
		await ready;
		const { before, code, after } = data;
		self.postMessage(JSON.parse(comboTiming(before, code, after)));
	} catch (error) {
		self.postMessage({ error: String(error) });
	}
};
