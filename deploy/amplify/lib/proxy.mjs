import http from 'node:http';
import { Readable } from 'node:stream';

import { backendPort } from './backend.mjs';

// Headers that belong to one connection and must not be copied to the next.
const HOP_BY_HOP = new Set(['connection', 'keep-alive', 'proxy-authenticate', 'proxy-authorization',
    'te', 'trailer', 'transfer-encoding', 'upgrade']);
// These statuses cannot carry a body in a Response.
const NO_BODY = new Set([101, 204, 205, 304]);

// node:http and not fetch: fetch would decompress the body and keep the content-encoding header.
export function forward(request, port) {
    const url = new URL(request.url);
    const headers = {};

    for (const [name, value] of request.headers) {
        if (!HOP_BY_HOP.has(name)) {
            headers[name] = value;
        }
    }

    return new Promise((resolve, reject) => {
        const upstream = http.request({ host: '127.0.0.1', port, method: request.method,
            path: url.pathname + url.search, headers }, (res) => {
            const out = new Headers();

            for (let i = 0; i < res.rawHeaders.length; i += 2) {
                if (!HOP_BY_HOP.has(res.rawHeaders[i].toLowerCase())) {
                    out.append(res.rawHeaders[i], res.rawHeaders[i + 1]);
                }
            }

            const empty = request.method === 'HEAD' || NO_BODY.has(res.statusCode);

            if (empty) {
                res.resume();
            }

            resolve(new Response(empty ? null : Readable.toWeb(res), { status: res.statusCode, headers: out }));
        });

        upstream.on('error', reject);

        if (request.body) {
            Readable.fromWeb(request.body).on('error', reject).pipe(upstream);
        } else {
            upstream.end();
        }
    });
}

export async function proxy(request) {
    let port;

    try {
        port = await backendPort();
        return await forward(request, port);
    } catch (err) {
        console.error('[financeapp] request failed:', err.message);
        return new Response('O ambiente de teste não conseguiu iniciar o servidor. Veja os logs no Amplify.',
            { status: 502, headers: { 'content-type': 'text/plain; charset=utf-8' } });
    }
}
