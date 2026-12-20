import { Button } from "@gcsim/primitives";
import { useRef, useState } from "react";

type Variant = { id: number; label: string; code: string; optimize: boolean };
type Selection = [number, number];
export type Combos = {
	range: Selection;
	original: boolean;
	optimizeOriginal: boolean;
	variants: Variant[];
};

export function initialCombos(range: Selection): Combos {
	return {
		range,
		original: true,
		optimizeOriginal: false,
		variants: [{ id: 1, label: "Combo 1", code: "", optimize: false }],
	};
}

export function comboEntries(config: string, combos: Combos) {
	const [start, end] = combos.range;
	const entries = combos.variants.map(({ label, code, optimize }) => ({
		label: label.trim(),
		optimize,
		build: () => config.slice(0, start) + code + config.slice(end),
	}));
	if (combos.original)
		entries.unshift({
			label: "Original",
			optimize: combos.optimizeOriginal,
			build: () => config,
		});
	return entries;
}

const field =
	"w-full rounded-g-input border border-g-line bg-g-canvas px-3 py-2 text-g-ink";
export function ComboEditor({
	config,
	value,
	onChange,
}: {
	config: string;
	value: Combos;
	onChange: (next: Combos) => void;
}) {
	const source = useRef<HTMLTextAreaElement>(null);
	const nextId = useRef(2);
	const [start, end] = value.range;
	const block = config.slice(start, end);
	const selecting = !block.trim();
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
	function add() {
		const id = nextId.current++;
		update({
			variants: [
				...value.variants,
				{ id, label: `Combo ${id}`, code: block, optimize: false },
			],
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
			<div className="flex flex-wrap justify-between gap-2">
				<label>
					<input
						type="checkbox"
						checked={value.original}
						onChange={(e) => update({ original: e.target.checked })}
					/>{" "}
					Include original
				</label>
				{value.original && (
					<label>
						<input
							type="checkbox"
							checked={value.optimizeOriginal}
							onChange={(e) => update({ optimizeOriginal: e.target.checked })}
						/>{" "}
						Optimize original substats
					</label>
				)}
			</div>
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
							<label>
								<input
									type="checkbox"
									checked={v.optimize}
									onChange={(e) => edit({ optimize: e.target.checked })}
								/>{" "}
								Optimize substats
							</label>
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
							onChange={(e) => edit({ code: e.target.value })}
						/>
					</div>
				);
			})}
			<Button type="button" variant="outline" onClick={add}>
				Add combo
			</Button>
		</>
	);
}
