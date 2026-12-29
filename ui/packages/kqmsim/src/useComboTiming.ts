import { useEffect, useRef, useState } from "react";
import type { Combos } from "./ComboEditor";
import type { Timing } from "./comboTiming.worker";

const empty = new Map<string, Timing>();

export function useComboTiming(
	config: string,
	combos: Combos,
	paused: boolean,
) {
	const [start, end] = combos.range;
	const block = config.slice(start, end);
	const worker = useRef<Worker | null>(null);
	const before = config.slice(0, start);
	const after = config.slice(end);
	const [cache, setCache] = useState(() => ({
		before,
		after,
		results: new Map<string, Timing>(),
	}));
	const results =
		cache.before === before && cache.after === after ? cache.results : empty;
	const codes = JSON.stringify([
		...new Set([block, ...combos.variants.map((v) => v.code)]),
	]);

	const [ready, setReady] = useState("");
	useEffect(() => {
		const timer = window.setTimeout(() => setReady(codes), 300);
		return () => window.clearTimeout(timer);
	}, [codes]);

	useEffect(() => {
		if (paused || !block.trim() || ready !== codes) return;
		const active = new Set<string>(JSON.parse(codes));
		const code = [...active].find((code) => code.trim() && !results.has(code));
		if (!code) return;
		let timeout: number | undefined;
		worker.current ??= new Worker(
			new URL("./comboTiming.worker.ts", import.meta.url),
		);
		const current = worker.current;
		const save = (result: Timing, failed = false) => {
			if (worker.current !== current) return;
			window.clearTimeout(timeout);
			timeout = undefined;
			if (failed) {
				current.terminate();
				worker.current = null;
			}
			const next = new Map([...results].filter(([key]) => active.has(key)));
			next.set(code, result);
			setCache({ before, after, results: next });
		};
		current.onmessage = ({ data }: MessageEvent<Timing>) => save(data);
		current.onerror = () => save({ error: "Timing worker failed." }, true);
		timeout = window.setTimeout(() => {
			save({ error: "Timing preview timed out." }, true);
		}, 15000);
		current.postMessage({
			before,
			code,
			after,
			wasm: import.meta.env.VITE_WASM_URL,
		});
		return () => {
			window.clearTimeout(timeout);
			if (timeout !== undefined) {
				worker.current?.terminate();
				worker.current = null;
			}
		};
	}, [codes, ready, paused, block, before, after, results]);

	useEffect(() => () => worker.current?.terminate(), []);
	return results;
}
