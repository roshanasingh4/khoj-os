// The setup hook (docs/contracts.md, "Welcome tour"). First-boot setup imports this module when the family presses
// "Start using the computer", and goes where it says:
//
//   const { afterSetupURL } = await import('/tour/hook.js');
//   location.assign(afterSetupURL({ mode }));        // '/tour/?from=setup' or '/'
//
// If the tour isn't installed the import fails, and setup goes to '/' as before. The tour runs after setup at home;
// in school mode the teacher sets the computer up, so setup goes straight home (students start it from Start).

export const TOUR_URL = '/tour/';

export function tourFinished() {
  try { return JSON.parse(localStorage.getItem('khoj.tour') || '{}').finished === true; } catch (_) { return false; }
}

export function afterSetupURL({ mode = 'home' } = {}) {
  if (mode === 'school' || tourFinished()) return '/';
  return `${TOUR_URL}?from=setup`;
}
