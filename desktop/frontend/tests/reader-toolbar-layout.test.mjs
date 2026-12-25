import assert from "node:assert/strict";
import { test } from "node:test";
import {
  getReaderToolbarLayout,
  getReaderToolbarRequiredWidth,
} from "../src/components/mail/reader/readerToolbarLayout.ts";

test("翻译与 AI 移入正文后，阅读工具栏利用腾出的宽度显示常用操作", () => {
  const narrow = getReaderToolbarLayout(480 - 2 * 18);
  assert.equal(narrow.density, "labels");
  assert.deepEqual(narrow.actions, ["reply", "reply-all", "forward", "label"]);
  assert.equal(narrow.showDelete, true);

  const medium = getReaderToolbarLayout(600 - 2 * 18);
  assert.equal(medium.density, "labels");
  assert.equal(medium.showCount, false);
  assert.deepEqual(medium.actions, [
    "reply",
    "reply-all",
    "forward",
    "archive",
    "label",
  ]);

  const wide = getReaderToolbarLayout(820);
  assert.deepEqual(wide.actions, [
    "reply",
    "reply-all",
    "forward",
    "archive",
    "snooze",
    "label",
  ]);
  assert.equal(wide.showCount, true);
  assert.equal(getReaderToolbarLayout(820), wide);
});

test("收纳断点只在固定占位全部放得下时升级", () => {
  for (const threshold of [140, 176, 212, 248, 374, 444, 514, 608, 698]) {
    const smaller = getReaderToolbarLayout(threshold - 0.1);
    const larger = getReaderToolbarLayout(threshold);
    assert.notEqual(smaller, larger);
    assert.equal(getReaderToolbarRequiredWidth(larger), threshold);
    assert.ok(
      smaller.actions.every((action) => larger.actions.includes(action)),
    );
  }

  for (let width = 200; width <= 900; width += 0.5) {
    assert.ok(
      getReaderToolbarRequiredWidth(getReaderToolbarLayout(width)) <= width,
    );
  }
});

test("极窄时先让常规操作和删除进入更多菜单，不扩展工具栏最小占位", () => {
  const minimum = getReaderToolbarLayout(104);
  assert.equal(getReaderToolbarLayout(0), minimum);
  assert.equal(getReaderToolbarLayout(139), minimum);
  assert.deepEqual(minimum.actions, []);
  assert.equal(minimum.showDelete, false);
  assert.equal(getReaderToolbarRequiredWidth(minimum), 104);
});
