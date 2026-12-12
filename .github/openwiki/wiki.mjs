import { lstat, mkdir, readFile, realpath, writeFile } from "node:fs/promises";
import { dirname, isAbsolute, join } from "node:path";
import { pathToFileURL } from "node:url";

// OpenWiki 0.9.0's host protocol is internal. Check the pin before importing it.
async function loadOpenWiki() {
  const dir = process.env.OPENWIKI_DIR;
  if (!dir || !isAbsolute(dir)) throw new Error("Set OPENWIKI_DIR to the absolute OpenWiki package directory");
  const pkg = JSON.parse(await readFile(join(dir, "package.json"), "utf8"));
  if (pkg.name !== "openwiki" || pkg.version !== "0.9.0") throw new Error("Expected openwiki@0.9.0");
  const load = path => import(pathToFileURL(join(dir, "dist", path)).href);
  const { HostSessionManager } = await load("integrations/core/session-manager.js");
  const { resolveRepositoryRoot } = await load("integrations/core/repository-root.js");
  const { formatRepositoryEvidenceResource } = await load("claims/evidence/repository/resource.js");
  const { PlanPageInput, ProposedPageClaimInput } = await load("integrations/core/protocol.js");
  const { createRepositoryPlan } = await load("generation/page-jobs.js");
  return { HostSessionManager, resolveRepositoryRoot, formatRepositoryEvidenceResource,
    PlanPageInput, ProposedPageClaimInput, createRepositoryPlan };
}

function preparePage({ path, title, purpose, sources, markdown, claims }, wiki) {
  if (!Array.isArray(sources) || !sources.length || !Array.isArray(claims) || !claims.length ||
      typeof markdown !== "string" || !markdown.trim() || markdown.trimStart().startsWith("---")) {
    throw new Error(`Expected sources, claims and Markdown without front matter for ${path}`);
  }
  const plan = wiki.PlanPageInput.parse({ path, title, purpose, seedPaths: sources });
  const resources = new Map(plan.seedPaths.map(file => [file, wiki.formatRepositoryEvidenceResource({ path: file })]));
  const proposed = claims.map(input => {
    const claim = wiki.ProposedPageClaimInput.parse(input);
    if (claim.id) throw new Error("OpenWiki assigns IDs to new claims");
    const evidence = claim.evidence.map(({ resource }) => {
      if (!resources.has(resource)) throw new Error(`Evidence outside planned sources for ${path}`);
      return { resource: resources.get(resource) };
    });
    return { statement: claim.statement, evidence };
  });
  const content = [
    "---",
    "type: " + (plan.path === "quickstart.md" ? "Guide" : "Reference"),
    "title: " + JSON.stringify(plan.title),
    "description: " + JSON.stringify(plan.purpose),
    "---", "", markdown.trim(), "",
  ].join("\n");
  return { plan, content, claims: proposed };
}

// Fresh checkouts only. The native init operation replaces an existing wiki.
export async function publish(pages) {
  const wiki = await loadOpenWiki();
  const root = await wiki.resolveRepositoryRoot(process.cwd());
  if (root !== await realpath(process.cwd())) throw new Error("Run from the Git checkout root");
  const prepared = pages.map(page => preparePage(page, wiki));
  const plan = prepared.map(page => page.plan);
  const byPath = new Map(prepared.map(page => ["/openwiki/" + page.plan.path, page]));
  const canonical = wiki.createRepositoryPlan("init", { pages: plan }, []);
  if (canonical.pages.some(page => !byPath.has(page.path))) throw new Error("Expected wiki-relative page paths");

  if (await lstat(join(root, "openwiki")).catch(error => {
    if (error.code !== "ENOENT") throw error;
  })) throw new Error("Refusing to replace existing openwiki/");

  const session = wiki.HostSessionManager.create({ host: "tram-batch" });
  const { runId } = await session.begin({ root, mode: "init", language: "en" });
  await session.submitPlan({ runId, pages: plan });
  for (;;) {
    const { status, job } = await session.nextPage({ runId });
    if (status === "complete") break;
    const page = byPath.get(job.path);
    if (!page || job.existing) throw new Error("Unexpected OpenWiki page job");
    const file = join(root, "openwiki", page.plan.path);
    await mkdir(dirname(file), { recursive: true });
    await writeFile(file, page.content, { flag: "wx" });
    await session.submitPage({ runId, jobId: job.id, claims: page.claims });
  }
  const result = await session.finish({ runId });
  if (result.status !== "complete" || result.sourceChanged) throw new Error("OpenWiki did not finish on a stable source tree");
  return result;
}
