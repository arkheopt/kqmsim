import type { Ace } from "ace-builds";
import type { CompletionSource } from "./types";

// Per-editor registration keeps Storybook and other simulator clients isolated.
export function attachCompletions(
	editor: Ace.Editor,
	source: CompletionSource,
) {
	let version = 0;
	const previous = editor.completers;
	const completer: Ace.Completer = {
		id: "gcsl",

		onSeen(ed) {
			// Leave room for the sticky run bar when typing near the viewport edge.
			requestAnimationFrame(() => {
				const widget = ed.container.querySelector(".ace_ghost_text_container");
				if (!widget || !ed.isFocused()) return;
				const bounds = widget.getBoundingClientRect();
				const bar = ed.container.nextElementSibling;
				const bottom =
					bar && getComputedStyle(bar).position === "sticky"
						? Math.min(window.innerHeight, bar.getBoundingClientRect().top)
						: window.innerHeight;
				const offset = Math.min(bounds.top - 48, bounds.bottom + 12 - bottom);
				if (offset > 0) window.scrollBy(0, Math.ceil(offset));
			});
		},
		getCompletions(ed, session, pos, prefix, done) {
			const ticket = ++version;
			const doc = session.getDocument();
			const cursor = doc.positionToIndex(pos, 0);
			clearHint();
			if (!ed.selection.isEmpty() || ed.inMultiSelectMode) {
				done(null, []);
				return;
			}
			const text = session.getValue();
			source(text, cursor, "manual")
				.then((items) => {
					if (
						ticket !== version ||
						session.getValue() !== text ||
						doc.positionToIndex(ed.getCursorPosition(), 0) !== cursor
					) {
						done(null, []);
						return;
					}
					done(
						null,
						items.map((item, i) => ({
							caption:
								item.label.split("\n")[0] +
								(item.label.includes("\n") ? " …" : ""),
							value: item.replace ? item.insert : prefix + item.insert,
							range: item.replace
								? {
										start: {
											row: pos.row,
											column: pos.column - item.replace.before,
										},
										end: {
											row: pos.row,
											column: pos.column + item.replace.after,
										},
									}
								: undefined,
							score: 1000 - i,
							meta: item.kind,
							completer,
						})),
					);
				})
				.catch(() => done(null, []));
		},
		cancel() {
			version++;
		},
	};
	editor.completers = [completer];
	editor.setOptions({
		enableBasicAutocompletion: true,
		enableLiveAutocompletion: false,
	});
	const popup = editor.completer;
	const inline = popup && "inlineEnabled" in popup ? popup : undefined;
	const prior = inline?.inlineEnabled ?? false;
	if (inline) inline.inlineEnabled = true;
	// Passive completions never open Ace's popup or capture navigation keys.
	let timer: ReturnType<typeof setTimeout> | undefined;
	let revision = 0;
	let hint = "";
	function clearHint() {
		revision++;
		clearTimeout(timer);
		if (hint) {
			hint = "";
			editor.removeGhostText();
		}
	}
	function afterExec(event: { command: { name?: string } }) {
		if (event.command.name !== "insertstring" || inline?.activated) return;
		clearHint();
		const ticket = revision;
		timer = setTimeout(async () => {
			if (
				ticket !== revision ||
				!editor.isFocused() ||
				inline?.activated ||
				editor.inMultiSelectMode ||
				!editor.selection.isEmpty()
			)
				return;
			const pos = editor.getCursorPosition();
			const line = editor.session.getLine(pos.row);
			if (
				!/[\p{L}_]{2,}$/u.test(line.slice(0, pos.column)) ||
				/[\p{L}\d_]/u.test(line[pos.column] ?? "")
			)
				return;
			const text = editor.getValue();
			const cursor = editor.session.doc.positionToIndex(pos, 0);
			const items = await source(text, cursor, "hint").catch(() => []);
			if (
				ticket !== revision ||
				inline?.activated ||
				!editor.isFocused() ||
				text !== editor.getValue()
			)
				return;
			const suffix = items[0]?.insert;
			if (!suffix || items[0].replace || /[\r\n]/.test(suffix)) return;
			hint = suffix;
			editor.setGhostText(hint);
		}, 300);
	}
	function onKey(event: KeyboardEvent) {
		if (event.isComposing) return;
		if (event.key === "Enter" && inline?.activated) inline.detach();
		if (
			event.key === "Escape" ||
			event.key === "Enter" ||
			event.key === "Tab"
		) {
			const value = hint;
			clearHint();
			if (
				value &&
				event.key === "Tab" &&
				!event.shiftKey &&
				!event.ctrlKey &&
				!event.altKey &&
				!event.metaKey
			) {
				event.preventDefault();
				event.stopPropagation();
				editor.insert(value);
			}
		}
	}
	editor.on("change", clearHint);
	editor.on("changeSelection", clearHint);
	editor.on("blur", clearHint);
	editor.commands.on("afterExec", afterExec);
	editor.container.addEventListener("keydown", onKey, true);
	return () => {
		version++;
		clearHint();
		editor.off("change", clearHint);
		editor.off("changeSelection", clearHint);
		editor.off("blur", clearHint);
		editor.commands.off("afterExec", afterExec);
		editor.container.removeEventListener("keydown", onKey, true);
		editor.completer?.detach();
		editor.removeGhostText();
		if (inline) inline.inlineEnabled = prior;
		editor.setOptions({
			enableBasicAutocompletion: false,
			enableLiveAutocompletion: false,
		});
		editor.completers = previous;
	};
}
