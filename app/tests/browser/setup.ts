import { execFileSync, spawn } from 'node:child_process';
import { cpSync, createWriteStream, mkdirSync, mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';

// Runs the built app from a copy, so a development server that is also open can't interfere.
export default async function setup() {
    const database =
        process.env.BROWSER_DATABASE_URL ?? 'postgres://fynance:solo-desarrollo@127.0.0.1:5442/fynance_browser';
    if (!database.includes('_browser')) throw new Error('BROWSER_DATABASE_URL must name a *_browser database');

    const port = process.env.BROWSER_PORT ?? '8020';
    const url = `http://127.0.0.1:${port}`;
    const directory = mkdtempSync(join(tmpdir(), 'fynance-browser-'));
    const binary = join(directory, process.platform === 'win32' ? 'server.exe' : 'server');
    cpSync('public', join(directory, 'public'), { recursive: true, filter: (path) => basename(path) !== 'hot' });
    mkdirSync(join(directory, 'storage/framework'), { recursive: true });
    execFileSync('go', ['build', '-o', binary, './tests/browser/server'], { stdio: 'inherit' });

    Object.assign(process.env, {
        APP_BASE_PATH: directory,
        APP_ENV: 'local',
        APP_KEY: 'base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=',
        APP_LOCALE: 'es',
        APP_URL: url,
        BCRYPT_ROUNDS: '4',
        BROADCAST_CONNECTION: 'log',
        BROWSER_LOG: join(directory, 'server.log'),
        BROWSER_SERVER: binary,
        CACHE_STORE: 'database',
        DATABASE_URL: database,
        INERTIA_SSR: 'false',
        MAIL_MAILER: 'log',
        QUEUE_CONNECTION: 'sync',
        SERVER_PORT: port,
        SESSION_DRIVER: 'database',
    });
    execFileSync(binary, ['migrate'], { cwd: directory, stdio: 'ignore' });
    const keys = execFileSync(binary, ['push:keys'], { cwd: directory, encoding: 'utf8' });
    for (const [, name, value] of keys.matchAll(/(VAPID_\w+)=(\S+)/g)) process.env[name] = value;

    const log = createWriteStream(process.env.BROWSER_LOG!);
    const server = spawn(binary, [], { cwd: directory, stdio: ['ignore', 'pipe', 'pipe'] });
    server.stdout.pipe(log, { end: false });
    server.stderr.pipe(log, { end: false });
    const closed = new Promise((resolve) => server.once('exit', resolve));
    const stop = async () => {
        server.kill();
        await closed;
        await new Promise((resolve) => log.end(resolve));
        rmSync(directory, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
    };
    for (let attempt = 0; attempt < 80; attempt++) {
        if (server.exitCode !== null) break;
        const answer = await fetch(`${url}/up`).catch(() => null);
        if (answer?.ok) return stop;
        await new Promise((resolve) => setTimeout(resolve, 250));
    }
    await stop();
    throw new Error(`The test server did not start on ${url}. Is the port in use?`);
}
