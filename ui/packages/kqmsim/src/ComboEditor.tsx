import { Button } from "@gcsim/primitives";
import { type ClipboardEvent, useRef, useState } from "react";
import type { Timing } from "./comboTiming.worker";
import { useComboTiming } from "./useComboTiming";

type Variant = { id: number; label: string; code: string };
type Selection = [number, number];
export type Combos = {
	range: Selection;
	original: boolean;
	optimize: boolean;
	variants: Variant[];
};

export function initialCombos(range: Selection): Combos {
	return {
		range,
		original: true,
		optimize: false,
		variants: [{ id: 1, label: "Combo 1", code: "" }],
	};
}

export function comboEntries(config: string, combos: Combos) {
	const [start, end] = combos.range;
	const entries = combos.variants.map(({ label, code }) => ({
		label: label.trim(),
		build: () => config.slice(0, start) + code + config.slice(end),
	}));
	if (combos.original)
		entries.unshift({
			label: "Original",
			build: () => config,
		});
	return entries;
}

function parseCombos(text: string) {
	const source = text
		.replace(/\r\n?/g, "\n")
		.replace(/^(?:[ \t\u00a0]|&#x20;|&#32;|&nbsp;)+/gim, (indent) =>
			indent.replace(/&#x20;|&#32;|&nbsp;|\u00a0/gi, " "),
		)
		.replace(/\\[ \t]*$/gm, "")
		.trim();
	const headers = [...source.matchAll(/^[ \t]*\\?#[ \t]*([^\n]+)$/gm)];
	if (headers.length < 2 || headers[0].index !== 0) return [];
	return headers.map((header, i) => ({
		label: header[1].trim(),
		code: source
			.slice(header.index! + header[0].length, headers[i + 1]?.index)
			.trim(),
	}));
}

const seconds = new Intl.NumberFormat("es-ES", {
	minimumFractionDigits: 2,
	maximumFractionDigits: 2,
});

function TimingPreview({ result }: { result?: Timing }) {
	if (!result)
		return <span className="text-g-sm text-g-ink-dim">Measuring…</span>;
	if ("error" in result)
		return (
			<span className="text-g-sm text-g-danger break-words">
				Timing unavailable · {result.error}
			</span>
		);
	const format = (frames: number) => seconds.format(frames / result.count / 60);
	return (
		<div className="flex flex-wrap gap-x-4 text-g-sm tabular-nums text-g-ink-dim">
			<span>
				Rotation{" "}
				<strong className="text-g-ink">{format(result.rotation)} s</strong>
			</span>
			<span>
				Block <strong className="text-g-ink">{format(result.block)} s</strong>
			</span>
			<span>
				{result.count} {result.count === 1 ? "rotation" : "rotations"}
			</span>
		</div>
	);
}

const field =
	"w-full rounded-g-input border border-g-line bg-g-canvas px-3 py-2 text-g-ink";
export function ComboEditor({
	config,
	paused,
	value,
	onChange,
}: {
	config: string;
	paused: boolean;
	value: Combos;
	onChange: (next: Combos) => void;
}) {
	const source = useRef<HTMLTextAreaElement>(null);
	const nextId = useRef(2);
	const [start, end] = value.range;
	const block = config.slice(start, end);
	const selecting = !block.trim();
	const timings = useComboTiming(config, value, paused);
	const [warning, setWarning] = useState(false);
	const update = (patch: Partial<Combos>) => onChange({ ...value, ...patch });
	function select() {
		const area = source.current!;
		const range: Selection = [area.selectionStart, area.selectionEnd];
		if (!config.slice(...range).trim()) {
			setWarning(true);
			return;
		}
		update({ range });
		setWarning(false);
	}
	function paste(event: ClipboardEvent<HTMLTextAreaElement>, i: number) {
		const parsed = parseCombos(event.clipboardData.getData("text/plain"));
		if (!parsed.length) return;
		event.preventDefault();
		const area = event.currentTarget;
		const replace =
			!area.value.trim() ||
			(area.selectionStart === 0 && area.selectionEnd === area.value.length);
		const variants = [...value.variants];
		if (replace) variants.splice(i, 1);
		const names = new Set(variants.map((v) => v.label.trim()));
		if (value.original) names.add("Original");
		const imported = parsed.map(({ label, code }) => {
			const id = nextId.current++;
			const base = label || "Combo " + id;
			let unique = base;
			for (let n = 2; names.has(unique); n++) unique = base + " (" + n + ")";
			names.add(unique);
			return { id, label: unique, code };
		});
		variants.splice(replace ? i : i + 1, 0, ...imported);
		update({ variants });
	}
	function add() {
		const id = nextId.current++;
		update({
			variants: [...value.variants, { id, label: `Combo ${id}`, code: block }],
		});
	}
	return (
		<>
			<div className="flex items-center justify-between gap-2">
				<strong>
					{selecting ? "Select the GCSL to replace" : "Selected GCSL"}
				</strong>
				{selecting ? (
					<Button type="button" onClick={select}>
						Use selection
					</Button>
				) : (
					<Button
						type="button"
						variant="outline"
						onClick={() => update({ range: [0, 0] })}
					>
						Change selection
					</Button>
				)}
			</div>
			{selecting ? (
				<>
					<textarea
						aria-label="Select GCSL block"
						ref={source}
						readOnly
						className={field + " h-56 font-mono text-sm"}
						spellCheck={false}
						value={config}
					/>
					{warning && (
						<span role="alert" className="text-g-danger">
							Highlight a block of GCSL first.
						</span>
					)}
				</>
			) : (
				<pre
					className={
						field +
						" max-h-36 overflow-auto whitespace-pre-wrap font-mono text-sm"
					}
				>
					{block}
				</pre>
			)}
			{!selecting && (
				<>
					<TimingPreview result={timings.get(block)} />
					<p className="text-g-sm text-g-ink-dim">
						Average times per rotation from one simulation before optimization
						and auto wait.
					</p>
				</>
			)}
			<div className="flex flex-wrap justify-between gap-2">
				<label>
					<input
						type="checkbox"
						checked={value.original}
						onChange={(e) => update({ original: e.target.checked })}
					/>{" "}
					Include original
				</label>
				<label>
					<input
						type="checkbox"
						checked={value.optimize}
						onChange={(e) => update({ optimize: e.target.checked })}
					/>{" "}
					Optimize substats for all combos
				</label>
			</div>
			<p className="text-g-sm text-g-ink-dim">
				Paste multiple combos into a replacement field to import them. Start
				each block with <code># Combo name</code> on its own line.
			</p>
			{value.variants.map((v, i) => {
				const edit = (patch: Partial<Variant>) =>
					update({
						variants: value.variants.map((x) =>
							x.id === v.id ? { ...x, ...patch } : x,
						),
					});
				return (
					<div
						key={v.id}
						className="grid gap-2 rounded-g-input border border-g-line p-3"
					>
						<div className="flex flex-wrap items-center gap-3">
							<input
								required
								aria-label={"Combo name " + (i + 1)}
								className={field + " min-w-32 flex-1"}
								value={v.label}
								onChange={(e) => edit({ label: e.target.value })}
							/>
							{value.variants.length > 1 && (
								<Button
									type="button"
									variant="outline"
									onClick={() =>
										update({
											variants: value.variants.filter((x) => x.id !== v.id),
										})
									}
								>
									Remove
								</Button>
							)}
						</div>
						<textarea
							aria-label={"Replacement " + (i + 1)}
							spellCheck={false}
							className={field + " h-24 font-mono text-sm"}
							placeholder="Enter replacement GCSL"
							required
							value={v.code}
							onPaste={(event) => paste(event, i)}
							onChange={(e) => edit({ code: e.target.value })}
						/>
						{!selecting && v.code.trim() && (
							<TimingPreview result={timings.get(v.code)} />
						)}
					</div>
				);
			})}
			<Button type="button" variant="outline" onClick={add}>
				Add combo
			</Button>
		</>
	);
}
