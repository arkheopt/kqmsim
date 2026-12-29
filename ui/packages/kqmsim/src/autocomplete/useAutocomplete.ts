import { resources } from "@gcsim/localization";
import { useEffect, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { type Catalog, indexNames } from "./catalog";
import { shortHint } from "./hint";
import type { Suggestion } from "./predictor";

async function load() {
	const [{ loadPredictor, commandsFor, sections }, { default: url }] =
		await Promise.all([import("./predictor"), import("./model.json?url")]);
	const response = await fetch(url);
	if (!response.ok) throw Error("GCSL prediction data unavailable");
	return {
		engine: loadPredictor(await response.json()),
		commandsFor,
		sections,
	};
}
let predictor: ReturnType<typeof load> | undefined;

type Reply = {
	catalog?: Catalog;
	id: number;
	Allowed?: string[];
	error?: string;
	fatal?: string;
};
type Batch = {
	head: string;
	commands: string[];
	resolve: (allowed: string[]) => void;
};

// Only one in-flight message and the newest pending edit can own a worker.
// Cancelling a stale popup never interrupts a newer document revision.
class Preview {
	private language: string;
	constructor(language: string) {
		this.language = language;
	}
	private worker?: Worker;
	private names?: Promise<ReturnType<typeof indexNames> | undefined>;
	private resolveNames?: (lookup?: ReturnType<typeof indexNames>) => void;
	private startup?: ReturnType<typeof setTimeout>;
	private running?: Batch;
	private next?: Batch;
	private id = 0;
	private timeout?: ReturnType<typeof setTimeout>;
	private latest = 0;
	private head = "";
	private cache = new Map<string, boolean>();

	private finish(allowed: string[]) {
		clearTimeout(this.timeout);
		this.running?.resolve(allowed);
		this.running = undefined;
		const next = this.next;
		this.next = undefined;
		if (next) this.send(next);
	}

	private connect() {
		if (this.worker) return;
		this.worker = new Worker(new URL("./preview.worker.ts", import.meta.url));
		const worker = this.worker;
		this.names = new Promise((resolve) => {
			this.resolveNames = resolve;
		});
		worker.onmessage = ({ data }: MessageEvent<Reply>) => {
			if (worker !== this.worker) return;
			if (data.fatal) {
				console.warn(data.fatal);
				this.restart();
				return;
			}
			if (data.id === 0) {
				clearTimeout(this.startup);
				const languages = Object.entries(resources)
					.sort(
						([left], [right]) =>
							Number(right === this.language) - Number(left === this.language),
					)
					.map(([, r]) => r.game);
				this.resolveNames?.(
					data.catalog ? indexNames(data.catalog, languages) : undefined,
				);
				return;
			}
			if (data.id === this.id) this.finish(data.Allowed ?? []);
		};
		worker.onerror = () => {
			if (worker === this.worker) this.restart();
		};
		this.startup = setTimeout(() => this.restart(), 20000);
		worker.postMessage({
			id: 0,
			catalog: true,
			wasm: import.meta.env.VITE_WASM_URL,
		});
	}
	private send(batch: Batch) {
		this.connect();
		this.running = batch;
		this.timeout = setTimeout(() => this.restart(), 10000);
		this.worker?.postMessage({
			id: ++this.id,
			wasm: import.meta.env.VITE_WASM_URL,
			head: batch.head,
			candidates: batch.commands,
		});
	}

	private restart() {
		clearTimeout(this.startup);
		this.resolveNames?.();
		this.names = undefined;
		this.worker?.terminate();
		this.worker = undefined;
		this.id++;
		this.cache.clear();
		this.finish([]);
	}
	dispose() {
		this.latest++;
		this.next?.resolve([]);
		this.next = undefined;
		this.restart();
	}

	suggest = async (
		text: string,
		cursor: number,
		mode: "manual" | "hint",
	): Promise<Suggestion[]> => {
		const version = ++this.latest;
		this.connect();
		const lookup = await this.names;
		if (version !== this.latest) return [];
		const names = lookup?.(text, cursor);
		const finish = (items: Suggestion[]) =>
			mode === "hint" ? shortHint(text, cursor, items) : items;
		if (names?.exclusive || (mode === "hint" && names?.items.length))
			return finish(names.items);
		const merge = (items: Suggestion[]) => [...items, ...(names?.items ?? [])];
		predictor ??= load();
		const { engine, commandsFor, sections } = await predictor;
		if (version !== this.latest) return [];
		const proposals = engine.suggest(text, cursor, 32, lookup?.character);
		const plain = proposals.filter((x) => !x.probe);
		const head = proposals.find((x) => x.probe)?.probe?.head;
		if (!head || plain.length >= 5) return finish(merge(plain.slice(0, 5)));
		if (head !== this.head) {
			this.head = head;
			this.cache.clear();
		}
		if (mode === "hint") {
			for (const proposal of proposals)
				if (proposal.probe) proposal.probe.tail = [];
		}
		const commands = commandsFor(proposals).filter((c) => !this.cache.has(c));
		if (commands.length) {
			const allowed = await new Promise<string[]>((resolve) => {
				const batch = { head, commands, resolve };
				if (!this.running) this.send(batch);
				else {
					this.next?.resolve([]);
					this.next = batch;
				}
			});
			if (version !== this.latest) return [];
			if (this.worker)
				for (const cmd of commands) this.cache.set(cmd, allowed.includes(cmd));
		}
		return finish(merge(sections(proposals, this.cache)));
	};
}
export function useAutocomplete(enabled: boolean, autoHints: boolean) {
	const { i18n } = useTranslation();
	const language = i18n.resolvedLanguage ?? i18n.language;
	const preview = useMemo(
		() => (enabled ? new Preview(language) : null),
		[enabled, language],
	);
	useEffect(() => () => preview?.dispose(), [preview]);
	return useMemo<Preview["suggest"] | undefined>(() => {
		if (!preview || autoHints) return preview?.suggest;
		return (text, cursor, mode) =>
			mode === "manual"
				? preview.suggest(text, cursor, mode)
				: Promise.resolve([]);
	}, [preview, autoHints]);
}
