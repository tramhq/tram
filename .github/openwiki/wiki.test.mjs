import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtemp, readFile, readdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { basename, dirname, join } from "node:path";
import test from "node:test";
import { publish } from "./wiki.mjs";

test("publish initializes a fresh Git checkout and preserves existing output", async () => {
  const original = process.cwd();
  const fixture = await mkdtemp(join(tmpdir(), "tram-wiki-test-"));
  const git = (...args) => execFileSync("git", args, { encoding: "utf8", timeout: 10000 }).trim();
  try {
    process.chdir(fixture);
    git("init", "-q");
    await writeFile("README.md", "Use tram to start.\n");
    await writeFile("example file.txt", "The default is 3.\n");
    git("add", "README.md", "example file.txt");
    git("-c", "user.email=test@example.invalid", "-c", "user.name=Test", "-c", "commit.gpgsign=false", "commit", "-qm", "fixture");

    const pages = [
      { path: "quickstart.md", title: "Start", purpose: "Start Tram", sources: ["README.md"],
        markdown: "# Start\n\nUse tram to start. See [Defaults](config/defaults.md).",
        claims: [{ statement: "Use tram to start.", evidence: [{ resource: "README.md" }] }] },
      { path: "config/defaults.md", title: "Defaults", purpose: "Read defaults", sources: ["example file.txt"],
        markdown: "# Defaults\n\nThe default is 3.",
        claims: [{ statement: "The default is 3.", evidence: [{ resource: "example file.txt" }] }] },
    ];
    await assert.rejects(publish([{ ...pages[0], sources: ["example file.txt"] }]), /outside planned/);
    await assert.rejects(publish([pages[0], { ...pages[1], path: "../unsafe.md" }]), /path/);
    assert.equal((await readdir(".")).includes("openwiki"), false);
    assert.deepEqual(await publish(pages), { status: "complete" });
    const read = path => readFile(join("openwiki", path), "utf8");
    const metadata = JSON.parse(await read(".last-update.json"));
    assert.equal(metadata.status, "complete");
    assert.equal(metadata.gitHead, git("rev-parse", "HEAD"));
    assert.equal(metadata.model, "host-agent/tram-batch");
    assert.ok(!(await readdir("openwiki")).includes(".run.json"));
    assert.ok((await read("index.md")).includes("(config/)"));
    for (const page of pages) {
      const markdown = await read(page.path);
      assert.ok(markdown.includes(page.markdown));
      assert.ok(markdown.includes("generated:"));
      const index = await read(join(dirname(page.path), "index.md"));
      assert.ok(index.includes(basename(page.path)));
      const sidecar = await read(".claims/" + page.path.replace(/\.md$/, ".json"));
      assert.ok(sidecar.includes(page.claims[0].statement));
      assert.ok(sidecar.includes("repo://" + encodeURIComponent(page.sources[0])));
    }
    const before = await read("quickstart.md");
    await assert.rejects(publish(pages), /Refusing to replace/);
    assert.equal(await read("quickstart.md"), before);
  } finally {
    process.chdir(original);
    await rm(fixture, { recursive: true });
  }
});
