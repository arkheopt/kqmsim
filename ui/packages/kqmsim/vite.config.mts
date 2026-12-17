import { createHash } from "node:crypto";
import { existsSync, readFileSync } from "node:fs";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const host = process.env.VERCEL_PROJECT_PRODUCTION_URL || process.env.VERCEL_URL;
process.env.VITE_SITE_ORIGIN = host ? `https://${host}` : "";

export default defineConfig(({ command }) => {
	if (command === "build" && !existsSync("public/main.wasm")) {
		throw new Error("Missing main.wasm. Run node scripts/build-wasm.mjs first.");
	}
	// Share the download between workers and invalidate it when the engine changes.
	const version = command === "build"
		? createHash("sha256").update(readFileSync("public/main.wasm")).digest("hex").slice(0, 16)
		: "dev";
	return {
		define: { "import.meta.env.VITE_WASM_URL": JSON.stringify(`/main.wasm?v=${version}`) },
		plugins: [
			tailwindcss(),
			react(),
			{
				name: "simulator-locales",
				enforce: "pre",
				transform(source, id) {
					if (!/\/localization\/src\/locales\/[A-Za-z]+\.json$/.test(id)) return;
					// Exclude the database landing page and guide tag from this app only.
					const locale = JSON.parse(source);
					if (!locale.db) return;
					delete locale.db.home;
					delete locale.db.DB_TAG_KQM_GUIDE;
					return JSON.stringify(locale);
				},
			},
		],
		resolve: { tsconfigPaths: true },
		server: {
			proxy: {
				"/api/assets": { target: "https://gcsim.app", changeOrigin: true },
			},
		},
	};
});
