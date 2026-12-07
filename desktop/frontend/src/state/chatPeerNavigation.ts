import { useEffect, useSyncExternalStore } from "react";
import type { ChatConversationItem } from "../types/chat";

const listeners = new Set<() => void>();
let focusTarget:
  { profile: string; peerEmail: string; revision: number } | undefined;
let revision = 0;
const selectedPeerByProfile: Record<string, string> = {};

const subscribe = (fn: () => void) => {
  listeners.add(fn);
  return () => {
    listeners.delete(fn);
  };
};

export function focusChatPeer(profile: string, peerEmail: string) {
  const clean = peerEmail.trim().toLowerCase();
  if (!clean) return;
  focusTarget = { profile, peerEmail: clean, revision: ++revision };
  selectedPeerByProfile[profile] = clean;
  listeners.forEach((fn) => fn());
}

export function setSelectedChatPeerEmail(profile: string, peerEmail: string) {
  const clean = peerEmail.trim().toLowerCase();
  if ((selectedPeerByProfile[profile] ?? "") === clean) return;
  selectedPeerByProfile[profile] = clean;
  listeners.forEach((fn) => fn());
}

export const useSelectedChatPeerEmail = (profile: string) =>
  useSyncExternalStore(
    subscribe,
    () => selectedPeerByProfile[profile] ?? "",
    () => "",
  );

export function useSyncChatPeerBridge({
  profileId,
  items,
  primaryEmail,
  selectedPeerKey,
  setSelectedPeerKey,
}: {
  profileId: string;
  items: ChatConversationItem[];
  primaryEmail?: string;
  selectedPeerKey: string;
  setSelectedPeerKey: (key: string) => void;
}) {
  const target = useSyncExternalStore(
    subscribe,
    () => (focusTarget?.profile === profileId ? focusTarget : undefined),
    () => undefined,
  );
  useEffect(() => {
    setSelectedChatPeerEmail(profileId, primaryEmail || selectedPeerKey);
  }, [primaryEmail, profileId, selectedPeerKey]);

  useEffect(() => {
    if (!target) return;
    const match = items.find(
      (it) =>
        it.primaryEmail.toLowerCase() === target.peerEmail ||
        it.peerKey.toLowerCase() === target.peerEmail ||
        it.alternateEmails.some((e) => e.toLowerCase() === target.peerEmail),
    );
    setSelectedPeerKey(match ? match.peerKey : target.peerEmail);
  }, [items, setSelectedPeerKey, target]);
}
