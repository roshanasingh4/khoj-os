// Where the tour sends children: every address is a page on this computer (docs/contracts.md).
export const HOME_URL = '/';
export const TYPING_TRAINER_URL = 'http://127.0.0.1:8741/';   // apps/skills-typing
export const CODE_URL = '/coding/';                           // apps/coding
export const LIFE_URL = '/life-skills/';                      // apps/life-skills, on the shell's origin
export const STORE_URL = 'http://127.0.0.1:8747/';            // store/ (Khoj Apps); an app is /app/<id>

/** The jobs on the home screen and the apps that do them (the help hub lists them in this order). `id` is the
 *  launcher id in /api/apps (apps.d); `builtin` apps are part of khoj-web's home. */
export const APPS = [
  { job: 'chapter', tile: 'books', url: '/books/', builtin: true },
  { job: 'ask', tile: 'ask', url: '/ask/', builtin: true },
  { job: 'practice', tile: 'practice', url: '/practice/', id: 'khoj-practice' },
  { job: 'lookup', tile: 'wiki', url: '/wiki/', builtin: true },
  { job: 'typing', tile: 'typing', url: TYPING_TRAINER_URL, id: 'khoj-skills' },
  { job: 'code', tile: 'code', url: CODE_URL, builtin: true },
  { job: 'life', tile: 'life', url: LIFE_URL, id: 'khoj-lifeskills' },
  { job: 'apps', tile: 'store', url: STORE_URL, id: 'khoj-store' },
];
