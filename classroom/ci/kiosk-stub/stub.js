// CI only: stands in for khoj-web's screens on a lab PC, so the test can see where the classroom sent it.
const u = new URL(location.href);
document.getElementById('where').textContent = u.pathname + u.search;
const f = u.searchParams.get('f');
if (f) document.getElementById('what').textContent = 'Book file ' + f + ', page ' + (u.searchParams.get('p') || '1');
