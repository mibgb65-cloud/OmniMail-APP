import type {
  ChatConversationItem,
  ChatMemberBadge,
} from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { SenderAvatar } from "../SenderAvatar";

export function MemberAvatar({ member }: { member: ChatMemberBadge }) {
  return (
    <SenderAvatar
      name={member.name}
      email={member.email}
      avatarText={member.avatarText}
      avatarTone={member.avatarTone}
      small
      className="chat-group-mini-avatar"
    />
  );
}

export function ConversationAvatar({
  item,
  className,
}: {
  item: ChatConversationItem;
  className: string;
}) {
  if (item.kind !== "group")
    return (
      <SenderAvatar
        name={item.displayName}
        email={item.primaryEmail}
        avatarText={item.avatarText}
        avatarTone={item.avatarTone}
        className={className}
      />
    );
  const members = item.groupAvatars?.slice(0, 4) ?? [];
  return (
    <span
      className={`chat-group-avatar-grid ${className}`}
      data-members={members.length}
      aria-hidden="true"
    >
      {members.length < 2 ? (
        <Icon name="users" size={20} />
      ) : (
        members.map((m, index) => (
          <MemberAvatar key={m.email || index} member={m} />
        ))
      )}
    </span>
  );
}
