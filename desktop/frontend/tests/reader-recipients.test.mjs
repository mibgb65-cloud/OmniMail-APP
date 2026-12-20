import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import {
  parseRecipientList,
  splitRecipientTokens,
} from "../src/utils/recipientList.ts";

test("parseRecipientList 无损解析大量收件人、引号逗号姓名与历史无引号逗号姓名", () => {
  const many = Array.from({ length: 250 }, (_, idx) => {
    const n = idx + 1;
    if (n === 2) return `"Doe, John" <member2@corp.example>`;
    if (n === 3) return `"Ops; Security" <member3@corp.example>`;
    return `成员 ${n} <member${n}@corp.example>`;
  }).join(", ");

  const parsed = parseRecipientList(many);
  assert.equal(parsed.length, 250);
  assert.deepEqual(parsed[1], {
    name: "Doe, John",
    email: "member2@corp.example",
    raw: `"Doe, John" <member2@corp.example>`,
  });
  assert.deepEqual(parsed[2], {
    name: "Ops; Security",
    email: "member3@corp.example",
    raw: `"Ops; Security" <member3@corp.example>`,
  });
  assert.equal(parsed[249].name, "成员 250");
  assert.equal(parsed[249].email, "member250@corp.example");

  const legacyUnquoted = parseRecipientList(
    "Doe, John <john@example.com>, Smith, Jane <jane@example.com>, solo@example.com",
  );
  assert.equal(legacyUnquoted.length, 3);
  assert.equal(legacyUnquoted[0].name, "Doe, John");
  assert.equal(legacyUnquoted[0].email, "john@example.com");
  assert.equal(legacyUnquoted[1].name, "Smith, Jane");
  assert.equal(legacyUnquoted[1].email, "jane@example.com");
  assert.equal(legacyUnquoted[2].name, "");
  assert.equal(legacyUnquoted[2].email, "solo@example.com");
});

test("parseRecipientList 兼容数组输入、顿号姓名与描述性无邮箱前缀文案", () => {
  assert.deepEqual(
    splitRecipientTokens(["Alice <a@x.com>", "b@x.com; c@x.com"]),
    ["Alice <a@x.com>", "b@x.com", "c@x.com"],
  );
  assert.equal(parseRecipientList("陆星河、陈以安、周明远").length, 3);
  assert.equal(
    parseRecipientList("邀请：陆星河、陈以安、周明远 · 来自工作邮箱").length,
    1,
  );
  assert.deepEqual(parseRecipientList("same@x.com <same@x.com>"), [
    { name: "", email: "same@x.com", raw: "same@x.com <same@x.com>" },
  ]);
});

test("阅读器收件人展开区与写信收件人芯片容器具备限高滚动样式保护", () => {
  const stylesDir = path.resolve(
    path.dirname(fileURLToPath(import.meta.url)),
    "../src/styles",
  );
  const readerRecipientsCss = readFileSync(
    path.join(stylesDir, "mail-reader-recipients.css"),
    "utf8",
  );
  const composeCss = readFileSync(path.join(stylesDir, "compose.css"), "utf8");

  assert.match(
    readerRecipientsCss,
    /\.reader-detail-headers-scroll\s*\{[^}]*max-height:\s*220px;/s,
  );
  assert.match(
    composeCss,
    /\.recipient-chips\s*\{[^}]*max-height:\s*96px;[^}]*overflow-y:\s*auto;/s,
  );
});
