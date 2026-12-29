import type { Suggestion } from "./predictor";

type Kind = "character" | "weapon" | "artifact";
type Entry = { key: string; class?: number };
export type Catalog = Record<Kind, Record<string, Entry>>;
type Dictionary = Record<string, Record<string, string>>;
type Name = {
	key: string;
	weaponClass?: number;
	aliases: string[];
	translations: { label: string; search: string }[];
};

function fold(s: string) {
	return s
		.normalize("NFD")
		.replace(/\p{M}/gu, "")
		.toLowerCase()
		.replace(/[^\p{L}\p{N}]/gu, "");
}

// The parser's maps determine membership. Translations only enrich searches.
export function indexNames(catalog: Catalog, languages: Dictionary[] = []) {
	function group(kind: Kind) {
		const byKey = new Map<string, Name>();
		for (const [spelling, entry] of Object.entries(catalog[kind])) {
			let name = byKey.get(entry.key);
			if (!name) {
				const translations = languages
					.map((lang) => lang[`${kind}_names`]?.[entry.key])
					.filter(Boolean);
				name = {
					key: entry.key,
					weaponClass: entry.class,
					aliases: [],
					translations: [...new Set(translations)].map((label) => ({
						label,
						search: fold(label),
					})),
				};
				byKey.set(entry.key, name);
			}
			if (spelling !== entry.key) name.aliases.push(spelling);
		}
		return [...byKey.values()];
	}
	const all = {
		character: group("character"),
		weapon: group("weapon"),
		artifact: group("artifact"),
	};
	const character = (name: string) =>
		Object.hasOwn(catalog.character, name)
			? catalog.character[name]
			: undefined;

	function lookup(
		kind: Kind,
		typed: string,
		after: string,
		quote: boolean,
		team?: Set<string>,
		weaponClass?: number,
	): Suggestion[] {
		const query = fold(typed);
		const matches: (Suggestion & { score: number })[] = [];
		for (const name of all[kind]) {
			if (team && !team.has(name.key)) continue;
			if (weaponClass && name.weaponClass && name.weaponClass !== weaponClass)
				continue;
			const alias = query && name.aliases.find((n) => n.startsWith(query));
			const translated =
				query && name.translations.find((t) => t.search.includes(query))?.label;
			const key = name.key;
			const score =
				key === query
					? 0
					: alias === query && query
						? 1
						: key.startsWith(query)
							? 2
							: alias
								? 3
								: translated
									? 4
									: key.includes(query)
										? 5
										: 6;
			if (score === 6) continue;
			const spelling = alias && (score === 1 || score === 3) ? alias : key;
			const shown = translated || name.translations[0]?.label;
			const info = [spelling !== key ? key : "", shown]
				.filter(Boolean)
				.join(" · ");
			const label = spelling + (info ? ` — ${info}` : "");
			const equipment = kind !== "character";
			const suffix = after.match(/^[\p{L}\p{N}_'-]*/u)?.[0] ?? "";
			const closing = equipment && after[suffix.length] !== '"' ? '"' : "";
			const value = (equipment && !quote ? '"' : "") + spelling + closing;
			const replace = !value.startsWith(typed) || !!suffix;
			if (!replace && value === typed) continue;
			matches.push({
				score,
				label,
				kind,
				insert: replace ? value : value.slice(typed.length),
				replace: replace
					? { before: typed.length, after: suffix.length }
					: undefined,
			});
		}
		return matches.sort(
			(a, b) => a.score - b.score || a.label.localeCompare(b.label),
		);
	}

	function names(text: string, cursor: number) {
		const before = text.slice(0, cursor);
		const line = before.slice(before.lastIndexOf("\n") + 1);
		const after = text.slice(cursor).split(/\r?\n/, 1)[0];
		if (/#|\/\//.test(line)) return;
		const statement = line.split(/[;{}]/).pop()?.trimStart() ?? "";
		const equip = statement.match(
			/^(\w+)\s+add\s+(weapon|set)\s*=\s*("?)\s*([^";]*)$/i,
		);
		if (equip) {
			const [, actor, type, quote, typed] = equip;
			const kind = type.toLowerCase() === "weapon" ? "weapon" : "artifact";
			return {
				exclusive: true,
				items: lookup(
					kind,
					typed,
					after,
					!!quote,
					undefined,
					kind === "weapon" ? character(actor.toLowerCase())?.class : undefined,
				),
			};
		}
		const clean = text.replace(/#.*|\/\/.*/g, "");
		const team = new Set<string>();
		for (const m of clean.matchAll(/\b(\w+)\s+char\s+[^;]*;/gi)) {
			const c = character(m[1].toLowerCase());
			if (c) team.add(c.key);
		}
		const active = statement.match(/^active\s+([\p{L}\p{N}_'-]*)$/iu);
		const field = statement.match(/(?:^|[\s(!])\.([\p{L}\p{N}_'-]*)$/u);
		const word = statement.match(/^[\p{L}\p{N}_'-]+$/u);
		const typed =
			active?.[1] ??
			field?.[1] ??
			word?.[0] ??
			(statement === "" ? "" : undefined);
		if (typed === undefined) return;
		const rotation = /\bactive\s+\w+\s*;/.test(
			before.replace(/#.*|\/\/.*/g, ""),
		);
		const restrict =
			(active || field || rotation || team.size === 4) && team.size
				? team
				: undefined;
		const items = lookup("character", typed, after, false, restrict);
		return { exclusive: !!field || !!after.trim(), items };
	}
	return Object.assign(names, { character });
}
