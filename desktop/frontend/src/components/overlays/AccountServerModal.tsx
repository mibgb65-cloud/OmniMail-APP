import { useApp } from "../../state/AppContext";
import { ImapServerModal } from "./ImapServerModal";
import { JmapServerModal } from "./JmapServerModal";

export function AccountServerModal({ accountId }: { accountId: string }) {
  const { workspace } = useApp();
  const account = workspace.accounts.find((item) => item.id === accountId);
  return account?.protocol === "jmap" ? (
    <JmapServerModal key={accountId} account={account} />
  ) : (
    <ImapServerModal key={accountId} accountId={accountId} />
  );
}
