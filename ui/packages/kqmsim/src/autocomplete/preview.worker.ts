/// <reference path="../../../executors/src/Workers/wasmTypes.d.ts" />

declare function autocompleteCatalog(): string;
declare function autocompleteBatch(request: string): string;
type Query = { id: number; wasm: string } & (
	| { catalog: true }
	| { head: string; candidates: string[] }
);
let ready: Promise<void> | undefined;
async function start(url: string) {
	importScripts("/wasm_exec.js");
	const go = new Go();
	const { instance } = await WebAssembly.instantiateStreaming(
		fetch(url),
		go.importObject,
	);
	void go.run(instance);
	if (typeof autocompleteBatch !== "function")
		throw Error("Rebuild main.wasm for autocomplete");
}

self.onmessage = async ({ data }: MessageEvent<Query>) => {
	const { id, wasm } = data;
	try {
		ready ??= start(wasm);
		await ready;
		if ("catalog" in data) {
			self.postMessage({ id, catalog: JSON.parse(autocompleteCatalog()) });
			return;
		}
		const { head, candidates } = data;
		const result = JSON.parse(
			autocompleteBatch(JSON.stringify({ head, candidates })),
		);
		self.postMessage({ id, ...result });
	} catch (error) {
		self.postMessage({ id, fatal: String(error) });
	}
};
