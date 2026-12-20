import assert from "node:assert/strict";
import { test } from "node:test";
import {
  formatRecipientDisplay,
  isValidEmailAddress,
  isValidRecipientToken,
  resolveReplyTargets,
  validateRecipientTokens,
} from "../src/utils/replyTarget.ts";

test("isValidEmailAddress 与 isValidRecipientToken 准确区分有效和无效地址", () => {
  assert.equal(isValidEmailAddress("alice@example.com"), true);
  assert.equal(isValidEmailAddress("Bob+tag@sub.corp.co"), true);
  assert.equal(isValidEmailAddress(""), false);
  assert.equal(isValidEmailAddress("noreply"), false);
  assert.equal(isValidEmailAddress("user@localhost"), false);
  assert.equal(isValidEmailAddress("user@.example.com"), false);
  assert.equal(isValidEmailAddress("bad addr@example.com"), false);

  assert.equal(isValidRecipientToken("Alice <alice@example.com>"), true);
  assert.equal(isValidRecipientToken('"Doe, John" <john@example.com>'), true);
  assert.equal(isValidRecipientToken("System <>"), false);
  assert.equal(isValidRecipientToken("Display Only"), false);
});

test("resolveReplyTargets 遵循 Reply-To 优先、无效回退 From、双无效返回空", () => {
  assert.deepEqual(
    resolveReplyTargets({
      senderName: "NoReply",
      senderEmail: "noreply@corp.com",
      rawHeaders: "Reply-To: Support <support@corp.com>\r\n",
    }),
    { recipients: ["Support <support@corp.com>"], source: "reply-to" },
  );

  assert.deepEqual(
    resolveReplyTargets({
      senderName: "Alice",
      senderEmail: "alice@corp.com",
      rawHeaders: "Reply-To: invalid-token\r\n",
    }),
    { recipients: ["Alice <alice@corp.com>"], source: "from" },
  );

  assert.deepEqual(
    resolveReplyTargets({
      senderName: "系统",
      senderEmail: "noreply",
      rawHeaders: "Reply-To: <>\r\nFrom: daemon\r\n",
    }),
    { recipients: [], source: "none" },
  );

  assert.deepEqual(
    validateRecipientTokens(
      '"Doe, John" <john@corp.com>, bad-addr, JOHN@corp.com, bob@corp.com',
    ),
    {
      valid: ['"Doe, John" <john@corp.com>', "bob@corp.com"],
      invalid: ["bad-addr"],
      allTokens: [
        '"Doe, John" <john@corp.com>',
        "bad-addr",
        "JOHN@corp.com",
        "bob@corp.com",
      ],
    },
  );

  assert.equal(formatRecipientDisplay("System", ""), "");
  assert.equal(
    formatRecipientDisplay("Doe, John", "john@corp.com"),
    '"Doe, John" <john@corp.com>',
  );
});
