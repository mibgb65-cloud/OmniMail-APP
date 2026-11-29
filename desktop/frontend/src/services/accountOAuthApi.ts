import type { FlowStartResult } from "../../bindings/omnimail/internal/oauth/models";
import * as AccountService from "../../bindings/omnimail/services/accountservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type { ProviderId } from "../types/account";

export const accountOAuthApi = {
  async startOAuthFlow(
    provider: ProviderId,
    mailboxHint = "",
  ): Promise<FlowStartResult> {
    if (!isWailsDesktop()) {
      return {
        flowId: `preview-${Date.now()}`,
        authUrl: "https://accounts.example.com/oauth",
        expiresAt: Date.now() + 300000,
      };
    }
    return AccountService.StartOAuthFlow(provider, mailboxHint);
  },

  async cancelOAuthFlow(flowId: string): Promise<void> {
    if (isWailsDesktop() && flowId)
      await AccountService.CancelOAuthFlow(flowId);
  },
};
