import assert from 'node:assert/strict';
import { execFile, spawn } from 'node:child_process';
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { promisify } from 'node:util';
import test from 'node:test';

const exec = promisify(execFile);
const binary = process.env.DREAMINATOR_WEB_BINARY;

test('browser language leaves TV settings alone and preserves unsaved settings', { skip: !binary, timeout: 120000 }, async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'dreaminator-language-'));
  const session = `dreaminator-language-${process.pid}`;
  const browser = async (...args) => (await exec('npx', ['--yes', 'agent-browser@0.41.2', '--session', session, ...args], { timeout: 30000 })).stdout;
  const evaluate = async (script) => {
    const result = JSON.parse(await browser('--json', 'eval', '-b', Buffer.from(script).toString('base64')));
    assert.equal(result.success, true, JSON.stringify(result));
    return result.data.result;
  };
  let service;
  t.after(async () => {
    if (service && service.exitCode === null && service.signalCode === null) {
      const exited = new Promise((done) => service.once('exit', done));
      service.kill('SIGTERM');
      await exited;
    }
    await browser('close').catch(() => {});
    await rm(dir, { recursive: true, force: true });
  });
  const listener = createServer();
  await new Promise((done) => listener.listen(0, '127.0.0.1', done));
  const port = listener.address().port;
  await new Promise((done) => listener.close(done));
  const base = `http://127.0.0.1:${port}`;
  for (const folder of ['data', 'enigma2', 'epgimport', 'picons']) await mkdir(join(dir, folder));
  await writeFile(join(dir, 'data/state.json'), JSON.stringify({
    sources: [], bouquets: [], settings: { serviceType: 4097, streamFormat: 'ts', refreshHour: -1,
      webifUrl: '', picons: false, language: 'ru' }, dirty: false, epg: {}, picons: {},
  }));
  service = spawn(resolve(binary), ['-listen', `127.0.0.1:${port}`, '-data', join(dir, 'data'),
    '-e2dir', join(dir, 'enigma2'), '-epgimport-dir', join(dir, 'epgimport'), '-plugin-dir', '',
    '-picon-dir', join(dir, 'picons'), '-webif', ''], { stdio: 'ignore' });
  const settings = async () => (await (await fetch(`${base}/api/state`)).json()).settings;
  for (let tries = 0; ; tries++) {
    try { await settings(); break; } catch (e) { if (tries > 100) throw e; }
    await new Promise((done) => setTimeout(done, 100));
  }
  await browser('open', `${base}/#/settings`);
  await browser('wait', '#tv-language');
  assert.equal((await settings()).language, 'ru', 'opening the page must not change TV language');

  // Force a different detected browser language independent of the test host.
  await evaluate(`Object.defineProperty(navigator, 'languages', { value: ['fr-FR'], configurable: true });
    localStorage.setItem('lang', 'auto'); window.dispatchEvent(new Event('languagechange'));`);
  await browser('wait', '--fn', 'document.documentElement.lang === "fr"');
  assert.equal((await settings()).language, 'ru');
  await browser('select', '#lang-select', 'en');
  assert.equal((await settings()).language, 'ru', 'explicit browser selection must remain local');

  await evaluate(`const player = document.querySelector('#tv-language').closest('.section-card').nextElementSibling.querySelector('select');
    player.value = '5002'; player.dispatchEvent(new Event('change', { bubbles: true }));`);
  await browser('select', '#tv-language', 'fr');
  await browser('select', '#lang-select', 'de');
  assert.equal(await evaluate('document.querySelector("#tv-language").value'), 'fr');
  assert.equal(await evaluate('document.querySelector("#tv-language").closest(".section-card").nextElementSibling.querySelector("select").value'), '5002');
  assert.equal((await settings()).serviceType, 4097, 'draft is not saved by language selection');
  assert.equal((await settings()).language, 'ru');
  await browser('click', '#save-settings');
  await browser('wait', '--fn', '!document.querySelector("#save-settings").disabled');
  assert.equal((await settings()).language, 'fr');
  assert.equal((await settings()).serviceType, 5002);

  await browser('reload');
  await browser('wait', '#tv-language');
  assert.equal(await evaluate('document.documentElement.lang'), 'de');
  assert.equal(await evaluate('document.querySelector("#tv-language").value'), 'fr');
  await browser('select', '#tv-language', 'auto');
  await browser('click', '#save-settings');
  await browser('wait', '--fn', '!document.querySelector("#save-settings").disabled');
  assert.equal((await settings()).language || '', '', 'auto must restore the receiver language');

  // A failed save must be visible and keep the draft available for retry.
  await browser('select', '#tv-language', 'es');
  await browser('network', 'route', '**/api/settings', '--abort');
  await browser('click', '#save-settings');
  await browser('wait', '--fn', '!document.querySelector("#save-settings").disabled');
  assert.equal((await settings()).language || '', '');
  assert.equal(await evaluate('document.querySelector("#tv-language").value'), 'es');
  await browser('network', 'unroute', '**/api/settings');
  await browser('click', '#save-settings');
  await browser('wait', '--fn', '!document.querySelector("#save-settings").disabled');
  assert.equal((await settings()).language, 'es');
});
