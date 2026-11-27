import { createBodyTranslationRenderer } from "../../src/components/mail/translation/translatedText.ts";

export const key = {
  profileId: "profile-a",
  mailId: "mail-a",
  requestId: "request-a",
};
export const options = {
  source: "auto",
  target: "zh-CN",
  mode: "translated",
  includeSubject: true,
};
export const first = {
  ...key,
  source: "en",
  subject: "更新主题",
  segments: { "First paragraph": "第一段", "Mail subject": "更新主题" },
  completedBatches: 1,
  completedSegments: 2,
  totalSegments: 3,
  totalBatches: 2,
};
export const second = {
  ...key,
  source: "en",
  segments: { "Second paragraph": "第二段" },
  completedBatches: 2,
  completedSegments: 3,
  totalSegments: 3,
  totalBatches: 2,
};
export const complete = {
  ...second,
  subject: first.subject,
  segments: { ...first.segments, ...second.segments },
};

export function fakeMailBody() {
  const container = { closest: () => null };
  const spans = new Map();
  const nodes = ["First paragraph", "Second paragraph"].map((data, index) => ({
    data,
    parentElement: container,
    after: (span) => {
      spans.set(index, span);
    },
  }));
  const document = {
    createTreeWalker() {
      let i = -1;
      return {
        get currentNode() {
          return nodes[i];
        },
        nextNode: () => nodes[++i],
      };
    },
    createElement() {
      return {
        ownerDocument: document,
        classList: new Set(),
        addEventListener() {},
        remove() {
          for (const [index, span] of spans)
            if (span === this) spans.delete(index);
        },
      };
    },
  };
  const inner = Object.assign(container, { ownerDocument: document });
  const before = globalThis.NodeFilter;
  globalThis.NodeFilter = { SHOW_TEXT: 4 };
  try {
    return { nodes, spans, render: createBodyTranslationRenderer(inner) };
  } finally {
    globalThis.NodeFilter = before;
  }
}
