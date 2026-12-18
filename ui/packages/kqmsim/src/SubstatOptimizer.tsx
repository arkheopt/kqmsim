import {
	Button,
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
	Spinner,
} from "@gcsim/primitives";
import { type FormEvent, useEffect, useRef, useState } from "react";
import type { OptimizerMessage } from "./optimizer.worker";

type Props = {
	config: string;
	disabled: boolean;
	onApply: (config: string, run: boolean) => void;
};

const fields = [
	["total_liquid_substats", "Flexible rolls per character", 20],
	["indiv_liquid_cap", "Maximum flexible rolls per stat", 10],
	["fixed_substats_count", "Fixed rolls per stat", 2],
] as const;

export function SubstatOptimizer({ config, disabled, onApply }: Props) {
	const [open, setOpen] = useState(false);
	const [progress, setProgress] = useState("");
	const [error, setError] = useState("");
	const [result, setResult] = useState("");
	const current = useRef<Worker | null>(null);
	useEffect(() => () => current.current?.terminate(), []);

	function stop() {
		current.current?.terminate();
		current.current = null;
		setProgress("");
	}

	function close() {
		stop();
		setOpen(false);
		setError("");
		setResult("");
	}

	function optimize(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (current.current || disabled) return;
		const values = new FormData(event.currentTarget);
		const options = [
			`fast=${Number(values.has("fast"))}`,
			...fields.map(([name]) => `${name}=${values.get(name)}`),
			`fine_tune=${Number(values.has("fine_tune"))}`,
			`show_substat_scalars=${Number(values.has("show_substat_scalars"))}`,
		].join(";");
		setError("");
		setProgress("Loading optimizer…");
		try {
			const worker = new Worker(
				new URL("./optimizer.worker.ts", import.meta.url),
			);
			current.current = worker;
			worker.onmessage = ({ data }: MessageEvent<OptimizerMessage>) => {
				if (current.current !== worker) return;
				if (data.type === "progress") {
					setProgress(data.message);
					return;
				}
				stop();
				if (data.type === "error") setError(data.message);
				else setResult(data.config);
			};
			worker.onerror = (event) => {
				if (current.current !== worker) return;
				stop();
				setError(event.message || "The optimizer stopped unexpectedly.");
			};
			worker.postMessage({
				wasm: import.meta.env.VITE_WASM_URL,
				config,
				options,
			});
		} catch (reason) {
			stop();
			setError(String(reason));
		}
	}

	function apply(run: boolean) {
		close();
		onApply(result, run);
	}

	return (
		<>
			<Button
				variant="outline"
				disabled={disabled}
				onClick={() => setOpen(true)}
			>
				Optimize substats
			</Button>
			<Dialog
				open={open}
				onOpenChange={(value) => {
					if (!value) close();
				}}
			>
				<DialogContent
					className="max-h-[90dvh] overflow-y-auto sm:max-w-xl"
					onInteractOutside={(event) => event.preventDefault()}
				>
					<DialogHeader>
						<DialogTitle>Optimize substats</DialogTitle>
						<DialogDescription>
							{result
								? "Review the optimized config. Applying it replaces the substat lines in your editor."
								: "Keep your main stats and rotation. The optimizer replaces existing substats and balances energy recharge and damage."}
						</DialogDescription>
					</DialogHeader>
					<form onSubmit={optimize} hidden={Boolean(result)}>
						<fieldset disabled={Boolean(progress)} className="grid gap-3">
							<p className="text-g-sm text-g-ink-dim">
								Each character needs a separate main stat line starting with{" "}
								<code>hp=4780</code> (5★) or <code>hp=3571</code> (4★).
							</p>
							<label className="flex items-start gap-2">
								<input type="checkbox" className="mt-1" name="fast" />
								<span>
									Fast mode
									<span className="block text-g-sm text-g-ink-dim">
										Uses 20% of the samples. Results may vary more between runs.
									</span>
								</span>
							</label>
							{fields.map(([name, label, value]) => (
								<label
									key={name}
									className="flex items-center justify-between gap-3"
								>
									{label}
									<input
										className="w-20 rounded-g-input border border-g-line bg-g-canvas px-2 py-1 text-g-ink"
										type="number"
										required
										min={name === "indiv_liquid_cap" ? 1 : 0}
										step={1}
										name={name}
										defaultValue={value}
									/>
								</label>
							))}
							<label className="flex items-center gap-2">
								<input type="checkbox" name="fine_tune" defaultChecked />
								Fine-tune energy recharge and damage
							</label>
							<label className="flex items-center gap-2">
								<input
									type="checkbox"
									name="show_substat_scalars"
									defaultChecked
								/>
								Show rolls as multipliers
							</label>
						</fieldset>
						{error && (
							<p
								role="alert"
								className="mt-4 whitespace-pre-wrap text-g-danger"
							>
								{error}
							</p>
						)}
						{progress && (
							<p
								role="status"
								className="mt-4 flex items-center gap-2 text-g-accent"
							>
								<Spinner />
								{progress}
							</p>
						)}
						<DialogFooter className="mt-5">
							<Button
								type="button"
								variant="outline"
								onClick={progress ? stop : close}
							>
								{progress ? "Stop" : "Cancel"}
							</Button>
							<Button type="submit" disabled={disabled || Boolean(progress)}>
								Optimize
							</Button>
						</DialogFooter>
					</form>
					{result && (
						<>
							<textarea
								aria-label="Optimized config"
								readOnly
								value={result}
								className="h-64 w-full min-w-0 rounded-g-input border border-g-line bg-g-canvas p-3 font-g-mono text-g-sm text-g-ink"
							/>
							<DialogFooter>
								<Button variant="outline" onClick={() => setResult("")}>
									Back
								</Button>
								<Button variant="secondary" onClick={() => apply(false)}>
									Apply
								</Button>
								<Button onClick={() => apply(true)}>Apply &amp; run</Button>
							</DialogFooter>
						</>
					)}
				</DialogContent>
			</Dialog>
		</>
	);
}
