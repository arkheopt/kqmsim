import AceEditor from "react-ace";

//THESE IMPORTS NEEDS TO BE AFTER IMPORTING AceEditor
import "ace-builds/src-noconflict/ext-language_tools";
//manually import supported themes cause we can't get for loop to work here
import "ace-builds/src-noconflict/theme-github";
import "ace-builds/src-noconflict/theme-kuroir";
import "ace-builds/src-noconflict/theme-monokai";
import "ace-builds/src-noconflict/theme-solarized_dark";
import "ace-builds/src-noconflict/theme-solarized_light";
import "ace-builds/src-noconflict/theme-terminal";
import "ace-builds/src-noconflict/theme-textmate";
import "ace-builds/src-noconflict/theme-tomorrow";
import "ace-builds/src-noconflict/theme-tomorrow_night";
import "ace-builds/src-noconflict/theme-twilight";
import "ace-builds/src-noconflict/theme-xcode";
//gcsim specific module
import "./mode-gcsim.dm.js";
import type { Ace } from "ace-builds";
import { useEffect, useState } from "react";
import { attachCompletions } from "./attachCompletions";
import type { AceEditorWrapperProps } from "./types.js";

export function AceEditorWrapper({
	completions,
	cfg,
	selectionRef,
	onChange,
	onRun,
	maxLines = 35,
	fontSize = 14,
	theme = "tomorrow_night",
}: AceEditorWrapperProps) {
	const [ace, setAce] = useState<Ace.Editor>();
	useEffect(() => {
		if (ace && completions) return attachCompletions(ace, completions);
	}, [ace, completions]);
	return (
		<AceEditor
			mode="gcsim"
			onLoad={(editor) => {
				setAce(editor);
				if (!selectionRef) return;
				selectionRef.current = () => {
					const range = editor.getSelectionRange();
					const document = editor.session.getDocument();
					const extra = document.getNewLineCharacter().length - 1;
					return [
						document.positionToIndex(range.start, 0) - range.start.row * extra,
						document.positionToIndex(range.end, 0) - range.end.row * extra,
					];
				};
			}}
			theme={theme}
			width="100%"
			onChange={onChange}
			value={cfg}
			name="config_editor"
			commands={
				onRun
					? [
							{
								name: "run",
								bindKey: { win: "Ctrl-Enter", mac: "Command-Enter" },
								exec: onRun,
							},
						]
					: []
			}
			editorProps={{
				$blockScrolling: true,
			}}
			setOptions={{
				maxLines: maxLines,
				// Ace sizes a short document from committed lines, excluding inline widgets.
				minLines: completions
					? Math.min(maxLines, cfg.split("\n").length + 7)
					: 1,
				fontSize: fontSize,
				tabSize: 2,
				highlightActiveLine: false,
			}}
		/>
	);
}
