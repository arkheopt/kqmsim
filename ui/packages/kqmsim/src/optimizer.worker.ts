/// <reference path="../../executors/src/Workers/wasmTypes.d.ts" />

// A separate Go runtime keeps long optimizations off the editor's validation
// worker. Terminating this worker cancels the entire calculation.
declare function optimizeSubstats(
	config: string,
	options: string,
	progress: (message: string) => void,
): string;

export type OptimizerMessage =
	| { type: "progress"; message: string }
	| { type: "error"; message: string }
	| {
			type: "result";
			config: string;
			dps?: { team: number; personal: number };
	  };

function send(message: OptimizerMessage) {
	self.postMessage(message);
}

function fail(reason: unknown) {
	send({
		type: "error",
		message: reason instanceof Error ? reason.message : String(reason),
	});
}

type Request = {
	wasm: string;
	config: string;
	options: string;
	character?: string;
	skipOptimization?: boolean;
	autoWait?: boolean;
	finalIterations?: number;
};
type Task = {
	module?: WebAssembly.Module;
	clean: string;
	batch: string;
	index: number;
	workers: number;
};

declare function optimizerBatch(
	clean: string,
	batch: string,
	index: number,
	workers: number,
): string;
declare function optimizeParallel(
	config: string,
	options: string,
	progress: (message: string) => void,
	workers: number,
	dispatch: (
		clean: string,
		batch: string,
		done: (results: string[] | string) => void,
	) => void,
	finish: (result: string) => void,
): void;

async function start(module: WebAssembly.Module) {
	importScripts("/wasm_exec.js");
	const go = new Go();
	const instance = await WebAssembly.instantiate(module, go.importObject);
	go.exit = (code) => fail(new Error(`Optimizer exited with code ${code}.`));
	void go.run(instance).catch(fail);
}

// Only one batch is in flight per helper. A new batch depends on the
// previous result, so no search decisions are made independently.
function evaluate(worker: Worker, task: Task): Promise<string> {
	return new Promise((resolve, reject) => {
		worker.onmessage = ({ data }) => {
			if (typeof data === "string") resolve(data);
			else reject(new Error(data.message));
		};
		worker.onerror = (event) =>
			reject(new Error(event.message || "Optimizer worker failed."));
		worker.onmessageerror = () =>
			reject(new Error("Cannot read optimizer samples."));
		worker.postMessage(task);
	});
}

function workerCount() {
	const memory = (navigator as Navigator & { deviceMemory?: number })
		.deviceMemory;
	const cores = navigator.hardwareConcurrency || 2;
	if (cores <= 2 || (memory && memory <= 2)) return 1;
	return Math.min(memory && memory <= 4 ? 2 : 5, Math.floor(cores / 2));
}

let loaded: WebAssembly.Module | undefined;
async function load(wasm: string) {
	if (loaded) return loaded;
	const response = await fetch(wasm);
	if (!response.ok) throw new Error("Could not load the simulator.");
	// Share the compiled module, never download or compile a copy per core.
	const module = await WebAssembly.compileStreaming(response);
	await start(module);
	loaded = module;
	return module;
}
async function optimize(data: Request) {
	const module = await load(data.wasm);
	const workers = workerCount();
	const progress = (message: string) => send({ type: "progress", message });
	if (workers === 1)
		return optimizeSubstats(data.config, data.options, progress);
	const helpers: Worker[] = [];
	try {
		for (let index = 1; index < workers; index++)
			helpers.push(new Worker(self.location.href));
		return await new Promise<string>((resolve, reject) => {
			optimizeParallel(
				data.config,
				data.options,
				progress,
				workers,
				(clean, batch, done) => {
					Promise.all(
						helpers.map((worker, i) =>
							evaluate(worker, {
								module: clean ? module : undefined,
								clean,
								batch,
								index: i + 1,
								workers,
							}),
						),
					).then(done, (reason) => {
						reject(reason);
						done(String(reason));
					});
				},
				resolve,
			);
		});
	} catch {
		// Nested workers or module sharing can be unavailable in some browsers.
		for (const worker of helpers.splice(0)) worker.terminate();
		progress("Retrying on one core...");
		return optimizeSubstats(data.config, data.options, progress);
	} finally {
		for (const worker of helpers) worker.terminate();
	}
}

function withIterations(config: string, count: number) {
	if (!Number.isInteger(count) || count < 1 || count > 2147483647)
		throw new Error("Invalid final iteration count.");
	let found = false;
	const updated = config.replace(
		/#[^\n]*|"(?:\\.|[^"\\])*"|\boptions\b[^;#]*;/gi,
		(statement) => {
			if (!/^options\b/i.test(statement)) return statement;
			return statement.replace(/(\biteration\s*=\s*)\d+\b/gi, (_, prefix) => {
				found = true;
				return prefix + count;
			});
		},
	);
	return found ? updated : "options iteration=" + count + ";\n" + config;
}

function score(config: string, name: string, autoWait: boolean) {
	if (autoWait) send({ type: "progress", message: "Checking final hits…" });
	const setup = JSON.parse(initializeAggregator(config, autoWait));
	if (setup.error) throw new Error(setup.error);
	const index = setup.character_details.findIndex(
		(c: { name: string }) => c.name === name,
	);
	const iterations = setup.simulator_settings.iterations ?? 1000;
	if (index < 0 || iterations < 1)
		throw new Error("Check the selected character and simulation iterations.");
	for (let i = 0; i < iterations; i++) {
		if (i % Math.ceil(iterations / 100) === 0)
			send({
				type: "progress",
				message: `Simulating ${i + 1} / ${iterations}`,
			});
		const sample = simulate();
		const error = typeof sample === "string" ? sample : aggregate(sample);
		if (error) throw new Error(JSON.parse(error).error);
	}
	const result = JSON.parse(flush());
	if (result.error) throw new Error(result.error);
	const team = result.stats.dps?.mean;
	const personal = result.stats.character_dps?.[index]?.mean;
	if (!Number.isFinite(team) || !Number.isFinite(personal))
		throw new Error(
			"Missing team or character DPS. Check the statistics settings.",
		);
	return { config: setup.config_file, dps: { team, personal } };
}

self.onmessage = async ({ data }: MessageEvent<Request | Task>) => {
	try {
		if ("batch" in data) {
			if (data.module) await start(data.module);
			const reply = optimizerBatch(
				data.clean,
				data.batch,
				data.index,
				data.workers,
			);
			const error = JSON.parse(reply).error;
			if (error) throw new Error(error);
			self.postMessage(reply);
			return;
		}
		if (data.skipOptimization) await load(data.wasm);
		const result = data.skipOptimization
			? { config: data.config }
			: JSON.parse(await optimize(data));
		if (result.error) throw new Error(result.error);
		if (!result.config) throw new Error("No optimized config was returned.");
		if (data.character && data.finalIterations !== undefined)
			result.config = withIterations(result.config, data.finalIterations);
		const validation = JSON.parse(validateConfig(result.config));
		if (validation.error) throw new Error(validation.error);
		send({
			type: "result",
			...(data.character
				? score(result.config, data.character, !!data.autoWait)
				: { config: result.config }),
		});
	} catch (error) {
		fail(error);
	}
};
