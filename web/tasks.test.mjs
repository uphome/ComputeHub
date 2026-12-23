// Optional UI checks: node --test web/tasks.test.mjs (Node 22.7+).
import test from 'node:test';
import assert from 'node:assert/strict';
import { myTasks, tasks } from './js/tasks.js';

const user = 'sample';
const gpu = { index: 2, user, task: 'train', seconds: 60, usedMiB: 2048, totalMiB: 8192, util: 20 };
const node = { id: 'alpha', model: 'demo', online: true, gpus: [gpu] };

test('group by host and count each GPU once even with multiple matching processes', () => {
  const shared = { ...gpu, processes: [
    { user: 'other', task: 'other-process', seconds: 120 },
    { user: 'local', task: 'train-a', seconds: 60 },
    { user: 'local', task: 'train-b', seconds: 90 },
  ] };
  const mine = myTasks({ owner: user, nodes: [
    node,
    { ...node, id: 'beta', owner: 'local', gpus: [shared] },
    { ...node, id: 'gone', online: false },
    { ...node, id: 'unused', owner: 'another' },
  ] });
  assert.deepEqual(mine.groups.map((g) => g.node.id), ['alpha', 'beta']);
  assert.deepEqual([mine.cards, mine.count, mine.offline], [2, 3, 1]);
  const html = tasks(mine, new Set(['alpha']));
  assert.doesNotMatch(html, /other-process|href="#node\/alpha"/);
  assert.match(html, /train-a/);
  assert.match(html, /train-b/);
});

test('escape task strings, exclude offline samples and preserve the empty view', () => {
  const mine = myTasks({ owner: user, nodes: [{ ...node, gpus: [{ ...gpu, task: '<test>' }] }] });
  assert.match(tasks(mine, new Set()), /&lt;test&gt;/);
  const empty = myTasks({ owner: user, nodes: [{ ...node, online: false }] });
  assert.equal(empty.count, 0);
  assert.match(tasks(empty, new Set()), /task-empty/);
});
