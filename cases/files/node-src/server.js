'use strict';
// A tiny status server. Checked with `node --check`; never started by slipcatch.
const http = require('http');

const routes = {
  '/health': () => ({ ok: true }),
  '/version': () => ({ name: 'status', version: '1.4.2' }),
};

function handle(req, res) {
  const route = routes[req.url];
  if (!route) {
    res.writeHead(404, { 'Content-Type': 'text/plain' });
    res.end('not found\n');
    return;
  }
  res.writeHead(200, { 'Content-Type': 'application/json' });
  res.end(JSON.stringify(route()) + '\n');
}

if (require.main === module) {
  const port = Number(process.env.PORT || 8080);
  http.createServer(handle).listen(port, () => console.log(`listening on ${port}`));
}

module.exports = { handle, routes };
