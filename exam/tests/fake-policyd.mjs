// A stand-in for khoj-policyd's admin socket (docs/contracts.md, exam mode): it acknowledges POST /v1/exam the way
// policyd is asked to, and writes each request to a log the test reads.
import http from 'node:http';
import fs from 'node:fs';

const [sock, log] = process.argv.slice(2);
try { fs.unlinkSync(sock); } catch {}
http.createServer((req, res) => {
  let body = '';
  req.on('data', c => { body += c; });
  req.on('end', () => {
    if (req.method === 'POST' && req.url === '/v1/exam') {
      let v = {};
      try { v = JSON.parse(body); } catch {}
      fs.appendFileSync(log, JSON.stringify({ at: new Date().toISOString(), ...v }) + '\n');
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ exam: { active: !!v.active, exam_id: v.exam_id || '', applied_at: new Date().toISOString() } }));
      return;
    }
    res.writeHead(404); res.end();
  });
}).listen(sock, () => fs.chmodSync(sock, 0o660));
