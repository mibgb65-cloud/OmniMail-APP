import { Events } from "@wailsio/runtime";
import { isWailsDesktop } from "./storageHelpers";

export const AGENT_EVENT_TURN_DELTA = "omnimail:agent:turn-delta";
export const AGENT_EVENT_MODELS_UPDATED = "omnimail:agent:models-updated";
export const AGENT_EVENT_AUTOMATION = "omnimail:agent:automation";
export const AGENT_EVENT_ACTIVITY = "omnimail:agent:activity";
export const AGENT_EVENT_TOOL_TRACE = "omnimail:agent:tool-trace";
export const AGENT_EVENT_UI_NAVIGATE = "omnimail:agent:ui-navigate";
export const AGENT_EVENT_UI_HIGHLIGHT = "omnimail:agent:ui-highlight";
export const AGENT_EVENT_LOGIN_URL = "omnimail:agent:login-url";
export const AGENT_EVENT_PERM_REQUEST = "omnimail:agent:permission-request";
export const AGENT_EVENT_PERM_RESOLVED = "omnimail:agent:permission-resolved";
export const AGENT_EVENT_OPEN_DRAFT = "omnimail:mcp:open-draft";

export interface AgentLoginUrlEvent {
  profileId: string;
  engine: string;
  authUrl: string;
}

type AgentEventHandler<T = unknown> = (payload: T) => void;

const localListeners = new Map<string, Set<AgentEventHandler>>();

export function emitAgentEvent<T>(eventName: string, payload: T): void {
  const bucket = localListeners.get(eventName);
  if (!bucket) return;
  bucket.forEach((fn) => fn(payload));
}

export function onAgentEvent<T>(
  eventName: string,
  handler: AgentEventHandler<T>,
): () => void {
  let bucket = localListeners.get(eventName);
  if (!bucket) {
    bucket = new Set();
    localListeners.set(eventName, bucket);
  }
  const wrapped: AgentEventHandler = (payload) => handler(payload as T);
  bucket.add(wrapped);

  let offWails: (() => void) | undefined;
  if (isWailsDesktop()) {
    offWails = Events.On(eventName, (ev) => {
      handler(ev.data as T);
    });
  }

  return () => {
    bucket?.delete(wrapped);
    offWails?.();
  };
}
