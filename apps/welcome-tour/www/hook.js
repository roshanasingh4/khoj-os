// The setup hook (docs/contracts.md, "Welcome tour"). First-boot setup imports this module when the adult presses
// "Start using the computer", and goes where it says:
//
//   const { afterSetupURL } = await import('/tour/hook.js');
//   location.assign(afterSetupURL({ mode }));
//
// Home: '/tour/?from=setup', the child's first run (setup's last screen says "Now give the computer to your child").
// School: '/tour/?view=lab&lab=1&from=setup', "Tour ready for students": the teacher's page for lab mode (voice off
// by default, teacher-paced stops, printable cards). Once the first tour is done, or if the tour isn't installed
// (the import fails), setup goes to '/' as before.

export const TOUR_URL = '/tour/';

export function tourFinished() {
  try { const p = JSON.parse(localStorage.getItem('khoj.tour') || '{}'); return p.day1 === true || p.finished === true; } catch (_) { return false; }
}

export function afterSetupURL({ mode = 'home' } = {}) {
  if (mode === 'school') return `${TOUR_URL}?view=lab&lab=1&from=setup`;
  if (tourFinished()) return '/';
  return `${TOUR_URL}?from=setup`;
}
