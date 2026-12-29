type Model = {
	alias: Record<string, string>;
	labels: Record<string, string>;
	blocks: Record<string, string[][]>;
	options: Record<string, string[]>;
	rows: [string[], string, number[]][];
	vocab: string[];
};
export type Suggestion = {
	kind: string;
	label: string;
	insert: string;
	replace?: { before: number; after: number };
	probe?: { head: string; command: string; tail: string[]; indent: string };
};

const defaultBuild = [
	"char lvl=90/90 cons=0 talent=10,10,10;",
	'add weapon="dullblade" refine=1 lvl=1/20;',
	'add set="braveheart" count=4;',
];

export const GCSL = (() => {
	const clean = (s: string) => s.replace(/\r/g, "").replace(/#.*|\/\/.*/g, "");
	const declarations = (s: string) =>
		[...clean(s).matchAll(/^\s*(\w+)\s+char\s+[^;]*;/gim)].map((m) =>
			m[1].toLowerCase(),
		);
	const action =
		/^(?:attack|charge|skill|burst|dash|jump|walk|aim|low_plunge|high_plunge|plunge|swap)(?:\[[^\]\n;]*\])?(?::\d+)?$/;
	// Los separadores dentro de parámetros no terminan una acción.
	function sequence(
		source: string,
		names: string[],
		normalize: (n: string) => string,
	) {
		const out: string[] = [];
		let actor = "",
			active = "";
		for (const m of clean(source).matchAll(
			/((?:\[[^\]\n;]*\]|[^[\],;{}\n])+)([,;{}]|\n|$)/g,
		)) {
			let line = m[1].trim().toLowerCase(),
				sep = m[2];
			if (!line) continue;
			if (line.startsWith("active ") && sep === ";") {
				active = normalize(line.split(/\s+/)[1]);
				out.length = 0;
				actor = "";
				continue;
			}
			const [first, ...rest] = line.split(/\s+/);
			if (names.includes(normalize(first))) {
				actor = normalize(first);
				line = rest.join(" ");
			}
			if (actor && action.test(line) && (sep === "," || sep === ";"))
				out.push(`${actor} ${line}${sep}`);
			if (sep !== ",") actor = "";
		}
		return { active, out };
	}
	function create(model: Model) {
		const { alias, blocks, options, rows, vocab } = model;
		const ids = new Map(vocab.map((v, i) => [v, i]));
		const actors = vocab.map((v) => v.split(" ")[0]);
		const index = new Map<string, number[]>();
		for (const [i, [team]] of rows.entries()) {
			for (const n of team) {
				const list = index.get(n) ?? [];
				list.push(i);
				index.set(n, list);
			}
		}
		// Weight team overlap and the longest matching suffix of the last five actions.
		function rank(
			team: string[],
			active: string,
			history: string[],
			forced = "",
			prefix = "",
			limit = 4,
		) {
			const hist = history.slice(-5).map((v) => ids.get(v));
			const candidates = new Set(team.flatMap((n) => index.get(n) || []));
			const scores = new Map<number, number>();
			// Retain a real contiguous example for each first action. Do not concatenate
			// independent top predictions from unrelated rotations.
			const examples = new Map<
				number,
				{ weight: number; seq: number[]; offset: number }
			>();
			for (const i of candidates) {
				const [members, start, seq] = rows[i];
				const shared = members.filter((n) => team.includes(n)).length;
				const weight =
					5 ** (shared - 1) *
					(members.length === shared && shared === team.length ? 6 : 1);
				for (let j = 0; j < seq.length; j++) {
					const id = seq[j],
						who = actors[id];
					if (forced ? who !== forced : !team.includes(who)) continue;
					const token = vocab[id];
					if (prefix && !token.slice(who.length + 1).startsWith(prefix))
						continue;
					let k = 0;
					while (
						k < hist.length &&
						k < j &&
						hist[hist.length - 1 - k] === seq[j - 1 - k]
					)
						k++;
					let w = weight;
					if (!hist.length) w *= j === 0 ? (start === active ? 300 : 60) : 1;
					else {
						w *= k ? 12 * 5 ** k : 1;
						if (k === history.length && k === j) w *= 4;
						if (
							!k &&
							j &&
							actors[seq[j - 1]] === history[history.length - 1].split(" ")[0]
						)
							w *= 3;
						if (!forced && j && vocab[seq[j - 1]].endsWith(",")) w *= 0.05;
					}
					scores.set(id, (scores.get(id) || 0) + w);
					if (j + 1 < seq.length && w > (examples.get(id)?.weight ?? 0))
						examples.set(id, { weight: w, seq, offset: j + 1 });
				}
			}
			return [...scores]
				.sort((a, b) => b[1] - a[1])
				.slice(0, limit)
				.map(([id]) => {
					const sample = examples.get(id);
					return {
						token: vocab[id],
						following: sample
							? sample.seq
									.slice(sample.offset, sample.offset + 3)
									.map((i) => vocab[i])
							: [],
					};
				});
		}
		function suggest(
			text: string,
			pos = text.length,
			limit = 5,
			character?: (name: string) => { key: string } | undefined,
		) {
			const norm = (n: string) =>
				Object.hasOwn(alias, n) ? alias[n] : (character?.(n)?.key ?? n);
			const builds = (name: string) => {
				const key = norm(name);
				if (Object.hasOwn(blocks, key) && blocks[key].length)
					return blocks[key];
				return character?.(name) ? [defaultBuild] : [];
			};
			const before = text.slice(0, pos),
				line = before.slice(before.lastIndexOf("\n") + 1);
			if (
				/#|\/\//.test(line) ||
				/^[^\n]*\S/.test(text.slice(pos).split("\n")[0])
			)
				return [];
			let pre = (line.split(/[;{}]/).pop() ?? "").trimStart().toLowerCase();
			if (
				/^(?:\w+\s+)?(?:attack|charge|skill|burst|dash|jump|walk|aim|low_plunge|high_plunge|plunge|swap)\b/.test(
					pre,
				)
			) {
				const masked = pre.replace(/\[[^\]]*(?:\]|$)/g, (s) =>
					" ".repeat(s.length),
				);
				if (masked.includes(","))
					pre = pre.slice(masked.lastIndexOf(",") + 1).trimStart();
			}
			const head = before.slice(0, before.length - pre.length);
			const raw = declarations(text),
				team = raw.map(norm);
			const display = (n: string) =>
				raw[team.indexOf(n)] || model.labels[n] || n;
			const { active, out } = sequence(head, team, norm);
			const res: Suggestion[] = [];
			const indent = line.match(/^\s*/)?.[0] ?? "";
			const existing = clean(text);
			const section = (lines: string[]) => lines.join(`\n${indent}`);
			function add(kind: string, s: string, typed = pre) {
				if (
					s.toLowerCase().startsWith(typed) &&
					s.length > typed.length &&
					!res.some((x) => x.insert === s.slice(typed.length))
				)
					res.push({ kind, label: s, insert: s.slice(typed.length) });
			}
			const inRot = !!(
				active ||
				out.length ||
				/\b(?:for|while|loop)\b[^{]*\{/.test(clean(head))
			);

			const [word] = pre.split(/\s/);
			const comma =
				out.at(-1)?.endsWith(",") && clean(head).trimEnd().endsWith(",");
			if (!comma && (!inRot || pre)) {
				if (team.length < 4 && !inRot) {
					function offerBuild(name: string) {
						const block = builds(name)[0];
						if (!block) return;
						const lines = block.map(
							(part) =>
								`${name} ${part.replace(/\btalent=\d+,\d+,\d+/, "talent=10,10,10")}`,
						);
						add("Full build", section(lines));
					}
					if (word && !team.includes(norm(word))) offerBuild(word);
					const counts: Record<string, number> = {};
					for (const [members] of rows) {
						const w = 6 ** members.filter((n) => team.includes(n)).length;
						for (const n of members)
							if (!team.includes(n)) counts[n] = (counts[n] || 0) + w;
					}
					for (const n of Object.keys(counts).sort(
						(a, b) => counts[b] - counts[a],
					)) {
						let name = display(n);
						if (word && norm(word) === n) name = word;
						else if (word && !name.startsWith(word) && n.startsWith(word))
							name = n;
						if (!name.startsWith(word) || name === word) continue;
						offerBuild(name);
						if (res.length >= 4) break;
					}
				}
				if (!inRot) {
					const name =
						raw.find((n) => n === word) || (!pre ? raw.at(-1) : null);
					if (name) {
						const used = clean(text)
							.split("\n")
							.map((l) => l.trim())
							.filter((l) => l.startsWith(`${name} add `) && l.endsWith(";"));
						for (const block of builds(name)) {
							const seen: Record<string, number> = {};
							const missing: string[] = [];
							for (const part of block.slice(1)) {
								const key = part.split(/[= ]/)[1];
								seen[key] = (seen[key] || 0) + 1;
								if (
									used.filter((l) => l.startsWith(`${name} add ${key}`))
										.length >= seen[key]
								)
									continue;
								missing.push(`${name} ${part}`);
							}
							const start = missing.findIndex((l) => l.startsWith(pre));
							if (start >= 0) add("Equipment", section(missing.slice(start)));
						}
						if (!pre && res.some((x) => x.kind === "Equipment"))
							res.sort(
								(a, b) =>
									Number(b.kind === "Equipment") -
									Number(a.kind === "Equipment"),
							);
					}
					const setup = ["options", "target", "energy"];
					const present = (key: string) =>
						new RegExp(`^\\s*${key}\\s`, "m").test(existing);
					for (const key of [...setup, "hurt"]) {
						if (!pre && (present(key) || key === "hurt")) continue;
						const list = options[key] ?? [];
						const rest =
							key === "hurt"
								? []
								: setup
										.filter((k) => k !== key && !present(k))
										.map((k) => options[k]?.[0])
										.filter(Boolean);
						for (const option of list.slice(0, pre ? list.length : 1))
							add("Settings", section([option, ...rest]));
						if (!pre && list.length) break;
					}
					const starts = new Map(team.map((n) => [n, 0]));
					for (const [members, start] of rows) {
						if (starts.has(start))
							starts.set(
								start,
								(starts.get(start) ?? 0) +
									6 ** members.filter((n) => team.includes(n)).length,
							);
					}
					for (const [n] of [...starts].sort((a, b) => b[1] - a[1]))
						add("Active", `active ${display(n)};`);
				}
			}
			if (
				team.length &&
				(inRot || team.includes(norm(word)) || team.length === 4)
			) {
				const forced = comma
					? out[out.length - 1].split(" ")[0]
					: pre.includes(" ")
						? norm(word)
						: "";
				if (forced && !team.includes(forced)) return res.slice(0, limit);
				const prefix = comma ? pre : forced ? pre.slice(word.length + 1) : "";
				const eligible = forced
					? [forced]
					: team.filter((n) => display(n).startsWith(word));
				if (eligible.length) {
					let prefixText = clean(head).trimEnd();
					if (comma) prefixText = `${prefixText.slice(0, -1)};`;
					for (const { token: t, following } of rank(
						team,
						active,
						out,
						forced || (eligible.length === 1 ? eligible[0] : ""),
						prefix,
						Math.max(limit, word ? 100 : 5),
					)) {
						const [n, ...parts] = t.split(" ");
						// End every accepted segment at a valid statement boundary.
						const body = parts.join(" ").replace(/(?::\d+)?[,;]$/, ";");
						const lead = comma
							? line.endsWith(",")
								? " "
								: ""
							: `${display(n)} `;
						const size = res.length;
						add("Action", lead + body);
						if (res.length === size) continue;
						const command = `${display(n)} ${body}`;
						const tail: string[] = [];
						let actor = n;
						// At most one switch, and only when starting on the current character.
						let switched = n !== (out.at(-1)?.split(" ")[0] ?? active);
						const spent = new Set<string>();
						function eligibleStep(who: string, part: string) {
							const key = part.match(/^[a-z_]+/)?.[0];
							if (!key || !["skill", "burst", "attack"].includes(key))
								return false;
							const resource = `${who} ${key}`;
							if (key !== "attack" && spent.has(resource)) return false;
							spent.add(resource);
							return true;
						}
						if (eligibleStep(n, body)) {
							for (const next of following) {
								const who = next.split(" ")[0];
								if (!team.includes(who)) break;
								if (who !== actor) {
									if (switched) break;
									switched = true;
									actor = who;
								}
								const part = next
									.slice(who.length + 1)
									.replace(/(?::\d+)?[,;]$/, ";");
								if (!eligibleStep(who, part)) break;
								tail.push(`${display(who)} ${part}`);
								if (/:\d+[,;]$/.test(next)) break;
							}
						}
						res[res.length - 1].probe = {
							head: prefixText,
							command,
							tail,
							indent,
						};
					}
				}
			}
			return res.slice(0, limit);
		}
		return { suggest, rank };
	}
	return { clean, declarations, sequence, create };
})();

export function loadPredictor(data: unknown) {
	return GCSL.create(data as Model);
}

// The current-frame checks for a whole segment share one WASM request.
export function commandsFor(items: Suggestion[]) {
	const starts = items.flatMap((x) => (x.probe ? [x.probe.command] : []));
	const tails = items.flatMap((x) => x.probe?.tail ?? []);
	return [...new Set([...starts, ...tails])].slice(0, 64);
}
export function sections(
	items: Suggestion[],
	allowed: ReadonlyMap<string, boolean>,
) {
	const result: Suggestion[] = [];
	for (const item of items) {
		const probe = item.probe;
		if (!probe) {
			result.push(item);
			continue;
		}
		if (!allowed.get(probe.command)) continue;
		let suffix = "";
		for (const cmd of probe.tail) {
			if (!allowed.get(cmd)) break;
			suffix += `\n${probe.indent}${cmd}`;
		}
		result.push({
			...item,
			kind: suffix ? "Rotation" : "Action",
			label: item.label + suffix,
			insert: item.insert + suffix,
		});
	}
	return result.slice(0, 5);
}
