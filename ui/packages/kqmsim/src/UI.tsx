import {
	DefaultSampleOptions,
	defaultEditorPrefs,
	Editor,
	ExecutorProvider,
	namedSeeds,
	ResultsView,
	ResultWarnings,
	SampleLog,
	SeedPicker,
	useExecutor,
	useRunResult,
	useValidation,
} from "@gcsim/components";
import { dynamicKey } from "@gcsim/localization";
import {
	Button,
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
	DropdownMenuItem,
	Label,
	Switch,
} from "@gcsim/primitives";
import type { Executor, ExecutorSupplier, Sample } from "@gcsim/types";
import { useLocalStorage } from "@gcsim/utils";
import { type ReactNode, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useAutocomplete } from "./autocomplete/useAutocomplete";
import { teamCharacters } from "./characters";
import { downloadSample } from "./downloadSample";
import { ComparisonDialog, FinalWait } from "./EquipmentCompare";
import { SubstatOptimizer } from "./SubstatOptimizer";

export function UI({
	exec,
	children,
}: {
	exec: ExecutorSupplier<Executor>;
	children: ReactNode;
}) {
	return (
		<ExecutorProvider exec={exec}>
			<Workspace settings={children} />
		</ExecutorProvider>
	);
}

function Workspace({ settings }: { settings: ReactNode }) {
	const { t } = useTranslation();
	const { exec, isReady, busy, run, cancel } = useExecutor();
	const { result: data, error } = useRunResult();
	const [autocomplete, setAutocomplete] = useLocalStorage(
		"gcsl-autocomplete",
		true,
	);
	const [config, setConfig] = useLocalStorage("cfg", "");
	const [incomingConfig, setIncomingConfig] = useState(() => {
		const value = new URLSearchParams(window.location.hash.slice(1)).get(
			"config",
		);
		return value?.trim() ? value : null;
	});
	const [prefs, setPrefs] = useLocalStorage(
		"sim-editor-prefs",
		defaultEditorPrefs,
	);
	const [tab, setTab] = useState("simulator");
	const completions = useAutocomplete(tab === "simulator", autocomplete);
	const selectionRef = useRef<(() => [number, number]) | null>(null);
	const [comparison, setComparison] = useState<
		"equipment" | [number, number]
	>();
	const [settingsOpen, setSettingsOpen] = useState(false);
	const { isValid, error: configError, parsedTeam } = useValidation(config);
	const [share, setShare] = useState("");
	const [copied, setCopied] = useState(false);
	const [sample, setSample] = useState<Sample | null>(null);
	const [seed, setSeed] = useState<string | null>(null);
	const [sampleError, setSampleError] = useState("");
	const [generating, setGenerating] = useState(false);
	const [sampleSettings, setSampleSettings] = useLocalStorage<string[]>(
		"sim-sample-settings",
		DefaultSampleOptions,
	);

	function dismissConfigImport() {
		setIncomingConfig(null);
		window.history.replaceState(
			window.history.state,
			"",
			window.location.pathname + window.location.search,
		);
	}

	function start(input: string) {
		setShare("");
		setCopied(false);
		setSample(null);
		setSeed(null);
		setSampleError("");
		run(input);
		setTab("results");
	}

	function createShare() {
		if (!data?.config_file) return;
		const url = new URL("/", window.location.origin);
		url.hash = new URLSearchParams({ config: data.config_file }).toString();
		setShare(url.href);
	}

	async function generateSample(next: string) {
		if (!data?.config_file || busy) return;
		setGenerating(true);
		setSampleError("");
		setSeed(next);
		try {
			setSample(await exec().sample(data.config_file, next));
		} catch (reason) {
			setSampleError(String(reason));
		} finally {
			setGenerating(false);
		}
	}

	return (
		<main className="sim-main">
			<div className="sim-tabs" role="tablist" aria-label="Simulation">
				{["simulator", "results", "sample"].map((value) => (
					<Button
						key={value}
						role="tab"
						aria-selected={tab === value}
						variant={tab === value ? "default" : "outline"}
						disabled={value !== "simulator" && !data}
						onClick={() => setTab(value)}
					>
						{value[0].toUpperCase() + value.slice(1)}
					</Button>
				))}
			</div>
			{error && (
				<div role="alert" className="sim-error">
					{error}
					<Button
						variant="outline"
						onClick={() => {
							cancel();
							setTab("simulator");
						}}
					>
						Return to simulator
					</Button>
				</div>
			)}
			{tab === "simulator" && (
				<Editor
					completions={completions}
					config={config}
					setConfig={setConfig}
					parsedTeam={parsedTeam}
					teamCharacters={teamCharacters}
					error={configError}
					prefs={prefs}
					onPrefsChange={setPrefs}
					showThemeSelector
					canRun={isReady && isValid && !busy}
					busy={!isReady || busy}
					onRun={() => start(config)}
					selectionRef={selectionRef}
					toolItems={
						<>
							<DropdownMenuItem
								disabled={busy || !isReady || !isValid || !parsedTeam.length}
								onSelect={() => setComparison("equipment")}
							>
								Compare equipment
							</DropdownMenuItem>
							<DropdownMenuItem
								disabled={busy || !isReady || !isValid || !parsedTeam.length}
								onSelect={() =>
									setComparison(selectionRef.current?.() ?? [0, 0])
								}
							>
								Compare combos
							</DropdownMenuItem>
						</>
					}
					settings={
						<div className="flex flex-wrap gap-2">
							<div
								className="flex items-center gap-2"
								title="Ctrl + Space always opens autocomplete"
							>
								<Switch
									id="gcsl-autocomplete"
									checked={autocomplete}
									onCheckedChange={setAutocomplete}
								/>
								<Label htmlFor="gcsl-autocomplete">Auto hints</Label>
							</div>
							<Button variant="outline" onClick={() => setSettingsOpen(true)}>
								Settings
							</Button>
							<SubstatOptimizer
								config={config}
								disabled={busy || !isReady || !config.trim()}
								onApply={(optimized, simulate) => {
									setConfig(optimized);
									if (simulate) start(optimized);
								}}
							/>
						</div>
					}
				/>
			)}
			{comparison && (
				<Dialog
					open
					onOpenChange={(open) => {
						if (!open) setComparison(undefined);
					}}
				>
					<ComparisonDialog
						selection={comparison === "equipment" ? undefined : comparison}
						config={
							comparison === "equipment"
								? config
								: config.replace(/\r\n?/g, "\n")
						}
						team={parsedTeam}
						onApply={(cfg) => {
							setComparison(undefined);
							setConfig(cfg);
						}}
					/>
				</Dialog>
			)}
			{tab === "results" && (
				<>
					{busy && (
						<div role="status" className="sim-actions">
							Running: {data?.statistics?.iterations ?? 0} /{" "}
							{data?.simulator_settings?.iterations ?? "…"}
							<Button onClick={cancel}>Stop</Button>
						</div>
					)}
					{data && (
						<>
							{!busy && <ResultWarnings data={data} />}
							<div className="sim-actions">
								<Button
									disabled={busy || !data.config_file || Boolean(share)}
									onClick={createShare}
								>
									Share config
								</Button>
								<Button
									variant="outline"
									onClick={async () => {
										try {
											await navigator.clipboard.writeText(
												data.config_file ?? "",
											);
											setCopied(true);
										} catch {
											setCopied(false);
										}
									}}
								>
									{copied ? "Copied" : "Copy config"}
								</Button>
								<Button
									variant="outline"
									onClick={() => {
										setConfig(data.config_file ?? "");
										setTab("simulator");
									}}
								>
									Edit config
								</Button>
								<FinalWait config={data.config_file} />
							</div>
							{share && (
								<div className="sim-actions">
									<label>
										Config link{" "}
										<input
											aria-label="Config link"
											readOnly
											value={share}
											onFocus={(event) => event.target.select()}
										/>
									</label>
								</div>
							)}
							<ResultsView
								model={data}
								names={data.character_details?.map((c) =>
									t(dynamicKey(`game:character_names.${c.name}`)),
								)}
							/>
						</>
					)}
				</>
			)}
			{tab === "sample" && data && (
				<>
					<SeedPicker
						seeds={namedSeeds(data)}
						value={seed}
						onPick={generateSample}
						running={busy || generating || !isReady}
					/>
					{generating && <p role="status">Generating sample…</p>}
					{sampleError && <p role="alert">{sampleError}</p>}
					{sample && (
						<SampleLog
							sample={sample}
							settings={sampleSettings}
							onSettingsChange={setSampleSettings}
							onDownload={downloadSample}
						/>
					)}
				</>
			)}
			<Dialog
				open={incomingConfig !== null}
				onOpenChange={(open) => {
					if (!open) dismissConfigImport();
				}}
			>
				<DialogContent>
					<DialogHeader>
						<DialogTitle>Load shared config?</DialogTitle>
						<DialogDescription>
							{config.trim()
								? "This will replace your saved config."
								: "Load this config into the simulator?"}
						</DialogDescription>
					</DialogHeader>
					<DialogFooter>
						<Button variant="outline" onClick={dismissConfigImport}>
							Cancel
						</Button>
						<Button
							onClick={() => {
								if (incomingConfig === null) return;
								setConfig(incomingConfig);
								setTab("simulator");
								dismissConfigImport();
							}}
						>
							{config.trim() ? "Replace config" : "Load config"}
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
			<Dialog open={settingsOpen} onOpenChange={setSettingsOpen}>
				<DialogContent>
					<DialogHeader>
						<DialogTitle>Settings</DialogTitle>
					</DialogHeader>
					{settings}
				</DialogContent>
			</Dialog>
		</main>
	);
}
