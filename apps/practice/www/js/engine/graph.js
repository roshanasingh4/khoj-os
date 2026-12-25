// The skill graph: skills with prerequisite edges (a DAG), loaded from data/skills.json (made from skills/*.json).
// Each skill gets a difficulty b on a "level" scale: Class g skills sit in [g-1, g), ordered by depth in the graph,
// so a student at level 3.4 has finished Class 3 and is part-way through Class 4.

/**
 * Build the graph. data = { strands: [{ id, name, home, skills: [...] }] }. Throws on unknown prerequisites or cycles.
 */
export function buildGraph(data) {
  const strands = data.strands.map(s => ({ id: s.id, name: s.name, home: s.home }));
  const skills = [], byId = new Map();
  for (const s of data.strands) {
    for (const k of s.skills) {
      if (byId.has(k.id)) throw new Error(`duplicate skill ${k.id}`);
      const sk = { ...k, strand: s.id, prereqs: k.prereqs ?? [] };
      skills.push(sk); byId.set(k.id, sk);
    }
  }
  for (const s of skills) {
    for (const p of s.prereqs) {
      if (!byId.has(p)) throw new Error(`skill ${s.id}: unknown prerequisite ${p}`);
      if (byId.get(p).grade > s.grade) throw new Error(`skill ${s.id}: prerequisite ${p} is in a later class`);
    }
  }
  // Topological order (Kahn), stable in file order.
  const indeg = new Map(skills.map(s => [s.id, s.prereqs.length]));
  const children = new Map(skills.map(s => [s.id, []]));
  for (const s of skills) for (const p of s.prereqs) children.get(p).push(s.id);
  const order = [], depth = new Map();
  const queue = skills.filter(s => !s.prereqs.length).map(s => s.id);
  while (queue.length) {
    const id = queue.shift();
    order.push(id);
    const s = byId.get(id);
    depth.set(id, s.prereqs.length ? Math.max(...s.prereqs.map(p => depth.get(p))) + 1 : 0);
    for (const c of children.get(id)) {
      indeg.set(c, indeg.get(c) - 1);
      if (indeg.get(c) === 0) queue.push(c);
    }
  }
  if (order.length !== skills.length) throw new Error('the skill graph has a cycle');
  // Difficulty: within each class, sort by (depth, topological position) and spread over [g-1, g).
  for (let g = 1; g <= 12; g++) {
    const inG = skills.filter(s => s.grade === g).sort((a, b) => (depth.get(a.id) - depth.get(b.id)) || (order.indexOf(a.id) - order.indexOf(b.id)));
    inG.forEach((s, i) => { s.b = s.b ?? (g - 1 + (i + 0.5) / inG.length); });
  }
  const ancestorsCache = new Map(), descendantsCache = new Map();
  const ancestors = id => {
    if (ancestorsCache.has(id)) return ancestorsCache.get(id);
    const out = new Set();
    for (const p of byId.get(id).prereqs) { out.add(p); for (const a of ancestors(p)) out.add(a); }
    ancestorsCache.set(id, out);
    return out;
  };
  const descendants = id => {
    if (descendantsCache.has(id)) return descendantsCache.get(id);
    const out = new Set();
    for (const c of children.get(id)) { out.add(c); for (const d of descendants(c)) out.add(d); }
    descendantsCache.set(id, out);
    return out;
  };
  return {
    strands, skills, byId, order, children, depth,
    get: id => byId.get(id),
    ancestors, descendants,
    strandOf: id => strands.find(s => s.id === byId.get(id).strand),
    maxGrade: Math.max(...skills.map(s => s.grade)),
  };
}
