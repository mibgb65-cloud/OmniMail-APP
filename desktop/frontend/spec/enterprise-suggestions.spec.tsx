import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { useRecipientSuggestions } from "../src/components/contacts/enterprise/useRecipientSuggestions";
import type { Member } from "../src/services/enterpriseDirectory";

const api = vi.hoisted(() => ({
  suggest: vi.fn(),
  suggestRecipients: vi.fn(),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/services/enterpriseDirectory", () => ({
  enterpriseDirectory: api,
}));
vi.mock("../src/services/backendClient", () => ({ contactApi: api }));

function Suggestions({ id, used }: { id: string; used: string[] }) {
  const people = useRecipientSuggestions("space", id, "li", [], used);
  return <span>{people.map((m) => m.email).join(",")}</span>;
}

it("切换发件邮箱后丢弃迟到的结果，并在剔除已选地址后补齐候选", async () => {
  vi.useFakeTimers();
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  const host = document.createElement("div");
  const root = createRoot(host);
  const slow = Promise.withResolvers<Member[]>();
  const rows = Array.from({ length: 8 }, (_, i) => ({
    email: "li" + i + "@example.test",
    name: "Li",
  }));
  api.suggestRecipients.mockResolvedValue([]);
  api.suggest.mockReturnValueOnce(slow.promise).mockResolvedValueOnce(rows);
  try {
    await act(async () => root.render(<Suggestions id="a" used={[]} />));
    await act(async () => {
      await vi.advanceTimersByTimeAsync(130);
    });
    await act(async () => root.render(<Suggestions id="b" used={[]} />));
    await act(async () => {
      await vi.advanceTimersByTimeAsync(130);
    });
    expect(host.textContent).toContain(rows[0].email);
    await act(async () => slow.resolve([]));
    expect(host.textContent).toContain(rows[0].email);
    await act(async () =>
      root.render(
        <Suggestions id="b" used={rows.slice(0, 6).map((m) => m.email)} />,
      ),
    );
    expect(host.textContent).toEqual(
      rows
        .slice(6)
        .map((m) => m.email)
        .join(","),
    );
  } finally {
    await act(async () => root.unmount());
    vi.useRealTimers();
    vi.unstubAllGlobals();
  }
});
