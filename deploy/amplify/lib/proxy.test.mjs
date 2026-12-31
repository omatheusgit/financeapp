import assert from 'node:assert/strict';
import http from 'node:http';
import { test } from 'node:test';
import { gzipSync } from 'node:zlib';

import { forward } from './proxy.mjs';

async function withServer(handler, run) {
    const server = http.createServer(handler);
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));

    try {
        await run(server.address().port);
    } finally {
        server.closeAllConnections();
        server.close();
    }
}

test('passes method, path, query, headers and body', () => withServer((req, res) => {
    let body = '';
    req.on('data', (chunk) => body += chunk);
    req.on('end', () => res.end(JSON.stringify([req.method, req.url, req.headers.authorization, body])));
}, async (port) => {
    const res = await forward(new Request('http://app.example/api/x.json?a=1&b=2', {
        method: 'POST', headers: { authorization: 'Bearer t' }, body: '{"k":1}'
    }), port);

    assert.deepEqual(await res.json(), ['POST', '/api/x.json?a=1&b=2', 'Bearer t', '{"k":1}']);
}));

test('keeps a compressed body and repeated headers as the server sent them', () => withServer((req, res) => {
    res.writeHead(201, [['content-encoding', 'gzip'], ['set-cookie', 'a=1'], ['set-cookie', 'b=2']]);
    res.end(gzipSync('oi'));
}, async (port) => {
    const res = await forward(new Request('http://app.example/'), port);

    assert.equal(res.status, 201);
    assert.equal(res.headers.get('content-encoding'), 'gzip');
    assert.deepEqual(res.headers.getSetCookie(), ['a=1', 'b=2']);
    assert.deepEqual(Buffer.from(await res.arrayBuffer()), gzipSync('oi'));
}));

test('answers without a body where none is allowed', () => withServer((req, res) => {
    res.writeHead(304);
    res.end();
}, async (port) => {
    const res = await forward(new Request('http://app.example/sw.js'), port);

    assert.equal(res.status, 304);
    assert.equal(res.body, null);
}));
