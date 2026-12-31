// Starts the Go server next to the Node.js function and keeps one healthy copy of it.
import { spawn } from 'node:child_process';
import { chmodSync, copyFileSync, existsSync, mkdirSync } from 'node:fs';
import net from 'node:net';
import path from 'node:path';

// The Amplify database password is a token that opens new connections for one hour only,
// and the Go server reads the password once. So the server is replaced before the hour ends.
export const MAX_AGE_MS = 45 * 60 * 1000;
// Longer than the 60 s limit of a request, so the old server finishes what it started.
const DRAIN_MS = 65 * 1000;
const START_TIMEOUT_MS = 50 * 1000;

let current = null; // { child, port, startedAt, ready }

export function backendPort() {
    if (!current || Date.now() - current.startedAt > MAX_AGE_MS) {
        const previous = current;
        current = start();

        if (previous) {
            setTimeout(() => previous.child?.kill(), DRAIN_MS).unref();
        }
    }

    return current.ready.then((server) => server.port);
}

function start() {
    const server = { child: null, port: 0, startedAt: Date.now(), ready: null };
    const forget = () => {
        if (current === server) {
            current = null;
        }
    };

    server.ready = run(server, forget).catch((err) => {
        server.child?.kill();
        forget();
        throw err;
    });

    return server;
}

async function run(server, forget) {
    const root = serverRoot();
    const env = { ...process.env, ...(await databaseEnv()) };

    if (!env.EBK_SECURITY_SECRET_KEY) {
        // Without it the server signs sessions with the key published in this repository.
        throw new Error('set the secret EBK_SECURITY_SECRET_KEY in Amplify');
    }

    server.port = await freePort();
    mkdirSync('/tmp/financeapp/storage', { recursive: true });

    server.child = spawn(executable(root), ['server', 'run', '--conf-path', path.join(root, 'conf', 'ezbookkeeping.ini')], {
        cwd: root,
        stdio: 'inherit',
        env: {
            EBK_USER_ENABLE_REGISTER: 'true',
            EBK_AUTH_ENABLE_FORGET_PASSWORD: 'false',
            EBK_MCP_ENABLE_MCP: 'false',
            ...env,
            EBK_SERVER_HTTP_ADDR: '127.0.0.1',
            EBK_SERVER_HTTP_PORT: String(server.port),
            EBK_SERVER_STATIC_ROOT_PATH: path.join(root, 'public'),
            EBK_LOG_MODE: 'console',
            // Only /tmp can be written, and it is lost when the function stops.
            EBK_STORAGE_LOCAL_FILESYSTEM_PATH: '/tmp/financeapp/storage'
        }
    });

    let failure = null;
    server.child.on('error', (err) => { failure = err; forget(); });
    server.child.on('exit', (code) => { failure = new Error(`server exited with code ${code}`); forget(); });

    await healthy(server.port, () => failure);
    await closeDataApi();
    return server;
}

function serverRoot() {
    const root = path.join(process.cwd(), 'server');

    if (!existsSync(root)) {
        throw new Error(`no server files in ${root}`);
    }

    return root;
}

// The bundle is read-only and may lose the executable bit, so the binary runs from /tmp.
function executable(root) {
    const name = `ezbookkeeping-${process.arch === 'arm64' ? 'arm64' : 'amd64'}`;
    const target = path.join('/tmp/financeapp', name);

    if (!existsSync(target)) {
        mkdirSync('/tmp/financeapp', { recursive: true });
        copyFileSync(path.join(root, 'bin', name), target);
        chmodSync(target, 0o755);
    }

    return target;
}

// On Amplify the address and the token come from the platform. Elsewhere the EBK_DATABASE_*
// variables are used as they are.
async function databaseEnv() {
    if (!process.env.AMPLIFY_DATABASE_HOST) {
        return {};
    }

    const config = await amplifyConfig();

    return {
        EBK_DATABASE_TYPE: 'postgres',
        EBK_DATABASE_HOST: `${config.host}:${config.port}`,
        EBK_DATABASE_NAME: config.database,
        EBK_DATABASE_USER: config.user,
        EBK_DATABASE_PASSWD: await config.password(),
        EBK_DATABASE_SSL_MODE: 'verify-full',
        EBK_DATABASE_MAX_OPEN_CONN: '5',
        EBK_DATABASE_MAX_IDLE_CONN: '2'
    };
}

async function amplifyConfig() {
    const { createDatabaseConnector } = await import('@aws-amplifygen3/db-js');
    return createDatabaseConnector().pgConfig();
}

// Amplify also publishes the tables of this database through its own REST API. The app does not
// use that API, so its two roles lose every right on our tables, on each start.
async function closeDataApi() {
    if (!process.env.AMPLIFY_DATABASE_HOST) {
        return;
    }

    const { default: pg } = await import('pg');
    const client = new pg.Client(await amplifyConfig());
    await client.connect();

    try {
        await client.query(REVOKE_SQL);
    } finally {
        await client.end();
    }
}

export const REVOKE_SQL = `
do $$
declare role_name text;
begin
    foreach role_name in array array['anon', 'authenticated'] loop
        if exists (select 1 from pg_roles where rolname = role_name) then
            execute format('revoke all on all tables in schema public from %I', role_name);
            execute format('revoke all on all sequences in schema public from %I', role_name);
        end if;
    end loop;
end $$;
revoke all on all tables in schema public from public;
`;

function freePort() {
    return new Promise((resolve, reject) => {
        const socket = net.createServer();
        socket.on('error', reject);
        socket.listen(0, '127.0.0.1', () => {
            const { port } = socket.address();
            socket.close(() => resolve(port));
        });
    });
}

async function healthy(port, failure) {
    const deadline = Date.now() + START_TIMEOUT_MS;

    while (Date.now() < deadline) {
        if (failure()) {
            throw failure();
        }

        try {
            const res = await fetch(`http://127.0.0.1:${port}/healthz.json`);

            if (res.ok) {
                return;
            }
        } catch {
            // Not listening yet.
        }

        await new Promise((resolve) => setTimeout(resolve, 200));
    }

    throw new Error('the server did not answer in time');
}
