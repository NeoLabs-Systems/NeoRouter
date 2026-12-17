const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const dir = path.join(__dirname, '../../landing');
const window = {};
vm.runInNewContext(fs.readFileSync(path.join(dir, 'js/download-platform.js'), 'utf8'), {window});
const {detect, recommend} = window.NeoRouterDownloadPlatform;
const page = fs.readFileSync(path.join(dir, 'downloads.html'), 'utf8');
const config = JSON.parse(page.match(/<script id="downloads-config" type="application\/json">([\s\S]+?)<\/script>/)[1]);
const builds = ['linux-x64','linux-arm64','macos-arm64','macos-x64','windows-x64.exe'].map(suffix => {
  const name = 'neorouter-cli-' + suffix;
  const rule = config.rules.find(r => new RegExp(r.pattern).test(name));
  assert.ok(rule, name);
  return {...rule, asset:{name}};
});
test('both Mac CLIs remain available, but an ambiguous MacIntel does not pick either', () => {
  const device = {platform:'MacIntel', userAgent:'Intel Mac OS X'};
  assert.equal(recommend(builds, detect(device)), null);
  for (const [hint,arch] of [['arm','arm64'], ['x86','x64']]) {
    assert.equal(recommend(builds, detect(device,{architecture:hint,bitness:'64'})).arch,arch);
  }
  assert.equal(recommend(builds, detect({...device, maxTouchPoints:5})), null);
});
test('match actual release CPU before OS package preference', () => {
  const arm = detect({userAgent:'Mozilla Linux aarch64 Ubuntu'});
  const x64Deb = {platform:'linux',arch:'x64',asset:{name:'example.deb'}};
  assert.equal(recommend([x64Deb, ...builds], arm).asset.name, 'neorouter-cli-linux-arm64');
  assert.equal(recommend([x64Deb], arm),null);
  for(const hints of [{architecture:'x86',bitness:'32'}, {architecture:'arm',bitness:'64'}])
    assert.equal(recommend(builds, detect({platform:'Win32'},hints)),null);
});
