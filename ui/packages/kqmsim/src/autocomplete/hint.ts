import type { Suggestion } from "./predictor";

// An automatic hint can only extend the token under the cursor. In particular
// it cannot assign values, finish a statement or replace an existing name.
export function shortHint(
	text: string,
	cursor: number,
	items: Suggestion[],
): Suggestion[] {
	const prefix = text.slice(0, cursor).match(/[\p{L}_][\p{L}\d_]*$/u)?.[0];
	if (!prefix || prefix.length < 2 || /[\p{L}\d_]/u.test(text[cursor] ?? ""))
		return [];
	for (const item of items) {
		if (item.replace) continue;
		if (item.probe && !/^\w+ \w+;$/.test(item.probe.command)) continue;
		const suffix = item.insert.match(/^[\p{L}\d_]+/u)?.[0];
		if (!suffix || suffix.length > 32) continue;
		return [{ kind: item.kind, label: prefix + suffix, insert: suffix }];
	}
	return [];
}
