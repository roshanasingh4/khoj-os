// Tiny web servers for the exam test: `node decoy.mjs NAME HOST PORT...` answers every request on each port with
// "decoy NAME PORT", so a test can tell what it reached.
import http from 'node:http';

const [name, host, ...ports] = process.argv.slice(2);
for (const p of ports) {
  http.createServer((req, res) => {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
    res.end(`<!doctype html><title>${name} ${p}</title><h1>decoy ${name} ${p}</h1>`);
  }).listen(+p, host);
}
