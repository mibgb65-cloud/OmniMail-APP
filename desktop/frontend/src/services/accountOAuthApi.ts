import type { FlowStartResult } from "../../bindings/omnimail/internal/oauth/models";
import * as AccountService from "../../bindings/omnimail/services/accountservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type { ProviderId } from "../types/account";
import type { OAuthProxyOptions } from "./accountProxyApi";

export const accountOAuthApi = {
  async startOAuthFlow(
    provider: ProviderId,
    mailboxHint = "",
    options?: OAuthProxyOptions,
  ): Promise<FlowStartResult> {
    if (!isWailsDesktop()) {
      return {
        flowId: `preview-${Date.now()}`,
        authUrl: "https://accounts.example.com/oauth",
        expiresAt: Date.now() + 300000,
      };
    }
    return options
      ? AccountService.StartOAuthFlowWithOptions(
          provider,
          mailboxHint,
          options.accountId ?? "",
          options.proxy ?? null,
          Boolean(options.confirmMailbox),
        )
      : AccountService.StartOAuthFlow(provider, mailboxHint);
  },

  async cancelOAuthFlow(flowId: string): Promise<void> {
    if (isWailsDesktop() && flowId)
      await AccountService.CancelOAuthFlow(flowId);
  },
};
