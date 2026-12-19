import aliases from "../../data/src/character-aliases.dm.json";
import type { model } from "@gcsim/types";

export type Choice =
	| { kind: "weapon"; key: string; refine: number }
	| { kind: "artifact"; key: string; second?: string };

export function equip(
	config: string,
	character: model.Character,
	item: Choice,
) {
	const name = character.name!;
	const names = [name, ...(aliases[name as keyof typeof aliases] ?? [])];
	const weapon = character.weapon;
	const equipment =
		item.kind === "weapon"
			? name +
				' add weapon="' +
				item.key +
				'" refine=' +
				item.refine +
				" lvl=" +
				(weapon?.level || 90) +
				"/" +
				(weapon?.max_level || 90) +
				";"
			: (item.second ? [item.key, item.second] : [item.key])
					.map(
						(key, _, sets) =>
							`${name} add set="${key}" count=${4 / sets.length};`,
					)
					.join("\n");
	let inserted = false;
	let declarationEnd = -1;
	const rewritten = config.replace(
		/#[^\n]*|"(?:\\.|[^"\\])*"|(\w+)\s+(char\b|add\s+(?:weapon|set)\s*=)[^;#]*;/gi,
		(line, owner: string | undefined, field: string, offset: number) => {
			if (!owner || !names.includes(owner.toLowerCase())) return line;
			if (field.toLowerCase() === "char") {
				declarationEnd = offset + line.length;
				return line;
			}
			if (/weapon/i.test(field) !== (item.kind === "weapon")) return line;
			if (inserted) return "";
			inserted = true;
			return equipment;
		},
	);
	if (inserted) return rewritten;
	if (declarationEnd < 0)
		throw new Error(`Could not locate the character declaration for ${name}.`);
	return (
		config.slice(0, declarationEnd) +
		"\n" +
		equipment +
		config.slice(declarationEnd)
	);
}
