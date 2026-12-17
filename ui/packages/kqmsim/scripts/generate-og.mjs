import { mkdir, readFile, writeFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { Resvg } from "@resvg/resvg-js";
import satori from "satori";

const require = createRequire(import.meta.url);
const publicDir = new URL("../public/", import.meta.url);
const font = await readFile(
	require.resolve("@fontsource/inter/files/inter-latin-600-normal.woff"),
);
const box = (style, children) => ({
	type: "div",
	props: { style: { display: "flex", ...style }, children },
});

// Add a card here to reuse the same layout and export settings.
const cards = [
	{
		name: "site",
		label: "GENSHIN IMPACT COMBAT SIMULATOR",
		title: "Build. Simulate.\nUnderstand.",
		description: "Explore team damage, rotations, and results.",
	},
	{
		name: "share",
		label: "SHARED SIMULATION",
		title: "Every rotation.\nEvery result.",
		description: "Open this simulation and explore the details.",
	},
];
await mkdir(new URL("og/", publicDir), { recursive: true });
for (const card of cards) {
	const svg = await satori(
		box(
			{
				width: "100%",
				height: "100%",
				background: "#091221",
				color: "#ffffff",
				fontFamily: "Inter",
				padding: "54px 64px",
				flexDirection: "column",
				position: "relative",
			},
			[
				box(
					{
						position: "absolute",
						right: -100,
						top: -160,
						width: 650,
						height: 900,
						border: "1px solid #405d78",
						borderRadius: 320,
						transform: "rotate(28deg)",
						background: "linear-gradient(135deg, #103c46, #091221)",
					},
					[],
				),
				box({ fontSize: 38 }, "Arkhe Sim"),
				box(
					{ marginTop: 48, fontSize: 17, letterSpacing: 4, color: "#46e3cd" },
					card.label,
				),
				box(
					{
						marginTop: 20,
						fontSize: 76,
						lineHeight: 1.05,
						whiteSpace: "pre",
						letterSpacing: -3,
					},
					card.title,
				),
				box(
					{ marginTop: 24, fontSize: 24, color: "#c0d3e8" },
					card.description,
				),
				box(
					{
						marginTop: "auto",
						justifyContent: "space-between",
						alignItems: "center",
						borderTop: "1px solid #405d78",
						paddingTop: 22,
						fontSize: 18,
					},
					[
						box({ color: "#46e3cd" }, "THEORYCRAFTING IN ACTION"),
						box({}, "Arkhe Sim"),
					],
				),
			],
		),
		{
			width: 1200,
			height: 630,
			fonts: [{ name: "Inter", data: font, weight: 600, style: "normal" }],
		},
	);
	await writeFile(
		new URL(`og/${card.name}.png`, publicDir),
		new Resvg(svg).render().asPng(),
	);
}
console.log("Generated Arkhe Sim social images (1200 × 630).");
