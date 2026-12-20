import { type ExecutorSupplier, WasmExecutor } from "@gcsim/executors";
import { Field, FieldTitle, NumberInput } from "@gcsim/primitives";
import { useLocalStorage } from "@gcsim/utils";
import { type ReactNode, useRef } from "react";
import { useTranslation } from "react-i18next";
import { UI } from "./UI";

const minWorkers = 1;
const maxWorkers = 30;

let exec: WasmExecutor | undefined;

const WasmMode = ({ children }: { children: ReactNode }) => {
	const { t } = useTranslation();
	const [workers, setWorkers] = useLocalStorage<number>("wasm-num-workers", 3);
	const [autoWait, setAutoWait] = useLocalStorage("sim-auto-wait", true);

	const supplier = useRef<ExecutorSupplier<WasmExecutor>>(() => {
		if (exec == null) {
			exec = new WasmExecutor(import.meta.env.VITE_WASM_URL);
			exec.setWorkerCount(workers);
			exec.autoWait = autoWait;
		}
		return exec;
	});

	const updateWorkers = (num: number) => {
		num = Math.min(Math.max(num, minWorkers), maxWorkers);
		setWorkers(num);
		supplier.current().setWorkerCount(num);
	};

	return (
		<UI exec={supplier.current}>
			<Field>
				<FieldTitle>{t("simple.workers")}</FieldTitle>
				{children}
				<NumberInput
					value={workers}
					onValueChange={updateWorkers}
					min={minWorkers}
					max={maxWorkers}
				/>
			</Field>
			<label className="flex items-center gap-2">
				<input
					type="checkbox"
					checked={autoWait}
					onChange={(e) => {
						supplier.current().autoWait = e.target.checked;
						setAutoWait(e.target.checked);
					}}
				/>
				Add a final wait if it improves team DPS
			</label>
		</UI>
	);
};

export default WasmMode;
