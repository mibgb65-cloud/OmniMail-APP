import { memo, useLayoutEffect, useMemo, useRef, type MouseEvent } from "react";
import type { AppContextValue } from "../../state/AppContext";
import type { MailItem } from "../../types/mail";
import { MailCard } from "./MailCard";
import { SenderGroupRow } from "./sender-groups/SenderGroupRow";

interface MailActions {
  openGroup: (mail: MailItem) => void;
  openMail: (id: string) => void;
  toggleChecked: (id: string) => void;
  toggleStar: (ids: string[]) => void;
  onContextMenu: (mail: MailItem, event: MouseEvent<HTMLElement>) => void;
}

interface RowProps {
  mail: MailItem;
  compact: boolean;
  checked: boolean;
  selected: boolean;
  summarized: boolean;
  agentHighlighted: boolean;
  selectionMode: boolean;
  actions: MailActions;
}

const MailRow = memo(function MailRow({ actions, ...props }: RowProps) {
  const { mail } = props;
  if (mail.senderGroup)
    return (
      <SenderGroupRow
        mail={mail}
        selected={props.selected}
        compact={props.compact}
        onOpen={() => actions.openGroup(mail)}
        onMenu={(event) => actions.onContextMenu(mail, event)}
      />
    );
  return (
    <MailCard
      {...props}
      onSelect={() => actions.openMail(mail.id)}
      onToggleCheck={() => actions.toggleChecked(mail.id)}
      onToggleStar={() => actions.toggleStar([mail.id])}
      onContextMenu={(event) => actions.onContextMenu(mail, event)}
    />
  );
});

// 事件读取最后一次提交的操作，避免草稿和 AI 更新让每行收到新的闭包。
function useRowActions(actions: MailActions) {
  const latest = useRef(actions);
  useLayoutEffect(() => {
    latest.current = actions;
  }, [actions]);
  return useMemo<MailActions>(
    () => ({
      openMail: (id) => latest.current.openMail(id),
      openGroup: (mail) => latest.current.openGroup(mail),
      toggleChecked: (id) => latest.current.toggleChecked(id),
      toggleStar: (ids) => latest.current.toggleStar(ids),
      onContextMenu: (mail, event) => latest.current.onContextMenu(mail, event),
    }),
    [],
  );
}

type MailRowsProps = Pick<
  AppContextValue,
  "mailStore" | "aiStore" | "agentBridge"
> & {
  compact: boolean;
  onRead?: () => void;
  onContextMenu: MailActions["onContextMenu"];
};

export function MailRows({
  onRead,
  mailStore,
  aiStore,
  agentBridge,
  compact,
  onContextMenu,
}: MailRowsProps) {
  const {
    filteredMails,
    checkedIds,
    selectedMail,
    openMail,
    toggleChecked,
    toggleStar,
  } = mailStore;
  const actions = useRowActions({
    openGroup: mailStore.senderGroups?.open,
    openMail: (id) => {
      onRead?.();
      openMail(id);
    },
    toggleChecked,
    toggleStar,
    onContextMenu,
  });
  const checked = useMemo(() => new Set(checkedIds), [checkedIds]);
  return filteredMails.map((mail) => (
    <MailRow
      key={mail.id}
      mail={mail}
      compact={compact}
      actions={actions}
      summarized={aiStore.hasMailSummary(mail)}
      selected={selectedMail?.id === mail.id}
      agentHighlighted={Boolean(agentBridge?.highlightedIdSet.has(mail.id))}
      checked={checked.has(mail.id)}
      selectionMode={checked.size > 0}
    />
  ));
}
