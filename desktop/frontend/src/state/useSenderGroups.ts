import { useCallback, useEffect, useRef, useState } from "react";
import {
  ListSenderGroups,
  SetSenderGroup,
} from "../../bindings/omnimail/services/mailservice";
import type { MailItem } from "../types/mail";
import { buildBackendSearchQuery } from "./mailFilter";
import type { RemoteBackfillEligibility } from "./mailListBackfillPolicy";
import { formatListScopeKey } from "./mailListLoadingPolicy";
import {
  senderKey,
  senderOf,
  supportsSenderGroups,
  type SenderIdentity,
} from "./senderGroups";
import { isWailsDesktop } from "./storageHelpers";
import { useProfileGuard } from "./useProfileGuard";

const empty: SenderIdentity[] = [];
const demoRules = new Map<string, SenderIdentity[]>();

export function useSenderGroups(
  profile: string,
  activeAccountId: string | null,
  ctx: RemoteBackfillEligibility,
  setCheckedIds: (ids: string[]) => void,
) {
  const isCurrent = useProfileGuard(profile);
  const [data, setData] = useState<{
    profile: string;
    rules: SenderIdentity[];
    failed?: boolean;
  }>();
  const [revision, retry] = useState(0);
  const [saving, setSaving] = useState(false);
  const writing = useRef(false);
  const [opened, setOpened] = useState<{
    scope: string;
    sender: SenderIdentity;
  }>();
  const scope = JSON.stringify([
    profile,
    formatListScopeKey(activeAccountId, { ...ctx, filterTab: "all" }),
  ]);
  // 在联系人内可切换未读等筛选。离开邮箱、目录或搜索后，返回时显示完整列表。
  if (opened && opened.scope !== scope) setOpened(undefined);
  const current = data?.profile === profile ? data : undefined;
  const rules = current?.rules ?? empty;
  const enabled = supportsSenderGroups(ctx.activeFolder) ? rules : empty;
  const focus =
    opened?.scope === scope
      ? enabled.find((rule) => senderKey(rule) === senderKey(opened.sender))
      : undefined;
  const busy = saving || !current;
  useEffect(() => {
    if (!profile) return;
    let active = true;
    const request = isWailsDesktop()
      ? ListSenderGroups(profile)
      : Promise.resolve(demoRules.get(profile));
    void request.then(
      (items) => {
        if (active) setData({ profile, rules: items?.length ? items : empty });
      },
      () => {
        if (active) setData({ profile, rules: empty, failed: true });
      },
    );
    return () => {
      active = false;
    };
  }, [profile, revision]);

  const close = useCallback(() => setOpened(undefined), []);
  const open = (mail: MailItem) => {
    setCheckedIds([]);
    setOpened({ scope, sender: senderOf(mail) });
  };
  async function save(sender: SenderIdentity, add: boolean) {
    if (!profile || !isCurrent() || busy || writing.current || current?.failed)
      return false;
    writing.current = true;
    setSaving(true);
    try {
      const remaining = rules.filter(
        (rule) => senderKey(rule) !== senderKey(sender),
      );
      const next = add ? [sender, ...remaining] : remaining;
      if (isWailsDesktop()) await SetSenderGroup(profile, sender, add);
      else demoRules.set(profile, next);
      if (!isCurrent()) return false;
      setData({ profile, rules: next });
      setCheckedIds([]);
      if (!add && focus && senderKey(focus) === senderKey(sender)) close();
      return true;
    } finally {
      writing.current = false;
      setSaving(false);
    }
  }
  const buildQuery = useCallback(
    (cursor = "") => {
      const query = buildBackendSearchQuery(
        { ...ctx, activeAccountId },
        cursor,
      );
      if (focus) query.exactSender = focus;
      else if (enabled.length) query.groupBySender = true;
      return query;
    },
    [activeAccountId, ctx, enabled, focus],
  );
  return {
    rules,
    enabled,
    focus,
    open,
    close,
    save,
    busy,
    failed: current?.failed,
    retry: () => retry((n) => n + 1),
    buildQuery,
  };
}
