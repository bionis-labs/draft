import assert from "node:assert/strict";
import { mock, test } from "node:test";
import { Autosaver } from "./autosave.ts";

function recorder() {
  const saved: Array<[string, string]> = [];
  const errors: unknown[] = [];
  const autosaver = new Autosaver(
    async (id, body) => void saved.push([id, body]),
    (error) => errors.push(error),
    150,
  );
  return { autosaver, saved, errors };
}

test("saves once, 150 ms after typing stops, with the latest text", (context) => {
  context.mock.timers.enable({ apis: ["setTimeout"] });
  const { autosaver, saved } = recorder();

  autosaver.schedule("a", "h");
  context.mock.timers.tick(100);
  autosaver.schedule("a", "hi");
  context.mock.timers.tick(149);
  assert.deepEqual(saved, []);
  context.mock.timers.tick(1);

  return autosaver.flush().then(() => assert.deepEqual(saved, [["a", "hi"]]));
});

test("flush saves right away and leaves nothing for the timer", async (context) => {
  context.mock.timers.enable({ apis: ["setTimeout"] });
  const { autosaver, saved } = recorder();

  autosaver.schedule("a", "text");
  await autosaver.flush();
  context.mock.timers.tick(1000);
  await autosaver.flush();

  assert.deepEqual(saved, [["a", "text"]]);
});

test("scheduling another page saves the first page's pending text first", async (context) => {
  context.mock.timers.enable({ apis: ["setTimeout"] });
  const { autosaver, saved } = recorder();

  autosaver.schedule("a", "first");
  autosaver.schedule("b", "second");
  await autosaver.flush();

  assert.deepEqual(saved, [["a", "first"], ["b", "second"]]);
});

test("saves run one at a time in the order they were asked for", async () => {
  mock.timers.reset();
  const order: string[] = [];
  const autosaver = new Autosaver(
    async (_id, body) => {
      order.push(`start ${body}`);
      await new Promise((resolve) => setImmediate(resolve));
      order.push(`end ${body}`);
    },
    () => {},
    0,
  );

  autosaver.schedule("a", "one");
  void autosaver.flush();
  autosaver.schedule("a", "two");
  await autosaver.flush();

  assert.deepEqual(order, ["start one", "end one", "start two", "end two"]);
});

test("a failed save is reported and the next save still runs", async () => {
  const errors: unknown[] = [];
  const saved: string[] = [];
  let first = true;
  const autosaver = new Autosaver(
    async (_id, body) => {
      if (first) {
        first = false;
        throw new Error("disk full");
      }
      saved.push(body);
    },
    (error) => errors.push(error),
    0,
  );

  autosaver.schedule("a", "one");
  await autosaver.flush();
  autosaver.schedule("a", "two");
  await autosaver.flush();

  assert.equal(errors.length, 1);
  assert.deepEqual(saved, ["two"]);
});


test("the saver is idle only with nothing pending and nothing in flight", async (context) => {
  context.mock.timers.enable({ apis: ["setTimeout"] });
  const { autosaver } = recorder();

  assert.equal(autosaver.isIdle(), true);
  autosaver.schedule("a", "text");
  assert.equal(autosaver.isIdle(), false);
  const done = autosaver.flush();
  assert.equal(autosaver.isIdle(), false);
  await done;
  assert.equal(autosaver.isIdle(), true);
});
