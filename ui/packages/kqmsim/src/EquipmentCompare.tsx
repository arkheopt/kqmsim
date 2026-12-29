import { dynamicKey } from "@gcsim/localization";
import {
	Button,
	DialogContent,
	DialogDescription,
	DialogHeader,
	DialogTitle,
	Spinner,
} from "@gcsim/primitives";
import type { model } from "@gcsim/types";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import artifacts from "../../ui/src/data/artifact.dm.json";
import characters from "../../ui/src/data/character.dm.json";
import weapons from "../../ui/src/data/weapon.dm.json";
import { ComboEditor, comboEntries, initialCombos } from "./ComboEditor";
import { type Choice, critCirclet, equip } from "./equipment";
import type { OptimizerMessage } from "./optimizer.worker";
import { OptimizerFields, optimizerOptions } from "./SubstatOptimizer";

type Props = {
	selection?: [number, number];
	config: string;
	team: model.Character[];
	onApply: (config: string) => void;
};
type Entry = { label: string; item?: Choice };
type Row = {
	detail: string;
	label: string;
	config: string;
	team: number;
	personal: number;
};

const number = new Intl.NumberFormat("es-ES", {
	maximumFractionDigits: 1,
	useGrouping: false,
});
const input =
	"rounded-g-input border border-g-line bg-g-canvas px-3 py-2 text-g-ink min-w-0";

export function FinalWait({ config }: { config?: string }) {
	const frames = config?.match(/(?:^|\n)\s*wait\(\s*(\d+)\s*\);\s*$/)?.[1];
	return frames ? (
		<span className="text-g-sm text-g-ink-dim">Final wait · {frames}f</span>
	) : null;
}

type Format = "table" | "csv";

function CopyResults({
	heading,
	detailHeading,
	rows,
}: {
	heading: string;
	detailHeading: string;
	rows: Row[];
}) {
	const [copied, setCopied] = useState<Format>();
	const [manual, setManual] = useState("");
	useEffect(() => {
		if (!copied) return;
		const timer = setTimeout(() => setCopied(undefined), 2000);
		return () => clearTimeout(timer);
	}, [copied]);

	async function copy(format: Format) {
		const data = [
			[heading, detailHeading, "Team DPS", "Personal DPS", "GCSL"],
			...rows.map(({ label, detail, team, personal, config }) => [
				label,
				detail,
				String(team).replace(".", ","),
				String(personal).replace(".", ","),
				config,
			]),
		];
		const separator = format === "table" ? "\t" : ",";
		const text = data
			.map((row) =>
				row
					.map((value) =>
						value.includes(separator) || /["\r\n]/.test(value)
							? '"' + value.replaceAll('"', '""') + '"'
							: value,
					)
					.join(separator),
			)
			.join("\r\n");
		setManual("");
		setCopied(undefined);
		try {
			const table = document.createElement("table");
			for (const values of data) {
				const row = table.insertRow();
				for (const value of values) {
					const cell = row.insertCell();
					for (const [i, line] of value.split(/\r\n?|\n/).entries()) {
						if (i) cell.append(document.createElement("br"));
						cell.append(line);
					}
				}
			}
			await navigator.clipboard.write([
				new ClipboardItem({
					"text/plain": new Blob([text], { type: "text/plain" }),
					"text/html": new Blob([table.outerHTML], { type: "text/html" }),
				}),
			]);
		} catch {
			try {
				await navigator.clipboard.writeText(text);
			} catch {
				setManual(text);
				return;
			}
		}
		setCopied(format);
	}

	return (
		<div className="mb-2 grid gap-2">
			<div className="flex flex-wrap justify-end gap-2">
				<Button type="button" variant="outline" onClick={() => copy("csv")}>
					{copied === "csv" ? "CSV copied" : "Copy CSV"}
				</Button>
				<Button type="button" onClick={() => copy("table")}>
					{copied === "table" ? "Table copied" : "Copy for spreadsheets"}
				</Button>
			</div>
			{manual && (
				<label className="w-full text-g-sm">
					Clipboard unavailable. Select the results below to copy them manually.
					<textarea
						aria-label="Results"
						readOnly
						className={input + " w-full font-mono"}
						value={manual}
						onFocus={(event) => event.target.select()}
					/>
				</label>
			)}
		</div>
	);
}

export function ComparisonDialog({ config, team, onApply, selection }: Props) {
	const [combos, setCombos] = useState(() =>
		initialCombos(selection ?? [0, 0]),
	);
	const comboMode = !!selection;
	const variants = comboEntries(config, combos);
	const labels = variants.map((v) => v.label);
	const duplicate =
		labels.includes("") || new Set(labels).size !== labels.length;
	const optimize = !comboMode || combos.optimize;

	const { t } = useTranslation();
	const [index, setIndex] = useState(0);
	const [kind, setKind] = useState<Choice["kind"]>("weapon");
	const [query, setQuery] = useState("");
	const [refine, setRefine] = useState(1);
	const [second, setSecond] = useState("");
	const [choices, setChoices] = useState<Entry[]>([]);
	const [baseline, setBaseline] = useState(true);
	const [progress, setProgress] = useState("");
	const [errors, setErrors] = useState<string[]>([]);
	const [rows, setRows] = useState<Row[]>([]);
	const [view, setView] = useState<Row>();
	const [copied, setCopied] = useState(false);
	const active = useRef<Worker | null>(null);
	useEffect(
		() => () => {
			active.current?.terminate();
			active.current = null;
		},
		[],
	);
	const char = team[index];
	const name = char.name!;
	const weaponClass =
		characters.data[name as keyof typeof characters.data]?.weapon_class;
	const isWeapon = kind === "weapon";
	const heading = comboMode ? "Combo" : isWeapon ? "Weapon" : "Artifacts";
	const detailHeading = comboMode ? "Substats" : "Circlet";
	const count = comboMode ? variants.length : choices.length + Number(baseline);
	const blocked = comboMode
		? duplicate ||
			!config.slice(...combos.range).trim() ||
			combos.variants.some((v) => !v.code.trim())
		: !choices.length;
	function title(type: string, key: string) {
		return t(dynamicKey(`game:${type}_names.${key}`), {
			defaultValue: key,
		});
	}
	const keys = comboMode
		? []
		: isWeapon
			? Object.values(weapons.data)
					.filter((w) => w.weapon_class === weaponClass)
					.map((w) => w.key)
			: Object.keys(artifacts.data);
	const items = keys
		.map((key) => ({ key, name: title(kind, key) }))
		.sort((a, b) => a.name.localeCompare(b.name));
	const filtered = items.filter(
		(x) =>
			(isWeapon || x.key !== second) &&
			`${x.name} ${x.key}`.toLowerCase().includes(query.trim().toLowerCase()),
	);
	function clear() {
		setChoices([]);
		setQuery("");
		setRows([]);
		setErrors([]);
		setView(undefined);
	}
	function stop() {
		active.current?.terminate();
		active.current = null;
		setProgress("");
	}
	function compare(e: FormEvent<HTMLFormElement>) {
		e.preventDefault();
		if (active.current || blocked) return;
		const form = new FormData(e.currentTarget);
		const finalIterations = form.get("finalIterations")
			? Number(form.get("finalIterations"))
			: undefined;
		const options = !optimize
			? ""
			: optimizerOptions(form) +
				(form.has("autoCirclet") ? ";auto_circlet=" + (index + 1) : "");
		const equipped =
			isWeapon && char.weapon?.name
				? `${title("weapon", char.weapon.name)} R${char.weapon.refine}`
				: Object.entries(char.sets ?? {})
						.map(([key, n]) => `${title("artifact", key)} (${n}pc)`)
						.join(" + ");
		const equipment: Entry[] = baseline
			? [
					{ label: equipped ? `${equipped} · Current` : "Current equipment" },
					...choices,
				]
			: choices;
		const queue = comboMode
			? variants
			: equipment.map(({ label, item }) => ({
					label,
					build: () => (item ? equip(config, char, item) : config),
				}));
		setRows([]);
		setView(undefined);
		setErrors([]);
		function run(i: number) {
			if (i >= queue.length) return stop();
			const { label, build } = queue[i];
			const prefix = `${i + 1} / ${queue.length} · ${label} · `;
			setProgress(`${prefix}Loading simulator…`);
			function failed(message: string) {
				stop();
				setErrors((prev) => [...prev, `${label} — ${message}`]);
				run(i + 1);
			}
			try {
				const cfg = build();
				const worker =
					active.current ??
					new Worker(new URL("./optimizer.worker.ts", import.meta.url));
				active.current = worker;
				worker.onmessage = ({ data }: MessageEvent<OptimizerMessage>) => {
					if (active.current !== worker) return;
					if (data.type === "progress")
						return setProgress(prefix + data.message);
					if (data.type === "error") return failed(data.message);
					const dps = data.dps;
					if (!dps) return failed("DPS unavailable.");
					setRows((prev) =>
						[
							...prev,
							{
								label,
								detail: comboMode
									? optimize
										? "Optimized"
										: "Fixed"
									: critCirclet(data.config, name) || "Unchanged",
								config: data.config,
								...dps,
							},
						].sort((a, b) => b.team - a.team),
					);
					run(i + 1);
				};
				worker.onerror = (e) => {
					if (active.current === worker) failed(e.message || "Worker failed.");
				};
				worker.postMessage({
					wasm: import.meta.env.VITE_WASM_URL,
					config: cfg,
					options,
					character: name,
					autoWait: form.has("autoWait"),
					skipOptimization: !optimize,
					finalIterations,
				});
			} catch (error) {
				failed(String(error));
			}
		}
		run(0);
	}
	return (
		<DialogContent
			className="max-h-[92dvh] overflow-y-auto sm:max-w-3xl"
			onInteractOutside={(e) => e.preventDefault()}
		>
			<DialogHeader>
				<DialogTitle>
					{comboMode ? "Compare combos" : "Compare equipment"}
				</DialogTitle>
				<DialogDescription>
					{comboMode ? (
						"Each combo replaces only the selected block. The same substat setting applies to every combo, including the original. Select a character to track personal DPS."
					) : (
						<>
							Each build starts from the editor, optimizes the team’s substats
							and simulates the resulting GCSL. Only the selected character’s
							CRIT circlet can change.
						</>
					)}
				</DialogDescription>
			</DialogHeader>
			<form className="grid min-w-0 gap-3" onSubmit={compare}>
				<fieldset disabled={!!progress} className="grid min-w-0 gap-3">
					<div className="flex flex-wrap gap-2">
						<select
							className={input}
							aria-label="Character"
							value={index}
							onChange={(e) => {
								setIndex(+e.target.value);
								clear();
							}}
						>
							{team.map((c, i) => (
								<option key={c.name} value={i}>
									{title("character", c.name!)}
								</option>
							))}
						</select>
					</div>
					{comboMode ? (
						<>
							<ComboEditor
								config={config}
								paused={!!progress}
								value={combos}
								onChange={(next) => {
									setCombos(next);
									clear();
								}}
							/>
							{duplicate && (
								<span role="alert" className="text-g-danger">
									Enter a unique name for each combo.
								</span>
							)}
						</>
					) : (
						<>
							<div className="flex flex-wrap gap-2">
								<select
									className={input}
									aria-label="Equipment"
									value={kind}
									onChange={(e) => {
										setKind(e.target.value as Choice["kind"]);
										clear();
									}}
								>
									<option value="weapon">Weapons</option>
									<option value="artifact">Artifacts</option>
								</select>
								{isWeapon ? (
									<select
										className={input}
										aria-label="Refinement"
										value={refine}
										onChange={(e) => setRefine(+e.target.value)}
									>
										{[1, 2, 3, 4, 5].map((n) => (
											<option key={n} value={n}>
												R{n}
											</option>
										))}
									</select>
								) : (
									<select
										className={`${input} flex-1`}
										aria-label="Set combination"
										value={second}
										onChange={(e) => setSecond(e.target.value)}
									>
										<option value="">4-piece sets</option>
										{items.map((x) => (
											<option key={x.key} value={x.key}>
												2pc {x.name} + 2pc…
											</option>
										))}
									</select>
								)}
							</div>
							<input
								className={input}
								type="search"
								placeholder={
									isWeapon
										? "Search compatible weapons"
										: "Search artifact sets"
								}
								value={query}
								onChange={(e) => setQuery(e.target.value)}
							/>
							<div className="grid max-h-44 grid-cols-1 gap-1 overflow-y-auto rounded-g-input border border-g-line p-2 sm:grid-cols-2">
								{filtered.map((x) => {
									const label = isWeapon
										? `${x.name} R${refine}`
										: second
											? `${x.name} + ${title(kind, second)}`
											: `${x.name} (4pc)`;
									const item: Choice = isWeapon
										? { kind, key: x.key, refine }
										: { kind, key: x.key, second };
									const selected = choices.some((c) => c.label === label);
									return (
										<label
											key={x.key}
											className="flex cursor-pointer items-center gap-2 rounded px-2 py-1 text-g-sm hover:bg-g-canvas"
										>
											<input
												type="checkbox"
												checked={selected}
												onChange={() =>
													setChoices(
														selected
															? choices.filter((c) => c.label !== label)
															: [...choices, { label, item }],
													)
												}
											/>
											{x.name}
										</label>
									);
								})}
								{!filtered.length && <span>No matching equipment found.</span>}
							</div>
							{!!choices.length && (
								<div className="flex flex-wrap gap-2">
									{choices.map((c) => (
										<button
											type="button"
											className="rounded-full border border-g-line px-3 py-1 text-g-sm text-g-accent"
											key={c.label}
											onClick={() => setChoices(choices.filter((x) => x !== c))}
										>
											{c.label} ×
										</button>
									))}
								</div>
							)}
							<label className="flex items-center gap-2">
								<input
									type="checkbox"
									checked={baseline}
									onChange={(e) => setBaseline(e.target.checked)}
								/>
								Include current equipment
							</label>
						</>
					)}
					<label className="flex items-center justify-between gap-3">
						<span>
							{comboMode
								? "Final iterations per combo"
								: "Final iterations per build"}
							<span className="block text-g-sm text-g-ink-dim">
								Leave blank to use the GCSL setting (default 1000). Optimizer
								samples stay the same.
							</span>
						</span>
						<input
							type="number"
							name="finalIterations"
							min={1}
							max={2147483647}
							step={1}
							placeholder="GCSL"
							className={input + " w-28"}
						/>
					</label>
					<label className="flex items-start gap-2">
						<input
							type="checkbox"
							className="mt-1"
							name="autoWait"
							defaultChecked
						/>
						<span>
							Add a final wait if it improves team DPS
							<span className="block text-g-sm text-g-ink-dim">
								Check up to 90 extra frames before the final run. Existing final
								waits and fixed durations are preserved.
							</span>
						</span>
					</label>
					{!comboMode && critCirclet(config, name) && (
						<label className="flex items-start gap-2">
							<input
								type="checkbox"
								className="mt-1"
								name="autoCirclet"
								defaultChecked
							/>
							<span>
								Auto-select CRIT circlet
								<span className="block text-g-sm text-g-ink-dim">
									Choose CRIT Rate or CRIT DMG before optimizing each build,
									including current equipment. Assumes active conditional CRIT
									bonuses.
								</span>
							</span>
						</label>
					)}
					{optimize && (
						<details>
							<summary className="cursor-pointer text-g-accent">
								Optimizer settings
							</summary>
							<div className="mt-3 grid gap-3">
								<OptimizerFields />
							</div>
						</details>
					)}
				</fieldset>
				<div className="flex items-center justify-between gap-3">
					{progress ? (
						<>
							<span className="flex items-center gap-2 text-g-sm" role="status">
								<Spinner />
								{progress}
							</span>
							<Button type="button" variant="outline" onClick={stop}>
								Stop
							</Button>
						</>
					) : (
						<>
							<span className="text-g-sm text-g-ink-dim">
								{count} {comboMode ? "combo" : "build"}
								{count === 1 ? "" : "s"} · {title("character", name)}
							</span>
							<Button type="submit" disabled={blocked}>
								Compare
							</Button>
						</>
					)}
				</div>
			</form>
			{errors.map((error) => (
				<p role="alert" key={error} className="text-g-danger">
					{error}
				</p>
			))}
			{!!rows.length && (
				<div className="overflow-x-auto">
					<CopyResults
						key={rows.length}
						heading={heading}
						detailHeading={detailHeading}
						rows={rows}
					/>
					<table className="w-full text-left text-g-sm tabular-nums">
						<thead className="text-g-ink-dim">
							<tr>
								<th>{heading}</th>
								<th>{detailHeading}</th>
								<th className="text-right">Team DPS ↓</th>
								<th className="text-right">Personal DPS</th>
								<th className="text-right">GCSL</th>
							</tr>
						</thead>
						<tbody>
							{rows.map((row) => (
								<tr key={row.label} className="border-t border-g-line">
									<td className="py-3">{row.label}</td>
									<td>
										<div>{row.detail}</div>
										<FinalWait config={row.config} />
									</td>
									<td className="text-right text-g-accent">
										{number.format(row.team)}
									</td>
									<td className="text-right">{number.format(row.personal)}</td>
									<td className="text-right">
										<button
											type="button"
											className="cursor-pointer pl-3 text-g-accent underline"
											onClick={() => {
												setView(row);
												setCopied(false);
											}}
										>
											View
										</button>
									</td>
								</tr>
							))}
						</tbody>
					</table>
				</div>
			)}
			{view && (
				<div className="grid gap-2">
					<strong>{view.label}</strong>
					<textarea
						readOnly
						aria-label={comboMode ? "Result GCSL" : "Optimized GCSL"}
						className={`${input} h-44 w-full font-mono text-sm`}
						value={view.config}
						onFocus={(e) => e.target.select()}
					/>
					<div className="flex justify-end gap-2">
						<Button
							variant="outline"
							onClick={async () => {
								await navigator.clipboard.writeText(view.config);
								setCopied(true);
							}}
						>
							{copied ? "Copied" : "Copy GCSL"}
						</Button>
						<Button disabled={!!progress} onClick={() => onApply(view.config)}>
							Apply to editor
						</Button>
					</div>
				</div>
			)}
		</DialogContent>
	);
}
