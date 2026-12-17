import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import test from "node:test";

function fixture(t) {
	const dir = mkdtempSync(join(tmpdir(), "engine-test-"));
	t.after(() => rmSync(dir, { recursive: true, force: true, maxRetries: 3 }));
	const local = join(dir, "local");
	const source = join(dir, "upstream");
	const git = (cwd, ...args) => execFileSync("git", args, {
		cwd, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"],
	}).trim();
	const write = (repo, path, text) => {
		mkdirSync(dirname(join(repo, path)), { recursive: true });
		writeFileSync(join(repo, path), text);
	};
	const read = path => readFileSync(join(local, path), "utf8").replaceAll("\r\n", "\n");
	function commit(repo) {
		git(repo, "add", "-A");
		git(repo, "commit", "-qm", "fixture");
		return git(repo, "rev-parse", "HEAD");
	}
	function setup(repo) {
		git(repo, "config", "user.email", "test@example.org");
		git(repo, "config", "user.name", "Test");
		git(repo, "config", "core.autocrlf", "false");
	}
	git(dir, "init", "-b", "develop", source);
	setup(source);
	write(source, "pkg/core/sim.go", "one\n2\n3\n4\n5\nsix\n");
	write(source, "internal/characters/a/data.go", "original\n");
	write(source, "ui/index.html", "our UI\n");
	write(source, "pkg/old.go", "old\n");
	const base = commit(source);
	git(dir, "clone", "-c", "core.autocrlf=false", source, local);
	setup(local);
	mkdirSync(join(local, "scripts"));
	copyFileSync(new URL("./sync-sim.mjs", import.meta.url), join(local, "scripts/sync-sim.mjs"));
	const config = JSON.parse(readFileSync(new URL("../sync-config.json", import.meta.url)));
	config.upstream = source;
	const configure = preserve => write(local, "sync-config.json", JSON.stringify({ ...config, preserve }));
	configure([]);
	write(local, "sync-state.json", JSON.stringify({ lastSynced: base, deferred: {} }));
	commit(local);
	function sync(arg, status = 0) {
		const result = spawnSync(process.execPath, ["scripts/sync-sim.mjs", ...(arg ? [arg] : [])], {
			cwd: local, encoding: "utf8",
		});
		const log = result.stdout + result.stderr;
		assert.equal(result.status, status, log);
		return log;
	}
	return { local, source, base, commit, read, write, configure, sync, git: (...args) => git(local, ...args) };
}

test("merges independent edits, excludes UI, honors file and directory holds, catches up on release", t => {
	const { local, source, base, commit, read, write, configure, sync, git } = fixture(t);
	configure(["internal/characters/a/", "pkg/old.go"]);
	write(local, "pkg/core/sim.go", "ours\n2\n3\n4\n5\nsix\n");
	const head = commit(local);
	write(source, "pkg/core/sim.go", "one\n2\n3\n4\n5\ntheirs\n");
	write(source, "ui/index.html", "other UI");
	write(source, "scripts/new.mjs", "external");
	write(source, "internal/characters/a/data.go", "incoming\n");
	write(source, "internal/characters/newchar/config.yml", "name: newchar\n");
	write(source, "internal/characters/a/extra.go", "extra\n");
	rmSync(join(source, "pkg/old.go"));
	const tip = commit(source);
	assert.match(sync("--check"), /Review UI names.*newchar/);
	assert.equal(git("rev-parse", "HEAD"), head);
	assert.equal(git("status", "--porcelain"), "");
	sync();
	assert.match(git("branch", "--show-current"), /^sync-sim\//);
	assert.equal(git("rev-parse", "develop"), head);
	assert.equal(read("pkg/core/sim.go"), "ours\n2\n3\n4\n5\ntheirs\n");
	assert.equal(read("ui/index.html"), "our UI\n");
	assert(!existsSync(join(local, "scripts/new.mjs")));
	assert.equal(read("internal/characters/a/data.go"), "original\n");
	assert(!existsSync(join(local, "internal/characters/a/extra.go")));
	assert.equal(read("pkg/old.go"), "old\n");
	assert.equal(JSON.parse(read("sync-state.json")).lastSynced, tip);
	assert.equal(JSON.parse(read("sync-state.json")).deferred["pkg/old.go"], base);
	assert.match(sync(), /No pending/);
	configure([]);
	commit(local);
	sync();
	assert.equal(read("internal/characters/a/data.go"), "incoming\n");
	assert.equal(read("internal/characters/a/extra.go"), "extra\n");
	assert(!existsSync(join(local, "pkg/old.go")));
	assert.deepEqual(JSON.parse(read("sync-state.json")).deferred, {});
	assert.equal(git("status", "--porcelain"), "");
});

test("conflicts stay on the review branch and block the build", t => {
	const { local, source, commit, read, write, sync, git } = fixture(t);
	write(local, "pkg/old.go", "ours\n");
	const head = commit(local);
	write(source, "pkg/old.go", "theirs\n");
	commit(source);
	assert.match(sync("--check", 1), /pkg\/old.go/);
	assert.equal(git("status", "--porcelain"), "");
	assert.doesNotMatch(sync("--build", 1), /Testing engine/);
	assert.equal(git("rev-parse", "develop"), head);
	assert.equal(git("diff", "--name-only", "--diff-filter=U"), "pkg/old.go");
	assert.match(read("pkg/old.go"), /<<<<<<< HEAD/);
});

test("rejects uncommitted edits and invalid protection rules", t => {
	const { local, configure, sync, git } = fixture(t);
	configure(["pkg/core/"]);
	assert.match(sync(null, 1), /clean branch/);
	configure(["pkg/../ui/"]);
	assert.match(sync("--check", 1), /Invalid engine path/);
	assert.equal(git("branch", "--show-current"), "develop");
	assert(existsSync(join(local, "sync-state.json")));
});

test("--build tests native Go before packaging real WASM on a review branch", { timeout: 180000 }, t => {
	const { local, source, commit, read, write, sync, git } = fixture(t);
	const app = "ui/packages/kqmsim/";
	const builder = app + "scripts/build-wasm.mjs";
	write(local, builder, readFileSync(new URL("../" + builder, import.meta.url)));
	write(local, app + "public/wasm_exec.js", "");
	write(local, "go.mod", "module example.org/fixture\n\ngo 1.25.0\n");
	write(local, "cmd/wasm/main.go", "package main\nfunc main() {}\n");
	write(local, "pkg/old.go", "package pkg\n");
	write(local, "pkg/core/sim.go", "package core\n");
	for (const path of ["internal/characters/a", "internal/artifacts", "internal/weapons",
		"internal/tests", "pkg/gcs", "pkg/simulation", "pkg/reactable"]) {
		write(local, path + "/data.go", "package sim\n");
	}
	write(local, "internal/tests/native_test.go",
		'package sim\nimport "testing"\nfunc TestEngine(t *testing.T) {}\n');
	const head = commit(local);
	write(source, "cmd/wasm/new.go", "package main\nconst updated = true\n");
	commit(source);
	assert.match(sync("--build"), /Building WASM/);
	assert.equal(git("rev-parse", "develop"), head);
	assert.equal(git("rev-parse", "HEAD~~"), head);
	assert.equal(git("status", "--porcelain"), "");
	assert.match(read(app + "public/wasm_exec.js"), /Go/);
	assert(WebAssembly.validate(readFileSync(join(local, app + "public/main.wasm"))));
});
