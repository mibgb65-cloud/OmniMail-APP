import { AddAccountModal } from "./AddAccountModal";
import type { ConnectSuiteOverlayModal } from "./addAccountCatalog";
import { ManualImapModal } from "./ManualImapModal";
import { MuseConnectModal } from "./MuseConnectModal";
import { OAuthFlowModal } from "./OAuthFlowModal";
import { ProviderGuideModal } from "./ProviderGuideModal";
import { WorkBuddyConnectModal } from "./WorkBuddyConnectModal";

export function ConnectSuiteOverlay({
  overlay,
}: {
  overlay: ConnectSuiteOverlayModal;
}) {
  switch (overlay.type) {
    case "add-account":
      return <AddAccountModal />;
    case "provider-guide":
      return (
        <ProviderGuideModal
          provider={overlay.provider}
          restoreTaskId={overlay.restoreTaskId}
          initialProxy={overlay.proxy}
        />
      );
    case "oauth-flow":
      return (
        <OAuthFlowModal
          provider={overlay.provider}
          stage={overlay.stage}
          overlay={overlay}
        />
      );
    case "manual-imap":
      return (
        <ManualImapModal
          restoreTaskId={overlay.restoreTaskId}
          initialProxy={overlay.proxy}
        />
      );
    case "muse-connect":
      return <MuseConnectModal restoreTaskId={overlay.restoreTaskId} />;
    case "workbuddy-connect":
      return <WorkBuddyConnectModal restoreTaskId={overlay.restoreTaskId} />;
  }
}
