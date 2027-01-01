import assert from 'node:assert/strict';
import { chmodSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { after, before, mock, test } from 'node:test';

import { backendPort, MAX_AGE_MS } from './backend.mjs';

// A stand-in for the Go server: it only answers the health check and says who it is.
const STUB = `#!/usr/bin/env node
require('node:http').createServer((req, res) => res.end(String(process.pid)))
    .listen(Number(process.env.EBK_SERVER_HTTP_PORT), '127.0.0.1');
`;

const name = `ezbookkeeping-${process.arch === 'arm64' ? 'arm64' : 'amd64'}`;
const copied = path.join('/tmp/financeapp', name);
const root = mkdtempSync(path.join(os.tmpdir(), 'amplify-'));
const previousCwd = process.cwd();
const started = new Set();

const pid = async (port) => {
    const id = Number(await (await fetch(`http://127.0.0.1:${port}/`)).text());
    started.add(id);
    return id;
};

before(() => {
    mkdirSync(path.join(root, 'server', 'bin'), { recursive: true });
    writeFileSync(path.join(root, 'server', 'bin', name), STUB);
    chmodSync(path.join(root, 'server', 'bin', name), 0o755);
    rmSync(copied, { force: true });
    process.chdir(root);
    delete process.env.AMPLIFY_DATABASE_HOST;
});

after(() => {
    process.chdir(previousCwd);

    for (const id of started) {
        try { process.kill(id); } catch { /* already gone */ }
    }

    rmSync(copied, { force: true });
    rmSync(root, { recursive: true, force: true });
});

test('does not start without the secret key', async () => {
    delete process.env.EBK_SECURITY_SECRET_KEY;
    await assert.rejects(backendPort(), /EBK_SECURITY_SECRET_KEY/);
});

test('starts once, and again after the server dies', async () => {
    process.env.EBK_SECURITY_SECRET_KEY = 'test-only';

    const first = await pid(await backendPort());
    assert.equal(await pid(await backendPort()), first);

    process.kill(first, 'SIGKILL');

    // The exit reaches the wrapper a moment after the signal.
    let next = first;

    for (let i = 0; i < 100 && next === first; i++) {
        await new Promise((resolve) => setTimeout(resolve, 50));
        next = await backendPort().then(pid).catch(() => first);
    }

    assert.notEqual(next, first);
});

test('replaces an old server and stops it only after the running requests finish', async () => {
    const oldPort = await backendPort();
    const old = await pid(oldPort);
    const drains = [];
    const realSetTimeout = globalThis.setTimeout;
    mock.method(globalThis, 'setTimeout', (fn, ms, ...args) => {
        if (ms > 60_000) {
            drains.push(fn);
            return { unref() {} };
        }

        return realSetTimeout(fn, ms, ...args);
    });
    const later = Date.now() + MAX_AGE_MS + 1;
    mock.method(Date, 'now', () => later);

    try {
        assert.notEqual(await pid(await backendPort()), old);
        assert.equal(await pid(oldPort), old);
        assert.equal(drains.length, 1);
        drains[0]();

        await assert.rejects(async () => {
            for (let i = 0; i < 100; i++) {
                await pid(oldPort);
                await new Promise((resolve) => realSetTimeout(resolve, 50));
            }
        });
    } finally {
        mock.restoreAll();
    }
});
