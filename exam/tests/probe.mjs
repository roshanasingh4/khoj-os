// `node probe.mjs URL...`: prints one line per URL, "ok URL" or "blocked URL CODE". Run as the student.
const out = [];
for (const u of process.argv.slice(2)) {
  try {
    const r = await fetch(u, { signal: AbortSignal.timeout(4000) });
    await r.text();
    // The lockdown answers plain web requests to other sites with the exam's "closed" page.
    if (r.headers.get('x-khoj-exam') === 'closed') out.push(`blocked ${u} closed-page`);
    else out.push(`ok ${u}`);
  } catch (e) {
    out.push(`blocked ${u} ${e.cause?.code || e.name}`);
  }
}
console.log(out.join('\n'));
