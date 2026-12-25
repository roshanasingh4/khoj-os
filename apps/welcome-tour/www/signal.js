// For apps: tell the welcome tour that the child did the job it is teaching (docs/contracts.md, "Welcome tour").
//
//   import { signal } from '/tour/signal.js';
//   signal('chapter.open');   // also 'chapter.read', 'chapter.close', 'ask.answered', 'practice.done', ...
//
// When the app is open inside the tour (a frame), the tour moves on. Either way it adds one to a whole-number
// counter on this computer ("starter job done"), and nothing else: no names, no text, nothing sent.
import { count } from './lib/store.js';

export function signal(event) {
  if (!/^[a-z]+\.[a-z.]+$/.test(event)) return;
  count(`job.${event}`);
  if (window.parent !== window) {
    try { window.parent.postMessage({ type: 'khoj:tour', event }, location.origin); } catch (_) { /* not ours */ }
  }
}
