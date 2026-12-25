// Writes the days the app would hand to the fleet agent for a simulated lab computer (30 days, 3 classes, a few
// profiles, one not counted, term checks), as JSON on stdout. impact-go/ signs them with impact/record and checks the chain.
import { loadGraph, prng } from './unit/helpers.mjs';
import { makeItem, guessRate } from '../www/js/engine/items.js';
import { startPlacement, nextPlacementSkill, recordPlacement } from '../www/js/engine/placement.js';
import { addDays } from '../www/js/engine/mastery.js';
import { checkpointLevels, addCheckpoint, dayTotals } from '../www/js/engine/impact.js';

const graph = loadGraph(), rnd = prng(7);
const place = (cls, theta) => {
  let st = startPlacement(cls), k = 0;
  for (;;) {
    const sid = nextPlacementSkill(st, graph);
    if (!sid) return st;
    const s = graph.get(sid), item = makeItem(s, 900 + k++);
    st = recordPlacement(st, graph, { sid, correct: s.b < theta + (rnd() - 0.5), guess: guessRate(item) });
  }
};
const profiles = [
  { id: 'a', cls: 4 }, { id: 'b', cls: 4 }, { id: 'c', cls: 6, counted: false }, { id: 'd', cls: 6 }, { id: 'e', cls: 8 },
];
const start = '2026-11-20', daily = [], cps = new Map(profiles.map(p => [p.id, []]));
const out = [];
for (let i = 0; i < 30; i++) {
  const date = addDays(start, i);
  for (const p of profiles) {
    if (rnd() < 0.5) daily.push({ pid: p.id, date, seconds: Math.floor(rnd() * 50 * 60), items: Math.floor(rnd() * 40), mastered: rnd() < 0.2 ? 1 : 0 });
    // Baseline on the first day, a term check when T3 starts (1 December).
    if (i === 0 || date === '2026-12-03') {
      const list = addCheckpoint(cps.get(p.id), { date, grade: p.cls, levels: checkpointLevels(place(p.cls, p.cls - 1 + i / 30), graph, date) });
      if (list) cps.set(p.id, list);
    }
  }
  out.push({ date, ...dayTotals(date, profiles, daily, cps) });
}
process.stdout.write(JSON.stringify({ days: out }));
