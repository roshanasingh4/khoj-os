// Making items: one entry point for the app and the tests.
import { GEN } from './gen.js';
import './gen-shape.js';
import './gen-frac.js';
import './gen-alg.js';
import { rng, hashSeed } from './rng.js';

export { GEN };

/** The item for a skill and a seed (a number or a string). Throws if the skill's generator is unknown. */
export function makeItem(skill, seed) {
  const g = GEN[skill.gen];
  if (!g) throw new Error(`skill ${skill.id}: unknown generator ${skill.gen}`);
  const s = typeof seed === 'string' ? hashSeed(seed) : seed >>> 0;
  const item = g(rng(s), skill.p ?? {});
  item.skill = skill.id;
  item.seed = s;
  return item;
}

/** The chance of answering right by guessing, for the mastery and placement models. */
export function guessRate(item) {
  if (item.answer.kind === 'choice') return 1 / (item.answer.n || item.choices.length);
  return 0.03;
}
