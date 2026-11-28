import assert from "node:assert/strict";
import test from "node:test";
import { runTranslationRequest } from "../src/components/mail/translation/translationRequest.ts";
import {
  applyTranslationBatch,
  canReuseTranslation,
  changeTranslationMode,
  failTranslation,
  finishTranslation,
  matchesTranslationRequest,
  startTranslation,
} from "../src/components/mail/translation/translationStreamState.ts";
import {
  complete,
  fakeMailBody,
  first,
  key,
  options,
  second,
} from "./helpers/fakeTranslationBody.mjs";

test("第二批挂起时第一批的标题和正文已进入渲染，第二段保持原文", async () => {
  const body = fakeMailBody();
  let entry = startTranslation(key, options, "bilibili");
  let listener;
  let subscribedBeforeCall = false;
  let unsubscribed = false;
  let finish;
  const waitingForSecond = new Promise((resolve) => {
    finish = resolve;
  });
  const running = runTranslationRequest(
    key,
    (handler) => {
      listener = handler;
      return () => {
        unsubscribed = true;
      };
    },
    () => {
      subscribedBeforeCall = typeof listener === "function";
      listener(first);
      return waitingForSecond;
    },
    (batch) => {
      entry = applyTranslationBatch(entry, batch);
      body.render(
        entry.mode === "original"
          ? undefined
          : { mode: entry.mode, ...entry.result.content },
      );
    },
    matchesTranslationRequest,
  );

  assert.equal(subscribedBeforeCall, true);
  assert.equal(unsubscribed, false);
  assert.equal(entry.phase, "pending");
  assert.equal(entry.result.content.subject, "更新主题");
  assert.deepEqual(
    body.nodes.map((node) => node.data),
    ["第一段", "Second paragraph"],
  );
  entry = changeTranslationMode(entry, "original");
  body.render();
  listener(second);
  assert.equal(entry.mode, "original");
  assert.deepEqual(
    body.nodes.map((node) => node.data),
    ["First paragraph", "Second paragraph"],
  );
  finish(complete);
  entry = finishTranslation(entry, await running);
  assert.equal(unsubscribed, true);
  assert.equal(entry.mode, "original");
  assert.equal(entry.result.content.segments["Second paragraph"], "第二段");
});

test("双语仅追加已完成段落；后续批次不会替换已有双语节点", () => {
  const body = fakeMailBody();
  body.render({ mode: "bilingual", target: "zh-CN", segments: first.segments });
  assert.equal(body.spans.size, 1);
  const firstSpan = body.spans.get(0);
  body.render({
    mode: "bilingual",
    target: "zh-CN",
    segments: complete.segments,
  });
  assert.equal(body.spans.get(0), firstSpan);
  assert.equal(body.spans.get(1).textContent, " 第二段");
  assert.deepEqual(
    body.nodes.map((node) => node.data),
    ["First paragraph", "Second paragraph"],
  );
});

test("部分失败、终态先到与重试不会丢失有效译文或误标完整缓存", () => {
  const started = startTranslation(key, options, "bilibili");
  const partial = finishTranslation(started, {
    ...first,
    failedSegments: 1,
    failureMessage: "翻译服务暂时限制请求，请稍后再试。",
  });
  assert.equal(partial.phase, "partial");
  assert.equal(partial.failedSegments, 1);
  assert.match(partial.error, /限制请求/);
  assert.equal(partial.result.content.segments["First paragraph"], "第一段");
  assert.equal(canReuseTranslation(partial, options, "bilibili"), false);
  assert.equal(applyTranslationBatch(partial, first), partial);
  const retryKey = { ...key, requestId: "retry" };
  const retried = startTranslation(
    retryKey,
    options,
    "bilibili",
    changeTranslationMode(partial, "original"),
    true,
  );
  assert.equal(retried.mode, "original");
  assert.equal(retried.completedBatches, 0);
  assert.equal(retried.completedSegments, 2);
  assert.equal(
    startTranslation(retryKey, options, "bilibili", partial, true, true)
      .completedSegments,
    0,
  );
  assert.equal(retried.result.content.subject, first.subject);
  assert.equal(applyTranslationBatch(retried, first), retried);
  assert.equal(failTranslation(retried, retryKey, "网络失败").phase, "partial");
  const final = finishTranslation(retried, { ...complete, ...retryKey });
  assert.equal(canReuseTranslation(final, options, "bilibili"), true);
  assert.deepEqual(final.result.content.segments, complete.segments);
  assert.equal(applyTranslationBatch(final, { ...first, ...retryKey }), final);
});

test("缓存回填不闪烁，只有新到的双语段落加入浮现类", () => {
  const body = fakeMailBody();
  const entry = finishTranslation(startTranslation(key, options, "ai"), {
    ...complete,
    cached: true,
  });
  assert.equal(entry.animateNew, false);
  body.render({
    mode: "bilingual",
    target: "zh-CN",
    segments: first.segments,
    animateNew: entry.animateNew,
  });
  body.render({
    mode: "bilingual",
    target: "zh-CN",
    segments: complete.segments,
    animateNew: true,
  });
  assert.equal(body.spans.get(0).classList.has("omnimail-tr-enter"), false);
  assert.equal(body.spans.get(1).classList.has("omnimail-tr-enter"), true);
});
