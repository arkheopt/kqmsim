import fs from "node:fs/promises";
import path from "node:path";
import { Workbook, SpreadsheetFile } from "@oai/artifact-tool";

const { target, margin, rows, reference } = JSON.parse(
	await fs.readFile("report.json", "utf8"),
);
const book = Workbook.create();
const names = [
	"Combo Comparison",
	"Top Team 2 (SSC Yae)",
	"Top Team 3 (SSC Mitya)",
	"Top Easy & Medium",
	"Calibration vs OP 33",
	"GCSL Configs",
	"Combos",
	"Top 10 por equipo",
	"Base de combos",
];
const sheets = names.map((n) => book.worksheets.add(n));
const [main, yae, mitya, easy, cal, configs, summary, top, base] = sheets;
const teams = ["yae", "mitya"],
	label = { yae: "SSC Yae", mitya: "SSC Mitya" };
const num = "#,##0.0",
	pct = "0.00%",
	sec = "0.000",
	delta = "+#,##0.0;-#,##0.0;0.0";
const col = (i) => String.fromCharCode(65 + i);
const loc = (s, addr) => s.getRange(addr);
const area = (s, r, c, h, w) => s.getRangeByIndexes(r - 1, c, h, w);
const grid = (s, r, c, a) => {
	if (a.length) area(s, r, c, a.length, a[0].length).values = a;
};
const calc = (s, r, c, a) => {
	if (a.length) area(s, r, c, a.length, a[0].length).formulas = a;
};
const link = (s, a) => "='" + s.name + "'!" + a;
const fmt = (s, r, h, formats) => {
	for (const [k, f] of Object.entries(formats)) {
		let a = area(s, r, k.charCodeAt(0) - 65, h, 1);
		a.setNumberFormat(f);
		a.format.horizontalAlignment = "right";
	}
};
const font = (color, bold = false, size = 10, name = "Calibri") => ({
	name,
	color,
	bold,
	size,
});
const ink = "#0F172A",
	green = "#DFFFEA",
	dark = "#101521",
	mint = "#85E9B6";
function layout(s, widths, h, black = false) {
	s.showGridLines = false;
	const a = area(s, 1, 0, h, widths.length);
	a.format.font = font(
		black ? "#F4FAFF" : ink,
		false,
		10,
		black ? "Questrial" : "Calibri",
	);
	a.format.rowHeight = 18;
	a.format.verticalAlignment = "center";
	a.format.fill = black ? dark : "#FFFFFF";
	widths.forEach((w, i) => (area(s, 1, i, h, 1).format.columnWidth = w));
	s.tabColor = black
		? "#16866A"
		: s === mitya
			? "#7253BB"
			: s === yae
				? "#BC447E"
				: "#315478";
}
function band(s, r, c, w, title, black = false) {
	const a = area(s, r, c, 1, w);
	a.merge();
	a.values = [[title]];
	a.format.font = font(
		r === 2 && !black ? "#475569" : ink,
		r !== 2 || black,
		r === 1 || (black && r === 2) ? 14 : 10,
		black ? "Questrial" : "Calibri",
	);
	a.format.fill = black ? green : "#FFFFFF";
	a.format.rowHeight = r === 1 || (black && r === 2) ? 28 : 21;
	a.format.horizontalAlignment = "left";
	if (r === 2 && !black) {
		a.format.wrapText = true;
		a.format.rowHeight = 32;
	}
}
function header(s, r, c, labels, black = false) {
	const a = area(s, r, c, 1, labels.length);
	a.values = [labels];
	a.format.fill = black ? "#192737" : "#1E293B";
	a.format.font = font(black ? mint : "#FFFFFF", true);
	a.format.wrapText = true;
	a.format.horizontalAlignment = "center";
	a.format.rowHeight = 34;
}
function table(s, title, subtitle, head, widths, n) {
	layout(s, widths, n + 4);
	band(s, 1, 0, Math.min(widths.length, 7), title);
	band(s, 2, 0, Math.min(widths.length, 8), subtitle);
	area(s, 3, 0, 1, 1).format.rowHeight = 9;
	header(s, 4, 0, head);
	s.freezePanes.freezeRows(4);
	for (let i = 1; i < n; i += 2)
		area(s, 5 + i, 0, 1, head.length).format.fill = "#F2F6FA";
}
const center = (s, c, r, h) => {
	if (h > 0) area(s, r, c, h, 1).format.horizontalAlignment = "center";
};
const n = rows.length,
	byMV = (x) => x.yae.MV / x.yae.Time;
rows.sort((a, b) => byMV(b) - byMV(a));
rows.forEach((x, i) => {
	x.id = i + 1;
	x.r = i + 5;
});
const rank = Object.fromEntries(
	teams.map((t) => [t, rows.slice().sort((a, b) => b[t].DPS - a[t].DPS)]),
);
const mvBase = reference.findIndex((x) => x.o.id === 33) + 5;
const windowText =
	(target - margin / 60).toFixed(2) +
	"–" +
	(target + margin / 60).toFixed(2) +
	" s";
function origin(s, c, count) {
	let a = area(s, 5, c, count, 1);
	a.format.fill = "#DCFCE7";
	a.format.font = font("#166534", true);
	a.format.horizontalAlignment = "center";
}
function highlight(s, c, h) {
	const a = area(s, 5, c, h, 1);
	a.conditionalFormats.add("colorScale", {
		colors: ["#FEE2E2", "#FFF7D8", "#A7F3D0"],
		thresholds: [
			{ type: "min" },
			{ type: "percentile", value: 50 },
			{ type: "max" },
		],
	});
}
table(
	cal,
	"Anastasya C6   /   33 controles de referencia",
	"Las columnas históricas son de la hoja C0. Los controles usan las builds C6 actuales con el combo original, sin la E especial. Cambian equipo y talentos.",
	[
		"OP #",
		"Combo original",
		"Yae histórico",
		"Yae C6",
		"Δ Yae",
		"Mitya histórico",
		"Mitya C6",
		"Δ Mitya",
		"Tiempo OP (s)",
		"Tiempo C6 (s)",
		"MV/s OP",
		"MV/s C6",
		"MV SSC C6",
		"GCSL de control",
	],
	[8, 68, 17, 17, 14, 17, 17, 14, 13, 13, 13, 13, 14, 95],
	reference.length,
);
grid(
	cal,
	5,
	0,
	reference.map(({ o, c }) => [
		o.id,
		o.combo,
		o.yae,
		c.yae.DPS,
		null,
		o.mitya,
		c.mitya.DPS,
		null,
		o.time,
		c.yae.Time,
		o.mv,
		null,
		c.yae.MV,
		c.code,
	]),
);
for (const [k, f] of [
	[4, (r) => "=D" + r + "/C" + r + "-1"],
	[7, (r) => "=G" + r + "/F" + r + "-1"],
	[11, (r) => "=M" + r + "/J" + r],
])
	calc(
		cal,
		5,
		k,
		reference.map((_, i) => [f(i + 5)]),
	);
fmt(cal, 5, 33, {
	C: num,
	D: num,
	E: pct,
	F: num,
	G: num,
	H: pct,
	I: sec,
	J: sec,
	K: pct,
	L: pct,
	M: pct,
});
table(
	main,
	"Anastasya C6   /   Comparación de combos SSC",
	"Objetivo " +
		windowText +
		"   |   " +
		n +
		" combos   |   100 semillas por equipo   |   C6 = skill sin parámetro   |   E = unseal   |   Base de MV/s = control 33 con C6",
	[
		"ID por MV/s",
		"Origen",
		"Combo",
		"MV SSC/s",
		"% base",
		"Tiempo (s)",
		"DPS equipo\nSSC Yae",
		"DPS Ana\nYae",
		"Orden Yae",
		"Cargas Yae",
		"DPS equipo\nSSC Mitya",
		"DPS Ana\nMitya",
		"Orden Mitya",
		"Cargas Mitya",
		"Aguante mín.",
		"Margen Q (s)",
		"GCSL estándar",
		"MV SSC",
		"Daño Yae",
		"Daño Ana\nYae",
		"Daño Mitya",
		"Daño Ana\nMitya",
		"Duración Yae (s)",
		"Duración Mitya (s)",
	],
	[
		10, 15, 65, 13, 12, 12, 17, 16, 25, 12, 17, 16, 25, 12, 12, 13, 96, 14, 18,
		18, 18, 18, 14, 14,
	],
	n,
);
grid(
	main,
	5,
	0,
	rows.map((x) => [
		x.id,
		x.origin,
		x.Combo,
		null,
		null,
		x.yae.Time,
		...teams.flatMap((t) => [x[t].DPS, x[t].Ana, x[t].names, x[t].Stacks]),
		Math.min(x.yae.MinStam, x.mitya.MinStam),
		null,
		x.code,
		x.yae.MV,
		...teams.flatMap((t) => [x[t].Damage, x[t].Personal]),
		x.yae.Seconds,
		x.mitya.Seconds,
	]),
);
calc(
	main,
	5,
	3,
	rows.map(({ r }) => [
		"=R" + r + "/F" + r,
		"=D" + r + "/'Calibration vs OP 33'!$L$" + mvBase,
	]),
);
calc(
	main,
	5,
	15,
	rows.map(({ r }) => ["=18-F" + r]),
);
fmt(main, 5, n, {
	D: pct,
	E: pct,
	F: sec,
	G: num,
	H: num,
	J: "0.00",
	K: num,
	L: num,
	N: "0.00",
	O: "0.0",
	P: sec,
	R: pct,
	S: num,
	T: num,
	U: num,
	V: num,
	W: sec,
	X: sec,
});
origin(main, 1, n);
highlight(main, 6, n);
highlight(main, 10, n);
const cols = { yae: ["G", "H", "I", "J"], mitya: ["K", "L", "M", "N"] };
function mainRef(x, c) {
	return link(main, c + x.r);
}
const best = (t) => (t === "yae" ? "D" : "G");
for (const [ti, t] of teams.entries()) {
	const s = sheets[ti + 1],
		a = rank[t],
		k = cols[t],
		b = best(t);
	table(
		s,
		label[t] + "   /   Anastasya C6",
		"Anastasya, Odette, Danica y " +
			(ti ? "Mitya" : "Yae") +
			". Orden por DPS sin espera final. La diferencia se mide frente al mejor control C6 de los 33 originales.",
		[
			"Puesto",
			"Origen",
			"Combo",
			"DPS equipo",
			"Δ mejor control",
			"DPS Ana",
			"Aporte Ana",
			"Orden de desbloqueo",
			"Cargas Polestar",
			"Espera (f)",
			"DPS con espera",
			"MV SSC/s",
			"Tiempo (s)",
			"Aguante mín.",
			"Dash",
			"Walk",
			"Práctico",
			"GCSL del combo",
			"ID",
			"DPS Ana con espera",
			"Desv. DPS",
		],
		[
			9, 15, 65, 17, 17, 17, 12, 25, 12, 11, 17, 13, 12, 12, 9, 9, 12, 95, 9,
			16, 14,
		],
		n,
	);
	grid(
		s,
		5,
		0,
		a.map((x, i) => [
			i + 1,
			null,
			null,
			null,
			null,
			null,
			null,
			null,
			null,
			x[t].Wait,
			x[t].WaitDPS,
			null,
			null,
			null,
			x.d,
			x.w,
			x[t].MinStam >= 0 && x[t].Time <= 18 ? "Sí" : "No",
			x[t].Code,
			x.id,
			x[t].WaitAna,
			x[t].SD,
		]),
	);
	calc(
		s,
		5,
		1,
		a.map((x, i) => [
			mainRef(x, "B"),
			mainRef(x, "C"),
			mainRef(x, k[0]),
			"=D" +
				(5 + i) +
				"-MAX('Calibration vs OP 33'!$" +
				b +
				"$5:$" +
				b +
				"$37)",
			mainRef(x, k[1]),
			"=F" + (i + 5) + "/D" + (i + 5),
			mainRef(x, k[2]),
			mainRef(x, k[3]),
		]),
	);
	calc(
		s,
		5,
		11,
		a.map((x) => ["D", "F", "O"].map((c) => mainRef(x, c))),
	);
	fmt(s, 5, n, {
		D: num,
		E: delta,
		F: num,
		G: pct,
		I: "0.00",
		K: num,
		L: pct,
		M: sec,
		N: "0.0",
		T: num,
		U: num,
	});
	origin(s, 1, n);
	highlight(s, 3, n);
}
const light = teams.flatMap((t) =>
	rank[t]
		.filter((x) => x.type !== "Hard")
		.slice(0, 30)
		.map((x, i) => ({ t, x, i })),
);
table(
	easy,
	"Combos de dificultad fácil y media",
	"Fácil sin N1D ni N3W y hasta 3 tipos de bloque. Media con hasta 2 N1D, 1 N3W y 4 tipos. Se excluyen la Q, el bloque C6 y el remate al contar los tipos.",
	[
		"Equipo",
		"Puesto",
		"Origen",
		"Dificultad",
		"Combo",
		"DPS equipo",
		"DPS Ana",
		"Orden",
		"MV SSC/s",
		"Tiempo (s)",
		"Aguante mín.",
		"Dash",
		"Walk",
		"GCSL del combo",
	],
	[14, 9, 14, 14, 66, 17, 17, 25, 12, 12, 12, 8, 8, 96],
	light.length,
);
grid(
	easy,
	5,
	0,
	light.map(({ t, x, i }) => [
		label[t],
		i + 1,
		x.origin,
		x.type === "Easy" ? "Fácil" : "Media",
		null,
		null,
		null,
		null,
		null,
		null,
		null,
		x.d,
		x.w,
		x[t].Code,
	]),
);
calc(
	easy,
	5,
	4,
	light.map(({ t, x }) =>
		["C", ...cols[t].slice(0, 3), "D", "F", "O"].map((c) => mainRef(x, c)),
	),
);
if (light.length)
	fmt(easy, 5, light.length, { F: num, G: num, I: pct, J: sec, K: "0.0" });
const cfg = teams.flatMap((t) =>
	rank[t].slice(0, 10).map((x, i) => ({ x, t, i })),
);
table(
	configs,
	"GCSL   /   Top 10 por equipo",
	"Copia la columna H de la fila elegida. La espera se aplica al final de las seis rotaciones.",
	[
		"Equipo",
		"Puesto",
		"Origen",
		"DPS sin espera",
		"Orden",
		"Espera (f)",
		"Combo",
		"GCSL completo",
		"DPS con espera",
	],
	[14, 10, 15, 17, 25, 12, 65, 156, 17],
	cfg.length,
);
grid(
	configs,
	5,
	0,
	cfg.map(({ x, t, i }) => [
		label[t],
		i + 1,
		x.origin,
		x[t].DPS,
		x[t].names,
		x[t].Wait,
		x.Combo,
		x[t].gcsl,
		x[t].WaitDPS,
	]),
);
fmt(configs, 5, cfg.length, { D: num, I: num });
area(configs, 5, 7, cfg.length, 1).format.font = font(
	ink,
	false,
	8,
	"Consolas",
);
area(configs, 5, 7, cfg.length, 1).format.wrapText = true;
area(configs, 5, 0, cfg.length, 9).format.rowHeight = 402;
area(configs, 5, 0, cfg.length, 9).format.verticalAlignment = "top";
for (const [s, k, h] of [
	[main, 16, n],
	[yae, 17, n],
	[mitya, 17, n],
	[easy, 13, light.length],
	[cal, 13, reference.length],
]) {
	if (!h) continue;
	const a = area(s, 5, k, h, 1);
	a.format.wrapText = true;
	a.format.font = font(ink, false, 8, "Consolas");
	a.format.rowHeight = 42;
	a.format.columnWidth = 116;
}

function unique(a, k) {
	const keys = new Set();
	return a.filter((x) => {
		if (keys.has(x[k])) return false;
		keys.add(x[k]);
		return true;
	});
}
const filtered = Object.fromEntries(
	teams.map((t) => [t, unique(rank[t], "signature")]),
);
const varied = Object.fromEntries(
	teams.map((t) => [t, unique(filtered[t], "cluster")]),
);
const picks = (t) =>
	[
		...varied[t],
		...filtered[t].filter((x) => !varied[t].includes(x)),
		...rank[t].filter((x) => !filtered[t].includes(x)),
	].slice(0, 10);
layout(
	base,
	[8, 69, 16, 11, 13, 13, 13, 16, 16, 28, 25, 14, 14, 16, 16, 68, 24],
	n + 1,
);
header(base, 1, 0, [
	"ID",
	"Combo limpio",
	"Dificultad",
	"Cancels",
	"Elementales",
	"Tiempo (s)",
	"MV SSC/s",
	"SSC Yae",
	"SSC Mitya",
	"Inicio cuatro acciones",
	"Final tres acciones",
	"Yae ID",
	"Mitya ID",
	"Yae variado",
	"Mitya variado",
	"Firma de acciones",
	"Grupo del top variado",
]);
base.freezePanes.freezeRows(1);
grid(
	base,
	2,
	0,
	rows.map((x, i) => [
		x.id,
		x.Combo,
		x.style,
		x.cancels,
		x.elements,
		null,
		null,
		null,
		null,
		x.start,
		x.end,
		...teams.map((t) => filtered[t][i]?.id ?? null),
		...teams.map((t) => varied[t][i]?.id ?? null),
		x.signature,
		x.cluster,
	]),
);
calc(
	base,
	2,
	5,
	rows.map((x) => ["F", "D", "G", "K"].map((c) => mainRef(x, c))),
);
fmt(base, 2, n, { F: sec, G: pct, H: num, I: num });
layout(top, [3, 10, 9, 68, 11, 14, 14, 17, 12, 13], 58, true);
band(top, 2, 1, 9, "Top 10   /   Anastasya C6", true);
for (let k = 0; k < 2; k++) {
	const r = 3 + k * 27;
	band(
		top,
		r,
		1,
		9,
		k
			? "Los diez mejores por DPS"
			: "Top variado por cancelaciones, desbloqueos y momento de la Q",
		true,
	);
	for (const [i, t] of teams.entries()) {
		const start = r + 1 + i * 13;
		band(top, start, 1, 9, label[t], true);
		header(
			top,
			start + 1,
			1,
			[
				"Puesto",
				"ID",
				"Combo limpio",
				"Cancels",
				"Elementales",
				"Tiempo (s)",
				"DPS equipo",
				"Pérdida",
				"Puesto global",
			],
			true,
		);
		const arr = k ? rank[t].slice(0, 10) : picks(t);
		grid(
			top,
			start + 2,
			1,
			arr.map((x, j) => [
				j + 1,
				x.id,
				x.Combo,
				x.cancels,
				x.elements,
				null,
				null,
				null,
				rank[t].indexOf(x) + 1,
			]),
		);
		calc(
			top,
			start + 2,
			6,
			arr.map((x, j) => [
				mainRef(x, "F"),
				mainRef(x, cols[t][0]),
				"=1-H" + (start + 2 + j) + "/'" + names[1 + i] + "'!$D$5",
			]),
		);
		fmt(top, start + 2, arr.length, { G: sec, H: num, I: pct });
		area(top, start + 2, 7, arr.length, 1).format.font = font(mint, true);
	}
}
const mean = (a, f) => a.reduce((p, x) => p + f(x), 0) / a.length;
function groups(t, k) {
	const d = new Map();
	for (const x of rank[t]) {
		if (!d.has(x[k])) d.set(x[k], []);
		d.get(x[k]).push(x[t].DPS);
	}
	return [...d].map(([key, ds]) => [key, ds[0], mean(ds, (z) => z), ds.length]);
}
const bot = 13 + groups("yae", "start").length,
	details = bot + 3 + groups("yae", "end").length;
layout(
	summary,
	[3, 30, 16, 17, 14, 29, 17, 17, 14, 16, 25],
	details + 10,
	true,
);
band(summary, 2, 1, 10, "Anastasya C6   /   " + windowText, true);
band(summary, 4, 1, 10, "Tiempo según equipo", true);
header(
	summary,
	5,
	1,
	[
		"Equipo",
		"Mejor ID",
		"DPS máx.",
		"Mejor (s)",
		"Inicio",
		"Mín. top 5 (s)",
		"Máx. top 5 (s)",
		"Media top 5 (s)",
		"MV/s top 5",
		"Final",
	],
	true,
);
grid(
	summary,
	6,
	1,
	teams.map((t) => [
		label[t],
		rank[t][0].id,
		null,
		null,
		rank[t][0].start,
		null,
		null,
		null,
		null,
		rank[t][0].end,
	]),
);
for (const [i, t] of teams.entries()) {
	const a = rank[t][0],
		tab = "'" + names[1 + i] + "'!";
	calc(summary, 6 + i, 3, [[mainRef(a, cols[t][0]), mainRef(a, "F")]]);
	calc(summary, 6 + i, 6, [
		["MIN", "MAX", "AVERAGE", "AVERAGE"].map(
			(f, j) => "=" + f + "(" + tab + (j === 3 ? "L5:L9" : "M5:M9") + ")",
		),
	]);
}
fmt(summary, 6, 2, { D: num, E: sec, G: sec, H: sec, I: sec, J: pct });
for (const [r, key, title] of [
	[9, "start", "Inicios"],
	[bot, "end", "Finales"],
]) {
	band(summary, r, 1, 10, title, true);
	for (const [i, t] of teams.entries()) {
		const arr = groups(t, key);
		header(
			summary,
			r + 1,
			1 + i * 4,
			[label[t], "DPS máx.", "DPS medio", "Combos"],
			true,
		);
		grid(summary, r + 2, 1 + i * 4, arr);
		fmt(
			summary,
			r + 2,
			arr.length,
			i ? { G: num, H: num } : { C: num, D: num },
		);
		area(summary, r + 2, 2 + i * 4, arr.length, 1).format.font = font(
			mint,
			true,
		);
	}
}
band(summary, details, 1, 10, "Cómo leer los resultados", true);
const notes = [
	"hE activa Honor. C6 usa skill sin parámetros. E desbloquea un compañero. N3C6 encadena tres ataques y la elemental especial.",
	"Tiempo de Ana desde hE hasta el cambio de personaje. MV SSC/s suma los multiplicadores de los golpes directos SSC de Ana y los divide por ese tiempo.",
	"El tiempo, los multiplicadores y las cargas se miden en las cinco rotaciones con cambio de personaje. El DPS y el daño abarcan las seis.",
	"Las cargas son la media de Polestar en los impactos SSC de Ana. El margen de Q es 18 s menos el tiempo del combo.",
	"Cada orden se probó con ocho semillas. El orden elegido se simuló con 100. Los rankings usan el DPS sin espera final.",
	"Auto-Wait evalúa de 0 a 90 frames al terminar el sexto ciclo. El GCSL del top 10 incluye la espera si mejora el DPS medio.",
	"Los controles conservan la secuencia original en C6, sin la E especial. Los casos 27 y 29 comparten acciones. La hoja histórica es de C0.",
	"La comparativa histórica usa los datos de Calibration vs OP 33 de la referencia. El daño indicado en Combo Comparison es el total medio de seis ciclos.",
	"El top variado prioriza una secuencia por grupo, después firmas distintas y finalmente DPS. Los IDs corresponden a la clasificación por MV/s.",
];
notes.forEach((v, i) => {
	const a = area(summary, details + i + 1, 1, 1, 10);
	a.merge();
	a.values = [[v]];
	a.format.wrapText = true;
	a.format.rowHeight = 28;
});
for (const [s, cols] of [
	[main, [0, 8, 12]],
	[yae, [0, 7, 14, 15, 16, 18]],
	[mitya, [0, 7, 14, 15, 16, 18]],
	[easy, [1, 2, 3, 7, 11, 12]],
	[configs, [1, 2, 4, 5]],
	[cal, [0]],
]) {
	for (const k of cols)
		center(
			s,
			k,
			5,
			s === configs
				? cfg.length
				: s === cal
					? 33
					: s === easy
						? light.length
						: n,
		);
}
for (const k of [0, 3, 4]) center(base, k, 2, n);
for (const k of [1, 2, 4, 5, 9]) center(top, k, 5, 52);
for (const k of [2, 5, 10]) center(summary, k, 6, 2);
for (const k of [4, 8]) center(summary, k, 11, details - 11);
book.recalculate();
const check = await book.inspect({
	kind: "table",
	range: "Combo Comparison!A4:K6",
	include: "values,formulas",
	tableMaxRows: 3,
	tableMaxCols: 11,
	maxChars: 600,
});
console.log(check.ndjson);
const file = process.argv[2];
await fs.mkdir(path.dirname(file), { recursive: true });
const exportFile = await SpreadsheetFile.exportXlsx(book);
await exportFile.save(file);
for (const [i, s] of sheets.entries()) {
	const range = [
		"A1:N9",
		"A1:L9",
		"A1:L9",
		"A1:H9",
		"A1:H8",
		"G1:I5",
		"B2:K14",
		"B2:J15",
		"A1:I6",
	][i];
	const img = await book.render({
		sheetName: s.name,
		range,
		scale: 0.8,
		format: "png",
	});
	await fs.writeFile(
		"sheet" + i + ".png",
		new Uint8Array(await img.arrayBuffer()),
	);
}
console.log(file);
