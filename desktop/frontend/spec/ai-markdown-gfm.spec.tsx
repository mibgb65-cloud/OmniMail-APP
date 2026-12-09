import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it } from "vitest";
import { AiMarkdown } from "../src/components/ai/AiMarkdown";

let root: Root;

beforeEach(() => {
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("AiMarkdown 完整解析 GFM 表格、删除线与任务列表，并保持外链/图片/原生控件安全边界", async () => {
  const sample = [
    "一、需要你关注或处理",
    "",
    "| 时间 | 来源 | 内容 | 建议 |",
    "|---|---|---|---|",
    "| 10:41 | 火山引擎 | **产品到期预警** `i-abc` | 今天续费 |",
    "| 10:05 | SheerID | 链接过期 https://sheerid.com | 去确认 |",
    "",
    "- [x] 已核查账单",
    "- [ ] ~~暂缓处理~~ 联系客服",
    "",
    "![remote](https://example.com/pixel.png)",
    "<script>alert(1)</script>",
  ].join("\n");

  await act(async () => {
    root.render(<AiMarkdown text={sample} />);
  });

  const wrap = document.querySelector(".ai-markdown-table-wrap");
  const table = wrap?.querySelector("table");
  expect(table).not.toBeNull();
  const headers = Array.from(table!.querySelectorAll("thead th")).map(
    (el) => el.textContent,
  );
  expect(headers).toEqual(["时间", "来源", "内容", "建议"]);
  expect(table!.querySelectorAll("tbody tr")).toHaveLength(2);
  expect(table!.querySelector("tbody strong")?.textContent).toBe(
    "产品到期预警",
  );
  expect(table!.querySelector("tbody code")?.textContent).toBe("i-abc");

  expect(document.querySelector("del")?.textContent).toBe("暂缓处理");
  expect(document.querySelectorAll(".ai-md-task-box")).toHaveLength(2);
  expect(document.querySelectorAll(".ai-md-task-box.is-checked")).toHaveLength(
    1,
  );

  // 安全边界：不渲染 <a>、<img>、<script> 与原生 <input>
  expect(document.querySelector("a")).toBeNull();
  expect(document.querySelector("img")).toBeNull();
  expect(document.querySelector("script")).toBeNull();
  expect(document.querySelector("input")).toBeNull();
});
